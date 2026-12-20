package crypto

import "testing"

func TestCipherRoundTrip(t *testing.T) {
	c, err := NewCipher("super-secret-master-key-for-testing")
	if err != nil {
		t.Fatalf("NewCipher failed: %v", err)
	}
	plain := []byte(`{"cookie":"session=abc123; pjwt=xyz"}`)
	enc, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if string(enc) == string(plain) {
		t.Fatal("ciphertext must not equal plaintext")
	}
	got, err := c.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if string(got) != string(plain) {
		t.Fatalf("got %q, want %q", got, plain)
	}
}

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("StrongPass123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !VerifyPassword(hash, "StrongPass123!") {
		t.Fatal("expected password to verify")
	}
	if VerifyPassword(hash, "WrongPass") {
		t.Fatal("expected wrong password to fail verification")
	}
}
