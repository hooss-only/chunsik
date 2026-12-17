package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

type Command struct {
	Data *discordgo.ApplicationCommand
	Handler func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

func (bot *Bot) addCommand(cmd Command) {
	bot.Commands = append(bot.Commands, cmd)
}

func (bot *Bot) registerCommands() error {
	for _, cmd := range bot.Commands {
		registered, err := bot.Session.ApplicationCommandCreate(
			bot.Session.State.User.ID,
			bot.Config.GuildID,
			cmd.Data,
		)

		if err != nil {
			return err
		}

		log.Printf("Registered command: %s (ID: %s)", registered.Name, registered.ID)
	}
	return nil
}

func (bot *Bot) registerHandlers() {
	bot.registerWeather()
	bot.registerLocation()
}
