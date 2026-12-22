package bypass

import (
	"Athanatos/core/requests"
	"Athanatos/core/utils"
	"encoding/json"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// Require phone verification to talk in the server and set the guild's `preferred_locale` to the PREFERRED_LOCALE env variable (defaults to Greek).
func PhoneLock(m *discordgo.MessageCreate) {
	godotenv.Load()
	PREFERRED_LOCALE := os.Getenv("PREFERRED_LOCALE")

	locale_valid := utils.IsValidLocale(PREFERRED_LOCALE)

	if !locale_valid {
		PREFERRED_LOCALE = "el"
	}

	dataMap := map[string]any{
		"preferred_locale":   PREFERRED_LOCALE,
		"verification_level": "4",
	}

	jsonData, _ := json.Marshal(dataMap)

	requests.Sendhttp("https://discord.com/api/v9/guilds/"+m.GuildID, "PATCH", jsonData)
}
