package utils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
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

// Print out console .env variable and values.
func PrintInfo() {
	godotenv.Load()
	envVariables, err := godotenv.Read()
	if err != nil {
		fmt.Println("Unable to read .env variables:", err)
		envVariables = map[string]string{}
	}

	warnings := []string{}
	minimizePrint, _ := strconv.ParseBool(os.Getenv("MINIMIZE_PRINT"))

	printBanner(minimizePrint)
	printIntro(minimizePrint)
	if !minimizePrint {
		fmt.Println()
		fmt.Print(".env Variables Status:\n")
	}
	for _, name := range []string{
		"MASS_BAN",
		"NON_OWNERS_CAN_NUKE",
		"ENABLE_TEST_COMMANDS",
		"BAN_RMV_MESSAGES",
		"MINIMIZE_PRINT",
		"BOT_INVISIBLE",
	} {
		if err := printBoolSetting(name); err != nil {
			warnings = append(warnings, name+" could not be parsed as a boolean. Please review src/.env and correct this value.")
		}
	}

	ownerID := os.Getenv("BOT_OWNER_ID")
	ownerMarker := "[♕]"
	if len(ownerID) < 17 || len(ownerID) > 25 {
		warnings = append(warnings, "BOT_OWNER_ID length looks off. Are you sure this is a User ID?")
		ownerMarker = "[_]"
	}
	fmt.Println("\t" + ownerMarker + " BOT_OWNER_ID reads as: \"" + ownerID + "\"")

	rolesSpamCount, err := clampedCountSetting("ROLES_SPAM_CT")
	if err != nil {
		warnings = append(warnings, "ROLES_SPAM_CT could not be parsed as an integer or is outside the supported range. Please review src/.env and correct this value. It will be set to 50.")
	}

	channelsSpamCount, e := strconv.Atoi(os.Getenv("CHANNELS_SPAM_CT"))

	if e != nil {
		channelsSpamCount = 50
		fmt.Printf("\t[!] Error parsing CHANNELS_SPAM_CT as an integer: %v; default of %d will be used.\n", e, channelsSpamCount)
		warnings = append(warnings, "CHANNELS_SPAM_CT could not be parsed as an integer. Please review src/.env and correct this value. A default of 50 will be used if bot is deployed as-is.")
	} else {
		channelsSpamCount, e = Clamp2(channelsSpamCount)
		fmt.Println("\t[*] CHANNELS_SPAM_CT reads as:", channelsSpamCount)
		if e != nil {
			fmt.Println("\t    which will be clamped to:", channelsSpamCount)
		}
	}

	if channelsSpamCount < 25 {
		warnings = append(warnings, "CHANNELS_SPAM_CT is low. Value of at least 25 recommended.")
	}
	if rolesSpamCount < 25 {
		warnings = append(warnings, "ROLES_SPAM_CT is low. Value of at least 25 recommended.")
	}

	botStatus := os.Getenv("BOT_STATUS")
	end := ""
	if len(botStatus) > 32 {
		end = "..."
	}
	botStatusMarker := "[*]"
	if botStatus == "" {
		botStatusMarker = "[_]"
	}
	fmt.Println("\t"+botStatusMarker+" BOT_STATUS read as:", TruncString(botStatus, 32), end) // avoid cluttering the terminal

	if len(botStatus) > 128 {
		warnings = append(warnings, "BOT_STATUS is longer than Discord's limit of 128. Will be truncated.")
	}
	if len(os.Getenv("EMBED_TITLE")) > 256 {
		warnings = append(warnings, "EMBED_TITLE is longer than Discord's limit of 256. Will be truncated.")
	}
	if len(os.Getenv("EMBED_DESCRIPTION")) > 4096 {
		warnings = append(warnings, "EMBED_DESCRIPTION is longer than Discord's limit of 4096. Will be truncated.")
	}
	if server_name_len := len(os.Getenv("SERVER_NAME")); server_name_len > 100 || server_name_len < 2 {
		warnings = append(
			warnings,
			"SERVER_NAME length is not within Discord's limits of 2-100. It will be truncated or replaced to fit the length requirements.",
		)
	}
	if os.Getenv("ROLE_NAME") == "" || len(os.Getenv("ROLE_NAME")) > 100 {
		warnings = append(warnings, "ROLE_NAME is either empty or too long. It will be truncated or replaced to fit the length requirements.")
	}

	printEnvironmentVariables(envVariables)
	printWarnings(warnings)
}

// Prints the values of the environment variables in the table nicely.
func printEnvironmentVariables(variables map[string]string) {
	speciallyHandled := map[string]struct{}{
		"MASS_BAN": {}, "NON_OWNERS_CAN_NUKE": {}, "ENABLE_TEST_COMMANDS": {},
		"BAN_RMV_MESSAGES": {}, "MINIMIZE_PRINT": {}, "BOT_INVISIBLE": {},
		"BOT_OWNER_ID":  {},
		"ROLES_SPAM_CT": {}, "CHANNELS_SPAM_CT": {}, "BOT_STATUS": {},
	}
	names := make([]string, 0, len(variables))
	for name := range variables {
		if _, ok := speciallyHandled[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	if _, ok := variables["SERVER_IMG_FILE_NAME"]; !ok {
		fmt.Println("\t[_] SERVER_IMG_FILE_NAME is not configured in .env")
	}

	for _, name := range names {
		value := variables[name]
		marker, status := environmentVariableStatus(name, value)
		if isSensitiveEnvironmentVariable(name) {
			value = "********"
		}
		if len(value) > 32 {
			value = TruncString(value, 32) + "..."
		}

		if name != "PREFERRED_LOCALE" {
			fmt.Printf("\t%s %s reads as: \"%s\"", marker, name, value)
			if status != "" {
				fmt.Printf(" (%s)", status)
			}
		} else {
			fmt.Println("\t[*] PREFERRED_LOCALE reads as:", value)
			fmt.Print("\t    Valid: ", IsValidLocale(value))
			if !IsValidLocale(value) {
				fmt.Print("\n\t    Value of 'el' (Greek) will be used during nuke.")
			}
		}
		fmt.Println()
	}
}

func environmentVariableStatus(name, value string) (string, string) {
	if name == "SERVER_IMG_FILE_NAME" {
		if value == "" {
			return "[!]", "path is not configured"
		}
		exists, err := FileExists(value)
		if err != nil {
			return "[!]", fmt.Sprintf("path check failed: %v", err)
		}
		if !exists {
			return "[!]", "path does not exist or is not a file"
		}
		return "[✓]", "file exists"
	}
	if value == "" {
		return "[_]", ""
	}
	return "[*]", ""
}

// Guess if an environment variable is potentially sensitive based on name.
func isSensitiveEnvironmentVariable(name string) bool {
	name = strings.ToUpper(name)
	for _, marker := range []string{
		"TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL", "PRIVATE",
		"KEY", "WEBHOOK", "COOKIE", "AUTH", "SESSION", "DATABASE", "DSN",
	} {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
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

// Prints boolean settings and what they will be parsed as.
func printBoolSetting(name string) error {
	rawValue := os.Getenv(name)
	parsedValue, err := strconv.ParseBool(rawValue)
	if err != nil {
		parsedValue = false
	}

	marker := "[F]"

	if parsedValue {
		marker = "[T]"
	}

	if err != nil {
		marker = "[_]"
	}
	errorStatus := "improperly (err parsing w/ Go's str to bool parse: Defaulted to false)."
	if err == nil {
		errorStatus = "properly (parsed w/o error by Go's str to bool parse)."
	}
	parsedText := "False"
	if parsedValue {
		parsedText = "True"
	}
	fmt.Println("\t"+marker, name, "reads as:", fmt.Sprintf("%q", rawValue), "\n\t    which parses to:", parsedText, ", and it parses", errorStatus)
	return err
}

// Prints clamped values nicely.
func clampedCountSetting(name string) (int, error) {
	value, parseErr := strconv.Atoi(os.Getenv(name))
	if parseErr != nil {
		value = 50
		fmt.Printf("\t[!] Error parsing %s as an integer: %v; default of %d will be used.\n", name, parseErr, value)
		return value, parseErr
	}
	if name == "ROLES_SPAM_CT" {
		fmt.Println("\t[*] ROLES_SPAM_CT reads as:", value)
		value, err := Clamp2(value)
		if err != nil {
			fmt.Println("\t    which will be clamped to:", value)
		}
	}
	return Clamp2(value)
}

// Prints out warnings.
func printWarnings(warnings []string) {
	if len(warnings) > 0 {
		fmt.Println("\nYou have", len(warnings), "warning(s).")
		for _, item := range warnings {
			fmt.Println("[!]", item)
		}
	}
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
