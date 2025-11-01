package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string

	DbHost     string
	DbName     string
	DbPort     string
	DbUser     string
	DbPassword string

	JwtSecret string

	MinioEndpoint        string
	MinioBucket          string
	MinioAccessKeyID     string
	MinioSecretAccessKey string
	MinioUseSSL          bool
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	useSsl, err := strconv.ParseBool(os.Getenv("MINIO_USE_SSL"))

	if err != nil {
		log.Fatal("Minio use ssl must boolean")
	}

	return &Config{
		Port: os.Getenv("PORT"),

		DbHost:     os.Getenv("DB_HOST"),
		DbName:     os.Getenv("DB_NAME"),
		DbPort:     os.Getenv("DB_PORT"),
		DbUser:     os.Getenv("DB_USER"),
		DbPassword: os.Getenv("DB_PASSWORD"),

		JwtSecret: os.Getenv("JWT_SECRET"),

		MinioEndpoint:        os.Getenv("MINIO_ENDPOINT"),
		MinioBucket:          os.Getenv("MINIO_BUCKET"),
		MinioAccessKeyID:     os.Getenv("MINIO_ACCESS_KEY_ID"),
		MinioSecretAccessKey: os.Getenv("MINIO_SECRET_ACCESS_KEY"),
		MinioUseSSL:          useSsl,
	}
}
