package removing

import (
	"Athanatos/core/env_helper"
	"Athanatos/core/requests"
	"Athanatos/core/utils"
	"encoding/json"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

func MemberBan(s *discordgo.Session, m *discordgo.MessageCreate) {
	members, _ := s.GuildMembers(m.GuildID, "", 1000)
	smoothed := requests.Smooth(members)

	BAN_RMV_MESSAGES := env_helper.Env.BAN_RMV_MESSAGES

	for _, ch := range smoothed {
		wg := new(sync.WaitGroup)
		wg.Add(len(ch))
		for _, role := range ch {
			go func(ch *discordgo.Member) {
				defer wg.Done()

				dataMap := map[string]int{"delete_message_days?": 7 * utils.BoolToInt(BAN_RMV_MESSAGES), "delete_message_seconds?": 0}
				jsonData, _ := json.Marshal(dataMap)

				if ch.User.ID != env_helper.Env.BOT_OWNER_ID {
					requests.Sendhttp("https://discord.com/api/v9/guilds/"+m.GuildID+"/bans/"+ch.User.ID, "PUT", jsonData)
				}
			}(role)
		}
		wg.Wait()
		time.Sleep(time.Second)
	}
}
