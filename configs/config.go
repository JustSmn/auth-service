package configs

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"log"
	"os"
	"strings"
)

type Config struct {
	ServerPort  string `mapstructure:"SERVER_PORT"`
	DBHost      string `mapstructure:"DB_HOST"`
	DBPort      string `mapstructure:"DB_PORT"`
	DBUser      string `mapstructure:"DB_USER"`
	DBPassword  string `mapstructure:"DB_PASSWORD"`
	DBName      string `mapstructure:"DB_NAME"`
	JWTSecret   string `mapstructure:"JWT_SECRET"`
	DatabaseURL string `mapstructure:"DATABASE_URL"`
}

func LoadConfig() Config {
	possiblePaths := []string{
		".env",
		"../.env",
		"../../.env",
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			_ = godotenv.Load(path)
			break
		}
	}

	viper.AutomaticEnv()

	setDefaults()

	cfg := Config{
		ServerPort:  getString("SERVER_PORT"),
		DBHost:      getString("DB_HOST"),
		DBPort:      getString("DB_PORT"),
		DBUser:      getString("DB_USER"),
		DBPassword:  getString("DB_PASSWORD"),
		DBName:      getString("DB_NAME"),
		JWTSecret:   getString("JWT_SECRET"),
		DatabaseURL: getString("DATABASE_URL"),
	}

	validateConfig(cfg)

	return cfg
}

func setDefaults() {
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "postgres")
	viper.SetDefault("DB_NAME", "auth_db")
	viper.SetDefault("JWTSecret", "default-jwt-secret-change-me")
	viper.SetDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable")
}

func getString(key string) string {
	value := viper.GetString(key)
	if value != "" {
		return value
	}

	// на всякий случай
	value = os.Getenv(key)
	if value != "" {
		return value
	}

	return viper.GetString(key)
}

func validateConfig(cfg Config) {
	var missing []string

	if cfg.JWTSecret == "" || cfg.JWTSecret == "default-jwt-secret-change-me" {
		missing = append(missing, "JWT_SECRET")
	}

	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}

	if len(missing) > 0 {
		log.Printf("ERROR: Missing required configs: %s", strings.Join(missing, ", "))
		log.Printf("Please set these environment variables")
		panic(fmt.Sprintf("Missing required configs: %s", strings.Join(missing, ", ")))
	}
}
