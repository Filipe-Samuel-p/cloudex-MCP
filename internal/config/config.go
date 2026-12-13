package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func GetDBUrl() string {

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalln("env empty")
	}

	return os.Getenv("DB_URL")
}
