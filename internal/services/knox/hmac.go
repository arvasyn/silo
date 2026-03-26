package knox

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Hash(plaintext string) (string, error) {
	if hmacSecret == nil {
		return "", ErrSealed
	}

	key, err := hmacSecret.Open()
	if err != nil {
		return "", err
	}
	defer key.Destroy()

	h := hmac.New(sha256.New, key.Bytes())
	h.Write([]byte(plaintext))

	return hex.EncodeToString(h.Sum(nil)), nil
}

func Equals(plaintext string, expected string) (bool, error) {
	fingerprint, err := Hash(plaintext)
	if err != nil {
		return false, err
	}

	return hmac.Equal([]byte(fingerprint), []byte(expected)), nil
}
