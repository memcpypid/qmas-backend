package config

import "github.com/spf13/viper"

type Config struct {
	Port             string
	GinMode          string
	Origin           string
	MongoURI         string
	MongoDBName      string
	AESKey           string
	CookieNameAccess string
}

func NewConfig() *Config {
	return &Config{
		Port:             viper.GetString("PORT"),
		GinMode:          viper.GetString("GIN_MODE"),
		Origin:           viper.GetString("ORIGIN"),
		MongoURI:         viper.GetString("MONGO_URI"),
		MongoDBName:      viper.GetString("MONGO_DB_NAME"),
		AESKey:           viper.GetString("AES_KEY"),
		CookieNameAccess: viper.GetString("COOKIE_NAME_ACCESS"),
	}
}
