package common

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"errors"
)

var (
	ErrAuthenticationFailed = errors.New("AES-GCM authentication failed")
	ErrDataTooShort         = errors.New("encrypted data too short (needs at least 16 bytes for tag)")
)

// DeriveAESKey derives a 256-bit AES key from password using SHA-256
func DeriveAESKey(password string) []byte {
	hash := sha256.Sum256([]byte(password))
	return hash[:]
}

// DecryptAESGCM decrypts AES-GCM encrypted data
// RisuAI uses:
// - Key: SHA-256(password)
// - IV/Nonce: 12 bytes of 0x00 (fixed)
// - Tag: last 16 bytes of data
func DecryptAESGCM(data []byte, password string) ([]byte, error) {
	if len(data) < 16 {
		return nil, ErrDataTooShort
	}

	key := DeriveAESKey(password)

	// Fixed 12-byte zero IV (as used by RisuAI)
	iv := make([]byte, 12)

	// Split ciphertext and tag
	ciphertext := data[:len(data)-16]
	tag := data[len(data)-16:]

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// Create GCM mode
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Combine ciphertext and tag for Go's GCM implementation
	combined := append(ciphertext, tag...)

	// Decrypt
	plaintext, err := aesGCM.Open(nil, iv, combined, nil)
	if err != nil {
		return nil, ErrAuthenticationFailed
	}

	return plaintext, nil
}

// EncryptAESGCM encrypts data using AES-GCM
func EncryptAESGCM(data []byte, password string) ([]byte, error) {
	key := DeriveAESKey(password)
	iv := make([]byte, 12)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Encrypt - Go appends tag to ciphertext automatically
	ciphertext := aesGCM.Seal(nil, iv, data, nil)

	return ciphertext, nil
}
