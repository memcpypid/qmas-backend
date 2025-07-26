package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
)

// Harus 32 byte untuk AES-256
var aesKey = []byte("12345678901234567890123456789012")

// EncryptAESJSON menerima data struct/interface dan mengembalikan string terenkripsi
func EncryptAESJSON(data interface{}) (string, error) {
	// Convert struct ke JSON
	plaintext, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	// Proses enkripsi
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAESJSON menerima string terenkripsi dan langsung decode ke struct tujuan
func DecryptAESJSON(encoded string, out interface{}) error {
	// Decode dari base64
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return errors.New("invalid ciphertext: too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return err
	}

	// Unmarshal ke struct tujuan
	return json.Unmarshal(plaintext, out)
}
