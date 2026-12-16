package discord

import (
	"fmt"
	"log"

	"chunsik/weather"

	"github.com/bwmarrin/discordgo"
)

func (bot *Bot) registerWeather() {
	command := Command {
		Data: &discordgo.ApplicationCommand {
			Name: 				"weather",
			Description: 	"현재 날씨를 조회합니다.",
		},
		Handler: bot.handleWeather,
	}

	bot.addCommand(command)
}

func (bot *Bot) handleWeather(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fp, err := bot.GetForecastPointByMember(i.Member)
	if err != nil {
		err = s.InteractionRespond(
			i.Interaction,
			&discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "구독하지 않은 사용자 입니다.",
				},
			},
		)
		if err != nil {
			log.Println(err)
		}
		return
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

	weatherData, err := bot.Dependencies.WeatherClient.GetCurrent(fp)
	if err != nil {
		log.Println(err)
		return
	}

	forecastData, err := bot.Dependencies.WeatherClient.GetForecast(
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
