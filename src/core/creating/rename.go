package creating

import (
	"Athanatos/core/env_helper"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func GuildRename(s *discordgo.Session, m *discordgo.MessageCreate) {

	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		fmt.Println("Error getting guild: ", err)
		return
	}

	server_name := env_helper.Env.SERVER_NAME

	guildID := guild.ID
	params := &discordgo.GuildParams{
		Name: server_name,
	}
	if env_helper.ServerIcon.BASE_64 != "" {
		params.Icon = "data:image/" + env_helper.ServerIcon.FILE_EXTENSION + ";base64," + env_helper.ServerIcon.BASE_64
	}

	if _, err := s.GuildEdit(guildID, params); err != nil {
		fmt.Println("Error editing guild "+guildID+": ", err)
	}
}
