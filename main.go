package main

import (
	"chunsik/weather"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env:", err)
	}

	token := os.Getenv("TOKEN");
	_ = token

	weatherClient := weather.NewClient(os.Getenv("KMA_KEY"))

	weatherClient.GetCurrent()
}
