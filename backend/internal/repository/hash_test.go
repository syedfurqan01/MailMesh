package repository

import "testing"

func TestHashTokenStable(t *testing.T) {
	a := HashToken("secret")
	b := HashToken("secret")
	c := HashToken("other")
	if a != b {
		t.Fatal("hash not stable")
	}
	if a == c {
		t.Fatal("different inputs should differ")
	}
	if len(a) != 64 {
		t.Fatalf("expected sha256 hex length 64, got %d", len(a))
	}
}
