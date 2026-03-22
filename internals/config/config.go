package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser string
	DBPass string
	DBHost string
	DBPort string
	DBName string
}

func LoadConfig() Config {

	loadEnv()
	cfg := Config{
		DBUser: os.Getenv("DB_USER"),
		DBPass: os.Getenv("DB_PASS"),
		DBHost: os.Getenv("DB_HOST"),
		DBPort: os.Getenv("DB_PORT"),
		DBName: os.Getenv("DB_NAME"),
	}

	fmt.Println("DEBUGGING CONFIG: ", cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)

	return cfg
}

func loadEnv() {
	dir, _ := os.Getwd()

	for {
		envPath := filepath.Join(dir, ".env")

		if _, err := os.Stat(envPath); err == nil {
			godotenv.Load(envPath)
			fmt.Println("load .env from: ", envPath)
			return
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			fmt.Println("No .env file found")
			return
		}

		dir = parent
	}
}
