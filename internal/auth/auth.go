package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Cipher stores user passwords reversibly encrypted: Subsonic clients
// authenticate with md5(password + salt), so the plaintext must be recoverable.
type Cipher struct {
	aead cipher.AEAD
}

func NewCipher(dataDir string) (*Cipher, error) {
	keyPath := filepath.Join(dataDir, ".secret")
	var key []byte
	if b, err := os.ReadFile(keyPath); err == nil && len(b) >= 32 {
		key = b[:32]
	} else {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(keyPath), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(keyPath, key, 0o600); err != nil {
			return nil, err
		}
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

func (c *Cipher) Encrypt(password string) string {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return ""
	}
	out := c.aead.Seal(nonce, nonce, []byte(password), nil)
	return base64.RawURLEncoding.EncodeToString(out)
}

func (c *Cipher) Decrypt(enc string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	plain, err := c.aead.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (c *Cipher) Verify(enc, password string) bool {
	plain, err := c.Decrypt(enc)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(plain), []byte(password)) == 1
}

// Token returns the Subsonic authentication token md5(password + salt).
func Token(password, salt string) string {
	sum := md5.Sum([]byte(password + salt))
	return hex.EncodeToString(sum[:])
}

// TokenMatches validates a Subsonic token against the stored password.
func (c *Cipher) TokenMatches(enc, salt, token string) bool {
	plain, err := c.Decrypt(enc)
	if err != nil {
		return false
	}
	want := Token(plain, salt)
	return subtle.ConstantTimeCompare([]byte(want), []byte(token)) == 1
}

// RandomPassword generates a readable first-run administrator password.
func RandomPassword(n int) string {
	const alphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", os.Getpid())
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf)
}
