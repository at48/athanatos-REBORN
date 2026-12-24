package utils

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"log"
	"os"

	_ "golang.org/x/image/webp"

	"github.com/bwmarrin/discordgo"
)

// Clamps num from 1 to 50.
func Clamp(num int) int {
	if num > 50 {
		return 50
	} else if num < 1 {
		return 1
	} else {
		return num
	}
}

// Clamps num from 1 to 50, returns an error if the value is outside of 1 to 50.
func Clamp2(num int) (int, error) {
	if num > 50 {
		return 50, fmt.Errorf("Value will be clamped to 50 (MAX).")
	} else if num < 1 {
		return 1, fmt.Errorf("Value will be clamped to 1 (MIN).")
	}
	return num, nil
}

// Print out a cool banner with the bot's name if minimizePrint is disabled.
func printBanner(minimizePrint bool) {
	if minimizePrint {
		return
	}

	fmt.Print("" +
		"##### ##### #   # ##### #   # ##### ##### ##### #####\n" +
		"#   #   #   #   # #   # ##  # #   #   #   #   # #    \n" +
		"#####   #   ##### ##### # # # #####   #   #   # #####\n" +
		"#   #   #   #   # #   # #  ## #   #   #   #   #     #\n" +
		"#   #   #   #   # #   # #   # #   #   #   ##### #####\n" +
		"\n" +
		"         ####  ##### ####  ##### ####  #   #\n" +
		"         #   # #     #   # #   # #   # ##  #\n" +
		"         ####  ##### ####  #   # ####  # # #\n" +
		"         #   # #     #   # #   # #   # #  ##\n" +
		"         #   # ##### ####  ##### #   # #   #\n",
	)
	fmt.Println()
}

// Print bot intro and about.
func printIntro(minimizePrint bool) {
	fmt.Println("\t\t\tAthanatos REBORN")
	if !minimizePrint {
		fmt.Println()
		fmt.Println("A powerful Discord nuke bot written in Go, capable of tearing down a server in seconds.")
		fmt.Println("[!] WARNING: This bot is extremely destructive. It can erase years worth of progress in under 10 seconds. Do not run maliciously or on servers you don't have permission to destroy.")
	}
	fmt.Println()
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

func IsValidServerImage(path string) {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Some error occured while opening file. \nIf you want to intentionally omit the server image, set SERVER_IMG_FILE_NAME to 'nil':", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Some error occured while getting file stats:", err)
	}

	if info.Size() > 48*1024 {
		log.Fatal("ERROR from utils.go > It is strongly recommended to keep server images smaller than 48 KB. Discord downscales them to 512x512 anyways so there's no point in larger files.")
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
}

func IsValidEmoji(path string) {
	info, err := os.Stat(path)
	if err != nil {
		log.Fatal("ERROR from utils.go > Error while getting emoji stats. If you want to intentionally omit an emoji set the .env path to nil. Error message:", err)
	}

	// Discord limit is 256 KiB, but this for efficiency.
	if info.Size() > 15*1024 {
		log.Fatal("ERROR from utils.go > Keep emoji file under 15 KB for efficiency. It gets scaled to 128x128 anyways.")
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
}
