package engine

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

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
			if windowsToast != nil && windowsToast(h, toastScript(title, body, wav, sounds)) {
				return
			}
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

// windowsToast launches a PowerShell -EncodedCommand of script, detached, in
// the active console user's session and reports whether it started. It is set
// by notify_windows.go and is nil elsewhere; false means "fall back to msg.exe".
var windowsToast func(h host.Host, script string) bool

// psq quotes s as a PowerShell single-quoted literal (no expansion possible).
func psq(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// toastScript builds the PowerShell that shows a toast (title/body XML-escaped
// by .NET, silent so the wav is the only sound) and plays wav if sounds is on.
// If the WinRT toast API is missing it falls back to msg.exe in that session.
func toastScript(title, body, wav string, sounds bool) string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	line("$ErrorActionPreference='Stop'")
	line("$t=" + psq(title))
	line("$b=" + psq(body))
	line("try{")
	line("[void][Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime]")
	line("[void][Windows.Data.Xml.Dom.XmlDocument,Windows.Data.Xml.Dom.XmlDocument,ContentType=WindowsRuntime]")
	line("$x=New-Object Windows.Data.Xml.Dom.XmlDocument")
	line(`$x.LoadXml('<toast><visual><binding template="ToastGeneric"><text>'+[Security.SecurityElement]::Escape($t)+'</text><text>'+[Security.SecurityElement]::Escape($b)+'</text></binding></visual><audio silent="true"/></toast>')`)
	line(`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe').Show([Windows.UI.Notifications.ToastNotification]::new($x))`)
	line("}catch{ & msg.exe * /TIME:8 ('Bluefire: '+$t+' - '+$b) }")
	if sounds {
		line("try{ (New-Object System.Media.SoundPlayer(" + psq(wav) + ")).PlaySync() }catch{}")
	}
	return b.String()
}

// encodedCommand is the base64 UTF-16LE form powershell -EncodedCommand takes,
// so no untrusted text ever touches the command line.
func encodedCommand(script string) string {
	u := utf16.Encode([]rune(script))
	buf := make([]byte, 0, 2*len(u))
	for _, c := range u {
		buf = append(buf, byte(c), byte(c>>8))
	}
	return base64.StdEncoding.EncodeToString(buf)
}
