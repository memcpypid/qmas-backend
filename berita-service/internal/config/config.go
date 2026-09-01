package config

import "github.com/spf13/viper"

type Config struct {
	Port             string
	GinMode          string
	Origin           string
	MongoURI         string
	MongoDBName      string
	CookieNameAccess string
	HTTPAuthURL      string
	COMMProtocol     string
	MinioEndpoint    string
	MinioAccessKey   string
	MinioSecretKey   string
	MinioBucket      string
	MinioSecure      bool
}

func NewConfig() *Config {
	return &Config{
		Port:             viper.GetString("PORT"),
		GinMode:          viper.GetString("GIN_MODE"),
		Origin:           viper.GetString("ORIGIN"),
		MongoURI:         viper.GetString("MONGO_URI"),
		MongoDBName:      viper.GetString("MONGO_DB_NAME"),
		CookieNameAccess: viper.GetString("COOKIE_NAME_ACCESS"),
		HTTPAuthURL:      viper.GetString("HTTP_AUTH_URL"),
		COMMProtocol:     viper.GetString("COMM_PROTOCOL"),
		MinioEndpoint:    viper.GetString("MINIO_ENDPOINT"),
		MinioAccessKey:   viper.GetString("MINIO_ACCESS_KEY"),
		MinioSecretKey:   viper.GetString("MINIO_SECRET_KEY"),
		MinioBucket:      viper.GetString("MINIO_BUCKET"),
		MinioSecure:      viper.GetBool("MINIO_SECURE"),
	}
}
