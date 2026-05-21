package auth

import "testing"

func TestHashPassword_RoundTrip(t *testing.T) {
	h, err := HashPassword("hello-world-12345")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !VerifyPassword("hello-world-12345", h) {
		t.Fatalf("expected verify ok")
	}
}

func TestVerifyPassword_Wrong(t *testing.T) {
	h, _ := HashPassword("right-password")
	if VerifyPassword("wrong-password", h) {
		t.Fatalf("expected verify fail")
	}
}

func TestVerifyPassword_Tampered(t *testing.T) {
	if VerifyPassword("x", "$argon2id$v=19$m=65536,t=3,p=2$AAAA$BBBB") {
		t.Fatalf("expected verify fail on garbage")
	}
	if VerifyPassword("x", "not-encoded") {
		t.Fatalf("expected verify fail on malformed")
	}
}
