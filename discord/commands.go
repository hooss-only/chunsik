package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var commands = []*discordgo.ApplicationCommand {
	{
		Name: 				"weather",
		Description: 	"현재 날씨를 조회합니다.",
	},
}

func (bot *Bot) registerCommands(guildID string) error {
	for _, cmd := range commands {
		registered, err := bot.session.ApplicationCommandCreate(
			bot.session.State.User.ID,
			guildID,
			cmd,
		)

		if err != nil {
			return err
		}

		log.Printf("Registered command: %s (ID: %s)", registered.Name, registered.ID)
	}
	return nil
}
