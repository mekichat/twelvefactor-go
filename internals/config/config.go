package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	AppEnv       string
	DatabasePath string
}

/*Factor 3 Config*/


func Load() Config {

	_ = godotenv.Load()

	port, ok := os.LookupEnv("PORT")
	if !ok || port == "" {
		port = "8080"
	}


	appEnv, ok := os.LookupEnv("APP_ENV")
	if !ok || port == "" {
		port = "developement"
	}


	dbPath, ok := os.LookupEnv("DATABASE_PATH")
	if !ok || port == "" {
		log.Fatal("DATABASE_PATH is required")
	}


	return Config{
		Port: port,
		AppEnv: appEnv,
		DatabasePath: dbPath,
	}
	

}