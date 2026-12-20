package main

import (
	"Athanatos/core/utils"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Overload()
	if err != nil {
		log.Fatal("Failed to load .env: ", err)
	}

	BOT_TOKEN := os.Getenv("BOT_TOKEN")
	sess, err := discordgo.New("Bot " + BOT_TOKEN)

	// Handlers
	sess.AddHandler(ConnectAll)

	//Intents
	sess.Identify.Intents = discordgo.IntentsAllWithoutPrivileged

	//Authorization
	err = sess.Open()

	BOT_OFFLINE, _ := strconv.ParseBool(os.Getenv("BOT_OFFLINE"))
	//Set Status
	sess.UpdateStreamingStatus(
		utils.BoolToInt(BOT_OFFLINE),
		utils.TruncString(os.Getenv("BOT_STATUS"), 128),
		"https://www.twitch.tv/404",
	)

	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	utils.PrintInfo()

	fmt.Println("\nThe bot is online!\n\n[/] TOKEN: **********" +
		"\n[/] LINK: https://discord.com/api/oauth2/authorize?client_id=" + sess.State.User.ID + "&permissions=8&scope=bot",
	)

	sc := make(chan os.Signal, 1)
	fmt.Println("\n\t[X] Press Ctrl + C to close.")
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
