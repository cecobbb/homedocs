package crypto

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	msg := []byte(`{"access_token":"abc","refresh_token":"xyz"}`)

	enc1, err := Encrypt(key, msg)
	if err != nil {
		t.Fatalf("Encrypt error = %v", err)
	}
	enc2, err := Encrypt(key, msg)
	if err != nil {
		t.Fatalf("Encrypt second error = %v", err)
	}
	if enc1 == enc2 {
		t.Fatalf("expected unique ciphertexts due to random nonce")
	}

	dec, err := Decrypt(key, enc1)
	if err != nil {
		t.Fatalf("Decrypt error = %v", err)
	}
	if !bytes.Equal(dec, msg) {
		t.Fatalf("decrypted mismatch: got %q want %q", dec, msg)
	}

	wrongKey := make([]byte, 32)
	wrongKey[0] = 99
	if _, err := Decrypt(wrongKey, enc1); err == nil {
		t.Fatalf("expected error decrypting with wrong key")
	}

	if _, err := Encrypt([]byte("short"), msg); err == nil {
		t.Fatalf("expected error with non-32-byte key")
	}
}

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected PHC prefix: %q", hash)
	}

	ok, err := VerifyPassword("correct-horse-battery-staple", hash)
	if err != nil || !ok {
		t.Fatalf("expected password verification to pass, ok=%v err=%v", ok, err)
	}

	ok, err = VerifyPassword("wrong-password", hash)
	if err != nil || ok {
		t.Fatalf("expected wrong password to fail, ok=%v err=%v", ok, err)
	}

	if _, err := VerifyPassword("x", "not-a-hash"); err == nil {
		t.Fatalf("expected error on malformed hash")
	}
}

func TestTokens(t *testing.T) {
	t1, err := GenerateToken(32)
	if err != nil {
		t.Fatalf("GenerateToken error = %v", err)
	}
	t2, err := GenerateToken(32)
	if err != nil {
		t.Fatalf("GenerateToken error = %v", err)
	}
	if t1 == t2 || len(t1) < 32 {
		t.Fatalf("unexpected tokens: %q %q", t1, t2)
	}
	h1 := HashToken(t1)
	h2 := HashToken(t1)
	if h1 != h2 || len(h1) != 64 {
		t.Fatalf("unexpected hash: %q", h1)
	}
}
