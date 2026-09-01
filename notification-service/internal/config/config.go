package config

import "github.com/spf13/viper"

type Config struct {
	Port             string
	GinMode          string
	Origin           string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSSLMode        string
	CookieNameAccess string
	VAPIDPublicKey   string
	VAPIDPrivateKey  string
	VAPIDSubscriber  string
	GRPCPort         string
}

func NewConfig() *Config {
	return &Config{
		Port:             viper.GetString("PORT"),
		GinMode:          viper.GetString("GIN_MODE"),
		Origin:           viper.GetString("ORIGIN"),
		DBHost:           viper.GetString("DB_HOST"),
		DBPort:           viper.GetString("DB_PORT"),
		DBUser:           viper.GetString("DB_USER"),
		DBPassword:       viper.GetString("DB_PASSWORD"),
		DBName:           viper.GetString("DB_NAME"),
		DBSSLMode:        viper.GetString("DB_SSL_MODE"),
		CookieNameAccess: viper.GetString("COOKIE_NAME_ACCESS"),
		VAPIDPublicKey:   viper.GetString("VAPID_PUBLIC_KEY"),
		VAPIDPrivateKey:  viper.GetString("VAPID_PRIVATE_KEY"),
		VAPIDSubscriber:  viper.GetString("VAPID_SUBSCRIBER"),
		GRPCPort:         viper.GetString("GRPC_NOTIFICATION"),
	}
}
