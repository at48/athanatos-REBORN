<div style="text-align: center; margin-bottom: 2rem;">
    <img src="src/athanatos-REBORN.webp" style="height: 200px; vertical-align: middle;" alt="Athanatos REBORN artwork">
    <img src="Demo.png" style="height: 200px; vertical-align: middle;" alt="Athanatos REBORN artwork">
</div>

# Athanatos REBORN

Athanatos REBORN is a destructive Discord bot written in Go. It is a fork of the
[original Athanatos Discord bot](https://github.com/n7tr/Athanatos-Discord-Bot)
and uses [`discordgo`](https://github.com/bwmarrin/discordgo).

The project is intended for controlled security testing in Discord servers that
you own or have explicit written permission to test. Use it to assess anti-nuke
tools, develop moderation integrations, etc.

> [!WARNING]
> This program can delete channels, rename a server, change settings and
> verification, replace roles, grant `@everyone` administrator access, spam channels, spam roles, send mass mentions, delete emojis, delete stickers, remove soundboard sounds, ban members, and leave the server. Unauthorized use may
> violate Discord's Terms of Service and can permanently destroy server data.
>
> Run it only in an isolated test server that you own or are allowed to test.
>
> ### **Some ethical things this bot was made for/can be used for:**
> - Testing anti nuke systems you are considering adding to your production server.
> - Testing anti nuke bots you are developing.
> - Studying Discord API/bot logic/Discordgo/the Go programming language (concurrency ooo).
> - Demonstrating or raising awareness of Discord nukes and their danger (you could make a KILLER youtube documentary demonstrating how truly dangerous they are, or another one on how limited many modern anti nuke bots are, or...).

See [CHANGES.md](CHANGES.md) for the fork summary and
[ENV_DOCS.md](ENV_DOCS.md) for every configuration variable.

## Requirements

- Go 1.26 or newer, matching `src/go.mod`
- A Discord application and bot account
- A bot token and the bot owner's Discord user ID
- Discord permissions appropriate to the operations you enable

## Setup

1. Clone the repository.
2. Enter `src/` and copy `.env.example` to `.env`.
3. Replace `BOT_TOKEN` and `BOT_OWNER_ID`.
4. Review [ENV_DOCS.md](ENV_DOCS.md) and deliberately configure the remaining
   values. Keep destructive options disabled until the test server is ready.
5. With the default image settings, keep the configured image files in `src/`.
6. Build and run:

   ```powershell
   cd src
   go mod download
   go build -o Athanatos.exe .
   .\Athanatos.exe
   ```

At startup, the process:

- loads `src/.env`;
- parses and validates boolean, integer, text, locale, and image settings;
- creates a Discord session;
- applies invisible or online/streaming presence;
- prints startup configuration with `BOT_TOKEN` and `WEBHOOK_URL` masked;
- starts the message handlers and prints the bot invite link.

The `.env` file is loaded from the process working directory. Run the executable
from `src/`, or mount an `.env` file at the working directory when using Docker.

> [!IMPORTANT]
> The current `src/Dockerfile` is pinned to `golang:1.21.5`, while
> `src/go.mod` declares Go 1.26. Update the builder image before using Docker,
> or build the Dockerfile only after aligning the Go versions.

## Discord application setup

In the Discord Developer Portal:

1. Create an application and bot account.
2. Copy the bot token into `BOT_TOKEN`.
3. Enable the privileged or non-privileged gateway intents needed by your test.
   The code requests `IntentsAllWithoutPrivileged`.
4. Invite the bot with administrator permissions in the isolated test server.
   The source's generated invite link requests permission value `8`
   (administrator).

Keep the bot token private. Do not commit `src/.env`, paste it into issue reports,
or reuse it after it has been exposed.

## Commands

Commands are exact, case-sensitive message text and must be sent in a guild text
channel unless marked as direct-message-only. The command message is deleted
by many handlers after authorization succeeds.

| Command | Availability | Behavior |
| --- | --- | --- |
| `.start` / `.s` | Guild text channel | Runs the full destructive sequence once per guild process: logs to the configured webhook, deletes channels, renames and reconfigures the guild, creates replacement channels and webhooks, replaces roles, edits permissions, deletes emojis, stickers, and soundboard sounds, creates roles and optional emojis, optionally bans members, creates an invite, and leaves the guild. |
| `.ban_all` | Guild text channel | Attempts to fetch up to 1,000 guild members and ban them. `BAN_RMV_MESSAGES` controls whether ban payloads request removal of message history. |
| `.admin_me` | Owner only, guild text channel | Creates a hoisted, mentionable administrator role named `ROLE_NAME` and assigns it to `BOT_OWNER_ID`. |
| `.leave` | Owner only, guild text channel | Leaves the current guild. |
| `.overcharge` | Owner only, guild text channel | Leaves every guild in the bot's current gateway state. |
| `.invite` | Direct messages | Returns the bot's OAuth2 invite link. |
| `.bypass` | Guild text channel | Deprecated; sends a direct-message notice that the bypass behavior has been removed. |

Test commands require `ENABLE_TEST_COMMANDS=true`:

| Command | Access behavior | Behavior |
| --- | --- | --- |
| `.attack_channels` | Controlled by `NON_OWNERS_CAN_NUKE` | Deletes all guild channels and creates one text channel. |
| `.ruin_settings` | Controlled by `NON_OWNERS_CAN_NUKE` | Renames the guild, changes its icon and security settings, and edits the `@everyone` role. |
| `.attack_roles` | Controlled by `NON_OWNERS_CAN_NUKE` | Deletes roles, edits the `@everyone` role, and creates `ROLES_SPAM_CT` roles. |
| `.flood_messages` | Controlled by `NON_OWNERS_CAN_NUKE` | Sends webhook and direct-message payloads to up to 50 existing text channels. It does not create channels. |
| `.flood_channels` | Controlled by `NON_OWNERS_CAN_NUKE` | Creates `CHANNELS_SPAM_CT` text channels. |
| `.attack_soundboard` | Controlled by `NON_OWNERS_CAN_NUKE` | Deletes guild soundboard sounds. |
| `.attack_emojis` | `BOT_OWNER_ID` only | Deletes guild emojis and creates seven configured replacement emojis when `NEW_EMOJI_PATH` is not `nil`. |
| `.attack_stickers` | `BOT_OWNER_ID` only | Deletes guild stickers. |

### Access and rejection behavior

- `NON_OWNERS_CAN_NUKE=true` permits `.start`, `.ban_all`, and the test handlers
  that use the shared access check.
- `false` restricts those operations to `BOT_OWNER_ID`.
- `.admin_me`, `.leave`, `.overcharge`, `.attack_emojis`, and `.attack_stickers`
  always check `BOT_OWNER_ID` directly.
- `.start` can be used once per guild while the process remains online. Restarting
  the process resets that in-memory cooldown.
- `SUPPRESS_INVALID_CREDS_MSG=true` suppresses the visible owner-error response
  for shared owner checks and leaves rejected command messages undeleted. It does
  not grant access.

Application checks are not a security boundary. Discord permissions, bot
ownership, and server isolation remain essential.

## Configuration summary

Required:

- `BOT_TOKEN`
- `BOT_OWNER_ID`

Safety and behavior:

- `NON_OWNERS_CAN_NUKE`
- `ENABLE_TEST_COMMANDS`
- `SUPPRESS_INVALID_CREDS_MSG`
- `MASS_BAN`
- `BAN_RMV_MESSAGES`
- `MINIMIZE_PRINT`
- `BOT_INVISIBLE`

Content and counts:

- `CHANNELS_SPAM_CT`, clamped to 1-40
- `ROLES_SPAM_CT`, clamped to 1-40
- `SERVER_NAME`, `CHANNEL_NAME`, `ROLE_NAME`
- `SERVER_IMG_FILE_NAME`, `NEW_EMOJI_PATH`
- `EMBED_TITLE`, `EMBED_DESCRIPTION`, `EMBED_IMG_URL`
- `PREFERRED_LOCALE`, `BOT_STATUS`
- `WEBHOOK_URL`

Booleans must parse as Go `true` or `false`. Counts must be integers; invalid
counts cause startup to exit. String limits and image validation are described
in [ENV_DOCS.md](ENV_DOCS.md).

## Docker

The included Dockerfile builds a distroless Linux image, but the builder stage
must be compatible with `src/go.mod` before it can be used. After updating the
base image:

```powershell
cd src
docker build -t athanatos-reborn .
docker run --rm --mount "type=bind,source=$PWD/.env,target=/app/.env,readonly" athanatos-reborn
```

The mount makes `.env` available as `/app/.env`. Set the container working
directory to `/app`, as the Dockerfile does. Docker does not make these
operations safe or authorized.

## Behavior notes

- `.flood_messages` can send up to seven rounds across up to 50 text channels.
- `.start` uses concurrent HTTP and Discord API operations and is not a
  deterministic cleanup utility.
- Discord permissions, rate limits, API errors, and server configuration can
  interrupt or partially complete operations.
- `.bypass` is deprecated and does not implement bypass or evasion behavior.
- Run one bot instance and wait for a destructive command to finish. Concurrent
  instances or overlapping commands send duplicate API requests.

## License

The project is released under [GPLv3](LICENSE).

## Attribution

- Fork: [at48](https://github.com/at48)
- Original project: [n7tr/Athanatos-Discord-Bot](https://github.com/n7tr/Athanatos-Discord-Bot)
- Discord library: [`discordgo`](https://github.com/bwmarrin/discordgo)
