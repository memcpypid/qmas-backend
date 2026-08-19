package config

import "go.uber.org/zap"

var AESKey []byte

func NewAESKey(cfg *Config, log *zap.Logger) []byte {
	if len(cfg.AESKey) != 32 {
		log.Fatal("AES_KEY harus tepat 32 karakter")
	}
	key := []byte(cfg.AESKey)
	AESKey = key
	return key
}
