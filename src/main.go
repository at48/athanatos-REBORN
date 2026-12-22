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

	BOT_INVISIBLE, _ := strconv.ParseBool(os.Getenv("BOT_INVISIBLE"))

	if BOT_INVISIBLE {
		sess.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: string(discordgo.StatusInvisible),
		})
	} else {
		sess.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: string(discordgo.StatusOnline),
			Activities: []*discordgo.Activity{
				{
					Name: utils.TruncString(os.Getenv("BOT_STATUS"), 128),
					Type: discordgo.ActivityTypeStreaming,
					URL:  "https://www.twitch.tv/404",
				},
			},
		})
	}

	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	utils.PrintInfo()

	fmt.Println("\nThe bot is online!\n\n[/] TOKEN: **********"+
		"\n[/] LINK:", utils.GetBotInviteLink(sess),
	)

	sc := make(chan os.Signal, 1)
	fmt.Println("\n\t[X] Press Ctrl + C to close.")
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
