package discord

import (
	"chunsik/weather"

	"log"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	session *discordgo.Session
	weather *weather.Client
}

func NewBot(session *discordgo.Session, weatherClient *weather.Client) *Bot {
  return &Bot{
		session: session,
    weather: weatherClient,
  }
}

func (bot *Bot) Start() error {
	bot.session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as %s", r.User.Username)
	})

	if err := bot.session.Open(); err != nil {
		return err
	}

	return nil
}
