# Changes

This document summarizes the current fork, relative to commit `f638f35` of [`n7tr/Athanatos-Discord-Bot`](https://github.com/n7tr/Athanatos-Discord-Bot).

### Commands

- Added `.admin_me`, restricted to `BOT_OWNER_ID`, which creates a hoisted administrator role and assigns it to the owner.
- `.admin_me` uses `ROLE_NAME`.
- Added `.invite`, which sends the bot invite link through direct messages.
- Retained `.start` as the configurable full sequence and added per-guild one-time cooldown handling.
- Added alias for `.start`: `.s`.
- Retained `.ban_all` as a dedicated mass-ban command.
- Added test-only guild operations for channels, roles, emojis, stickers, soundboard sounds, and message/channel flooding. These handlers are enabled through `ENABLE_TEST_COMMANDS=true` and do part of the main nuke sequence.
- Expanded `.start` to process stickers and soundboard sounds, create configured replacement emojis, and report progress through the console.
- Changed the order of some of the operations on the `.start` sequence to prioritize certain actions (destruction of channels) more.
- Added `SUPPRESS_INVALID_CREDS_MSG` to silence and preserve rejected owner-only command messages without changing command authorization.
- Retained `.leave` and `.overcharge`, both restricted to `BOT_OWNER_ID`.
- Deprecated `.bypass`; it now sends a direct-message notice instead of executing bypass behavior.

### Configuration and startup

- Loads `src/.env` with `godotenv.Overload`.
- Uses `BOT_TOKEN` for the Discord session and `BOT_OWNER_ID` for owner-only command checks.
- Prints startup configuration, masked sensitive values, clamped counts, locale validation, server-image checks, and warnings.
- Supports invisible status through `BOT_INVISIBLE` and streaming-style activity text through `BOT_STATUS`.
- Applies `1`-`40` clamping to channel and role spam counts where supported by each command.
- Supports an optional emoji image through `NEW_EMOJI_PATH`; setting it to `nil` disables emoji creation.
- Truncates Discord text fields to supported limits or supplies defaults for missing values.
- Provides `src/.env.example` as a sanitized configuration template.
- Added lots of more environment variables for even more configs, such as `MINIMIZE_PRINT`, `BAN_RMV_MESSAGES` and `NON_OWNERS_CAN_NUKE`.
- Renamed some misleading env variables.
- Added better .env variable handling; variables are only loaded once into a struct so they only need to be validated once.
- Much stricter environment variable handling; no fallbacks, more checks, and parse errors immediately exit the program. This is to prevent unintended behavior from those who don't read the console.
- Edit names of misleading functions like `DeleteRoles()` and `EditRoles()` and added more documentation on the function.
- Removed webhook spam as it was unreliable and highly subject to rate limiting. It just uses vanilla message spam now.
- Added permissions checks for many commands to avoid too many 429 and cloudflare rate limit bans.

### Destructive behavior

- `.start` had some operations reordered, can now spam emoji, can now delete stickers, destroy soundboard, log info and timestamp, log operations, etc.
- `.attack_channels` deletes channels and creates one replacement channel.
- `.attack_roles` deletes roles, edits the `@everyone` role, and creates configured role spam.
- `.flood_messages` sends the `.start`-style embed payload across existing text channels only, without creating channels. It processes up to 50 text channels and performs seven rounds of direct and optional webhook sends.
- `.flood_channels` creates configured channel spam.
- Additional test-only handlers operate on guild emojis, stickers, and soundboard sounds. Keep these operations disabled outside isolated, explicitly authorized test servers.
- `.ban_all` can ban guild members and optionally remove up to seven days of message history, depending on Discord and Discordgo API support.
- A lot more test commands were added, read README.md for more info.

### Safety and access controls

- `BOT_OWNER_ID` identifies the configured owner.
- `NON_OWNERS_CAN_NUKE=false` restricts `.start`, `.ban_all`, and test handlers that implement owner checks.
- Test handlers remain behind `ENABLE_TEST_COMMANDS=true` and should not be enabled in production environments.
- `SUPPRESS_INVALID_CREDS_MSG=true` suppresses the owner-error reply and leaves rejected command messages undeleted; it does not grant access or bypass owner checks.
- Application-level checks do not replace Discord permissions, server isolation, least-privilege bot configuration, or explicit authorization.
- `.admin_me` is owner-only but grants the role administrator permissions and should be used only in an intentionally controlled server.

## Development

- Split command handlers across `attack`, `bypass`, `invite`, and `other` modules.
- Moved reusable operations into `core/` packages for channel and role creation, removal, HTTP requests, server lifecycle actions, and utilities.
- Added utility tests for masking and server-image checks.
- Added Docker and startup documentation.

## Responsible use

The project is licensed under GPLv3. See [LICENSE](LICENSE).

Use this software only in servers you own or are explicitly authorized to test. I do not condone unauthorized disruption, mass banning, or destruction of communities.
