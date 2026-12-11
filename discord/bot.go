package discord

import (
	"chunsik/weather"

	"log"

	"github.com/bwmarrin/discordgo"
)


type Config struct {
	GuildID string
}

type Dependencies struct {
	WeatherClient *weather.Client
}

type Bot struct {
	session *discordgo.Session
	config Config
	dependencies Dependencies
}

func NewBot(session *discordgo.Session, config Config, dependencies Dependencies) *Bot {
  return &Bot{
		session: session,
		config: config,
		dependencies: dependencies,
  }
}

func (bot *Bot) Start() error {
	bot.session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as %s", r.User.Username)
	})

	bot.registerCommands(bot.config.GuildID)

	if err := bot.session.Open(); err != nil {
		return err
	}

	return nil
}
