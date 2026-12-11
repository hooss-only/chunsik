package weather

import (
	"net/http"
	"time"
)

type Client struct {
	apiKey string
	http *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

const apiUrl = "https://apis.data.go.kr/1360000/VilageFcstInfoService_2.0"
