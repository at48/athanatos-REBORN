package main

import (
	"Athanatos/commands"
	"Athanatos/core/env_helper"
	"sync"

	"github.com/bwmarrin/discordgo"
)

func ConnectAll(s *discordgo.Session, m *discordgo.MessageCreate) {
	var wg sync.WaitGroup

	if s == nil || s.State == nil || s.State.User == nil || m == nil || m.Author == nil {
		return
	}

	// production
	commands.AdminMe(s, m)          // .admin_me
	commands.Leave(s, m)            // .leave
	commands.BanAll(s, m, &wg)      // .ban_all
	commands.Start(s, m, &wg)       // .start
	commands.LeaveEveryServer(s, m) // .overcharge
	commands.BypassWarn(s, m, &wg)  // .bypass
	commands.GetInvite(s, m, &wg)   // .invite

	enableTestCommands := env_helper.Env.ENABLE_TEST_COMMANDS
	if enableTestCommands {
		commands.AttackChannels(s, m, &wg)
		commands.AttackStickers(s, m)
		commands.AttackEmojis(s, m)
		commands.RuinSettings(s, m, &wg)
		commands.AttackRoles(s, m, &wg)
		commands.FloodMessages(s, m, &wg)
		commands.FloodChannels(s, m, &wg)
		commands.AttackSoundboard(s, m)
	}
}
