package utils

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"log"
	"os"

	_ "golang.org/x/image/webp"

	"github.com/bwmarrin/discordgo"
)

// Clamps num from 1 to 40.
func Clamp(num int) int {
	if num > 40 {
		return 40
	} else if num < 1 {
		return 1
	} else {
		return num
	}
}

// Clamps num from 1 to 40, returns an error if the value is outside of 1 to 40.
func Clamp2(num int) (int, error) {
	if num > 40 {
		return 40, fmt.Errorf("Value will be clamped to 40 (MAX).")
	} else if num < 1 {
		return 1, fmt.Errorf("Value will be clamped to 1 (MIN).")
	}
	return num, nil
}

// true : 1, false : 0.
func BoolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

var validLocales = map[string]struct{}{
	"ar": {}, "bg": {}, "cs": {}, "da": {},
	"de": {}, "el": {}, "en-GB": {}, "en-US": {},
	"es-419": {}, "es-ES": {}, "fi": {}, "fr": {},
	"he": {}, "hi": {}, "hr": {}, "hu": {},
	"id": {}, "it": {}, "ja": {}, "ko": {},
	"lt": {}, "nl": {}, "no": {}, "pl": {},
	"pt-BR": {}, "ro": {}, "ru": {}, "sv-SE": {},
	"th": {}, "tr": {}, "uk": {}, "vi": {},
	"zh-CN": {}, "zh-TW": {},
}

// Check if the provided locale is a valid Discord locale.
func IsValidLocale(locale string) bool {
	_, ok := validLocales[locale]
	return ok
}

// Truncate string s to fit a maximum length m.
func TruncString(s string, m int) string {
	if m <= 0 {
		return ""
	}

	runes := []rune(s)

	if len(runes) <= m {
		return s
	}

	return string(runes[:m])
}

// check if file on path exists
func FileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return !info.IsDir(), nil // make sure it isn't a directory
	}

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, err
}

func GetBotInviteLink(sess *discordgo.Session) string {
	return "https://discord.com/api/oauth2/authorize?client_id=" + sess.State.User.ID + "&permissions=8&scope=bot"
}

// Check if image is valid server image. Returns file's base64 encode and extension.
func IsValidServerImage(path string) (string, string) {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Some error occured while opening file. \nIf you want to intentionally omit the server image, set SERVER_IMG_FILE_NAME to 'nil':", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Some error occured while getting file stats:", err)
	}

	if info.Size() > 256*1024 {
		log.Fatal("ERROR from utils.go > Keep server images smaller than 256 KB.\n" +
			"To shrink the file: \n" +
			"- Downscale it to 512x512; Discord downscales server icons when it gets rendered so it makes no difference if the resolution is higher.\n" +
			"- Use WEBP files, which uses more efficient compression (note: minor visual details might be lost, but this should be extremely minor for a tiny Discord icon).\n" +
			"- Don't use very high entropy images.",
		)
	}

	defer file.Close()

	config, format, err := image.DecodeConfig(file)
	if err != nil {
		log.Fatal("ERROR from utils.go > Some error occured while decoding the file:", err)
	}

	// Supported formats
	if format != "png" && format != "jpeg" && format != "webp" {
		log.Fatal("ERROR from utils.go > Server image is not of valid type (png, jpg, webp).")
	}

	// Discord server icons should be square.
	if config.Width != config.Height {
		log.Fatal("ERROR from utils.go > Make sure your server image is completely square so the image applies exactly like you would expect.")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Failed to read image:", err)
	}

	return base64.StdEncoding.EncodeToString(data), format
}

// Check if path is valid Discord emoji. Returns base64 string encoding of the emoji and file extension.
func IsValidEmoji(path string) (string, string) {
	info, err := os.Stat(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Error while getting emoji stats. If you want to intentionally omit an emoji set the .env path to nil. Error message:", err)
	}

	// Discord limit is 256 KiB, but this for efficiency.
	if info.Size() > 36*1024 {
		log.Fatal("ERROR from utils.go > Keep emoji file under 36 KB for efficiency.\n" +
			"If you need help reducing size, try:\n" +
			"- Downscale image to no larger than 128x128. Discord scales it down to that size anyways so higher quality makes no difference.\n" +
			"- Use WEBP files, which uses more efficient compression (note: minor visual details might be lost, but this should be extremely minor for a tiny Discord emoji).\n" +
			"- Don't use very high entropy images.",
		)
	}

	file, err := os.Open(path)
	if err != nil {
		file.Close()
		log.Fatal("ERROR from utils.go > Error opening emoji file:", err)
	}
	defer file.Close()

	// Try to decode the image to confirm it's valid
	_, format, err := image.DecodeConfig(file)
	if err != nil {
		log.Fatal("ERROR from utils.go > Error while decoding img.")
	}

	// Discord accepts these formats
	switch format {
	case "png", "jpeg", "webp":
		// intentionally empty
	default:
		log.Fatal("ERROR from utils.go > Emoji format not png, jpeg, or webp.")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Failed to read emoji file:", err)
	}

	return base64.StdEncoding.EncodeToString(data), format
}

// Gets if bot is in a guild.
func BotInGuild(s *discordgo.Session, guildID string) bool {
	if s == nil || s.State == nil {
		return false
	}

	_, err := s.State.Guild(guildID)
	return err == nil
}

// Gets bot's permission integer in a guild.
func BotPermissionInteger(s *discordgo.Session, guildID string) int64 {
	if s == nil || s.State == nil || s.State.User == nil {
		return 0
	}

	// Get guild from cache
	guild, err := s.State.Guild(guildID)
	if err != nil {
		return 0
	}

	// Get bot member from cache
	member, err := s.State.Member(guildID, s.State.User.ID)
	if err != nil {
		return 0
	}

	// Build a lookup map of assigned roles
	assignedRoles := make(map[string]struct{}, len(member.Roles))

	for _, roleID := range member.Roles {
		assignedRoles[roleID] = struct{}{}
	}

	var perms int64

	for _, role := range guild.Roles {
		// @everyone role
		if role.ID == guildID {
			perms |= role.Permissions
			continue
		}

		// Assigned roles
		if _, exists := assignedRoles[role.ID]; exists {
			perms |= role.Permissions
		}
	}

	return perms
}
