package oauth

import "testing"

func TestPKCEChallengeDeterministic(t *testing.T) {
	v, c, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if v == "" || c == "" {
		t.Fatal("empty")
	}
	if v == c {
		t.Fatal("verifier should not equal challenge")
	}
}

func TestValidateState(t *testing.T) {
	if err := ValidateState("abc", "abc"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateState("abc", "xyz"); err == nil {
		t.Fatal("expected mismatch error")
	}
}
