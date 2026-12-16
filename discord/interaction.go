package discord

import (
	"github.com/bwmarrin/discordgo"
)

func (bot *Bot) handleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	command_name := i.ApplicationCommandData().Name
	for _, cmd := range bot.Commands {
		if command_name == cmd.Data.Name {
			cmd.Handler(s, i);
		}
	}
}

