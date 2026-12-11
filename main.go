package main

import (
	"chunsik/weather"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env:", err)
	}

	token := os.Getenv("TOKEN");

	weatherClient := weather.NewClient(os.Getenv("KMA_KEY"))
	_ = weatherClient

	fmt.Println(token)
}
