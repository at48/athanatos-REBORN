package commands

import (
	"sync"

	"github.com/bwmarrin/discordgo"
)

func BypassWarn(s *discordgo.Session, m *discordgo.MessageCreate, wg *sync.WaitGroup) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if m.Content == ".bypass" && m.GuildID != "" {
		channel, err := s.UserChannelCreate(m.Author.ID)
		if err != nil {
			return
		}

		_, err = s.ChannelMessageSend(channel.ID,
			"# Error!\n**`.bypass` command is deprecated. Use .start instead, and read the [README](https://github.com/at48/athanatos-REBORN/blob/main/README.md) for more info.**",
		)
		if err != nil {
			return
		}

		// Delete the original command message.
		err = s.ChannelMessageDelete(m.ChannelID, m.ID)
		if err != nil {
			return
		}
	}
}
