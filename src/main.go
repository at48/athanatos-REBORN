package main

import (
	"Athanatos/core/env_helper"
	"Athanatos/core/utils"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

func main() {

	env_helper.Setup()

	BOT_TOKEN := env_helper.Env.BOT_TOKEN
	sess, err := discordgo.New("Bot " + BOT_TOKEN)

	// Handlers
	sess.AddHandler(ConnectAll)

	//Intents
	sess.Identify.Intents = discordgo.IntentsAllWithoutPrivileged

	//Authorization
	err = sess.Open()

	BOT_INVISIBLE := env_helper.Env.BOT_INVISIBLE

	if BOT_INVISIBLE {
		sess.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: string(discordgo.StatusInvisible),
		})
	} else {
		sess.UpdateStatusComplex(discordgo.UpdateStatusData{
			Status: string(discordgo.StatusOnline),
			Activities: []*discordgo.Activity{
				{
					Name: env_helper.Env.BOT_STATUS,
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

	env_helper.PrintEnvVariables()

	fmt.Println("\nThe bot is online!\n\n[/] TOKEN: **********"+
		"\n[/] LINK:", utils.GetBotInviteLink(sess),
	)

	sc := make(chan os.Signal, 1)
	fmt.Println("\n\t[X] Press Ctrl + C to close.")
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
