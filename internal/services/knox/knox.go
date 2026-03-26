package knox

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/awnumar/memguard"
)

var (
	ErrSealed          = errors.New("knox: vault is sealed")
	ErrKnoxKeyMismatch = errors.New("knox: Knox key verification failed")
	ErrHmacKeyMismatch = errors.New("knox: HMAC key mismatch")
)

var (
	KnoxUnseal time.Time = time.Time{}
	HmacUnseal time.Time = time.Time{}
	KnoxSeal   time.Time = time.Time{}
	HmacSeal   time.Time = time.Time{}

	encryptionKey *memguard.Enclave
	hmacSecret    *memguard.Enclave
	keyTest       = "knox/key-verification:v1::Hello, World! Key Test@@@! $#^&*()&*(456784"
)

func Unseal(encodedKey []byte, identity string) (bool, error) {
	dataDirectory := strings.TrimSuffix(os.Getenv("DATA_DIRECTORY"), "/") + "/"

	switch identity {
	case "aes":
		ciphertext, err := os.ReadFile(dataDirectory + "aes-key-test.txt")
		if err != nil {
			return false, fmt.Errorf("knox: reading key test file: %w", err)
		}

		rawKey, err := base64.StdEncoding.DecodeString(string(encodedKey))
		if err != nil {
			return false, fmt.Errorf("knox: decoding key: %w", err)
		}
		defer wipe(rawKey)

		plaintext, err := decrypt(string(ciphertext), rawKey)
		if err != nil {
			return false, fmt.Errorf("knox: decrypting key test: %w", err)
		}

		if plaintext != keyTest {
			return false, ErrKnoxKeyMismatch
		}

		keyCopy := make([]byte, len(rawKey))
		copy(keyCopy, rawKey)

		encryptionKey = memguard.NewEnclave(keyCopy)
		KnoxUnseal = time.Now()
	case "hmac":
		ciphertext, err := os.ReadFile(dataDirectory + "hmac-secret-test.txt") // Fixed filename
		if err != nil {                                                        // Added error check
			return false, fmt.Errorf("knox: reading hmac test file: %w", err)
		}

		rawKey, err := base64.StdEncoding.DecodeString(string(encodedKey))
		if err != nil {
			return false, fmt.Errorf("knox: decoding key: %w", err)
		}
		defer wipe(rawKey)

		h := hmac.New(sha256.New, rawKey)
		h.Write([]byte(keyTest))
		fingerprint := hex.EncodeToString(h.Sum(nil))

		ok := hmac.Equal(ciphertext, []byte(fingerprint))
		if !ok {
			return false, ErrHmacKeyMismatch
		}

		keyCopy := make([]byte, len(rawKey))
		copy(keyCopy, rawKey)

		hmacSecret = memguard.NewEnclave(keyCopy)
		HmacUnseal = time.Now()
	default:
		return false, fmt.Errorf("knox: unknown identity %q", identity)
	}

	return true, nil
}

func Create(length int, identity string) (string, error) {
	dataDirectory := strings.TrimSuffix(os.Getenv("DATA_DIRECTORY"), "/") + "/"

	rawKey := make([]byte, length)

	if _, err := rand.Read(rawKey); err != nil {
		return "", fmt.Errorf("knox: generating key: %w", err)
	}

	defer wipe(rawKey)

	switch identity {
	case "aes":
		ciphertext, err := encrypt(keyTest, rawKey)
		if err != nil {
			return "", fmt.Errorf("knox: encrypting key test: %w", err)
		}

		if err := os.WriteFile(dataDirectory+"aes-key-test.txt", []byte(ciphertext), 0600); err != nil {
			return "", fmt.Errorf("knox: writing aes key test file: %w", err)
		}
	case "hmac":
		h := hmac.New(sha256.New, rawKey)
		h.Write([]byte(keyTest))

		fingerprint := hex.EncodeToString(h.Sum(nil))

		if err := os.WriteFile(dataDirectory+"hmac-secret-test.txt", []byte(fingerprint), 0600); err != nil {
			return "", fmt.Errorf("knox: writing hmac secret test file: %w", err)
		}
	}

	encoded := base64.StdEncoding.EncodeToString(rawKey)
	return encoded, nil
}

func IsAesSealed() bool {
	return encryptionKey == nil
}

func IsHmacSealed() bool {
	return hmacSecret == nil
}

func IsSealed() bool {
	return IsAesSealed() || IsHmacSealed()
}

func Seal() {
	if encryptionKey != nil {
		encryptionKey = nil
		KnoxSeal = time.Now()
	}
	if hmacSecret != nil {
		hmacSecret = nil
		HmacSeal = time.Now()
	}
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
