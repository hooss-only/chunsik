package main

import (
	"chunsik/discord"
	"chunsik/weather"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Failed to load .env:", err)
	}


	weatherClient := weather.NewClient(os.Getenv("KMA_KEY"))
	discord_session, err := discordgo.New("Bot " + os.Getenv("TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	defer discord_session.Close()

	bot := discord.NewBot(
		discord_session,
		discord.Config {
			GuildID: os.Getenv("GUILD_ID"),
		},
		discord.Dependencies {
			WeatherClient: weatherClient,
		},
	)
	
	if err := bot.Start(); err != nil {
		log.Fatal(err)
	}

	stop := make(chan os.Signal, 1)
  signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

  <-stop
  log.Println("Shutting down...")
}
