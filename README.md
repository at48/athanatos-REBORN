<img src="src/athanatos-REBORN.png" style="height: 200px; display: block; margin: 0 auto;" alt="Athanatos REBORN artwork">

# Athanatos [REBORN]

Athanatos REBORN is a Discord bot written in Go and fork of the [original Athanatos Discord bot](https://github.com/n7tr/Athanatos-Discord-Bot). It uses [`discordgo`](https://github.com/bwmarrin/discordgo) and provides tons of configuration options.

See [CHANGES.md](CHANGES.md) for the fork summary and [ENV_DOCS.md](ENV_DOCS.md) for complete environment-variable documentation.

> [!WARNING]
> This bot is destructive, powerful, and very fast. It can delete channels, rename servers, replace roles, grant `@everyone` administrator access, send mass pings, delete emojis, ban members, and otherwise utterly render a server unrecognisable in under a minute.
>
> Run it only in an isolated server that you own or have explicit written permission to test.

But if you want to do that, well, I really can't stop you, I'm a line on a README. But don't do it. You might get banned from Discord and some people probably spent a lot of time building that server.

## Purpose

This fork is maintained as a Go and Discord API learning/dual use project for controlled security and moderation testing.

You can use it to:
- Test antinuke bots you're considering adding to your server.
- Test your own antinuke bot that you are developing.
- Filmmaking/Documentaries involving Discord nukes.
- Study nuke bots/Discord API

The code is released under the [GNU General Public License v3](LICENSE) so you can study and build it.

## Requirements

- Go 1.21.5+
- A Discord application and bot token
- Bot permissions appropriate to the operations you enable

## Setup

1. Clone the repository.
2. Copy `src/.env.example` to `src/.env`.
3. Set at least `BOT_TOKEN` and `BOT_OWNER_ID`.
4. Review [ENV_DOCS.md](ENV_DOCS.md) and set the remaining values deliberately.
5. Place `SERVER_IMG_FILE_NAME` inside `src/` if you enable the server icon change.
6. Build and run:

   ```powershell
   cd src
   go mod download
   go build -o Athanatos.exe .
   .\Athanatos.exe
   ```

7. Invite the bot to the isolated test server with the link printed at startup.

At startup, the bot:

- loads `src/.env`;
- validates and prints a non-sensitive configs;
- opens the Discord session;
- sets either invisible or online presence;
- waits for configured commands.

## Commands

Commands are case and whitespace-sensitive and must be entered exactly as shown. Destructive commands should be used only in an authorized test server.

| Command | Where | Behavior |
| --- | --- | --- |
| `.start` or `.s` | Server text channel | Runs the full configured nuke sequence: modifies server metadata and verification settings, deletes channels, creates spam channels and webhooks, replaces roles, grants everyone admin powers, optionally bans members, deletes emojis, deletes stickers, spams emojis, and leaves the server. |
| `.ban_all` | Server text channel | Attempts to ban up to 1,000 guild members and applies the `BAN_RMV_MESSAGES` setting. |
| `.attack_channels` | Server text channel | Deletes the server's channels and creates one replacement text channel. |
| `.ruin_settings` | Server text channel | Test-only command that renames the server, applies verification/settings changes, and edits the server roles. |
| `.attack_roles` | Server text channel | Test-only command that deletes the server roles, applies role edits, and creates the configured number of roles. |
| `.flood_messages` | Server text channel | Test-only command that sends the `.start`-style embed payload with TTS and `@everyone` across existing text channels, up to a 50-channel limit. It does not create channels. |
| `.flood_channels` | Server text channel | Test-only command that creates the configured number of text channels. |
| Emoji, sticker, and soundboard test operations | Server text channel | Additional test-only handlers can modify guild emoji, sticker, and soundboard content. They require test commands to be enabled and should only be used in an isolated, authorized test server. |
| `.leave` | Server text channel | Attempts to leave the current server. Intended for the configured bot owner. |
| `.admin_me` | Server text channel | Creates a hoisted role with administrator permission and assigns it to `BOT_OWNER_ID`. Owner-only. |
| `.overcharge` | Server text channel | Attempts to leave every server visible to the bot. Restricted to `BOT_OWNER_ID`. |
| `.invite` | Direct messages | Sends the bot's OAuth2 invite link. |
| `.bypass` | Server text channel | Deprecated. Sends a direct-message notice and does not run the old bypass behavior. |

`.start` and `.ban_all` require `BOT_OWNER_ID` when `NON_OWNERS_CAN_NUKE=false`. `.start` can only be deployed once per guild.

### Test commands

Set `ENABLE_TEST_COMMANDS=true` to enable the test-only guild operations. Keep this disabled by default and use test commands only in a bot-owned or explicitly authorized isolated server.

These commands are limited destructive or stress-testing operations. They are useful for observing anti-nuke behavior, debugging bot code, and partial server damage, but they are not a complete or accurate representation of a modern `.start` nuke sequence. Combining them or running them repeatedly can still delete data, alter server settings and roles, spam mentions and channels, or trigger Discord API rate limits.

> [!WARNING]
> Do not run destructive commands more than once or deploy the bot twice at the same time. Concurrent executions and duplicate bot instances send overlapping Discord API requests, which can trigger Discord API rate limits and make repeated or inconsistent changes across the server. Only deploy one bot instance and wait for a command to finish before using another destructive command.
>
> It is strongly recommended to set `NON_OWNERS_CAN_NUKE=false` and configure `BOT_OWNER_ID`. This limits destructive commands such as `.start`, `.ban_all`, `.attack_channels`, and `.leave` to the configured bot owner, reducing the risk of unauthorized users triggering mass disruption or driving the bot into Discord API limits.

## Why `.bypass` is Deprecated

The old `.bypass` behavior attempted to evade anti-nuke protections by changing server settings and flooding the server with pings. It is no longer implemented because it was unreliable and could be interrupted or blocked by modern moderation (antinuke).

Sending `.bypass` now only sends a deprecation notice. `.start` remains a separate, highly destructive test sequence. I recommend you use that instead to test the bot's reaction time. If you want a pseudo-`.bypass`, just enable test commands and run `.flood_messages` and then `.ruin_settings`

## Configuration

The main settings are:

- Authentication: `BOT_TOKEN`, `BOT_OWNER_ID`
- Access: `NON_OWNERS_CAN_NUKE`
- Test commands: `ENABLE_TEST_COMMANDS`
- Rejected owner-only commands: `SUPPRESS_INVALID_CREDS_MSG`
- Mass ban: `MASS_BAN`, `BAN_RMV_MESSAGES`
- Console: `MINIMIZE_PRINT`
- Presence: `BOT_INVISIBLE`, `BOT_STATUS`
- Spam counts: `CHANNELS_SPAM_CT`, `ROLES_SPAM_CT`
- Admin role name: `ROLE_NAME` (used by `.admin_me` and role spam)
- Server text and images: `SERVER_NAME`, `SERVER_IMG_FILE_NAME`, `CHANNEL_NAME`, `ROLE_NAME`
- Optional emoji image: `NEW_EMOJI_PATH` (`nil` disables emoji creation)
- Embed content: `EMBED_TITLE`, `EMBED_DESCRIPTION`, `EMBED_IMG_URL`
- Server settings: `PREFERRED_LOCALE`
- Reporting: `WEBHOOK_URL`

Boolean values should be lowercase `true` or `false`. Counts are clamped to `1`-`50`. Do not commit `src/.env` or share its token or webhook URL.

See [ENV_DOCS.md](ENV_DOCS.md) for defaults, limits, and startup behavior.

## Docker

A `src/Dockerfile` is included. Build it from the `src/` directory:

```powershell
cd src
docker build -t athanatos-reborn .
docker run --rm --mount "type=bind,source=$PWD/.env,target=/app/.env,readonly" athanatos-reborn
```

Keep the container and `.env` file isolated. Docker does not make destructive bot operations safe or authorized.

## FAQ

**Why isn't `.env` loading?**

The file must be named exactly `.env`, exist in `src/`, and contain valid names and values. Startup calls `godotenv.Overload()`, so process environment behavior should also be checked when running under a service manager or container.

**Why is a setting not taking effect?**

Invalid booleans parse as `false` in many paths. Invalid or missing integer values receive conservative fallbacks or are clamped. Use lowercase values and restart the process after editing `src/.env`.

**Can the bot bypass anti-nuke or moderation systems?**

No. The deprecated `.bypass` command does not bypass protections. It only sends a deprecation notice. Anti-nuke systems, Discord permissions, rate limits, API errors, or webhook permissions can interrupt or prevent operations. This is not a guarantee of success or a bypass mechanism.

## Development

Run Go tests from the repository root:

```powershell
cd src
go test ./...
```

The utility package includes tests for sensitive environment-variable detection and server-image file checks.

## Hosting
If you don't want to pay, it is recommended to just run the bot on your local machine when you need it, since that is much easier than finding a competent host and/or running the bot on them. Most hosts these days are incompetent usually because of one of the below reasons:

- Too weak (limited RAM/Compute).
- Costs money for 24/7 hosting past the free trial.
- Complicated to set up.
- All the free server spots have been taken (what naturally happens when you host free server).

You can still try to find one and/or pay money for hosting, though.

## Attribution

- Fork and modifications: [at48](https://github.com/at48)
- Original project: [n7tr/Athanatos-Discord-Bot](https://github.com/n7tr/Athanatos-Discord-Bot)
- Discord library: [`discordgo`](https://github.com/bwmarrin/discordgo)
