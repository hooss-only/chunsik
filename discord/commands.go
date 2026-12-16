package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

type Command struct {
	Data *discordgo.ApplicationCommand
	Handler func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

func (bot *Bot) AddCommand(cmd Command) {
	bot.Commands = append(bot.Commands, cmd)
}

/*
var commands = []*discordgo.ApplicationCommand {
	{
		Name: 				"weather",
		Description: 	"현재 날씨를 조회합니다.",
	},
	{
		Name:					"location",
		Description:	"날씨 API의 위치를 설정합니다.",
	},
}
*/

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
}
