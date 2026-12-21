# Changes

This file summarizes changes in this fork compared with the upstream repository, [`n7tr/Athanatos-Discord-Bot`](https://github.com/n7tr/Athanatos-Discord-Bot).

The comparison is based on upstream commit `f638f35` (2024-07-20) and fork commit `b43b247` (2026-12-20). These are Git commit dates and may not be the exact dates individual edits were made.

## Fork changes

- Modified by at48:
  - `README.md`
  - `src/commands/attack.go`
  - `src/commands/bypass.go`
  - `src/commands/other.go`
  - `src/core/bypass/bypass_chans.go`
  - `src/core/bypass/bypass_spam.go`
  - `src/core/creating/channels.go`
  - `src/core/creating/rename.go`
  - `src/core/creating/roles.go`
  - `src/core/removing/members.go`
  - `src/core/start_end/logs.go`
  - `src/main.go`

- Improved startup and environment-configuration handling, including clearer diagnostics and masking of sensitive values in console output.
- Added support for configuring the bot's displayed status and offline presence.
- Added configurable owner checks for certain destructive commands and an owner-only restriction for leaving the current server. The restriction on leaving all servers was already present upstream.
- Added utility helpers for boolean conversion and string truncation; applied length checks to configured text and names.
- Added environment-variable documentation, an `.env.example` template, and utility tests. Removed the tracked `.env` file.
- Reworked the README, added project artwork, and updated ignore rules.

This changelog is informational; it does not replace the license, attribution, source-code, or other obligations that may apply under GPLv3.
