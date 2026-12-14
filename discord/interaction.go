package discord

import (
	"chunsik/weather"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

func (bot *Bot) handleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "weather":
		bot.handleWeather(s, i);
	}
}

func (bot *Bot) handleWeather(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fp, err := bot.getForecastPointByMember(i.Member)
	if err != nil {
		content :=  "구독되지 않은 유저입니다."
		_, err = s.InteractionResponseEdit(
			i.Interaction,
			&discordgo.WebhookEdit{
				Content: &content,
			},
		)

		if err != nil {
			log.Println(err)
			return
		}
	}

	fields := []*discordgo.MessageEmbedField{
		{
			Name: "온도",
			Value: "..℃",
			Inline: true,
		},
		{
			Name: "습도",
			Value: "..%",
			Inline: true,
		},
		{
			Name: "풍속",
			Value: "..m/s",
			Inline: true,
		},
		{
			Name: "1시간 이내 강우 확률",
			Value: "..%",
		},
	}

	embeds := []*discordgo.MessageEmbed {
		{
			Title: fp.Name+" 날씨",
			Fields: fields,
			Footer: &discordgo.MessageEmbedFooter{
				Text: "기상청의 api를 활용하였습니다.",
			},
		},
	}

	err = s.InteractionRespond(
		i.Interaction,
		&discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Embeds: embeds,
			},
		},
	)

	if err != nil {
		log.Println(err)
		return
	}

	weatherData, err := bot.dependencies.WeatherClient.GetCurrent(fp)
	if err != nil {
		log.Println(err)
		return
	}

	forecastData, err := bot.dependencies.WeatherClient.GetForecast(
		fp, 
		weather.GetVilageFcstBaseNow(),
	)

	fields = []*discordgo.MessageEmbedField{
		{
			Name: "온도",
			Value: fmt.Sprintf("%.1f℃", weatherData.Temperature),
			Inline: true,
		},
		{
			Name: "습도",
			Value: fmt.Sprintf("%.1f%%", weatherData.Humidity),
			Inline: true,
		},
		{
			Name: "풍속",
			Value: fmt.Sprintf("%.1fm/s", weatherData.WindSpeed),
			Inline: true,
		},
		{
			Name: "1시간 이내 강우 확률",
			Value: fmt.Sprintf("%d%%", int(forecastData.ChanceOfRain)),
		},
	}

	if weatherData.RainType != weather.RainTypeNone {
		fields = append(fields, &discordgo.MessageEmbedField{ 
			Name: "강수",
			Value: fmt.Sprintf(
				"%s %.1fmm/h", 
				weatherData.Rain.RainType, 
				weatherData.Rain.Precipitation,
			),
		})
	}

	embeds[0].Fields = fields

	_, err = s.InteractionResponseEdit(
		i.Interaction,
		&discordgo.WebhookEdit{
			Embeds: &embeds,
		},
	)

	if err != nil {
		log.Println(err)
		return
	}
}
