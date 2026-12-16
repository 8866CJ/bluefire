#!/usr/bin/env python3
"""Save one screenshot of a Proxmox VM's console as PNG: pve-screen.py <vmid> <out.png> [node]

For unattended installs that stop on a screen (no guest agent yet). Uses the API token from PVE_HOST,
PVE_TOKEN_ID, PVE_TOKEN_SECRET (needs VM.Console), the VNC websocket (vncproxy + vncwebsocket) and a
minimal RFB 3.8 client: VNC auth with the ticket, raw encoding, one full framebuffer. Standard library
plus `cryptography` (DES for VNC auth) only.
"""
import base64, json, os, socket, ssl, struct, sys, urllib.parse, urllib.request, zlib

from cryptography.hazmat.primitives.ciphers import Cipher, modes
try:
    from cryptography.hazmat.decrepit.ciphers.algorithms import TripleDES
except ImportError:
    from cryptography.hazmat.primitives.ciphers.algorithms import TripleDES


def api(method, path, data=None):
    host = os.environ['PVE_HOST']
    url = f'https://{host}:8006/api2/json{path}'
    body = urllib.parse.urlencode(data).encode() if data else None
    req = urllib.request.Request(url, data=body, method=method, headers={
        'Authorization': f"PVEAPIToken={os.environ['PVE_TOKEN_ID']}={os.environ['PVE_TOKEN_SECRET']}"})
    ctx = ssl.create_default_context(); ctx.check_hostname = False; ctx.verify_mode = ssl.CERT_NONE
    with urllib.request.urlopen(req, context=ctx, timeout=30) as r:
        return json.load(r)['data']


class WS:
    """Just enough of a websocket client for binary frames."""
    def __init__(self, host, path, headers):
        ctx = ssl.create_default_context(); ctx.check_hostname = False; ctx.verify_mode = ssl.CERT_NONE
        self.s = ctx.wrap_socket(socket.create_connection((host, 8006), timeout=30), server_hostname=host)
        key = base64.b64encode(os.urandom(16)).decode()
        req = (f'GET {path} HTTP/1.1\r\nHost: {host}:8006\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n'
               f'Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: binary\r\n'
               + ''.join(f'{k}: {v}\r\n' for k, v in headers.items()) + '\r\n')
        self.s.sendall(req.encode())
        resp = b''
        while b'\r\n\r\n' not in resp:
            c = self.s.recv(1)
            if not c: raise ConnectionError('websocket closed during handshake')
            resp += c
        if b' 101 ' not in resp.split(b'\r\n')[0]: raise ConnectionError(resp.decode(errors='replace').strip())
        self.buf = b''

    def send(self, data):
        mask = os.urandom(4); n = len(data)
        hdr = bytes([0x82]) + (bytes([0x80 | n]) if n < 126 else bytes([0x80 | 126]) + struct.pack('>H', n) if n < 65536 else bytes([0x80 | 127]) + struct.pack('>Q', n))
        self.s.sendall(hdr + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))

    def _raw(self, n):
        out = b''
        while len(out) < n:
            c = self.s.recv(n - len(out))
            if not c: raise ConnectionError('websocket closed')
            out += c
        return out

    def _frame(self):
        b0, b1 = self._raw(2); n = b1 & 0x7f
        if n == 126: n = struct.unpack('>H', self._raw(2))[0]
        elif n == 127: n = struct.unpack('>Q', self._raw(8))[0]
        mask = self._raw(4) if b1 & 0x80 else None
        data = self._raw(n)
        if mask: data = bytes(b ^ mask[i % 4] for i, b in enumerate(data))
        op = b0 & 0x0f
        if op == 8: raise ConnectionError('websocket closed by server')
        return data if op in (0, 1, 2) else b''

    def read(self, n):
        while len(self.buf) < n: self.buf += self._frame()
        out, self.buf = self.buf[:n], self.buf[n:]
        return out


def vnc_response(password, challenge):
    key = bytes(int(f'{b:08b}'[::-1], 2) for b in password.encode()[:8].ljust(8, b'\0'))   # VNC reverses each key byte's bits
    enc = Cipher(TripleDES(key), modes.ECB()).encryptor()
    return enc.update(challenge) + enc.finalize()


def png(path, w, h, rgb_rows):
    def chunk(t, d): return struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    raw = b''.join(b'\0' + r for r in rgb_rows)
    with open(path, 'wb') as f:
        f.write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(raw, 6)) + chunk(b'IEND', b''))


def main():
    vmid, out = sys.argv[1], sys.argv[2]; node = sys.argv[3] if len(sys.argv) > 3 else json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'pve.json')))['node']
    p = api('POST', f'/nodes/{node}/qemu/{vmid}/vncproxy', {'websocket': 1})
    q = urllib.parse.urlencode({'port': p['port'], 'vncticket': p['ticket']})
    ws = WS(os.environ['PVE_HOST'], f'/api2/json/nodes/{node}/qemu/{vmid}/vncwebsocket?{q}',
            {'Authorization': f"PVEAPIToken={os.environ['PVE_TOKEN_ID']}={os.environ['PVE_TOKEN_SECRET']}"})
    ws.read(12); ws.send(b'RFB 003.008\n')
    types = ws.read(ws.read(1)[0])
    if 2 not in types: raise SystemExit(f'no VNC auth offered: {list(types)}')
    ws.send(b'\x02'); ws.send(vnc_response(p['ticket'], ws.read(16)))
    if struct.unpack('>I', ws.read(4))[0] != 0: raise SystemExit('VNC auth failed')
    ws.send(b'\x01')
    w, h = struct.unpack('>HH', ws.read(4)); ws.read(16); ws.read(struct.unpack('>I', ws.read(4))[0])
    ws.send(struct.pack('>BxxxBBBBHHHBBBxxx', 0, 32, 24, 0, 1, 255, 255, 255, 16, 8, 0))   # 32bpp little-endian BGRX
    ws.send(struct.pack('>BxHi', 2, 1, 0))                                                   # raw encoding only
    ws.send(struct.pack('>BBHHHH', 3, 0, 0, 0, w, h))
    fb = bytearray(w * h * 3); got = 0
    while got < w * h:
        t = ws.read(1)[0]
        if t == 0:
            ws.read(1); n = struct.unpack('>H', ws.read(2))[0]
            for _ in range(n):
                x, y, rw, rh, enc = struct.unpack('>HHHHi', ws.read(12))
                if enc == -223:   # DesktopSize pseudo-rectangle
                    continue
                if enc != 0: raise SystemExit(f'unexpected encoding {enc}')
                data = ws.read(rw * rh * 4)
                for row in range(rh):
                    src = data[row * rw * 4:(row + 1) * rw * 4]; o = ((y + row) * w + x) * 3
                    fb[o:o + rw * 3] = bytes(c for i in range(rw) for c in (src[i * 4 + 2], src[i * 4 + 1], src[i * 4]))
                got += rw * rh
        elif t == 1: ws.read(3); ws.read(struct.unpack('>H', ws.read(2))[0] * 6)   # colour map
        elif t == 2: pass                                                          # bell
        elif t == 3: ws.read(3); ws.read(struct.unpack('>I', ws.read(4))[0])       # cut text
        else: raise SystemExit(f'unexpected server message {t}')
    png(out, w, h, [bytes(fb[r * w * 3:(r + 1) * w * 3]) for r in range(h)])
    print(f'{out}: {w}x{h}')


if __name__ == '__main__':
    main()
