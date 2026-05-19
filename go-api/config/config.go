package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret   []byte
	NodeAPIURL  string
	Port        string
}

var AppConfig *Config

func Init() {
	godotenv.Load()

	AppConfig = &Config{
		JWTSecret:  []byte(os.Getenv("JWT_SECRET")),
		NodeAPIURL: os.Getenv("NODE_API_URL"),
		Port:       getPort(),
	}
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	return port
}
