// Package aeslib est le portage Go de la classe TypeScript AesLib.
//
// Compatible avec WebCrypto (AES-GCM, clé 256 bits, IV 12 octets) :
//   - la clé est échangée en base64 (32 octets bruts)
//   - encryptedData = base64(ciphertext || tag GCM de 16 octets)
//   - iv = base64(12 octets)
package cryptoutil

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

const (
	keySize     = 32 // 256 bits
	gcmNonceLen = 12 // 12 octets pour GCM
)

// Encrypted représente le résultat d'un chiffrement.
type Encrypted struct {
	EncryptedData string `json:"encryptedData"`
	IV            string `json:"iv"`
}

// GenerateAESKey génère une clé AES-256 aléatoire encodée en base64.
func GenerateAESKey() (string, error) {
	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("error generating AES key: %w", err)
	}
	return base64.StdEncoding.EncodeToString(key), nil
}

// TextToCrypted chiffre un texte avec une clé base64 (AES-256-GCM).
func TextToCrypted(text, keyBase64 string) (*Encrypted, error) {
	if text == "" {
		return nil, errors.New("invalid input: 'text' must be a non-empty string")
	}
	if keyBase64 == "" {
		return nil, errors.New("invalid input: 'keyBase64' must be a non-empty string")
	}

	gcm, err := newGCM(keyBase64)
	if err != nil {
		return nil, fmt.Errorf("error encrypting text: %w", err)
	}

	iv := make([]byte, gcmNonceLen)
	if _, err := rand.Read(iv); err != nil {
		return nil, fmt.Errorf("error encrypting text: %w", err)
	}

	// Seal ajoute le tag d'authentification à la fin, comme WebCrypto.
	encrypted := gcm.Seal(nil, iv, []byte(text), nil)

	return &Encrypted{
		EncryptedData: base64.StdEncoding.EncodeToString(encrypted),
		IV:            base64.StdEncoding.EncodeToString(iv),
	}, nil
}

// CryptedToText déchiffre des données chiffrées avec TextToCrypted
// (ou avec la version TypeScript).
func CryptedToText(encryptedData, iv, keyBase64 string) (string, error) {
	if encryptedData == "" {
		return "", errors.New("invalid input: 'encryptedData' must be a non-empty string")
	}
	if iv == "" {
		return "", errors.New("invalid input: 'iv' must be a non-empty string")
	}
	if keyBase64 == "" {
		return "", errors.New("invalid input: 'keyBase64' must be a non-empty string")
	}

	gcm, err := newGCM(keyBase64)
	if err != nil {
		return "", fmt.Errorf("error decrypting text: %w", err)
	}

	encrypted, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", fmt.Errorf("error decrypting text: %w", err)
	}
	ivBytes, err := base64.StdEncoding.DecodeString(iv)
	if err != nil {
		return "", fmt.Errorf("error decrypting text: %w", err)
	}
	if len(ivBytes) != gcmNonceLen {
		return "", fmt.Errorf("error decrypting text: iv must be %d bytes", gcmNonceLen)
	}

	plain, err := gcm.Open(nil, ivBytes, encrypted, nil)
	if err != nil {
		return "", fmt.Errorf("error decrypting text: %w", err)
	}
	return string(plain), nil
}

// IterateToMakePasswordLonger répète le texte jusqu'à atteindre 32 octets,
// tronque à 32 octets puis encode en base64 (même comportement que la
// version TypeScript). Attention : ce n'est PAS une dérivation de clé sûre
// (voir la note sur PBKDF2/Argon2 plus bas).
func IterateToMakePasswordLonger(text string) (string, error) {
	if text == "" {
		return "", errors.New("invalid input: 'text' must be a non-empty string")
	}
	src := []byte(text)
	result := make([]byte, 0, keySize+len(src))
	for len(result) < keySize {
		result = append(result, src...)
	}
	return base64.StdEncoding.EncodeToString(result[:keySize]), nil
}

// ExportKey / ImportKey : en Go la clé est déjà un []byte, ces helpers
// convertissent simplement de/vers base64.

func ExportKey(key []byte) (string, error) {
	if len(key) == 0 {
		return "", errors.New("invalid input: 'key' must be a valid key")
	}
	return base64.StdEncoding.EncodeToString(key), nil
}

func ImportKey(keyBase64 string) ([]byte, error) {
	if keyBase64 == "" {
		return nil, errors.New("invalid input: 'keyBase64' must be a non-empty string")
	}
	key, err := base64.StdEncoding.DecodeString(keyBase64)
	if err != nil {
		return nil, fmt.Errorf("error importing key: %w", err)
	}
	switch len(key) {
	case 16, 24, 32:
		return key, nil
	}
	return nil, fmt.Errorf("error importing key: invalid key length %d", len(key))
}

/* === Utilitaires === */

func newGCM(keyBase64 string) (cipher.AEAD, error) {
	key, err := ImportKey(keyBase64)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}