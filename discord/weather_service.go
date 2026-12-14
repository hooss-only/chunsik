package discord

import (
	"errors"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func (bot *Bot) sendWeatherMessage(user *discordgo.User) error {
	channel, err := bot.session.UserChannelCreate(user.ID)
	if err != nil {
		return err
	}
	
	_, err = bot.session.ChannelMessageSend(channel.ID, "test")
	if err != nil {
		var restErr *discordgo.RESTError
		if errors.As(err, &restErr) && restErr.Message != nil {
			switch restErr.Message.Code {
			case 50007:
				_, err = bot.session.ChannelMessageSend(
					"1580989523825918084",
					fmt.Sprintf(
						"%s, 현재 디엠을 보낼 수 없습니다. 차단 상태를 확인해주세요.",
						user.Mention(),
					),
				)
			case 50278:
				_, err = bot.session.ChannelMessageSend(
					"1580989523825918084",
					fmt.Sprintf(
						"%s, 현재 디엠을 보낼 수 없습니다. 서버 디엠 설정을 확인해주세요.",
						user.Mention(),
					),
				)
			}
		}
		return err
	}

	return nil
}

func (bot *Bot) sendWeatherMessageForSubs() error {
	members, err := bot.getAllMembers()
	if err != nil {
		return err
	}
	
	for _, member := range members {
		for _, roleID := range member.Roles {
			if _, exists := bot.config.Weather.Roles[roleID]; exists {
				bot.sendWeatherMessage(member.User)
			}
		}
		fmt.Print("\n")
	}

	return nil
}
