package discord

import "github.com/bwmarrin/discordgo"

func (bot *Bot) getAllMembers()  ([]*discordgo.Member, error) {
	var result []*discordgo.Member
	after := ""
	limit := 1000 // discord max request limit

	for {
		members, err := bot.session.GuildMembers(bot.config.GuildID, after, limit)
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
