package config

import "github.com/spf13/viper"

type Config struct {
	Port              string
	GinMode           string
	Origin            string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	JWTSecret         string
	JWTRefreshSecret  string
	CookieNameAccess  string
	CookieNameRefresh string
	GRPCPort          string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
}

func NewConfig() *Config {
	cfg := &Config{
		Port:              viper.GetString("PORT"),
		GinMode:           viper.GetString("GIN_MODE"),
		Origin:            viper.GetString("ORIGIN"),
		DBHost:            viper.GetString("DB_HOST"),
		DBPort:            viper.GetString("DB_PORT"),
		DBUser:            viper.GetString("DB_USER"),
		DBPassword:        viper.GetString("DB_PASSWORD"),
		DBName:            viper.GetString("DB_NAME"),
		DBSSLMode:         viper.GetString("DB_SSL_MODE"),
		JWTSecret:         viper.GetString("JWT_SECRET"),
		JWTRefreshSecret:  viper.GetString("JWT_REFRESH_SECRET"),
		CookieNameAccess:  viper.GetString("COOKIE_NAME_ACCESS"),
		CookieNameRefresh: viper.GetString("COOKIE_NAME_REFRESH"),
		GRPCPort:          viper.GetString("GRPC_PORT"),
		RedisAddr:         viper.GetString("REDIS_ADDR"),
		RedisPassword:     viper.GetString("REDIS_PASSWORD"),
		RedisDB:           viper.GetInt("REDIS_DB"),
	}
	if cfg.RedisAddr == "" {
		cfg.RedisAddr = "localhost:56379"
	}
	return cfg
}
