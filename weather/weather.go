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
