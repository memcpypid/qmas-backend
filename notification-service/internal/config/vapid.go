package config

import (
	webpush "github.com/SherClockHolmes/webpush-go"
	"go.uber.org/zap"
)

var VAPIDPublicKey string
var VAPIDPrivateKey string

func NewVAPID(cfg *Config, log *zap.Logger) (publicKey, privateKey string) {
	publicKey = cfg.VAPIDPublicKey
	privateKey = cfg.VAPIDPrivateKey

	if publicKey == "" || privateKey == "" {
		log.Warn("VAPID keys tidak ditemukan, generate baru...")
		priv, pub, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			log.Fatal("Gagal generate VAPID keys", zap.Error(err))
		}
		privateKey = priv
		publicKey = pub
		log.Info("VAPID keys berhasil di-generate", zap.String("public_key", pub))
	}
	VAPIDPublicKey = publicKey
	VAPIDPrivateKey = privateKey
	return publicKey, privateKey
}
