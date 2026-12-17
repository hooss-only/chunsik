package discord

import (
	"github.com/bwmarrin/discordgo"

	"fmt"

	"chunsik/weather"
)

func (bot *Bot) GetAllMembers()  ([]*discordgo.Member, error) {
	var result []*discordgo.Member
	after := ""
	limit := 1000 // discord max request limit

	for {
		members, err := bot.Session.GuildMembers(bot.Config.GuildID, after, limit)
		if err != nil {
			return nil, err
		}
		if len(members) == 0 {
			break
		}
			result = append(result, members...)
			after = members[len(members)-1].User.ID
	}

	return result, nil
}

func (bot *Bot) GetForecastPointByMember(member *discordgo.Member) (weather.ForecastPoint, error) {
	var fp weather.ForecastPoint
	for _, roleID := range member.Roles {
		if values, exists := bot.Config.Weather.Roles[roleID]; exists {
			role, _ := bot.Session.State.Role(bot.Config.GuildID, roleID)

			fp.Nx = values[0]
			fp.Ny = values[1]
			fp.Name = role.Name
			
			return fp, nil
		}
	}

	return fp, fmt.Errorf("The user is not a subscriber")
}

func (bot *Bot) GetRoleName(roleID string) (string, error) {
	role, err := bot.Session.State.Role(bot.Config.GuildID, roleID)
	if err == nil {
		return role.Name, nil
	}

	roles, err := bot.Session.GuildRoles(bot.Config.GuildID);
	if err != nil {
		return "", err
	}

	for _, r := range roles {
		if r.ID == roleID {
			return r.Name, nil
		}
	}

	return "", fmt.Errorf("failed to find role: %s", roleID)
}
