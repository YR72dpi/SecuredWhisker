package cryptoutil

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"path/filepath"
	"testing"
)

func TestLoadOrGenerate_GeneratesAndReusesKeyPair(t *testing.T) {
	dir := t.TempDir()

	svc, err := LoadOrGenerate(dir)
	if err != nil {
		t.Fatalf("LoadOrGenerate failed: %v", err)
	}
	if svc.PrivateKeyPath != filepath.Join(dir, privateKeyFileName) {
		t.Fatalf("unexpected private key path: %s", svc.PrivateKeyPath)
	}

	// Loading again should reuse the already generated key pair rather than
	// regenerating a new one.
	svc2, err := LoadOrGenerate(dir)
	if err != nil {
		t.Fatalf("second LoadOrGenerate failed: %v", err)
	}
	if string(svc.PublicKeyPEM) != string(svc2.PublicKeyPEM) {
		t.Fatalf("expected the same public key to be reused across loads")
	}
}

func TestRSAService_Decrypt_MatchesFrontendOAEPScheme(t *testing.T) {
	dir := t.TempDir()
	svc, err := LoadOrGenerate(dir)
	if err != nil {
		t.Fatalf("LoadOrGenerate failed: %v", err)
	}

	publicKey, err := ParsePublicKeyPEM(svc.PublicKeyPEM)
	if err != nil {
		t.Fatalf("ParsePublicKeyPEM failed: %v", err)
	}

	plaintext := "super-secret-password"
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, []byte(plaintext), nil)
	if err != nil {
		t.Fatalf("EncryptOAEP failed: %v", err)
	}
	encoded := base64.StdEncoding.EncodeToString(ciphertext)

	decrypted, err := svc.Decrypt(encoded)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("expected %q, got %q", plaintext, decrypted)
	}
}

func TestRSAService_SignAndVerify(t *testing.T) {
	dir := t.TempDir()
	svc, err := LoadOrGenerate(dir)
	if err != nil {
		t.Fatalf("LoadOrGenerate failed: %v", err)
	}

	if err := svc.SignAndVerify("hello"); err != nil {
		t.Fatalf("SignAndVerify failed: %v", err)
	}
}
