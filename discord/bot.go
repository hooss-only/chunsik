package discord

import (
	"chunsik/weather"

	"log"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

type Dependencies struct {
	WeatherClient *weather.Client
}

type Bot struct {
	session *discordgo.Session
	config Config
	dependencies Dependencies
}

func NewBot(session *discordgo.Session, dependencies Dependencies) *Bot {
  return &Bot{
		session: session,
		dependencies: dependencies,
  }
}

func (bot *Bot) Start() error {
	if err := bot.loadConfig(); err != nil {
		return fmt.Errorf("Failed to load config: %v", err);
	}

	bot.session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as %s", r.User.Username)
		
		if err := s.UpdateCustomStatus("로마는 귀여워"); err != nil {
			log.Printf("Failed to update custom status: %v", err);
		}

		if err := bot.registerCommands(bot.config.GuildID); err != nil {
			log.Printf("Failed to register command: %v", err);
		}
		
		if err := bot.sendWeatherMessageForSubs(); err != nil {
			log.Printf("Failed to send message: %v", err);
		}
	})

	bot.session.AddHandler(bot.handleInteraction)

	if err := bot.session.Open(); err != nil {
		return err
	}

	return nil
}
