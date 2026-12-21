<img src="src/athanatos-REBORN.png" style="height: 200px; display: block; margin: 0 auto;">

# Athánatos [REBORN] Discord Bot

[Athanatos REBORN](https://github.com/at48/athanatos-REBORN) is an enhanced fork of the [original Athanatos Discord bot](https://github.com/n7tr/Athanatos-Discord-Bot) by n7tr/Blood Group. It is written in Go and uses [discordgo](https://github.com/bwmarrin/discordgo).

See [CHANGES.md](CHANGES.md) for a summary of notable project changes.

Modifications were made by your boy [at48](https://github.com/at48).

> [ ! WARNING ! ]
> Athanatos is an extremely destructive bot that can delete all channels in under 3 seconds, destructively change server configuration (removing server picture, changing name, setting verification level to highest, giving @everyone administrator permissions etc.), spam tons of pings, and mass-ban members. Use it only in a server you own or control and have explicit permission to test. Do not deploy to actual, production communities.

## Why I enhanced this bot
<details>
<summary>Click to show</summary>
I enhanced Athanatos to gain practical, hands-on experience with the Go programming language and discordgo, including Discord API, concurrency, configuration handling, and command design. Reworking it also helped me study how destructive automation is implemented and how Discord moderation tools may respond to it.

The changes are intended for learning, experimentation, and defensive security research. The source may help developers understand bot architecture and test safeguards in an isolated environment.
</details>

## Why I am releasing this bot
<details>
<summary>Click to show</summary>
I am a strong believer in free access to programming knowledge and the idea that source code is protected speech. Even if the code is destructive, it still provides educational value to Go learners, those studying Discord API, and more.

Releasing this project gives developers an educational example of bot architecture and the risks associated with disruptive Discord automation.

This project is released under the [GNU General Public License v3](LICENSE). You may study, modify, and redistribute it under the license terms. Release does not make unauthorized or destructive use acceptable or harmless.
</details>

## Setup

### Requirements

- [Go 1.21.5 or newer](https://go.dev/dl/)
- A Discord application + bot token
- Administrator permission in any server used for testing

### Installation

1. Clone or download this repository.
2. Duplicate the `.env.example` file, put it in `src/`, and rename it to `.env`.
3. Fill out the `.env` file in `src/`. (Configure the variables described in [ENV_DOCS.md](ENV_DOCS.md).)
4. Build and run the bot:

   ```powershell
   cd src
   go mod download
   go build -o Athanatos.exe .
   .\Athanatos.exe
   ```

5. Add the bot to a controlled test server using the invite link printed in the console.
6. Set `BOT_OWNER_ID` and `NON_OWNERS_TO_NUKE=false` before testing destructive commands.

## Commands
To use, type the desired command exactly as below in any channel on the server you want to test on.
| Command | Description |
| --- | --- |
| `.start` | Runs the main destructive sequence: removes channels, creates channels and roles, modifies server configuration, sends mass pings, and performs other configured actions. |
| `.ban_all` | Attempts to ban up to `1000` members and is subject to the bot owner and `NON_OWNERS_TO_NUKE` configuration. |
| `.leave` | Makes the bot leave the current server. Restricted to `BOT_OWNER_ID`. |
| `.overcharge` | Makes the bot leave every server it belongs to. Restricted to `BOT_OWNER_ID`. |
| `.bypass` | Performs destructive actions that doesn't normally trigger antinuke bots. Although weaker than `.start`, it is still destructive and should not be used outside an authorized test environment. |

Configuration examples and all environment variable names are documented in [ENV_DOCS.md](ENV_DOCS.md).

## FAQ

**Why is my `.env` file not being loaded?**  
The file must be named exactly `.env` and placed inside `src/`. Confirm that all required variable names match [ENV_DOCS.md](ENV_DOCS.md).

**Can the bot bypass anti-nuke protections?**  
The project contains experimental bypass behavior, but no bypass mechanism is guaranteed to work. It should not be used to evade moderation in a server you do not control.

**My server was damaged by this bot. What should I do?**  
Stop the bot and restore the server with Discord's moderation tools. The bot's behaviour and acceptable usage is documented well, and unfortunately, responsibility for unauthorized use belongs to the person who operated it.

## Hosting

Local execution in a controlled environment is strongly recommended. If you choose to use a hosting provider, you are responsible for bot authorization, account security, data access, and compliance with the provider's and Discord's rules.

## Original project links

- [Blood Group website](https://blood-group.vercel.app)
- [Athanatos website](https://athanatos-bot.vercel.app/)
- [Original Discord server](https://discord.gg/SnkQ8S5kRz) (Closed and inactive since Jan 1, 2025.)

## Thanks

Special thanks to [morg](https://github.com/00-Morg-00) for code improvements.
