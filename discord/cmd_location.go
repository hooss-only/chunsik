package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (bot *Bot) registerLocation() {
	command := Command {
		Data: &discordgo.ApplicationCommand {
			Name: "location",
			Description: "날씨 API의 위치를 설정합니다.",
			Options: []*discordgo.ApplicationCommandOption {
				{
					Type: 				discordgo.ApplicationCommandOptionString,
					Name: 				"location_name",
					Description: 	"지역 이름",
					Required: 		true,
					Choices: 			[]*discordgo.ApplicationCommandOptionChoice{},
				},
			},
		},
		Handler: bot.handleLocation,
	}
	
	for roleID := range bot.Config.Roles {
		roleName, err := bot.GetRoleName(roleID)
		if err != nil {
			log.Println(err)
			continue
		}
		
		command.Data.Options[0].Choices = append(
			command.Data.Options[0].Choices,
			&discordgo.ApplicationCommandOptionChoice{
				Name: 	roleName,
				Value: 	roleID,
			},
		)
	}

	bot.addCommand(command)
}

func (bot *Bot) handleLocation(s *discordgo.Session, i *discordgo.InteractionCreate) {
	for _, roleID := range i.Member.Roles {
		if _, ok := bot.Config.Roles[roleID]; ok {
			if err := s.GuildMemberRoleRemove(i.GuildID, i.Member.User.ID, roleID); err != nil{
				log.Printf("Failed to remove role %s from %s", roleID, i.Member.User.ID)
				s.InteractionRespond(
					i.Interaction,
					&discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "기존 역할 제거에 실패했습니다.",	
						},
					},
				)
				return
			}
		}
	}

	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return
	}

	roleID := options[0].StringValue()
	roleName, err := bot.GetRoleName(roleID)
	if err != nil {
		log.Printf("Failed to get role name of %s", roleID)
		return
	}
	
	if err := s.GuildMemberRoleAdd(i.GuildID, i.Member.User.ID, roleID); err != nil{
		log.Printf("Failed to add role %s from %s", roleID, i.Member.User.ID)
		s.InteractionRespond(
			i.Interaction,
			&discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "새로운 역할 부여에 실패하였습니다.",
				},
			},
		)
		return
	}

	s.InteractionRespond(
		i.Interaction,
		&discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: roleName+"로 변경되었습니다.",

			},
		},
	)
}
