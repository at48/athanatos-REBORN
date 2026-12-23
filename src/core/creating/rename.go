package creating

import (
	"Athanatos/core/env_helper"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/bwmarrin/discordgo"
)

func GuildRename(s *discordgo.Session, m *discordgo.MessageCreate) {

	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		fmt.Println("Error getting guild: ", err)
		return
	}

	server_name := env_helper.Env.SERVER_NAME

	SERVER_IMG_FILE_NAME := env_helper.Env.SERVER_IMG_FILE_NAME

	avatarData, _ := os.ReadFile(SERVER_IMG_FILE_NAME)
	avatarBase64 := base64.StdEncoding.EncodeToString(avatarData)

	guildID := guild.ID
	s.GuildEdit(guildID, &discordgo.GuildParams{
		Name: server_name,
		Icon: "data:image/png;base64," + avatarBase64,
	})
}
