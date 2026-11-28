package host

import (
	"crypto/sha512"
	"crypto/subtle"
	"strings"
)

const b64 = "./0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// SHA512Crypt implements the $6$ scheme (5000 rounds) so that password hashes
// are reproducible from the seed and no guest tool is needed.
func SHA512Crypt(password, salt string) string {
	if len(salt) > 16 {
		salt = salt[:16]
	}
	p, s := []byte(password), []byte(salt)
	hb := sha512.New()
	hb.Write(p)
	hb.Write(s)
	hb.Write(p)
	b := hb.Sum(nil)

	ha := sha512.New()
	ha.Write(p)
	ha.Write(s)
	n := len(p)
	for ; n > 64; n -= 64 {
		ha.Write(b)
	}
	ha.Write(b[:n])
	for n = len(p); n > 0; n >>= 1 {
		if n&1 == 1 {
			ha.Write(b)
		} else {
			ha.Write(p)
		}
	}
	a := ha.Sum(nil)

	hp := sha512.New()
	for range p {
		hp.Write(p)
	}
	dp := hp.Sum(nil)
	pp := make([]byte, 0, len(p))
	for len(pp) < len(p) {
		pp = append(pp, dp...)
	}
	pp = pp[:len(p)]

	hs := sha512.New()
	for i := 0; i < 16+int(a[0]); i++ {
		hs.Write(s)
	}
	ss := hs.Sum(nil)[:len(s)]

	for i := 0; i < 5000; i++ {
		c := sha512.New()
		if i&1 == 1 {
			c.Write(pp)
		} else {
			c.Write(a)
		}
		if i%3 != 0 {
			c.Write(ss)
		}
		if i%7 != 0 {
			c.Write(pp)
		}
		if i&1 == 1 {
			c.Write(a)
		} else {
			c.Write(pp)
		}
		a = c.Sum(nil)
	}
	var out strings.Builder
	out.WriteString("$6$" + salt + "$")
	emit := func(b2, b1, b0 byte, n int) {
		w := uint(b2)<<16 | uint(b1)<<8 | uint(b0)
		for ; n > 0; n-- {
			out.WriteByte(b64[w&0x3f])
			w >>= 6
		}
	}
	x, y, z := 0, 21, 42
	for i := 0; i < 21; i++ {
		emit(a[x], a[y], a[z], 4)
		x, y, z = (y+1)%63, (z+1)%63, (x+1)%63
	}
	emit(0, 0, a[63], 2)
	return out.String()
}

// CryptMatches reports whether plain produces hash. Only $6$ hashes can be
// verified; any other scheme returns false (Bluefire only plants $6$, so a
// different scheme means the password was changed).
func CryptMatches(hash, plain string) bool {
	if hash == "" {
		return plain == ""
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[1] != "6" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(SHA512Crypt(plain, parts[2])), []byte(hash)) == 1
}
