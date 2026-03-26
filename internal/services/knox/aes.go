package knox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

func Encrypt(plaintext string) (string, error) {
	if len(plaintext) == 0 {
		return "", nil
	}
	if encryptionKey == nil {
		return "", ErrSealed
	}

	key, err := encryptionKey.Open()
	if err != nil {
		return "", fmt.Errorf("knox: opening enclave: %w", err)
	}
	defer key.Destroy()

	return encrypt(plaintext, []byte(key.String()))
}

func Decrypt(ciphertext string) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}
	if encryptionKey == nil {
		return "", ErrSealed
	}

	key, err := encryptionKey.Open()
	if err != nil {
		return "", fmt.Errorf("knox: opening enclave: %w", err)
	}
	defer key.Destroy()

	return decrypt(ciphertext, []byte(key.String()))
}

func encrypt(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("knox: creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("knox: creating GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("knox: generating nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decrypt(ciphertext string, key []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("knox: decoding ciphertext: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("knox: creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("knox: creating GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("knox: ciphertext too short")
	}

	plaintext, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", fmt.Errorf("knox: decrypting: %w", err)
	}

	return string(plaintext), nil
}
