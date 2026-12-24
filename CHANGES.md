# Changes

This document summarizes the current fork, relative to commit `f638f35` of [`n7tr/Athanatos-Discord-Bot`](https://github.com/n7tr/Athanatos-Discord-Bot).

## Current release updates

### Commands

- Added `.admin_me`, restricted to `BOT_OWNER_ID`, which creates a hoisted administrator role and assigns it to the owner.
- `.admin_me` uses `ROLE_NAME` as the role name and falls back to `⚔ Athanatos REBORN` when unset or truncated to the Discord limit.
- Added `.invite`, which sends the bot invite link through direct messages.
- Retained `.start` as the configurable full sequence and added per-guild one-time cooldown handling.
- Retained `.ban_all` as a dedicated mass-ban command.
- Added test-only guild operations for channels, roles, emojis, stickers, soundboard sounds, and message/channel flooding. These handlers are enabled through `ENABLE_TEST_COMMANDS=true`.
- Expanded `.start` to process stickers and soundboard sounds, create configured replacement emojis, and report progress through the console.
- Added `SUPPRESS_INVALID_CREDS_MSG` to silence and preserve rejected owner-only command messages without changing command authorization.
- Retained `.leave` and `.overcharge`, both restricted to `BOT_OWNER_ID`.
- Deprecated `.bypass`; it now sends a direct-message notice instead of executing bypass behavior.

### Configuration and startup

- Loads `src/.env` with `godotenv.Overload`.
- Uses `BOT_TOKEN` for the Discord session and `BOT_OWNER_ID` for owner-only command checks.
- Prints startup configuration, masked sensitive values, clamped counts, locale validation, server-image checks, and warnings.
- Supports invisible status through `BOT_INVISIBLE` and streaming-style activity text through `BOT_STATUS`.
- Applies `1`-`50` clamping to channel and role spam counts where supported by each command.
- Supports an optional emoji image through `NEW_EMOJI_PATH`; setting it to `nil` disables emoji creation.
- Truncates Discord text fields to supported limits or supplies defaults for missing values.
- Provides `src/.env.example` as a sanitized configuration template.

### Destructive behavior

- `.start` can rename and reconfigure a guild, set its verification level and preferred locale, delete channels, create text channels and webhooks, replace roles, edit permissions, send embed and mention traffic, optionally ban members, delete emojis, and leave the guild.
- `.attack_channels` deletes channels and creates one replacement channel.
- `.attack_roles` deletes roles, edits the `@everyone` role, and creates configured role spam.
- `.flood_messages` sends the `.start`-style embed payload across existing text channels only, without creating channels. It processes up to 50 text channels and performs seven rounds of direct and optional webhook sends.
- `.flood_channels` creates configured channel spam.
- Additional test-only handlers operate on guild emojis, stickers, and soundboard sounds. Keep these operations disabled outside isolated, explicitly authorized test servers.
- `.ban_all` can ban guild members and optionally remove up to seven days of message history, depending on Discord and Discordgo API support.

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