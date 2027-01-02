package bypass

import (
	"Athanatos/core/env_helper"
	"Athanatos/core/requests"
	"Athanatos/core/utils"
	"encoding/json"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// Require phone verification to talk in the server and set the guild's `preferred_locale` to the PREFERRED_LOCALE env variable (defaults to Greek).
func PhoneLock(s *discordgo.Session, m *discordgo.MessageCreate) {
	permissions := utils.BotPermissionInteger(s, m.GuildID)
	if permissions&discordgo.PermissionManageServer == 0 &&
		permissions&discordgo.PermissionAdministrator == 0 {
		fmt.Println("Missing Manage Server permission.")
		return
	}

	PREFERRED_LOCALE := env_helper.Env.PREFERRED_LOCALE

	dataMap := map[string]any{
		"preferred_locale":   PREFERRED_LOCALE,
		"verification_level": "4",
	}

	jsonData, _ := json.Marshal(dataMap)

	requests.Sendhttp("https://discord.com/api/v9/guilds/"+m.GuildID, "PATCH", jsonData)
}
