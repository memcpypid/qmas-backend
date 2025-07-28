package config

import (
	"log"
	"os"
)

var AESKey []byte

func InitAesKey() {
	aesKey := os.Getenv("AES_SECRET_KEY")
	if len(aesKey) != 32 {
		log.Fatal("AES_SECRET_KEY must be 32 bytes")
	}

	AESKey = []byte(aesKey)
}
