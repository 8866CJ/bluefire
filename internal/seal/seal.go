// Package seal keeps the answer key off the disk in readable form. It is
// obfuscation with authentication, not DRM: see docs/DESIGN.md §5.
package seal

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/scenario"
)

// Bundle is everything the engine needs, as stored (encrypted) on the image.
type Bundle struct {
	Version    int                          `json:"v"`
	ScenarioID string                       `json:"id"`
	Name       string                       `json:"name"`
	Facts      check.Facts                  `json:"facts"`
	Checks     []scenario.CheckDef          `json:"checks"`
	Groups     []scenario.Group             `json:"groups"`
	Stash      map[string]map[string]string `json:"stash"` // per-check journal ("" = base setup)
	Engine     scenario.Engine              `json:"engine"`
	EngineSHA  string                       `json:"engine_sha256"` // hash of the installed engine binary
	DebugHash  string                       `json:"debug_hash"`    // HashAnswer of the coach's debug passphrase, "" = debug view off
	// Review is the answer key page, sealed again under ReviewKey. The engine opens it only after
	// the competitor ends the round from the review page (see D-review in docs/DECISIONS.md).
	// Empty when the image was built with --no-review.
	Review []byte `json:"review,omitempty"`
}

const magic = "BFSEAL1\n"

func derive(secret []byte, purpose string) []byte {
	k, err := hkdf.Key(sha256.New, secret, nil, "bluefire/"+purpose, 32)
	if err != nil {
		panic(err)
	}
	return k
}

// ReviewKey seals the answer key that the review page shows once the round has ended.
func ReviewKey(secret []byte) []byte { return derive(secret, "review") }

// MACKey is the key used for state-file and scoreboard authentication.
func MACKey(secret []byte, purpose string) []byte { return derive(secret, "mac/"+purpose) }

// Seal compresses and encrypts data. The nonce is derived from the key and
// plaintext so that sealing is reproducible.
func Seal(secret, data []byte) []byte {
	var z bytes.Buffer
	w, _ := gzip.NewWriterLevel(&z, gzip.BestCompression)
	w.Write(data)
	w.Close()
	key := derive(secret, "bundle")
	m := hmac.New(sha256.New, derive(secret, "nonce"))
	m.Write(z.Bytes())
	nonce := m.Sum(nil)[:12]
	blk, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(blk)
	out := append([]byte(magic), nonce...)
	return gcm.Seal(out, nonce, z.Bytes(), []byte(magic))
}

var ErrTampered = errors.New("sealed data is corrupt or was modified")

func Open(secret, blob []byte) ([]byte, error) {
	if len(blob) < len(magic)+12+16 || string(blob[:len(magic)]) != magic {
		return nil, ErrTampered
	}
	blk, _ := aes.NewCipher(derive(secret, "bundle"))
	gcm, _ := cipher.NewGCM(blk)
	nonce, ct := blob[len(magic):len(magic)+12], blob[len(magic)+12:]
	z, err := gcm.Open(nil, nonce, ct, []byte(magic))
	if err != nil {
		return nil, ErrTampered
	}
	r, err := gzip.NewReader(bytes.NewReader(z))
	if err != nil {
		return nil, ErrTampered
	}
	return io.ReadAll(io.LimitReader(r, 64<<20))
}

func SealBundle(secret []byte, b *Bundle) []byte {
	j, _ := json.Marshal(b)
	return Seal(secret, j)
}

func OpenBundle(secret, blob []byte) (*Bundle, error) {
	j, err := Open(secret, blob)
	if err != nil {
		return nil, err
	}
	var b Bundle
	if err := json.Unmarshal(j, &b); err != nil {
		return nil, ErrTampered
	}
	return &b, nil
}

// ---- secret splitting ----

const trailerMagic = "\x00BFK1"

// The image secret is 32 bytes: half is appended to the engine binary, half
// lives in a small file. Neither half alone opens the bundle.

// AppendTrailer returns the engine binary with half of the secret appended.
func AppendTrailer(bin, half []byte) []byte {
	out := append(append([]byte{}, StripTrailer(bin)...), trailerMagic...)
	return append(out, half...)
}

func StripTrailer(bin []byte) []byte {
	n := len(trailerMagic) + 16
	if len(bin) > n && string(bin[len(bin)-n:len(bin)-16]) == trailerMagic {
		return bin[:len(bin)-n]
	}
	return bin
}

func readTrailer(bin []byte) ([]byte, bool) {
	n := len(trailerMagic) + 16
	if len(bin) > n && string(bin[len(bin)-n:len(bin)-16]) == trailerMagic {
		return bin[len(bin)-16:], true
	}
	return nil, false
}

// LoadSecret reassembles the image secret from the engine binary and the id file.
func LoadSecret(enginePath, idPath string) ([]byte, error) {
	bin, err := os.ReadFile(enginePath)
	if err != nil {
		return nil, err
	}
	a, ok := readTrailer(bin)
	if !ok {
		return nil, errors.New("engine binary carries no image key (was it replaced?)")
	}
	idHex, err := os.ReadFile(idPath)
	if err != nil {
		return nil, err
	}
	b, err := hex.DecodeString(strings.TrimSpace(string(idHex)))
	if err != nil || len(b) != 16 {
		return nil, errors.New("image id file is damaged")
	}
	return append(append([]byte{}, a...), b...), nil
}

func FileSHA256(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]), nil
}

func SHA256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// ---- answer hashing (forensics, debug passphrase) ----

// Normalize makes answer comparison forgiving: case, surrounding and repeated
// whitespace, and trailing punctuation do not matter.
func Normalize(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	return strings.TrimRight(s, ".;, ")
}

const pbkdfIter = 60000

// HashAnswer returns "salt$hash" for the normalized answer.
func HashAnswer(answer, salt string) string {
	k, _ := pbkdf2.Key(sha256.New, Normalize(answer), []byte(salt), pbkdfIter, 32)
	return salt + "$" + hex.EncodeToString(k)
}

// AnswerMatches reports whether the candidate matches a stored HashAnswer value.
func AnswerMatches(stored, candidate string) bool {
	salt, _, ok := strings.Cut(stored, "$")
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(HashAnswer(candidate, salt)), []byte(stored)) == 1
}
