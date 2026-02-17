package main

import (
	"os"

	"gin-quickstart/initializers"
	"gin-quickstart/router"
)

func init(){
	initializers.LoadEnvs()
	initializers.ConnectDatabase()
}

func main() {
	router := router.SetupRouter()
	router.Run("localhost:" + GetEnv("PORT"))
}

func GetEnv(key string) string {
    return os.Getenv(key)
}