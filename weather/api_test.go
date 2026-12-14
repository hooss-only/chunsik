package weather

import (
	"testing"
	"os"

	"fmt"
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


	weather, err := client.GetCurrent(ForecastPoint{Nx: 89, Ny: 90})
	if err != nil {
		t.Fatal("failed to get current:", err)
	}

	_ = weather
}

func TestGetForecast(t *testing.T) {
	if err := godotenv.Load("../.env"); err != nil {
		t.Fatal("failed to load env:", err)
	}
	apiKey := os.Getenv("KMA_KEY")
  if apiKey == "" {
    t.Skip("KMA_KEY is not set")
  }

  client := NewClient(apiKey)

	forecast, err := client.GetForecast(
		ForecastPoint{Nx: 89, Ny: 90}, 
		GetVilageFcstBaseNow(),
	)
	if err != nil {
		t.Fatal("failed to get forecast:", err)
	}

	fmt.Printf("chance of rain: %.1f%%\n", forecast.ChanceOfRain);
}
