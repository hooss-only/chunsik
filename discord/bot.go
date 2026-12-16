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
	Session *discordgo.Session
	Config Config
	Dependencies Dependencies
	Commands []Command
}

func NewBot(session *discordgo.Session, dependencies Dependencies) *Bot {
  return &Bot{
		Session: session,
		Dependencies: dependencies,
  }
}

func (bot *Bot) Start() error {
	if err := bot.loadConfig(); err != nil {
		return fmt.Errorf("Failed to load config: %v", err);
	}

	bot.Session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as %s", r.User.Username)
		
		if err := s.UpdateCustomStatus("로마는 귀여워"); err != nil {
			log.Printf("Failed to update custom status: %v", err);
		}
		
		bot.registerHandlers()
		if err := bot.registerCommands(); err != nil {
			log.Printf("Failed to register command: %v", err);
		}
	})

	bot.Session.AddHandler(bot.handleInteraction)

	if err := bot.Session.Open(); err != nil {
		return err
	}

	return nil
}
