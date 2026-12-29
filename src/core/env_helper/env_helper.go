package env_helper

import (
	"Athanatos/core/utils"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Environment struct {
	BOT_TOKEN    string
	BOT_OWNER_ID string

	NON_OWNERS_CAN_NUKE        bool
	MASS_BAN                   bool
	BAN_RMV_MESSAGES           bool
	MINIMIZE_PRINT             bool
	BOT_INVISIBLE              bool
	ENABLE_TEST_COMMANDS       bool
	SUPPRESS_INVALID_CREDS_MSG bool
	DEBUG_MODE                 bool

	CHANNELS_SPAM_CT int
	ROLES_SPAM_CT    int

	WEBHOOK_URL          string
	EMBED_IMG_URL        string
	PREFERRED_LOCALE     string
	BOT_STATUS           string
	CHANNEL_NAME         string
	SERVER_NAME          string
	ROLE_NAME            string
	SERVER_IMG_FILE_NAME string
	NEW_EMOJI_PATH       string
	EMBED_TITLE          string
	EMBED_DESCRIPTION    string
}

type Image struct {
	BASE_64        string
	FILE_EXTENSION string
}

var Env Environment

var ServerIcon Image
var Emoji Image

// Loads environment variables into struct Env.
func Setup() {
	err := godotenv.Overload()
	if err != nil {
		log.Fatal("ERROR from env_helper.go > error overloading variables (godotenv):", err)
	}
	Env = Environment{
		BOT_TOKEN:    os.Getenv("BOT_TOKEN"),
		BOT_OWNER_ID: os.Getenv("BOT_OWNER_ID"),
	}
	_, e := strconv.Atoi(Env.BOT_OWNER_ID)
	if len(Env.BOT_OWNER_ID) < 17 || len(Env.BOT_OWNER_ID) > 19 {
		log.Fatal("ERROR from env_helper.go > BOT_OWNER_ID length looks off. Make sure it is a User ID.")
	}
	if e != nil {
		log.Fatal("ERROR from env_helper.go > BOT_OWNER_ID does not appear to be an integer. Please make sure it only consists of numeric characters.")
	}

	Env.NON_OWNERS_CAN_NUKE = getBoolEnv("NON_OWNERS_CAN_NUKE")
	Env.MASS_BAN = getBoolEnv("MASS_BAN")
	Env.BAN_RMV_MESSAGES = getBoolEnv("BAN_RMV_MESSAGES")
	Env.BAN_RMV_MESSAGES = getBoolEnv("BAN_RMV_MESSAGES")
	Env.MINIMIZE_PRINT = getBoolEnv("MINIMIZE_PRINT")
	Env.BOT_INVISIBLE = getBoolEnv("BOT_INVISIBLE")
	Env.ENABLE_TEST_COMMANDS = getBoolEnv("ENABLE_TEST_COMMANDS")
	Env.SUPPRESS_INVALID_CREDS_MSG = getBoolEnv("SUPPRESS_INVALID_CREDS_MSG")
	Env.DEBUG_MODE = getBoolEnv("DEBUG_MODE")

	Env.CHANNELS_SPAM_CT = getSpamCtEnv("CHANNELS_SPAM_CT")
	Env.ROLES_SPAM_CT = getSpamCtEnv("ROLES_SPAM_CT")

	Env.WEBHOOK_URL = os.Getenv("WEBHOOK_URL")
	Env.EMBED_IMG_URL = os.Getenv("EMBED_IMG_URL")
	Env.PREFERRED_LOCALE = os.Getenv("PREFERRED_LOCALE")

	if !utils.IsValidLocale(Env.PREFERRED_LOCALE) {
		fmt.Println("ERROR from env_helper.go > PREFERRED_LOCALE is not valid Discord locale. Please replace.")
		log.Fatal("Discord locales are as follows: bg, cs, da, de, el, en-GB, en-US, es-419, es-ES, fi, fr, hi, hr, hu, id, it, ja, ko, lt, nl, no, pl, pt-BR, ro, ru, sv-SE, th, tr, uk, vi, zh-CN, zh-TW")
	}

	Env.BOT_STATUS = os.Getenv("BOT_STATUS")
	if len(Env.BOT_STATUS) > 128 {
		log.Fatal("ERROR from env_helper.go > BOT_STATUS is over Discord's limit of 128 characters. Please cut it.")
	}

	Env.CHANNEL_NAME = os.Getenv("CHANNEL_NAME")
	if len(Env.CHANNEL_NAME) > 100 {
		log.Fatal("ERROR from env_helper.go > CHANNEL_NAME length is greater than Discord's limit of 100 characters. Please cut it.")
	}

	if Env.CHANNEL_NAME == "" {
		log.Fatal("ERROR from env_helper.go > CHANNEL_NAME is not provided or is empty.")
	}

	Env.SERVER_NAME = os.Getenv("SERVER_NAME")
	if len(Env.SERVER_NAME) > 100 {
		log.Fatal("ERROR from env_helper.go > SERVER_NAME length is greater than Discord's limit of 100 characters.")
	}
	if len(Env.SERVER_NAME) < 2 {
		log.Fatal("ERROR from env_helper.go > SERVER_NAME length is shorter than Discord's limit of 2 characters.")
	}

	Env.ROLE_NAME = os.Getenv("ROLE_NAME")
	if len(Env.ROLE_NAME) > 100 {
		log.Fatal("ERROR from env_helper.go > ROLE_NAME length over Discord's 100 character limit")
	}
	if Env.ROLE_NAME == "" {
		log.Fatal("ERROR from env_helper.go > ROLE_NAME not provided or is empty.")
	}

	Env.SERVER_IMG_FILE_NAME = os.Getenv("SERVER_IMG_FILE_NAME")
	var b64, fileExtension string

	if Env.SERVER_IMG_FILE_NAME != "nil" {
		b64, fileExtension = utils.IsValidServerImage(Env.SERVER_IMG_FILE_NAME)

		ServerIcon.BASE_64 = b64
		ServerIcon.FILE_EXTENSION = fileExtension
	}

	Env.NEW_EMOJI_PATH = os.Getenv("NEW_EMOJI_PATH")
	if Env.NEW_EMOJI_PATH != "nil" {
		b64, fileExtension = utils.IsValidEmoji(Env.NEW_EMOJI_PATH)

		Emoji.BASE_64 = b64
		Emoji.FILE_EXTENSION = fileExtension
	}

	Env.EMBED_TITLE = os.Getenv("EMBED_TITLE")
	if len(Env.EMBED_TITLE) > 256 {
		log.Fatal("ERROR from env_helper.go > EMBED_TITLE length over Discord's 256 character limit. Cut it please.")
	}

	Env.EMBED_DESCRIPTION = os.Getenv("EMBED_DESCRIPTION")
	if len(Env.EMBED_DESCRIPTION) > 4096 {
		log.Fatal("ERROR from env_helper.go > EMBED_DESCRIPTION length over Discord's 4096 character limit")
	}
}

func printBoolError(varName string, err error) {
	fmt.Printf("ERROR from env_helper.go > Issue with getting/parsing %s (boolean) from .env file\n", varName)
	fmt.Println("Make sure it is typed exactly 'true' or 'false':", err)
	os.Exit(1)
}

func getBoolEnv(varName string) bool {
	v, e := strconv.ParseBool(os.Getenv(varName))

	if e != nil {
		printBoolError(varName, e)
	}

	return v
}

func getSpamCtEnv(varName string) int {
	v, e := strconv.Atoi(os.Getenv(varName))

	if e != nil {
		fmt.Printf("ERROR from env_helper.go > Issue with getting/parsing %v (int) from .env file\n", varName)
		fmt.Println("Make sure it is an integer with no letters, spaces, or commas.")
		os.Exit(1)
	}

	v, e = utils.Clamp2(v)

	if e != nil {
		fmt.Printf("ERROR from env_helper.go > Make sure %s is between 1 and 50.", varName)
		os.Exit(1)
	}

	return v
}

func PrintEnvVariables() {
	if !Env.MINIMIZE_PRINT {
		printBanner()
	}
	fmt.Println("Athanatos REBORN")
	fmt.Println()
	fmt.Println("  - Athanatos REBORN is a powerful Discord nuke bot written in Go.")
	fmt.Println("    It is a fork of the original Athanatos bot written by n7tr and Blood Group.")
	fmt.Println("  - Repository: https://github.com/at48/athanatos-REBORN")
	fmt.Println()
	fmt.Println("Env variables:")
	fmt.Println()
	PrintStruct(Env)
}

func PrintStruct(data any) {
	v := reflect.ValueOf(data)

	// Fields that should be masked
	sensitiveFields := map[string]bool{
		"BOT_TOKEN":   true,
		"WEBHOOK_URL": true,
	}

	// Handle pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			fmt.Println("<nil>")
			return
		}
		v = v.Elem()
	}

	// Ensure input is a struct
	if v.Kind() != reflect.Struct {
		log.Fatal("PrintStruct: expected a struct")
	}

	t := v.Type()

	// Find longest field name for alignment
	maxLen := 0
	for i := 0; i < v.NumField(); i++ {
		if length := len(t.Field(i).Name); length > maxLen {
			maxLen = length
		}
	}

	// Print fields
	for i := 0; i < v.NumField(); i++ {
		name := t.Field(i).Name
		value := fmt.Sprintf("%v", v.Field(i).Interface())

		// Mask sensitive values
		if sensitiveFields[name] {
			value = strings.Repeat("*", 32)
		}

		end := ""
		cutoffLength := 92
		if len(value) > cutoffLength {
			end = "..."
		}
		fmt.Printf("[*] %-*s : %s%v\n", maxLen, name, utils.TruncString(value, 128), end)
	}
}

func printBanner() {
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
