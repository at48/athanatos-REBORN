# .env File Usage and Documentation
The `.env` file stores configuration, authentication tokens, and other settings.
This document provides a tutorial on how to set the variables, what they do, how to avoid common isuses, and more.

**Create a copy of `src/.env.example`, rename the copy to `src/.env`, and keep it named exactly `.env`.**

## Cool things to look out for
- Don't commit the `.env` file with your secrets, and especially don't commit it to a GitHub repository.
- Don't put trailing or leading spaces for values in quotation marks. Good: "true", bad: " true"
- Use all lowercase for boolean values. Good: "true", "false", bad: "TRuE", "FALse".
- Don't make typos.
- Don't forget to fill out certain fields
- Read the console to verify things are fine, please.

## To fill out the file:
Open a text/code editor like VSCode or Notepad and change the values (i.e. the stuff to the right of the equal signs) to your desired configs, token, and User ID.

# Documentation
What each of the fields do and how to fill them out.
## Authentication Variables
<span style="color: orange; font-weight: bold;">BOT_TOKEN</span> - Your bot token, duh.

<span style="color: orange; font-weight: bold;">BOT_OWNER_ID</span> - Bot owner ID. The user with this ID will be able to use certain commands like `.leave` or the destructive commands, if configured to not allow non-owners.

## Configs

### Booleans
Do not mix capitalization, otherwise unexpected behavior/reading errors might occur. i.e. type `true`, not `TRue`.

<span style="color: orange; font-weight: bold;">NON_OWNERS_CAN_NUKE</span> - Whether or not non-owners can use server nuking commands like `.ban_all` or `.start`. Suggested value: `false` to prevent unauthorized users from deploying your bot on servers.

<span style="color: orange; font-weight: bold;">ENABLE_TEST_COMMANDS</span> - Enables test-only guild operations, including channel, role, emoji, sticker, soundboard, and message operations. Suggested and safest value: `false`. Enable this only when needed and it is recommended to setup and restrict the commands to `BOT_OWNER_ID`. These operations can delete or alter guild content, change settings, send traffic, and trigger Discord API rate limits since they aren't queued like `.start`. Additionally, they should only be used for things like testing the bot's code or seeing what trips anti nuke bots. They are limited in power and aren't as accurate of a depiction of a real nuke as a `.start` sequence.

<span style="color: orange; font-weight: bold;">SUPPRESS_INVALID_CREDS_MSG</span> - When `true`, rejected owner-only command attempts receive no "You are not the bot owner" reply and are left undeleted. This changes only the rejection response; it does not grant command access. Suggested value: `false`.

<span style="color: orange; font-weight: bold;">MASS_BAN</span> - Whether or not to automatically ban up to 1000 people at the end of the `.start` sequence. Does not disable `.ban_all`.

<span style="color: orange; font-weight: bold;">BAN_RMV_MESSAGES</span> - Whether or not to delete the message history (up to 7 days) of users banned by the bot.

<span style="color: orange; font-weight: bold;">MINIMIZE_PRINT</span> - Whether or not to minimize the content printed in the console.

<span style="color: orange; font-weight: bold;">BOT_INVISIBLE</span> - Whether or not the bot will be invisible (i.e. appear offline to others). If set to true, the bot will appear as offline/inactive. This has no effect on the bot's destructive capabilities, and commands like `.start` will still work like normal. NOTE: Bot status will NOT be shown if this is set to true; invisibility suppresses them.

---
### Integers
**DO NOT TAMPER WITH THE CLAMPS.** Discord heavily throttles your token past 50 requests per second.

<span style="color: orange; font-weight: bold;">ROLES_SPAM_CT</span> - How many roles to flood the server with in the `.start` command sequence. This value is clamped from 1 to 50. Suggested value: 25+

<span style="color: orange; font-weight: bold;">CHANNELS_SPAM_CT</span> - How many channels to create in `.start` and `.flood_channels`. This value is clamped from 1 to 50. Suggested value: 25+. `.flood_messages` does not create channels; it uses existing text channels and is limited to 50 channels.

---
### Strings
<span style="color: orange; font-weight: bold;">WEBHOOK_URL</span> - The bot can post information to a Discord webhook after a nuke. Put the full link for a Discord webhook integration for a channel where bot activity reports should be posted. You can make one by opening your server and going to **Integrations > Webhooks > New Webhook**. KEEP THE URL SECRET. It contains a sensitive token.

<span style="color: orange; font-weight: bold;">EMBED_IMG_URL</span> - Image hosted on the provided URL will be displayed on the embed the bot spams while nuking.

<span style="color: orange; font-weight: bold;">PREFERRED_LOCALE</span> - Preferred locale to set during a test server configuration sequence. Discord locale codes are used. Invalid values fall back to Greek (`el`) according to the current startup validation behavior.

<span style="color: orange; font-weight: bold;">BOT_STATUS</span> - What the bot will set its status to (the status is the little text field displayed next to the bot's name on the users list).

<span style="color: orange; font-weight: bold;">CHANNEL_NAME</span> - What the spammed channel's names are (note: incompatible characters will be removed by Discord. For the spam to work, make sure there is at least one valid character in the name).

<span style="color: orange; font-weight: bold;">SERVER_NAME</span> - What to set the server name as during a nuke. For maximum destruction, put a character not on a standard keyboard to make deleting the server, which requires typing the name of it, one more annoying.

<span style="color: orange; font-weight: bold;">ROLE_NAME</span> - Name used for spammed roles and for the role created by `.admin_me`. It is truncated to 100 characters; if it is empty, a default name is used.

<span style="color: orange; font-weight: bold;">SERVER_IMG_FILE_NAME</span> - Name of the image that the bot will set as the server icon. **Put the image in the `/src` folder.** Try to use `.png` or `.webp`, I cannot guarantee that other formats will work.

<span style="color: orange; font-weight: bold;">NEW_EMOJI_PATH</span> - Path to the optional image used for emoji creation. Use `nil` to disable this behavior. The image must be a supported PNG, JPEG, or WebP file; keep it under 15 KB for startup validation.

<span style="color: orange; font-weight: bold;">EMBED_TITLE</span> - Title of the embeds spammed in the channels during the mass-pinging.

<span style="color: orange; font-weight: bold;">EMBED_DESCRIPTION</span> - Content of the embeds spammed in the channels during the mass-pinging.