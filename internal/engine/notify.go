package engine

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"bluefire/internal/host"
)

// tone synthesizes a short mono WAV: one sine segment per frequency.
func tone(freqs []float64, segMs int) []byte {
	const rate = 22050
	seg := rate * segMs / 1000
	n := seg * len(freqs)
	var b bytes.Buffer
	hdr := make([]byte, 44)
	copy(hdr, "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:], uint32(36+2*n))
	copy(hdr[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(hdr[16:], 16)
	binary.LittleEndian.PutUint16(hdr[20:], 1)
	binary.LittleEndian.PutUint16(hdr[22:], 1)
	binary.LittleEndian.PutUint32(hdr[24:], rate)
	binary.LittleEndian.PutUint32(hdr[28:], rate*2)
	binary.LittleEndian.PutUint16(hdr[32:], 2)
	binary.LittleEndian.PutUint16(hdr[34:], 16)
	copy(hdr[36:], "data")
	binary.LittleEndian.PutUint32(hdr[40:], uint32(2*n))
	b.Write(hdr)
	for i, f := range freqs {
		for j := 0; j < seg; j++ {
			env := math.Min(1, math.Min(float64(j), float64(seg-j))/400) // fade in/out, no clicks
			v := int16(9000 * env * math.Sin(2*math.Pi*f*float64(i*seg+j)/rate))
			binary.Write(&b, binary.LittleEndian, v)
		}
	}
	return b.Bytes()
}

// WriteSounds creates the gain/loss sounds next to the engine.
func WriteSounds(dir string) {
	os.WriteFile(filepath.Join(dir, "gain.wav"), tone([]float64{659.25, 880}, 140), 0o644)
	os.WriteFile(filepath.Join(dir, "loss.wav"), tone([]float64{440, 311.13}, 180), 0o644)
}

// DesktopNotifier shows a desktop notification (and optionally plays a sound)
// in the session of the (you) user. Failures are silent: scoring never
// depends on a desktop being present.
func DesktopNotifier(h host.Host, user string, sounds bool, dir string) func(title, body string, gain bool) {
	return func(title, body string, gain bool) {
		wav := filepath.Join(dir, "loss.wav")
		if gain {
			wav = filepath.Join(dir, "gain.wav")
		}
		if h.OS() == "windows" {
			h.Run("msg.exe", "*", "/TIME:8", "Bluefire: "+title+" - "+body)
			return
		}
		u, ok := host.FindUser(h, user)
		if !ok {
			return
		}
		rt := "/run/user/" + strconv.Itoa(u.UID)
		if !host.Exists(h, rt+"/bus") {
			return
		}
		icon := "dialog-warning"
		if gain {
			icon = "emblem-default"
		}
		env := []string{"-u", user, "--", "env", "DBUS_SESSION_BUS_ADDRESS=unix:path=" + rt + "/bus", "XDG_RUNTIME_DIR=" + rt}
		h.Run("runuser", append(env, "notify-send", "-a", "Bluefire", "-i", icon, title, body)...)
		if sounds {
			if _, code, err := h.Run("runuser", append(env, "paplay", wav)...); err != nil || code != 0 {
				h.Run("runuser", append(env, "aplay", "-q", wav)...)
			}
		}
	}
}
