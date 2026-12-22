package commands

import (
	"Athanatos/core/utils"
	"sync"

	"github.com/bwmarrin/discordgo"
)

func GetInvite(s *discordgo.Session, m *discordgo.MessageCreate, wg *sync.WaitGroup) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if m.Content == ".invite" && m.GuildID == "" {
		channel, err := s.UserChannelCreate(m.Author.ID)
		if err != nil {
			return
		}

		_, _ = s.ChannelMessageSend(channel.ID,
			"# My invite link is:\n"+utils.GetBotInviteLink(s),
		)
	}
}
