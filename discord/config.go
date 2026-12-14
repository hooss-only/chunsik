package discord

import (
	"os"

	"encoding/json"
)

type Weather struct {
	Roles map[string][]int `json:"roles"`
}

type Config struct {
	GuildID string 	`json:"guild"`
	Weather					`json:"weather"`
}

func (bot *Bot) loadConfig() error {
	file, err := os.Open("config.json")
	if err != nil {
		return err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&bot.config); err != nil {
		return err
	}

	return nil
}
