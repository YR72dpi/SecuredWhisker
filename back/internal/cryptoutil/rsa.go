// Package cryptoutil provides the RSA key management and OAEP
// encryption/decryption primitives used to protect credentials and private
// key hand-offs between clients and this service. It mirrors the behaviour
// of the Symfony CryptService (phpseclib3) and the front-end's Web Crypto
// RSA-OAEP/SHA-256 implementation (see front/lib/Crypto/RsaLib.ts), so keys
// are encoded as PKCS8 (private) / PKIX-SPKI (public) PEM blocks.
package cryptoutil

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

const (
	privateKeyFileName = "privateKey.key"
	publicKeyFileName  = "publicKey.key"
	keyBits            = 2048
)

// RSAService holds the service's own RSA keypair and exposes the operations
// needed by the HTTP handlers (decrypting client-encrypted secrets, proving
// the key pair is valid, signing messages).
type RSAService struct {
	privateKey     *rsa.PrivateKey
	PrivateKeyPath string
	PublicKeyPath  string
	PublicKeyPEM   []byte
}

// LoadOrGenerate ensures an RSA key pair exists under keysDir (generating one
// on first boot, just like the `app:generate-rsa-keys` Symfony command) and
// loads it into memory.
func LoadOrGenerate(keysDir string) (*RSAService, error) {
	if err := os.MkdirAll(keysDir, 0o750); err != nil {
		return nil, fmt.Errorf("unable to create keys directory: %w", err)
	}

	privatePath := filepath.Join(keysDir, privateKeyFileName)
	publicPath := filepath.Join(keysDir, publicKeyFileName)

	if _, err := os.Stat(privatePath); os.IsNotExist(err) {
		if err := generateAndPersistKeyPair(privatePath, publicPath); err != nil {
			return nil, err
		}
	}

	privatePEM, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, fmt.Errorf("unable to read private key: %w", err)
	}
	publicPEM, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, fmt.Errorf("unable to read public key: %w", err)
	}

	privateKey, err := ParsePrivateKeyPEM(privatePEM)
	if err != nil {
		return nil, fmt.Errorf("unable to parse private key: %w", err)
	}

	return &RSAService{
		privateKey:     privateKey,
		PrivateKeyPath: privatePath,
		PublicKeyPath:  publicPath,
		PublicKeyPEM:   publicPEM,
	}, nil
}

func generateAndPersistKeyPair(privatePath, publicPath string) error {
	privateKey, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		return fmt.Errorf("unable to generate RSA key pair: %w", err)
	}

	if err := os.WriteFile(privatePath, EncodePrivateKeyPEM(privateKey), 0o600); err != nil {
		return fmt.Errorf("unable to write private key: %w", err)
	}
	if err := os.WriteFile(publicPath, EncodePublicKeyPEM(&privateKey.PublicKey), 0o644); err != nil {
		return fmt.Errorf("unable to write public key: %w", err)
	}

	return nil
}

// EncodePrivateKeyPEM encodes an RSA private key as a PKCS8 PEM block.
func EncodePrivateKeyPEM(key *rsa.PrivateKey) []byte {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		// rsa.PrivateKey always marshals successfully.
		panic(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

// EncodePublicKeyPEM encodes an RSA public key as a PKIX/SPKI PEM block.
func EncodePublicKeyPEM(key *rsa.PublicKey) []byte {
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		panic(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
}

// ParsePrivateKeyPEM decodes a PKCS8 (or PKCS1, for compatibility) PEM block
// into an RSA private key.
func ParsePrivateKeyPEM(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM block")
	}

	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("PEM block does not contain an RSA private key")
		}
		return rsaKey, nil
	}

	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// ParsePublicKeyPEM decodes a PKIX/SPKI PEM block into an RSA public key.
func ParsePublicKeyPEM(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM block")
	}

	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("PEM block does not contain an RSA public key")
	}
	return rsaKey, nil
}

// Decrypt decrypts a base64-encoded RSA-OAEP/SHA-256 ciphertext produced by
// the client (see RsaLib.textToCrypted on the front-end), mirroring
// CryptService::decrypt.
func (s *RSAService) Decrypt(encryptedBase64 string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("invalid base64 payload: %w", err)
	}

	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, s.privateKey, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("unable to decrypt payload: %w", err)
	}

	return string(plaintext), nil
}

// SignAndVerify signs an arbitrary message with the service's private key
// and immediately verifies the signature with the matching public key,
// mirroring ApiController::getServerPublicKey's integrity self-check.
func (s *RSAService) SignAndVerify(message string) error {
	hashed := sha256.Sum256([]byte(message))

	signature, err := rsa.SignPSS(rand.Reader, s.privateKey, crypto.SHA256, hashed[:], nil)
	if err != nil {
		return fmt.Errorf("unable to sign message: %w", err)
	}

	if err := rsa.VerifyPSS(&s.privateKey.PublicKey, crypto.SHA256, hashed[:], signature, nil); err != nil {
		return fmt.Errorf("signature verification failed: %w", err)
	}

	return nil
}
