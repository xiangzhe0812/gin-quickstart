package initializers

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvs() {
    err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found, using environment variables")
    }
    _ = os.Getenv("PORT") // ensure env vars are accessible
}