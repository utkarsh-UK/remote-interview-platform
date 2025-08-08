package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/utkarsh-UK/remote-interview/config"
	"github.com/utkarsh-UK/remote-interview/internal/http"
)

func loadEnv() {
	env := os.Getenv("ENV")
	switch env {
	case "production":
		godotenv.Load(".prod.env")
	default:
		godotenv.Load(".local.env")
	}
}

func main() {
	loadEnv()

	port := config.GetEnv("PORT", "8080")

	router := http.SetupRouter()

	fmt.Printf("Starting server on port %s...\n", port)
	router.Run(fmt.Sprintf(":%v", port)) // Start the server on the specified port
}
