package host

import "testing"

func TestSHA512Crypt(t *testing.T) {
	// Reference vectors from the SHA-crypt specification.
	got := SHA512Crypt("Hello world!", "saltstring")
	want := "$6$saltstring$svn8UoSVapNtMuq1ukKS4tPQd8iKwSMHWjl/O817G3uBnIFNjnQJuesI68u4OTLiBFdcbYEdFCoEOfaS35inz1"
	if got != want {
		t.Fatalf("got %s", got)
	}
	if !CryptMatches(want, "Hello world!") || CryptMatches(want, "hello") || CryptMatches("$y$abc$def", "x") {
		t.Fatal("CryptMatches")
	}
}
