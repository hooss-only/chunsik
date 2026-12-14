package weather

import (
	"testing"
	"os"
	"github.com/joho/godotenv"
)

func TestGetCurrent(t *testing.T) {
	if err := godotenv.Load("../.env"); err != nil {
		t.Fatal("failed to load env:", err)
	}
	apiKey := os.Getenv("KMA_KEY")
  if apiKey == "" {
    t.Skip("KMA_KEY is not set")
  }

  client := NewClient(apiKey)

	weather, err := client.GetCurrent()
	if err != nil {
		t.Fatal("failed to get current:", err)
	}

	_ = weather
}
