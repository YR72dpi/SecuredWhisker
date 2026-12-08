package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"

	"securedWhisker/back/internal/models"
)

const jwtKeyBits = 2048

// Claims is the JWT payload issued on successful login, compatible with
// LexikJWTAuthenticationBundle's default claims ("username", "roles", "exp").
type Claims struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	UserID   uint     `json:"uid"`
	jwt.RegisteredClaims
}

// JWTService issues and validates RS256 JWTs.
type JWTService struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	ttl        time.Duration
}

// NewJWTService loads the RSA keypair used to sign/verify JWTs from the
// given PEM files, generating a fresh RSA-2048 keypair on first boot if the
// files do not exist yet (mirroring `lexik:jwt:generate-keypair
// --skip-if-exists`). It returns an error only for genuine I/O/parsing
// failures (unreadable directory, corrupt key, ...).
func NewJWTService(privateKeyPath, publicKeyPath, passphrase string, ttlSeconds int) (*JWTService, error) {
	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		if err := generateAndPersistJWTKeyPair(privateKeyPath, publicKeyPath); err != nil {
			return nil, err
		}
	}

	privateKey, err := loadRSAPrivateKey(privateKeyPath, passphrase)
	if err != nil {
		return nil, fmt.Errorf("loading JWT private key %q: %w", privateKeyPath, err)
	}

	publicKey, err := loadRSAPublicKey(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("loading JWT public key %q: %w", publicKeyPath, err)
	}

	return &JWTService{
		privateKey: privateKey,
		publicKey:  publicKey,
		ttl:        time.Duration(ttlSeconds) * time.Second,
	}, nil
}

// GenerateToken creates a signed JWT for the given user.
func (s *JWTService) GenerateToken(user *models.User) (string, error) {
	now := time.Now()
	claims := Claims{
		Username: user.Username,
		Roles:    user.Roles(),
		UserID:   user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(s.privateKey)
}

// ParseToken validates a JWT and returns its claims.
func (s *JWTService) ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.publicKey, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

// generateAndPersistJWTKeyPair creates a fresh RSA-2048 keypair and writes it
// as PKCS8 (private) / PKIX-SPKI (public) PEM files, creating the containing
// directories as needed.
func generateAndPersistJWTKeyPair(privatePath, publicPath string) error {
	if err := os.MkdirAll(filepath.Dir(privatePath), 0o750); err != nil {
		return fmt.Errorf("unable to create JWT keys directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(publicPath), 0o750); err != nil {
		return fmt.Errorf("unable to create JWT keys directory: %w", err)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, jwtKeyBits)
	if err != nil {
		return fmt.Errorf("unable to generate JWT RSA key pair: %w", err)
	}

	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("unable to marshal JWT private key: %w", err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return fmt.Errorf("unable to marshal JWT public key: %w", err)
	}

	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})

	if err := os.WriteFile(privatePath, privatePEM, 0o600); err != nil {
		return fmt.Errorf("unable to write JWT private key: %w", err)
	}
	if err := os.WriteFile(publicPath, publicPEM, 0o644); err != nil {
		return fmt.Errorf("unable to write JWT public key: %w", err)
	}

	logrus.WithFields(logrus.Fields{"private_key": privatePath, "public_key": publicPath}).
		Info("Generated a new JWT RSA key pair")
	return nil
}

// loadRSAPrivateKey reads a PEM encoded RSA private key, transparently
// decrypting it with passphrase when it is encrypted (legacy OpenSSL
// "Proc-Type: 4,ENCRYPTED" PEM, e.g. keys imported from
// LexikJWTAuthenticationBundle). It accepts PKCS1 ("RSA PRIVATE KEY") and
// PKCS8 ("PRIVATE KEY") encodings.
func loadRSAPrivateKey(path, passphrase string) (*rsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}

	der := block.Bytes
	//lint:ignore SA1019 IsEncryptedPEMBlock/DecryptPEMBlock are deprecated but
	// remain the only way to decrypt the legacy OpenSSL PEM encryption used by
	// externally-imported (e.g. LexikJWTAuthenticationBundle generated) keys.
	if x509.IsEncryptedPEMBlock(block) { //nolint:staticcheck
		der, err = x509.DecryptPEMBlock(block, []byte(passphrase)) //nolint:staticcheck
		if err != nil {
			return nil, fmt.Errorf("decrypting private key with passphrase: %w", err)
		}
	}

	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}

	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("unsupported private key encoding: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key is not an RSA key")
	}
	return rsaKey, nil
}

// loadRSAPublicKey reads a PEM encoded SPKI/PKIX RSA public key.
func loadRSAPublicKey(path string) (*rsa.PublicKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}

	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing public key: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not an RSA key")
	}
	return rsaKey, nil
}
