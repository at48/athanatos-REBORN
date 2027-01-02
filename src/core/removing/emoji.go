package removing

import (
	"Athanatos/core/env_helper"
	"Athanatos/core/requests"
	"Athanatos/core/utils"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

func EmojiDelete(s *discordgo.Session, m *discordgo.MessageCreate) {
	botPerms := utils.BotPermissionInteger(s, m.GuildID)
	if botPerms&1073741824 == 0 && botPerms&discordgo.PermissionAdministrator == 0 {
		fmt.Println("ERROR from EmojiDelete > Bot does not have permission to delete emojis; nothing happened.")
		return
	}

	emojis, _ := s.GuildEmojis(m.GuildID)
	smoothed := requests.Smooth(emojis)

	for _, ch := range smoothed {
		wg := new(sync.WaitGroup)
		wg.Add(len(ch))
		for _, emoji := range ch {
			go func(emoji *discordgo.Emoji) {
				defer wg.Done()

				emojid := emoji.ID

				data := []byte{}
				jsonData, _ := json.Marshal(data)

				requests.Sendhttp("https://discord.com/api/v9/guilds/"+m.GuildID+"/emojis/"+emojid, "DELETE", jsonData)
			}(emoji)
		}
		wg.Wait()
		time.Sleep(time.Second)
	}
}

func StickerDelete(s *discordgo.Session, m *discordgo.MessageCreate) {
	botPerms := utils.BotPermissionInteger(s, m.GuildID)
	if botPerms&1073741824 == 0 && botPerms&discordgo.PermissionAdministrator == 0 {
		fmt.Println("ERROR from StickerDelete > Bot does not have permission to delete stickers; nothing happened.")
		return
	}

	url := "https://discord.com/api/v9/guilds/" + m.GuildID + "/stickers"

	response, err := s.Request("GET", url, nil)
	if err != nil {
		fmt.Println("Failed to fetch stickers:", err)
		return
	}

	var stickers []*discordgo.Sticker
	if err := json.Unmarshal(response, &stickers); err != nil {
		fmt.Println("Failed to decode stickers:", err)
		return
	}

	smoothed := requests.Smooth(stickers)

	for _, batch := range smoothed {
		wg := new(sync.WaitGroup)
		wg.Add(len(batch))

		for _, sticker := range batch {
			go func(sticker *discordgo.Sticker) {
				defer wg.Done()

				stickerID := sticker.ID

				data := []byte{}
				jsonData, _ := json.Marshal(data)

				requests.Sendhttp(
					"https://discord.com/api/v9/guilds/"+m.GuildID+"/stickers/"+stickerID,
					"DELETE",
					jsonData,
				)
			}(sticker)
		}

		wg.Wait()
		time.Sleep(time.Second)
	}
}

func EmojiSpam(s *discordgo.Session, m *discordgo.MessageCreate) {
	botPerms := utils.BotPermissionInteger(s, m.GuildID)
	if botPerms&8796093022208 == 0 && botPerms&discordgo.PermissionAdministrator == 0 {
		fmt.Println("ERROR from EmojiSpam > Bot does not have permission to create emojis; nothing happened.")
		return
	}

	if env_helper.Env.NEW_EMOJI_PATH == "nil" || env_helper.Emoji.BASE_64 == "" {
		fmt.Println("EmojiSpam skipped: NEW_EMOJI_PATH is nil or emoji base64 data is empty.")
		return
	}

	encoded := "data:image/" + env_helper.Emoji.FILE_EXTENSION + ";base64," + env_helper.Emoji.BASE_64

	const count = 7
	var wg sync.WaitGroup
	errCh := make(chan error, count)

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			_, err := s.GuildEmojiCreate(m.GuildID, &discordgo.EmojiParams{
				Name:  fmt.Sprintf("athanatos_reborn_%d", i+1),
				Image: encoded,
				Roles: []string{},
			})
			if err != nil {
				errCh <- fmt.Errorf("emoji %d: %w", i, err)
			}
		}(i)
	}

	// Wait with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// all finished
	case <-time.After(3 * time.Second):
		fmt.Println("Timed out after 3 seconds; some requests did not finish")
		return
	}

	close(errCh)

	// Print any errors that occurred
	hasErrors := false
	for err := range errCh {
		fmt.Println(err)
		hasErrors = true
	}

	if hasErrors {
		fmt.Println("EmojiSpam finished with errors.")
	} else {
		fmt.Println("Emoji upload complete.")
	}
}

func DeleteSoundboardSounds(s *discordgo.Session, m *discordgo.MessageCreate) {
	botPerms := utils.BotPermissionInteger(s, m.GuildID)
	if botPerms&1073741824 == 0 && botPerms&discordgo.PermissionAdministrator == 0 {
		fmt.Println("ERROR from DeleteSoundboardSounds > Bot does not have permission to delete soundboard sounds; nothing happened.")
		return
	}
	const batchSize = 50

	// Fetch all soundboard sounds for the guild
	endpoint := discordgo.EndpointGuild(m.GuildID) + "/soundboard-sounds"
	body, err := s.RequestWithBucketID("GET", endpoint, nil, endpoint)
	if err != nil {
		log.Printf("failed to fetch soundboard sounds: %v", err)
		return
	}

	var data struct {
		Items []struct {
			SoundID string `json:"sound_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("failed to unmarshal soundboard sounds: %v", err)
		return
	}

	soundIDs := make([]string, 0, len(data.Items))
	for _, item := range data.Items {
		soundIDs = append(soundIDs, item.SoundID)
	}

	// Delete in batches of 50
	for i := 0; i < len(soundIDs); i += batchSize {
		end := i + batchSize
		if end > len(soundIDs) {
			end = len(soundIDs)
		}
		batch := soundIDs[i:end]

		var wg sync.WaitGroup
		wg.Add(len(batch))

		for _, soundID := range batch {
			go func(id string) {
				defer wg.Done()

				delEndpoint := discordgo.EndpointGuild(m.GuildID) + "/soundboard-sounds/" + id
				_, err := s.RequestWithBucketID("DELETE", delEndpoint, nil, delEndpoint)
				if err != nil {
					log.Printf("failed to delete soundboard sound %s: %v", id, err)
				}
			}(soundID)
		}

		wg.Wait()
		time.Sleep(time.Second)
	}
}
