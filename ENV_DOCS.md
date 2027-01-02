# Environment Configuration

After recent changes, environment variables do not fall back and will error if misread, out of range, or not intentionally specified to not be provided. This is to prevent unintentional behavior from value clamps and typos, such as `" true"` or `"yes"` parsing to `false`.

Configuration should be stored in `src/.env`. Copy `src/.env.example` and name the copy exactly `.env`.

The application uses `godotenv.Overload`, then reads all values with `os.Getenv`. They are handled by a struct in `env_helper/env_helper.go` and all the values are loaded, pasred, set, checked for errors, and printed before any nuking is done.

> [!WARNING]
> Never commit `.env` or share `BOT_TOKEN` or `WEBHOOK_URL`. Reset a token or webhook immediately if it has been exposed or committed; they are like passwords and people can control your bot or send messages to your webhook.

## Setup

1. Open powershell in the project directory, and run:

   ```powershell
   Copy-Item src\.env.example src\.env
   ```

2. Edit `src/.env` in your favorite text/code editor.
3. Run `go run .` in the src directory:

   ```powershell
   cd src
   go run .
   ```

Do not add quotes around the variable names or comments after values.
`strconv.ParseBool` and the parser accepts Go boolean forms, but the project convention and startup guidance heavily recommends lowercase `true` or `false` values.

## Authentication

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `BOT_TOKEN` | string | required | Discord bot token. It is masked as 32 stars in startup output and used in the bot authorization header. |
| `BOT_OWNER_ID` | string | required | Discord user ID of the owner. Used by owner-only commands and shared access checks. |

`BOT_OWNER_ID` must be the numeric Discord snowflake as a string. BOT owner checks
compare it directly with the message author's ID.

## Access and safety

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `NON_OWNERS_CAN_NUKE` | boolean | `false` | When `true`, `.start`, `.ban_all`, and test handlers using the shared access check may be used by non-owners. When `false`, those commands require `BOT_OWNER_ID`. |
| `ENABLE_TEST_COMMANDS` | boolean | `false` | Registers test-only guild handlers. Keep it disabled outside isolated, explicitly authorized test servers. |
| `SUPPRESS_INVALID_CREDS_MSG` | boolean | `false` | For shared owner checks, `true` suppresses the visible rejection and leaves rejected command messages undeleted. It does not grant access. |
| `MASS_BAN` | boolean | `true` | When `true`, `.start` invokes the member-ban phase. It does not disable `.ban_all`. |
| `BAN_RMV_MESSAGES` | boolean | `true` | Adds Discord's message-history removal setting to ban requests. It is used for `.start` and `.ban_all`. |

Additional hard owner-only commands are `.admin_me`, `.leave`, `.overcharge`,
`.attack_emojis`, and `.attack_stickers`. These checks do not depend on
`NON_OWNERS_CAN_NUKE`.

## Startup and presence

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `MINIMIZE_PRINT` | boolean | `false` | Suppresses the ASCII banner and many numbered progress messages. Startup configuration is still printed. |
| `BOT_INVISIBLE` | boolean | `false` | When `true`, sets Discord presence to invisible and does not set activity text. Otherwise, the bot appears as online and uses `BOT_STATUS` as streaming-style activity text. |
| `BOT_STATUS` | string | `.start to initiate / Athanatos REBORN` | Activity name; Discord's maximum is 128 characters. |

## Counts

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `CHANNELS_SPAM_CT` | integer | `40` | Used by `.start` and `.flood_channels`. Clamped to 1-40. |
| `ROLES_SPAM_CT` | integer | `40` | Used by `.start` and `.attack_roles`. Clamped to 1-40. |

Counts must contain only an integer. The startup parser exits for non-integer
input. Values outside 1-40 will be rejected with an error.

Discord API limits and rate limits still apply. A 40 count does not guarantee
that all requests complete.

## Guild and embed text

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `SERVER_NAME` | string | `★ Athanatos REBORN` | New guild name used by `.start` and `.ruin_settings`. Must be 2-100 characters. |
| `CHANNEL_NAME` | string | `> Athanatos REBORN <` | Name used for replacement and flood channels. Must be non-empty and at most 100 characters. |
| `ROLE_NAME` | string | `⚔ Athanatos REBORN` | Used for `.admin_me`, role edits, and role spam. Must be non-empty and at most 100 characters. |
| `EMBED_TITLE` | string | project-specific text | Spam embed title. Maximum 256 characters. |
| `EMBED_DESCRIPTION` | string | project-specific text | Spam embed description. Maximum 4096 characters. |
| `EMBED_IMG_URL` | string | GitHub raw image URL | Image URL included in message payloads. An empty or inaccessible URL may prevent an embed image from rendering. |
| `PREFERRED_LOCALE` | string | `el` (Greek) | Discord guild locale used by settings changes. It must be a supported Discord locale code or startup exits. |

Supported locale codes include:

`bg`, `cs`, `da`, `de`, `el`, `en-GB`, `en-US`, `es-419`, `es-ES`, `fi`, `fr`, `hi`, `hr`, `hu`, `id`, `it`, `ja`, `ko`, `lt`, `nl`, `no`, `pl`, `pt-BR`, `ro`, `ru`, `sv-SE`, `th`, `tr`, `uk`, `vi`, `zh-CN`, `zh-TW`.

For more information check [DISCORD_LOCALE_REF.md](DISCORD_LOCALE_REF.md).

Discord may remove unsupported characters or reject malformed channel names.

## Images

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `SERVER_IMG_FILE_NAME` | path or `nil` | `athanatos-REBORN.png` | Relative path is resolved from the process working directory. The file must decode as PNG, JPEG, or WebP, be square, and be no larger than 8 MB. Set to `nil` to leave the server icon unchanged. |
| `NEW_EMOJI_PATH` | path or `nil` | `athanatos-reborn-128x128-emoji.png` | Optional emoji source file. Startup validation is skipped for `nil`; otherwise the file must decode and be 15 KB or smaller in startup validation. Runtime emoji creation rejects files over 256 KB. |

Set either image variable to exactly `nil` to disable that startup image validation.
For emoji creation, `nil` also prevents `.start` and `.attack_emojis` from creating
new emojis.

The server-image implementation reads `SERVER_IMG_FILE_NAME` during guild rename.
Keep the file in `src/` when running from `src/`. It is not a URL setting.

## Reporting

| Variable | Type | Default/template | Notes |
| --- | --- | --- | --- |
| `WEBHOOK_URL` | URL or empty | empty | Discord webhook URL used after `.start` begins and for its reporting payload. It is masked in startup output. |

You can create a webhook in the Discord channel settings under
**Integrations > Webhooks**. Keep the complete URL secret. It contains a sensitive token.

If `WEBHOOK_URL` is empty, webhook reporting calls still receive an empty URL.
Prefer a dedicated private reporting channel and a webhook created for that
channel.

## Example

The sanitized template is [src/.env.example](src/.env.example):

```dotenv
BOT_TOKEN="YOUR_BOT_TOKEN"
BOT_OWNER_ID="YOUR_DISCORD_USER_ID"

NON_OWNERS_CAN_NUKE="false"
MASS_BAN="true"
BAN_RMV_MESSAGES="true"
MINIMIZE_PRINT="false"
BOT_INVISIBLE="false"
ENABLE_TEST_COMMANDS="false"
SUPPRESS_INVALID_CREDS_MSG="false"

ROLES_SPAM_CT="40"
CHANNELS_SPAM_CT="40"

WEBHOOK_URL=""
EMBED_IMG_URL="https://github.com/at48/athanatos-REBORN/blob/main/src/athanatos-REBORN.png?raw=true"

PREFERRED_LOCALE="el"

BOT_STATUS=".start to initiate / Athanatos REBORN"

CHANNEL_NAME="> Athanatos REBORN <"
SERVER_NAME="★ Athanatos REBORN"
ROLE_NAME="⚔ Athanatos REBORN"

SERVER_IMG_FILE_NAME="athanatos-REBORN.webp"
NEW_EMOJI_PATH="athanatos-reborn-128x128-emoji.webp"

EMBED_TITLE="**This server has been nuked by Athanatos REBORN.**"
EMBED_DESCRIPTION="This server was unfortunately nuked by Athanatos REBORN, a modified version of the [original Athanatos bot](https://github.com/n7tr/Athanatos-Discord-Bot) made by Blood Group.\n\nYou can find the modified source code and more information on the bot [here](https://github.com/at48/athanatos-reborn).\n\nFree as in Freedom: The bot is fully open-source and licensed under the permissive [GNU GPLv3](https://www.gnu.org/licenses/gpl-3.0.en.html), forever!"
```

## Troubleshooting

**Startup says the `.env` file could not be loaded**

- Confirm the file is named exactly `.env`.
- Confirm it is in `src/` or in the executable/container working directory.
- Confirm every boolean and integer is unquoted or quoted consistently with no
  leading or trailing spaces inside the value.

**Startup reports a boolean parsing error**

Use lowercase `true` or `false` for every boolean variable.

**Startup reports an invalid locale**

Use one of the locale codes listed above. The code does not silently fall back.

**Startup cannot open an image**

- Use a path relative to the working directory.
- Set the value to `nil` if the image is intentionally omitted.
- Confirm PNG/JPEG/WebP format, server-icon squareness and 8 MB maximum, or emoji startup size and format requirements.

**`BOT_OWNER_ID` is rejected**

Copy the numeric Discord user ID. Do not use a username or display name. Discord Developer Mode can be used to copy a user's ID.

**Another error occurred**

Read the error message and see if that helps.