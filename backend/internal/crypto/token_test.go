package crypto

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	c, err := NewTokenCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	ct, err := c.Encrypt("access-token-value")
	if err != nil {
		t.Fatal(err)
	}
	if string(ct) == "access-token-value" {
		t.Fatal("ciphertext should differ from plaintext")
	}
	pt, err := c.Decrypt(ct)
	if err != nil {
		t.Fatal(err)
	}
	if pt != "access-token-value" {
		t.Fatalf("got %q", pt)
	}
}

func TestRejectBadKeyLength(t *testing.T) {
	if _, err := NewTokenCipher([]byte("short")); err == nil {
		t.Fatal("expected error")
	}
}
