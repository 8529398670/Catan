# Settlers API

Every route this server answers, apart from the pages at /login/*, /join/*, /i/{scope} and /docs/*. Generated from the code by scripts/api_docs.sh: an app's own routes get their docs the same way, and a test fails until they do.

This file is generated: do not edit it. Change the docs next to the handlers and run `scripts/api_docs.sh`.

## Contents

- [Calling the API](#calling-the-api)
- [Errors](#errors)
- [Account](#account)
- [Sign-in](#sign-in)
- [API keys](#api-keys)
- [Files](#files)
- [Admin](#admin)
- [Invite links](#invite-links)
- [Owner](#owner)
- [Webhooks](#webhooks)
- [Monitoring](#monitoring)
- [Chat](#chat)
- [Games](#games)
- [Instances](#instances)
- [Schemas](#schemas)

## Calling the API

| Way in | How |
|---|---|
| Browser session | A browser session. Its POSTs carry csrf_token in the body. The cookie's name is server.cookie_name, with the __Host- prefix while server.secure_cookies is on. |
| API key | An API key, as Authorization: Bearer <id>.<secret>. |

## Errors

An error reply is a JSON object whose `error` says what went wrong.

| Status | Meaning | Body |
|---|---|---|
| 400 | The request was refused as it stands. | [`Error`](#error) |
| 401 | Not signed in. | [`Error`](#error) |
| 403 | Not allowed, or a bad csrf_token. | [`Error`](#error) |
| 404 | No such thing, or this feature is switched off. | [`Error`](#error) |
| 409 | The record has moved on: an undo too late, or a stale edit. | [`Error`](#error) |
| 410 | Gone for good: an instance that was deleted. | [`Error`](#error) |
| 413 | Over a size or storage limit. | [`Error`](#error) |
| 429 | Too many requests. | [`Error`](#error) |
| 503 | In maintenance mode, or the instance is being restored. Retry-After says when to try again. | [`Maintenance`](#maintenance) |

## Account

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/account/avatar`](#post-apiaccountavatar) | Set your avatar | browser session or API key, anyone signed in |
| POST | [`/api/account/avatar/clear`](#post-apiaccountavatarclear) | Remove your avatar | browser session or API key, anyone signed in |
| POST | [`/api/account/avatar/image`](#post-apiaccountavatarimage) | Upload an avatar picture | browser session or API key, anyone signed in |
| POST | [`/api/account/bot-offers`](#post-apiaccountbot-offers) | Choose which trades bots offer you | browser session or API key, anyone signed in |
| POST | [`/api/account/layout`](#post-apiaccountlayout) | Save your table layout | browser session or API key, anyone signed in |
| POST | [`/api/account/login-link`](#post-apiaccountlogin-link) | A login link for yourself | browser session or API key, anyone signed in |
| POST | [`/api/account/login-link/cancel`](#post-apiaccountlogin-linkcancel) | Stop your own login link working | browser session or API key, anyone signed in |
| POST | [`/api/account/pace`](#post-apiaccountpace) | Set how fast computer moves are shown | browser session or API key, anyone signed in |
| POST | [`/api/account/password`](#post-apiaccountpassword) | Set or clear your password | browser session only, anyone signed in |
| POST | [`/api/account/pin`](#post-apiaccountpin) | Set or clear your PIN | browser session only, anyone signed in |
| POST | [`/api/account/rename`](#post-apiaccountrename) | Rename your account | browser session or API key, anyone signed in |
| GET | [`/api/account/sessions`](#get-apiaccountsessions) | Your signed-in devices | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/revoke-others`](#post-apiaccountsessionsrevoke-others) | Sign out every other device | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/{session_id}/label`](#post-apiaccountsessionssession_idlabel) | Name one of your devices | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/{session_id}/revoke`](#post-apiaccountsessionssession_idrevoke) | Sign out one of your devices | browser session or API key, anyone signed in |
| POST | [`/api/account/shortcuts`](#post-apiaccountshortcuts) | Change your keyboard shortcuts | browser session or API key, anyone signed in |
| POST | [`/api/account/theme`](#post-apiaccounttheme) | Pick your theme | browser session or API key, anyone signed in |
| POST | [`/api/account/themes`](#post-apiaccountthemes) | Replace your own themes | browser session or API key, anyone signed in |
| POST | [`/api/account/trade-window`](#post-apiaccounttrade-window) | Keep the trade window open after a trade | browser session or API key, anyone signed in |
| POST | [`/api/account/two-factor/confirm`](#post-apiaccounttwo-factorconfirm) | Turn two-factor on | browser session only, anyone signed in |
| POST | [`/api/account/two-factor/disable`](#post-apiaccounttwo-factordisable) | Turn two-factor off | browser session only, anyone signed in |
| POST | [`/api/account/two-factor/start`](#post-apiaccounttwo-factorstart) | Begin two-factor setup | browser session only, anyone signed in |
| GET | [`/api/account/view-links`](#get-apiaccountview-links) | Your view links | browser session only, anyone signed in |
| POST | [`/api/account/view-links`](#post-apiaccountview-links) | Make a view link to your account | browser session only, anyone signed in |
| POST | [`/api/account/view-links/{link_id}/revoke`](#post-apiaccountview-linkslink_idrevoke) | Stop one of your view links | browser session only, anyone signed in |
| POST | [`/api/bulk/account/sessions/revoke`](#post-apibulkaccountsessionsrevoke) | Sign out one of your devices, for many at once | browser session or API key, anyone signed in |
| GET | [`/api/changes`](#get-apichanges) | Hear when what a page shows has changed | browser session only, anyone signed in |
| GET | [`/api/language`](#get-apilanguage) | The UI's text | anyone |
| POST | [`/api/layouts/shared`](#post-apilayoutsshared) | Share a table layout | browser session or API key, anyone signed in |
| GET | [`/api/layouts/shared/{layout_id}`](#get-apilayoutssharedlayout_id) | Open a shared table layout | browser session or API key, anyone signed in |
| POST | [`/api/logout`](#post-apilogout) | Sign out | browser session or API key, anyone signed in |
| POST | [`/api/logs/events`](#post-apilogsevents) | Record what happened on the page | browser session or API key, anyone signed in |
| GET | [`/api/me`](#get-apime) | Who am I | browser session or API key, anyone signed in |
| GET | [`/api/team`](#get-apiteam) | List team | browser session or API key, anyone signed in |

### POST /api/account/avatar

Set your avatar

An icon (from the list the account screen offers) or an emoji, on one of 12 colors. Replaces any picture.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_avatar`](mcp.md#set_avatar) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `color` | integer | yes | 0 to 11 | Background color, 0-11. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `emoji` | string | no |  | For kind emoji: one emoji. |
| `icon` | string | no |  | For kind icon: a Bootstrap icon name without bi-, from the avatar list. |
| `kind` | string | yes | one of `icon`, `emoji` |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `person` | [`Person`](#person) | yes |  |  |

### POST /api/account/avatar/clear

Remove your avatar

Back to your initials.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`clear_avatar`](mcp.md#clear_avatar) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `person` | [`Person`](#person) | yes |  |  |

### POST /api/account/avatar/image

Upload an avatar picture

The body is a png, jpeg, gif or webp of at most 1 MiB. It is cropped to a square and stored as a 128-pixel PNG; nothing else from the file is kept. A browser session sends its csrf token in the X-CSRF-Token header.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: Picture bytes: MCP messages are JSON. Send the file to this address with the same key. |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `X-CSRF-Token` | header | string | no |  | From GET /api/me. Browser sessions only. |

**Request body**

Raw bytes, as `application/octet-stream`.

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `person` | [`Person`](#person) | yes |  |  |

### POST /api/account/bot-offers

Choose which trades bots offer you

By default a bot's offer passes you over when you do not have the cards it wants: it counts as declined and you are not asked. Turn that off to be asked either way, for example to make counter-offers. Applies at every table, from the next offer on.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_bot_offers`](mcp.md#set_bot_offers) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `possible_only` | boolean | yes |  | true has bots offer you only trades you have the cards for (the default); false has them ask you either way. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `possible_only` | boolean | yes |  |  |

### POST /api/account/layout

Save your table layout

Replace where your panels (players, chat, log, options) and pieces (status, dice, trade, roll, hand, ...) sit on the game screen: one JSON object of at most 64 KB. null puts the default arrangement back.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_game_layout`](mcp.md#set_game_layout) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `layout` | object or null | yes |  | Your table layout: one JSON object of at most 64 KB. The browser (static/js/layout.js) writes and cleans it: v, preset, zones (left, right, bottom, the board slots board_top_left, board_top_center, board_top_right, board_left, board_left_2, board_left_foot, board_right, board_bottom_left, board_bottom and board_bottom_right, bar_left, bar_center, bar_right, hidden, each with panels (players, chat, log and options may also float in a board slot) and, for the first three, mode tabs\|stack and a width or height), autohide, side_hidden, resizable (zone edges draggable outside customizing), and saved (named layouts, each {id, name, layout}). null puts the default arrangement back. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `layout` | object or null | yes |  | What is saved now; null for the default arrangement. |
| `ok` | boolean | yes |  |  |

### POST /api/account/login-link

A login link for yourself

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`create_my_login_link`](mcp.md#create_my_login_link) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/account/login-link/cancel

Stop your own login link working

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`cancel_my_login_link`](mcp.md#cancel_my_login_link) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Links removed: 0 or 1. |

### POST /api/account/pace

Set how fast computer moves are shown

Your pace for every table: how long each move by a bot, or by a seat on autoplay, is shown before the next. A table where you chose another pace (POST /api/games/{game_id}/seat) keeps it. The bots wait for the slowest pace among the people seated.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_play_pace`](mcp.md#set_play_pace) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `pace_ms` | integer | yes | one of `0`, `300`, `800`, `1500`, `2500` | How long each computer move is shown, in milliseconds: 0 instant, 300 fast, 800 normal, 1500 slow, 2500 very slow. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `pace_ms` | integer | yes |  |  |

### POST /api/account/password

Set or clear your password

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | no |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `password_digest` | string | yes |  |  |
| `username` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `has_password` | boolean | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/pin

Set or clear your PIN

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `pin` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `has_pin` | boolean | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/rename

Rename your account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`rename_account`](mcp.md#rename_account) |
| Errors | 400, 401, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### GET /api/account/sessions

Your signed-in devices

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_my_sessions`](mcp.md#list_my_sessions) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `sessions` | array of [`Session`](#session) | yes |  |  |
| `total` | integer | yes |  |  |

### POST /api/account/sessions/revoke-others

Sign out every other device

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_other_sessions`](mcp.md#revoke_my_other_sessions) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  |  |

### POST /api/account/sessions/{session_id}/label

Name one of your devices

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`label_my_session`](mcp.md#label_my_session) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/sessions/{session_id}/revoke

Sign out one of your devices

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_session`](mcp.md#revoke_my_session) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/account/shortcuts

Change your keyboard shortcuts

Replace your changed keyboard shortcuts: action name to binding, such as "search": "Mod+K" (Mod is Cmd on a Mac, Ctrl elsewhere). Send the whole set; an empty binding switches a key off, and {} puts every key back to its default.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_shortcuts`](mcp.md#set_shortcuts) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `shortcuts` | map of string | yes |  | Action name to binding, such as "search": "Mod+K". Mod is Cmd on a Mac and Ctrl elsewhere. Only changed shortcuts are listed; an empty binding switches that key off. Replaces the whole set; {} puts every key back to its default. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `shortcuts` | map of string | yes |  |  |

### POST /api/account/theme

Pick your theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_theme`](mcp.md#set_theme) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  |  |

### POST /api/account/themes

Replace your own themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_themes`](mcp.md#set_themes) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of [`Theme`](#theme) or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  |  |
| `themes` | array of [`Theme`](#theme) or null | yes |  | What you now see; null while the built-in themes apply. |
| `themes_builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes_custom` | boolean | yes |  |  |

### POST /api/account/trade-window

Keep the trade window open after a trade

On a wide screen the trade window stays open while an offer is out. This chooses whether it also stays open once a trade goes through. Applies at every table.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_trade_window`](mcp.md#set_trade_window) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `stays_open` | boolean | yes |  | true keeps the trade window open after a trade goes through, ready for the next one; false closes it (the default). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `stays_open` | boolean | yes |  |  |

### POST /api/account/two-factor/confirm

Turn two-factor on

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `recovery_codes` | array of string | yes |  |  |

### POST /api/account/two-factor/disable

Turn two-factor off

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/account/two-factor/start

Begin two-factor setup

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `secret` | string | yes |  |  |

### GET /api/account/view-links

Your view links

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 401, 403, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `links` | array of [`ViewLink`](#viewlink) | yes |  | Newest first, revoked and expired ones included for 30 days. |

### POST /api/account/view-links

Make a view link to your account

A link that shows your account to whoever opens it, read-only, with no sign-in. It lasts 7 days and any number of visits unless you say otherwise. The path is shown only now.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link` | [`ViewLink`](#viewlink) | yes |  |  |
| `view_path` | string | yes |  | Path of the view link. Anyone holding it sees the account read-only: treat it like a password. Shown only now. |

### POST /api/account/view-links/{link_id}/revoke

Stop one of your view links

The link stops working, and every view it has open ends.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ended` | integer | yes |  | Views it had open, now ended. |
| `link` | [`ViewLink`](#viewlink) | yes |  |  |

### POST /api/bulk/account/sessions/revoke

Sign out one of your devices, for many at once

Runs POST /api/account/sessions/{session_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_session_bulk`](mcp.md#revoke_my_session_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### GET /api/changes

Hear when what a page shows has changed

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `topics` | query | string | no |  | The topics this page watches, comma-separated: lower-case words like jobs or files, at most 32. |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/language

The UI's text

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

An empty object.

### POST /api/layouts/shared

Share a table layout

Saves a table layout under a short random id, so it can be shared as /table-layout#share=<id>. Sharing the same name and layout again returns the same id. Each account keeps its 100 newest.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`share_game_layout`](mcp.md#share_game_layout) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `layout` | object | yes |  | The layout to share: one JSON object of at most 64 KB, the core of a table layout (v, preset, zones, autohide, side_hidden). The browser cleans it when it is opened. |
| `name` | string | yes |  | What the layout is called; at most 60 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `id` | string | yes |  | The layout's share id. The link is /table-layout#share=<id>. |
| `layout` | object | yes |  |  |
| `name` | string | yes |  |  |

### GET /api/layouts/shared/{layout_id}

Open a shared table layout

The name and layout saved under a share id, for anyone signed in who has the link.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_shared_game_layout`](mcp.md#get_shared_game_layout) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `layout_id` | path | string | yes |  | A shared layout's id, from a share link. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `id` | string | yes |  | The layout's share id. The link is /table-layout#share=<id>. |
| `layout` | object | yes |  |  |
| `name` | string | yes |  |  |

### POST /api/logout

Sign out

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: Ends a browser session; a key has none to end. |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/logs/events

Record what happened on the page

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The browser's own activity reports (track.js), not an action. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of object | yes |  |  |
| `tab` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accepted` | integer | yes |  |  |

### GET /api/me

Who am I

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`whoami`](mcp.md#whoami) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

[`Me`](#me).

### GET /api/team

List team

People with an active account, a page at a time: id and display name.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_team`](mcp.md#list_team) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `members` | array of [`Member`](#member) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

## Sign-in

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/login`](#post-apilogin) | Redeem a login link | anyone |
| GET | [`/api/login/options`](#get-apiloginoptions) | What sign-in offers | anyone |
| POST | [`/api/login/password`](#post-apiloginpassword) | Sign in with a password | anyone |
| POST | [`/api/login/two-factor`](#post-apilogintwo-factor) | Finish a sign-in with a code | anyone |
| POST | [`/api/view`](#post-apiview) | Open a view link | anyone |

### POST /api/login

Redeem a login link

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |

**Reply 200**: Success

[`SignIn`](#signin).

### GET /api/login/options

What sign-in offers

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `passwords` | boolean | yes |  |  |
| `salt` | string | no |  |  |
| `two_factor` | boolean | yes |  |  |

### POST /api/login/password

Sign in with a password

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `password_digest` | string | yes |  |  |
| `username` | string | yes |  |  |

**Reply 200**: Success

[`SignIn`](#signin).

### POST /api/login/two-factor

Finish a sign-in with a code

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `code` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/view

Open a view link

Opens the account a view link shows, read-only, in this browser. Any session the browser held ends first. A view never asks for a two-factor code: it can change nothing. With auto, a link made without auto_open answers 409 and spends nothing.

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto` | boolean | no |  |  |
| `credential` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## API keys

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/keys`](#get-apiadminkeys) | Every key in the app | browser session only, admins |
| POST | [`/api/admin/keys`](#post-apiadminkeys) | Create a key that acts as someone else | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/delete`](#post-apiadminkeyskey_iddelete) | Delete anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/expiry`](#post-apiadminkeyskey_idexpiry) | Change when anyone's key expires | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/rename`](#post-apiadminkeyskey_idrename) | Rename anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/restore`](#post-apiadminkeyskey_idrestore) | Undo deleting anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/revoke`](#post-apiadminkeyskey_idrevoke) | Revoke anyone's key | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/keys`](#get-apiadminusersuser_idkeys) | An account's keys | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/keys`](#post-apiadminusersuser_idkeys) | Make a key for an account | browser session or API key, admins |
| GET | [`/api/keys`](#get-apikeys) | Your API keys | browser session only, anyone signed in |
| POST | [`/api/keys`](#post-apikeys) | Create an API key | browser session only, anyone signed in |
| POST | [`/api/keys/self/mint`](#post-apikeysselfmint) | Make a short-lived key for an agent | API key only, anyone signed in |
| POST | [`/api/keys/self/revoke`](#post-apikeysselfrevoke) | Revoke the calling key | API key only, anyone signed in |
| POST | [`/api/keys/self/rotate`](#post-apikeysselfrotate) | Rotate the calling key | API key only, anyone signed in |
| POST | [`/api/keys/{key_id}/delete`](#post-apikeyskey_iddelete) | Delete one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/expiry`](#post-apikeyskey_idexpiry) | Change when one of your keys expires | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/mint-keys`](#post-apikeyskey_idmint-keys) | Let one of your keys make keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/rename`](#post-apikeyskey_idrename) | Rename one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/restore`](#post-apikeyskey_idrestore) | Undo deleting one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/revoke`](#post-apikeyskey_idrevoke) | Revoke one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/rotate`](#post-apikeyskey_idrotate) | Rotate one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/sign-in`](#post-apikeyskey_idsign-in) | Let one of your keys make sign-in links | browser session only, anyone signed in |

### GET /api/admin/keys

Every key in the app

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep keys whose name or owner contains this, in any case. |
| `live` | query | string | no | one of `true` | Leave out revoked and expired keys. |
| `sort` | query | string | no | one of `display_name`, `name`, `role`, `last_used_at`, `expires_at`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/keys

Create a key that acts as someone else

Any admin may do this for an ordinary user, and only the owner for another admin. Nobody may do it for the owner. The key records who made it and shows that to the person it acts as.

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer or null | no | 0 to 3650 | Absent or null: the configured default. 0: never expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | no | one of `admin`, `user`, `viewer`; default `user` |  |
| `user_id` | integer | yes | at least 1 |  |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/admin/keys/{key_id}/delete

Delete anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/keys/{key_id}/expiry

Change when anyone's key expires

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 0 to 3650 | Counted from now. 0 means it never expires. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/admin/keys/{key_id}/rename

Rename anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/keys/{key_id}/restore

Undo deleting anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/admin/keys/{key_id}/revoke

Revoke anyone's key

Stops the key at once, and every key it made, down the chain. Needs a browser session or a key with may_mint_keys (any other key gets 403 key_minting_off), which may not revoke the owner's keys.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Manages API keys, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/admin/users/{user_id}/keys

An account's keys

One account's keys, revoked and expired ones included, newest first. Each row says which key minted it (minted_by_key, empty when a person made it). Needs a browser session or a key with may_mint_keys; any other key gets 403 key_minting_off. Follows the owner ladder: nobody lists the owner's keys this way, and only the owner lists another admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Manages API keys, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |

### POST /api/admin/users/{user_id}/keys

Make a key for an account

Needs a browser session or a key the owner allowed to make keys (may_mint_keys); any other key gets 403 key_minting_off. The role is capped at the account's own; expires_in_days is required (1-365). Never for the owner. The new key records the key that made it, can never make keys or sign-in links itself, and is revoked when that key is revoked or deleted. Answers with the key and its credential, shown only now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Makes an API key, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 1 to 365 | Required: 1-365. A minted key always expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` | Capped at the account's own role. |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### GET /api/keys

Your API keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep keys whose name contains this, in any case. |
| `live` | query | string | no | one of `true` | Leave out revoked and expired keys. |
| `sort` | query | string | no | one of `name`, `role`, `last_used_at`, `expires_at`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/keys

Create an API key

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer or null | no | 0 to 3650 | Absent or null: the configured default. 0: never expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | no | one of `admin`, `user`, `viewer`; default `user` |  |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/keys/self/mint

Make a short-lived key for an agent

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | [`mint_api_key`](mcp.md#mint_api_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

**Reply 201**: Success

[`AgentKey`](#agentkey).

### POST /api/keys/self/revoke

Revoke the calling key

Revokes the calling key at once, with the keys, login links and invite links it made. A viewer key may call it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: Revokes the calling key: over MCP it would end the connection's own key. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/self/rotate

Rotate the calling key

Gives the calling key a new secret and answers its new credential, shown only now. The old secret stops working at once. The key's id, name, role, grants, lineage and expiry stay as they are, so the keys and links it made keep working; rotating never extends the expiry. A viewer key may call it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: Makes an API key's credential, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`RotatedKey`](#rotatedkey).

### POST /api/keys/{key_id}/delete

Delete one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/expiry

Change when one of your keys expires

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 0 to 3650 | Counted from now. 0 means it never expires. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/mint-keys

Let one of your keys make keys

The owner or an instance admin, on one of your own admin-role keys. When on, the key may make keys for other accounts (never the owner's) through POST /api/admin/users/{user_id}/keys, list them, and revoke them. Each key it makes records it, and revoking or deleting this key revokes them all.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `may_mint_keys` | boolean | yes |  | true lets this key make, list and revoke other accounts' keys, each recording this key and revoked with it. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/rename

Rename one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/restore

Undo deleting one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/revoke

Revoke one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/rotate

Rotate one of your keys

The owner only: gives one of the owner's own keys a new secret and answers its new credential, shown only now. The old secret stops working at once; nothing else about the key changes.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`RotatedKey`](#rotatedkey).

### POST /api/keys/{key_id}/sign-in

Let one of your keys make sign-in links

Off by default. When on, the key may ask POST /api/account/login-link for a link that signs your account in on a browser, which then can do everything you can, including what keys may not. The link works once, for at most 15 minutes.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `may_sign_in` | boolean | yes |  | true lets the key make a login link for your account: one that works once, for at most 15 minutes. |

**Reply 200**: Success

[`APIKey`](#apikey).

## Files

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/account/storage`](#get-apiaccountstorage) | Your storage | browser session or API key, anyone signed in |
| GET | [`/api/admin/files`](#get-apiadminfiles) | List everyone's files | browser session or API key, admins |
| POST | [`/api/admin/files/{file_id}/delete`](#post-apiadminfilesfile_iddelete) | Delete anyone's file | browser session only, admins |
| GET | [`/api/admin/files/{file_id}/download`](#get-apiadminfilesfile_iddownload) | Download anyone's file | browser session only, admins |
| POST | [`/api/admin/files/{file_id}/rename`](#post-apiadminfilesfile_idrename) | Rename any file | browser session only, admins |
| POST | [`/api/admin/files/{file_id}/restore`](#post-apiadminfilesfile_idrestore) | Put back a deleted file | browser session only, admins |
| GET | [`/api/admin/storage`](#get-apiadminstorage) | Storage for everyone | browser session or API key, admins |
| POST | [`/api/bulk/files/delete`](#post-apibulkfilesdelete) | Delete a file, for many at once | browser session or API key, anyone signed in |
| POST | [`/api/bulk/files/restore`](#post-apibulkfilesrestore) | Restore a deleted file, for many at once | browser session or API key, anyone signed in |
| GET | [`/api/files`](#get-apifiles) | List your files | browser session or API key, anyone signed in |
| POST | [`/api/files`](#post-apifiles) | Start an upload | browser session or API key, anyone signed in |
| GET | [`/api/files/{file_id}`](#get-apifilesfile_id) | One of your files | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/chunks/{index}`](#post-apifilesfile_idchunksindex) | Send the next piece of an upload | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/delete`](#post-apifilesfile_iddelete) | Delete a file | browser session or API key, anyone signed in |
| GET | [`/api/files/{file_id}/download`](#get-apifilesfile_iddownload) | Download one of your files | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/finish`](#post-apifilesfile_idfinish) | Finish an upload | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/rename`](#post-apifilesfile_idrename) | Rename a file | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/restore`](#post-apifilesfile_idrestore) | Restore a deleted file | browser session or API key, anyone signed in |

### GET /api/account/storage

Your storage

How many bytes your files use, and your quota (files.quota_bytes_per_user, always above 0).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`my_storage`](mcp.md#my_storage) |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `quota_bytes` | integer | yes |  |  |
| `used_bytes` | integer | yes |  |  |

### GET /api/admin/files

List everyone's files

Every account's files, a page at a time, with whose each one is (user_id, user_name). next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_files`](mcp.md#admin_list_files) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep files whose name or owner contains this, in any case. |
| `sort` | query | string | no | one of `name`, `user_name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `files` | array of object | yes |  |  |
| `files[].chunks` | integer | yes |  |  |
| `files[].created_at` | string (date-time) | yes |  |  |
| `files[].id` | string | yes |  |  |
| `files[].name` | string | yes |  |  |
| `files[].received` | integer | yes |  |  |
| `files[].size` | integer | yes |  |  |
| `files[].state` | string | yes | one of `uploading`, `ready` |  |
| `files[].type` | string | yes |  |  |
| `files[].user_id` | integer | yes |  |  |
| `files[].user_name` | string | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/files/{file_id}/delete

Delete anyone's file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/admin/files/{file_id}/download

Download anyone's file

Written to the activity log when the file is someone else's.

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Reply 200**: The file, always as an attachment

Raw bytes, as `application/octet-stream`.

### POST /api/admin/files/{file_id}/rename

Rename any file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  | As stored. |
| `ok` | boolean | yes |  |  |

### POST /api/admin/files/{file_id}/restore

Put back a deleted file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

### GET /api/admin/storage

Storage for everyone

How many bytes everyone's files use together, and this instance's storage limit (0 for none).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_storage`](mcp.md#admin_storage) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `quota_bytes` | integer | yes |  | The instance's storage limit, or 0 for none. |
| `used_bytes` | integer | yes |  |  |

### POST /api/bulk/files/delete

Delete a file, for many at once

Runs POST /api/files/{file_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_delete_bulk`](mcp.md#files_delete_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/files/restore

Restore a deleted file, for many at once

Runs POST /api/files/{file_id}/restore once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_restore_bulk`](mcp.md#files_restore_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### GET /api/files

List your files

Your uploaded files, a page at a time: id, name, type, size, state (always ready: a file still uploading is not listed) and when. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_list`](mcp.md#files_list) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep files whose name contains this, in any case. |
| `sort` | query | string | no | one of `name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `files` | array of [`File`](#file) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/files

Start an upload

Then send each piece in order and finish. A file over files.max_file_bytes, or one that would pass files.quota_bytes_per_user, is a 409.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_start_upload`](mcp.md#files_start_upload) |
| Errors | 400, 401, 403, 404, 409, 413, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes |  |  |
| `size` | integer | yes | at least 0 |  |
| `type` | string | no |  | Shown in the list. Downloads are always application/octet-stream. |

**Reply 201**: Created

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunk_bytes` | integer | yes |  | Every piece but the last is exactly this long. |
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### GET /api/files/{file_id}

One of your files

One file: its details, and for an unfinished upload how many pieces have arrived (received), which is where to resume.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_get`](mcp.md#files_get) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunk_bytes` | integer | yes |  | Every piece but the last is exactly this long. |
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### POST /api/files/{file_id}/chunks/{index}

Send the next piece of an upload

The body is the raw bytes. Pieces go in order, from 0. A browser session sends its csrf token in the X-CSRF-Token header. A 409 carries received, the piece to send next. Counts against server.rate_limit_upload_max.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: File bytes: MCP messages are JSON, and clients cap their size. files_start_upload says where to send each piece, with the same key. |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `index` | path | integer | yes | at least 0 |  |
| `X-CSRF-Token` | header | string | no |  | From GET /api/me. Browser sessions only. |

**Request body**

Raw bytes, as `application/octet-stream`.

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `received` | integer | yes |  |  |

### POST /api/files/{file_id}/delete

Delete a file

Move one of your files to the bin. It can be restored for ten minutes; after that it is gone.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_delete`](mcp.md#files_delete) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/files/{file_id}/download

Download one of your files

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_download_url`](mcp.md#files_download_url) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Reply 200**: The file, always as an attachment

Raw bytes, as `application/octet-stream`.

### POST /api/files/{file_id}/finish

Finish an upload

Seal an upload once every piece has arrived; the file is then ready to download. Asked again, it answers the same. If pieces are missing it says how many arrived (received).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_finish_upload`](mcp.md#files_finish_upload) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

### POST /api/files/{file_id}/rename

Rename a file

Give one of your files a new name. expect, when given, is the name you think it has now; a rename made meanwhile is refused with the current name.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_rename`](mcp.md#files_rename) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  | As stored. |
| `ok` | boolean | yes |  |  |

### POST /api/files/{file_id}/restore

Restore a deleted file

Bring back a file you deleted, while it is still in the bin and your storage quota has room.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_restore`](mcp.md#files_restore) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

## Admin

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/games`](#get-apiadmingames) | List every game with its progress | browser session or API key, admins |
| DELETE | [`/api/admin/games/{game_id}`](#delete-apiadmingamesgame_id) | Delete any game | browser session or API key, admins |
| POST | [`/api/admin/games/{game_id}/edit`](#post-apiadmingamesgame_idedit) | Change a player's cards, the bandit or the pirate | browser session or API key, admins |
| POST | [`/api/admin/games/{game_id}/end`](#post-apiadmingamesgame_idend) | End any game | browser session or API key, admins |
| POST | [`/api/admin/games/{game_id}/end-turn`](#post-apiadmingamesgame_idend-turn) | Force the turn to end | browser session or API key, admins |
| POST | [`/api/admin/games/{game_id}/rollback`](#post-apiadmingamesgame_idrollback) | Rewind a game | browser session or API key, admins |
| POST | [`/api/admin/games/{game_id}/seats/{seat}`](#post-apiadmingamesgame_idseatsseat) | Hand a seat to a bot, or back | browser session or API key, admins |
| GET | [`/api/admin/mirrors`](#get-apiadminmirrors) | Mirrors between accounts | browser session or API key, admins |
| POST | [`/api/admin/mirrors`](#post-apiadminmirrors) | Mirror one account's data into another | browser session or API key, admins |
| POST | [`/api/admin/mirrors/{mirror_id}/delete`](#post-apiadminmirrorsmirror_iddelete) | End a mirror | browser session or API key, admins |
| POST | [`/api/admin/mirrors/{mirror_id}/sync`](#post-apiadminmirrorsmirror_idsync) | Bring a mirror up to date now | browser session or API key, admins |
| GET | [`/api/admin/theme-defaults`](#get-apiadmintheme-defaults) | Default themes | browser session or API key, admins |
| POST | [`/api/admin/theme-defaults`](#post-apiadmintheme-defaults) | Replace the default themes | browser session or API key, admins |
| GET | [`/api/admin/users`](#get-apiadminusers) | List users | browser session or API key, admins |
| POST | [`/api/admin/users`](#post-apiadminusers) | Create an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/cancel-login-link`](#post-apiadminusersuser_idcancel-login-link) | Stop an account's login link working | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/copy-from`](#post-apiadminusersuser_idcopy-from) | Copy another account's data into this one | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/delete`](#post-apiadminusersuser_iddelete) | Delete an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/disabled`](#post-apiadminusersuser_iddisabled) | Disable or enable a user | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/expiry`](#post-apiadminusersuser_idexpiry) | Set when an account expires | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/export`](#post-apiadminusersuser_idexport) | Export an account's data to move it | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/import`](#post-apiadminusersuser_idimport) | Import an account's data from another instance | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/reissue-login`](#post-apiadminusersuser_idreissue-login) | A new login link for an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/rename`](#post-apiadminusersuser_idrename) | Rename someone | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/reset-two-factor`](#post-apiadminusersuser_idreset-two-factor) | Turn off an account's two-factor | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/revoke-access`](#post-apiadminusersuser_idrevoke-access) | Revoke a user's access | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/role`](#post-apiadminusersuser_idrole) | Change an account's role | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/sessions`](#get-apiadminusersuser_idsessions) | An account's signed-in devices | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/sessions/{session_id}/revoke`](#post-apiadminusersuser_idsessionssession_idrevoke) | Sign out one of an account's devices | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/theme`](#post-apiadminusersuser_idtheme) | Give an account a theme | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/view-links`](#get-apiadminusersuser_idview-links) | An account's view links | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/view-links`](#post-apiadminusersuser_idview-links) | Make a view link to an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/view-links/{link_id}/revoke`](#post-apiadminusersuser_idview-linkslink_idrevoke) | Stop an account's view link | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/cancel-login-link`](#post-apibulkadminuserscancel-login-link) | Stop an account's login link working, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/delete`](#post-apibulkadminusersdelete) | Delete an account, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/disabled`](#post-apibulkadminusersdisabled) | Disable or enable a user, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/reset-two-factor`](#post-apibulkadminusersreset-two-factor) | Turn off an account's two-factor, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/revoke-access`](#post-apibulkadminusersrevoke-access) | Revoke a user's access, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/role`](#post-apibulkadminusersrole) | Change an account's role, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/sessions/revoke`](#post-apibulkadminuserssessionsrevoke) | Sign out one of an account's devices, for many at once | browser session or API key, admins |

### GET /api/admin/games

List every game with its progress

Every game table, newest first, a page at a time: the same rows as GET /api/games, with the state version, turn, phase, the seat that has to act and when the game last changed.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_games`](mcp.md#admin_list_games) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `games` | array of [`AdminGame`](#admingame) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### DELETE /api/admin/games/{game_id}

Delete any game

Removes a game in any status, with its history and its chat, for everyone. POST /api/games/{game_id}/restore puts it back within 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_game`](mcp.md#admin_delete_game) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/games/{game_id}/edit

Change a player's cards, the bandit or the pirate

Sets a seat's hand and development cards, and the bandit's or the pirate's hex, in a game being played. Cards move to and from the bank and the deck, so there are never more of any card than the game has; a change they cannot cover is refused with 409 and nothing changes. The log tells the table what was changed and how many cards the seat now holds, not which. Recorded as one more version.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_edit_game`](mcp.md#admin_edit_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dev` | array of string or null | no |  | The development cards the seat holds, one entry per card: knight, road_building, year_of_plenty, monopoly or victory_point; with Cities & Knights its progress cards instead, all but the two worth a point. [] takes them all. Cards come from and go back to the deck, which must have them; new ones can be played at once. |
| `hand` | array of integer or null | no |  | The seat's whole hand, five counts in resources order (wood, brick, wool, grain, ore), and three more for paper, cloth and coin in a game that has them. The difference goes to or comes from the bank, which must be able to cover it. |
| `pirate` | integer or null | no | at least 0 | On sea maps, a sea hex (a board.hexes index) to put the pirate on. |
| `robber` | integer or null | no | at least 0 | A board.hexes index to put the bandit on. |
| `seat` | integer | yes | at least 0 | The seat to change: an index into the game's seats. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/admin/games/{game_id}/end

End any game

Stops a game being played, whoever hosts it. It is kept as finished with no winner.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_end_game`](mcp.md#admin_end_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/admin/games/{game_id}/end-turn

Force the turn to end

For a player who has gone away: settles whatever the game is waiting for with the simplest allowed moves (everyone owing a discard discards, the dice are rolled, the bandit is moved, an open offer is withdrawn; in setup the placements owed are made), then ends the turn. In a game with paired turns the paired player's phase may need the same again. Recorded in the log.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_end_turn`](mcp.md#admin_end_turn) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/admin/games/{game_id}/rollback

Rewind a game

Make an earlier version of a game its current state. The rewind is recorded as one more version, with a log entry naming who did it, so it can itself be rewound. A finished game rewound to before its end is being played again.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_rollback_game`](mcp.md#admin_rollback_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `version` | integer | yes | at least 0 | The version to go back to, from GET /api/games/{game_id}/history. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/admin/games/{game_id}/seats/{seat}

Hand a seat to a bot, or back

In a game being played, bot true has a bot play the seat from now on (the person is remembered and sees the table as a spectator), and bot false gives it back. A seat that was a bot's from the start cannot be given back. Recorded as one more version.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_seat_bot`](mcp.md#admin_seat_bot) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |
| `seat` | path | integer | yes | at least 0 | The seat: an index into the game's seats. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `bot` | boolean or null | yes |  | true hands the seat to a bot; false gives it back to the person it was taken from. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### GET /api/admin/mirrors

Mirrors between accounts

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_mirrors`](mcp.md#admin_list_mirrors) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | query | integer | no | at least 0 | Only the mirrors this account is on, either side. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirrors` | array of [`Mirror`](#mirror) | yes |  |  |

### POST /api/admin/mirrors

Mirror one account's data into another

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_mirror`](mcp.md#admin_create_mirror) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror` | [`Mirror`](#mirror) or null | yes |  |  |

### POST /api/admin/mirrors/{mirror_id}/delete

End a mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_mirror`](mcp.md#admin_delete_mirror) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `mirror_id` | path | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Copies deleted (remove_copies). |

### POST /api/admin/mirrors/{mirror_id}/sync

Bring a mirror up to date now

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_sync_mirror`](mcp.md#admin_sync_mirror) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `mirror_id` | path | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror` | [`Mirror`](#mirror) or null | yes |  |  |

### GET /api/admin/theme-defaults

Default themes

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_get_theme_defaults`](mcp.md#admin_get_theme_defaults) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes` | array of [`Theme`](#theme) or null | yes |  | null while the built-in themes apply. |

### POST /api/admin/theme-defaults

Replace the default themes

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_theme_defaults`](mcp.md#admin_set_theme_defaults) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `themes` | array of [`Theme`](#theme) or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `ok` | boolean | yes |  |  |
| `themes` | array of [`Theme`](#theme) or null | yes |  |  |

### GET /api/admin/users

List users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_users`](mcp.md#admin_list_users) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | query | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |
| `users` | array of [`User`](#user) | yes |  |  |

### POST /api/admin/users

Create an account

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_user`](mcp.md#admin_create_user) |
| Errors | 400, 401, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `user_id` | integer | yes |  |  |

### POST /api/admin/users/{user_id}/cancel-login-link

Stop an account's login link working

Void an account's live login link without making a new one: a link that went somewhere it should not have.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_cancel_login_link`](mcp.md#admin_cancel_login_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Links removed: 0 or 1. |

### POST /api/admin/users/{user_id}/copy-from

Copy another account's data into this one

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_copy_user_data`](mcp.md#admin_copy_user_data) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | yes |  |  |
| `not_copied` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record this app never copies, and why: records shared between people. |
| `parts` | array of [`UserDataPart`](#userdatapart) | yes |  | What each part copied, in the order the app registered them. |

### POST /api/admin/users/{user_id}/delete

Delete an account

Remove an account for good, with its sessions, login link and API keys.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_user`](mcp.md#admin_delete_user) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | [`Revoked`](#revoked) | yes |  |  |

### POST /api/admin/users/{user_id}/disabled

Disable or enable a user

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_disabled`](mcp.md#admin_set_user_disabled) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `disabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/expiry

Set when an account expires

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_expiry`](mcp.md#admin_set_user_expiry) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/export

Export an account's data to move it

Everything the account made in the app (its themes and shortcuts, its files, and the app's own records), as one bundle for POST /api/admin/users/{user_id}/import on another instance of this app. Read from one snapshot and streamed as it is made. Sessions, API keys, login, invite and view links, webhooks, mirrors, the password, the PIN and two-factor never leave. Nothing changes here: moving is export, import, then deleting this account. The bundle holds the account's data in the clear, so whoever relays it keeps it no longer than the import takes. 409 for the owner, an owner seat or a service account; the owner rule applies.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: a transfer bundle is a binary stream |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: The bundle: a gzip'd tar of manifest.json, files/<file id> and parts/<part>.jsonl

Raw bytes, as `application/x-transfer+gzip`.

### POST /api/admin/users/{user_id}/import

Import an account's data from another instance

The body is a bundle from POST /api/admin/users/{user_id}/export on another instance of this app, sent as it came; it is exempt from server.body_limit_bytes and capped at transfer.max_bytes, as sent and as unpacked (413 too_large). Every record arrives as a new one of user_id's, with a new id, in one step: all of it or none. Themes and shortcuts arrive only in an account with none of its own. 400 bad_bundle for a bundle that is not well formed; 409 format_unsupported, app_mismatch or unknown_part for one this app cannot read; 413 instance_quota when the files would pass the instance's storage. 409 for the owner, an owner seat or a service account; the owner rule applies. dry_run=true reads it all and writes nothing.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: a transfer bundle is a binary stream |
| Errors | 400, 401, 403, 404, 409, 413, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `on_name_clash` | query | string | no |  | A record whose name the account already has: suffix (the default) imports it with " (from <exported account's name>)" added; merge puts its items into the account's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `dry_run` | query | string | no |  | true reads the whole bundle and says what would be imported, and writes nothing; false (the default) imports it. |
| `X-CSRF-Token` | header | string | no |  | From GET /api/me. Browser sessions only. |

**Request body**

Raw bytes, as `application/x-transfer+gzip`.

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | yes |  |  |
| `not_transferred` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record that did not move, and why: shared between people, or not transferable yet. |
| `parts` | array of [`TransferPart`](#transferpart) | yes |  | What each part imported, in the order the app registered them. |

### POST /api/admin/users/{user_id}/reissue-login

A new login link for an account

For someone who lost their device or their link: a fresh login link for their account.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reissue_login`](mcp.md#admin_reissue_login) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/rename

Rename someone

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_rename_user`](mcp.md#admin_rename_user) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/reset-two-factor

Turn off an account's two-factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reset_two_factor`](mcp.md#admin_reset_two_factor) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/revoke-access

Revoke a user's access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_access`](mcp.md#admin_revoke_access) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `revoked` | [`Revoked`](#revoked) | yes |  |  |

### POST /api/admin/users/{user_id}/role

Change an account's role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_role`](mcp.md#admin_set_user_role) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `role` | string | yes |  |  |

### GET /api/admin/users/{user_id}/sessions

An account's signed-in devices

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_user_sessions`](mcp.md#admin_list_user_sessions) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `sessions` | array of [`Session`](#session) | yes |  |  |
| `total` | integer | yes |  |  |

### POST /api/admin/users/{user_id}/sessions/{session_id}/revoke

Sign out one of an account's devices

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_user_session`](mcp.md#admin_revoke_user_session) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/theme

Give an account a theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_theme`](mcp.md#admin_set_user_theme) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme` | [`Theme`](#theme) | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  | The theme the account now uses. |

### GET /api/admin/users/{user_id}/view-links

An account's view links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_view_links`](mcp.md#admin_list_view_links) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `links` | array of [`ViewLink`](#viewlink) | yes |  | Newest first, revoked and expired ones included for 30 days. |

### POST /api/admin/users/{user_id}/view-links

Make a view link to an account

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_view_link`](mcp.md#admin_create_view_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link` | [`ViewLink`](#viewlink) | yes |  |  |
| `view_path` | string | yes |  | Path of the view link. Anyone holding it sees the account read-only: treat it like a password. Shown only now. |

### POST /api/admin/users/{user_id}/view-links/{link_id}/revoke

Stop an account's view link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_view_link`](mcp.md#admin_revoke_view_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `link_id` | path | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ended` | integer | yes |  | Views it had open, now ended. |
| `link` | [`ViewLink`](#viewlink) | yes |  |  |

### POST /api/bulk/admin/users/cancel-login-link

Stop an account's login link working, for many at once

Runs POST /api/admin/users/{user_id}/cancel-login-link once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_cancel_login_link_bulk`](mcp.md#admin_cancel_login_link_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/delete

Delete an account, for many at once

Runs POST /api/admin/users/{user_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_user_bulk`](mcp.md#admin_delete_user_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/disabled

Disable or enable a user, for many at once

Runs POST /api/admin/users/{user_id}/disabled once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_disabled_bulk`](mcp.md#admin_set_user_disabled_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/reset-two-factor

Turn off an account's two-factor, for many at once

Runs POST /api/admin/users/{user_id}/reset-two-factor once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reset_two_factor_bulk`](mcp.md#admin_reset_two_factor_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/revoke-access

Revoke a user's access, for many at once

Runs POST /api/admin/users/{user_id}/revoke-access once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_access_bulk`](mcp.md#admin_revoke_access_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/role

Change an account's role, for many at once

Runs POST /api/admin/users/{user_id}/role once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_role_bulk`](mcp.md#admin_set_user_role_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/sessions/revoke

Sign out one of an account's devices, for many at once

Runs POST /api/admin/users/{user_id}/sessions/{session_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_user_session_bulk`](mcp.md#admin_revoke_user_session_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

## Invite links

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/invite-links`](#get-apiadmininvite-links) | List invite links | browser session or API key, admins |
| POST | [`/api/admin/invite-links`](#post-apiadmininvite-links) | Create an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/delete`](#post-apiadmininvite-linkslink_iddelete) | Delete an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/limits`](#post-apiadmininvite-linkslink_idlimits) | Change an invite link's places and expiry | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/rename`](#post-apiadmininvite-linkslink_idrename) | Rename an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/restore`](#post-apiadmininvite-linkslink_idrestore) | Undo deleting an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/revoke`](#post-apiadmininvite-linkslink_idrevoke) | Switch off an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/switch-on`](#post-apiadmininvite-linkslink_idswitch-on) | Switch an invite link back on | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/delete`](#post-apibulkadmininvite-linksdelete) | Delete an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/restore`](#post-apibulkadmininvite-linksrestore) | Undo deleting an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/revoke`](#post-apibulkadmininvite-linksrevoke) | Switch off an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/switch-on`](#post-apibulkadmininvite-linksswitch-on) | Switch an invite link back on, for many at once | browser session or API key, admins |
| POST | [`/api/join/claim`](#post-apijoinclaim) | Sign in as an existing account | anyone |
| POST | [`/api/join/create`](#post-apijoincreate) | Join as a new account | anyone |
| POST | [`/api/join/info`](#post-apijoininfo) | What an invite link is | anyone |
| POST | [`/api/join/match`](#post-apijoinmatch) | Accounts matching a name | anyone |

### GET /api/admin/invite-links

List invite links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_invite_links`](mcp.md#admin_list_invite_links) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | query | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `invite_links` | array of [`InviteLink`](#invitelink) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/invite-links

Create an invite link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_invite_link`](mcp.md#admin_create_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_by` | integer | yes |  |  |
| `created_by_name` | string | no |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `join_path` | string | yes |  | The link to hand out, shown in this response only. A credential: treat it like a password. |
| `label` | string | yes |  |  |
| `live` | boolean | yes |  |  |
| `max_uses` | integer | yes |  |  |
| `remaining` | integer | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `role` | string | yes | one of `user`, `viewer` | The role each person who joins gets. |
| `used` | integer | yes |  |  |

### POST /api/admin/invite-links/{link_id}/delete

Delete an invite link

Take an invite link off the list and stop it working. The accounts it made stay.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_invite_link`](mcp.md#admin_delete_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/limits

Change an invite link's places and expiry

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_invite_link_limits`](mcp.md#admin_set_invite_link_limits) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/admin/invite-links/{link_id}/rename

Rename an invite link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_rename_invite_link`](mcp.md#admin_rename_invite_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/restore

Undo deleting an invite link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_restore_invite_link`](mcp.md#admin_restore_invite_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/admin/invite-links/{link_id}/revoke

Switch off an invite link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_invite_link`](mcp.md#admin_revoke_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/switch-on

Switch an invite link back on

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_switch_on_invite_link`](mcp.md#admin_switch_on_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/bulk/admin/invite-links/delete

Delete an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_invite_link_bulk`](mcp.md#admin_delete_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/restore

Undo deleting an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/restore once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_restore_invite_link_bulk`](mcp.md#admin_restore_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/revoke

Switch off an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_invite_link_bulk`](mcp.md#admin_revoke_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/switch-on

Switch an invite link back on, for many at once

Runs POST /api/admin/invite-links/{link_id}/switch-on once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_switch_on_invite_link_bulk`](mcp.md#admin_switch_on_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/join/claim

Sign in as an existing account

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

[`Joined`](#joined).

### POST /api/join/create

Join as a new account

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 201**: Success

[`Joined`](#joined).

### POST /api/join/info

What an invite link is

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `remaining` | integer | yes |  |  |

### POST /api/join/match

Accounts matching a name

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_create` | boolean | yes |  |  |
| `matches` | array of object | yes |  |  |
| `matches[].display_name` | string | yes |  |  |
| `matches[].has_pin` | boolean | yes |  |  |
| `matches[].id` | integer | yes |  |  |

## Owner

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/owner/jobs`](#get-apiownerjobs) | Background jobs | browser session only, the owner |
| POST | [`/api/owner/jobs/{name}/run`](#post-apiownerjobsnamerun) | Run a job now | browser session only, the owner |
| GET | [`/api/owner/logs/days`](#get-apiownerlogsdays) | The days on record | browser session only, instance admins and the owner |
| GET | [`/api/owner/logs/days/{date}`](#get-apiownerlogsdaysdate) | One day's entries | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/days/{date}/delete`](#post-apiownerlogsdaysdatedelete) | Delete one day | browser session only, the owner |
| GET | [`/api/owner/logs/days/{date}/download`](#get-apiownerlogsdaysdatedownload) | One day's entries as a file | browser session only, instance admins and the owner |
| GET | [`/api/owner/logs/ip-names`](#get-apiownerlogsip-names) | What the owner calls addresses | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/ip-names`](#post-apiownerlogsip-names) | Name an address or a range, or rename one | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/ip-names/delete`](#post-apiownerlogsip-namesdelete) | Take a name off an address or a range | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/prune`](#post-apiownerlogsprune) | Apply the retention rules now | browser session only, the owner |
| GET | [`/api/owner/logs/stream`](#get-apiownerlogsstream) | New log entries as they happen | browser session only, instance admins and the owner |
| GET | [`/api/owner/portal`](#get-apiownerportal) | ProjectPortal's accounts | browser session only, the owner |
| POST | [`/api/owner/portal/connect`](#post-apiownerportalconnect) | Connect ProjectPortal | browser session only, the owner |
| POST | [`/api/owner/portal/disconnect`](#post-apiownerportaldisconnect) | Disconnect ProjectPortal | browser session only, the owner |
| POST | [`/api/owner/portal/owner-sign-in`](#post-apiownerportalowner-sign-in) | Let ProjectPortal sign you in | browser session only, the owner |
| GET | [`/api/owner/settings`](#get-apiownersettings) | config.yaml, as a form | browser session only, the owner |
| POST | [`/api/owner/settings`](#post-apiownersettings) | Save settings | browser session only, the owner |
| POST | [`/api/owner/users/{user_id}/password-access`](#post-apiownerusersuser_idpassword-access) | Allow or block an account's password | browser session only, instance admins and the owner |
| POST | [`/api/portal/owner-login-link`](#post-apiportalowner-login-link) | A login link for the owner, for ProjectPortal | API key only, admins |

### GET /api/owner/jobs

Background jobs

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `jobs` | array of [`Job`](#job) | yes |  |  |

### POST /api/owner/jobs/{name}/run

Run a job now

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The job's name, from GET /api/owner/jobs. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/logs/days

The days on record

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `q` | query | string | no |  | The Logs screen's search. |

**Reply 200**: Success

[`LogDays`](#logdays).

### GET /api/owner/logs/days/{date}

One day's entries

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |
| `q` | query | string | no |  | The Logs screen's search. |
| `before` | query | integer or null | no | at least 0 |  |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |

**Reply 200**: Success

[`LogDay`](#logday).

### POST /api/owner/logs/days/{date}/delete

Delete one day

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deleted` | boolean | yes |  |  |

### GET /api/owner/logs/days/{date}/download

One day's entries as a file

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |

**Reply 200**: Success

Text, as `application/x-ndjson`.

### GET /api/owner/logs/ip-names

What the owner calls addresses

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 403, 404, 429, 503 |

**Reply 200**: Success

[`IPNames`](#ipnames).

### POST /api/owner/logs/ip-names

Name an address or a range, or rename one

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |
| `target` | string | yes | e.g. `10.0.0.0/24` | An address, or a range such as 10.0.0.0/24. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `target` | string | yes |  |  |

### POST /api/owner/logs/ip-names/delete

Take a name off an address or a range

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `target` | string | yes | e.g. `10.0.0.0/24` | An address, or a range such as 10.0.0.0/24. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deleted` | boolean | yes |  |  |

### POST /api/owner/logs/prune

Apply the retention rules now

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`PruneResult`](#pruneresult).

### GET /api/owner/logs/stream

New log entries as they happen

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `q` | query | string | no |  | The Logs screen's search. |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/owner/portal

ProjectPortal's accounts

The service accounts ProjectPortal works through, each with its live keys and when they expire.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accounts` | array of [`PortalAccount`](#portalaccount) | yes |  | Every service account, oldest first. |

### POST /api/owner/portal/connect

Connect ProjectPortal

Makes the service account named name (ProjectPortal when left out) if there is none, and one admin key for it, lasting days (1-365), that may make keys for other accounts and never makes sign-in links for other admins. owner_sign_in true also lets it sign you, the owner, in. Answers with the key and its credential, shown only now: paste it into ProjectPortal as this app's admin key.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer | yes | 1 to 365 | How long the key lasts, in days. |
| `name` | string | no | 1 to 80 characters; default `ProjectPortal` | The service account's name. Left out: ProjectPortal. |
| `owner_sign_in` | boolean or null | no |  | true lets the account sign you, the owner, in (owner_sign_in); false stops it. Left out: unchanged. |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/owner/portal/disconnect

Disconnect ProjectPortal

Revokes every key of the service account user_id, and with them every key and link those keys made. The account stays, with no way in, until Connect gives it a key again.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `user_id` | integer | yes |  | The service account. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `revoked` | integer | yes |  | Its keys revoked. The keys and links they made went with them. |

### POST /api/owner/portal/owner-sign-in

Let ProjectPortal sign you in

on true lets the service account user_id make one-time, 15-minute login links for you, the owner, so Join and Open in ProjectPortal sign you in as yourself. on false stops it. Links it already made still work until used or expired; Disconnect voids them.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  | true lets it make one-time login links for you; false stops it. |
| `user_id` | integer | yes | at least 1 | The service account. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/settings

config.yaml, as a form

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

[`SettingsSnapshot`](#settingssnapshot).

### POST /api/owner/settings

Save settings

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `changes` | object | yes |  | Setting paths and their new values. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `version` | string | yes |  |  |

**Reply 200**: Success

[`SettingsResult`](#settingsresult).

### POST /api/owner/users/{user_id}/password-access

Allow or block an account's password

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `allowed` | boolean | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `password_blocked` | boolean | yes |  |  |

### POST /api/portal/owner-login-link

A login link for the owner, for ProjectPortal

Only a service account's key, and only once the owner switched on "Sign me in from ProjectPortal" for that account (403 otherwise). Answers a login link for the owner that works once, for 15 minutes, and user_id, the owner's id here. Two-factor sign-in still asks for a code.

|  |  |
|---|---|
| Who may call | API key only, admins |
| MCP tool | None, HTTP only: ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `user_id` | integer | yes |  | The owner's account id here. |

## Webhooks

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/owner/webhooks`](#get-apiownerwebhooks) | Webhooks | browser session only, the owner |
| POST | [`/api/owner/webhooks`](#post-apiownerwebhooks) | Create a webhook | browser session only, the owner |
| GET | [`/api/owner/webhooks/events`](#get-apiownerwebhooksevents) | Events a webhook can ask for | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/delete`](#post-apiownerwebhookswebhook_iddelete) | Delete a webhook | browser session only, the owner |
| GET | [`/api/owner/webhooks/{webhook_id}/deliveries`](#get-apiownerwebhookswebhook_iddeliveries) | Recent deliveries | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/deliveries/{delivery_id}/resend`](#post-apiownerwebhookswebhook_iddeliveriesdelivery_idresend) | Send a failed delivery again | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/enabled`](#post-apiownerwebhookswebhook_idenabled) | Switch a webhook on or off | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/rename`](#post-apiownerwebhookswebhook_idrename) | Rename a webhook | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/restore`](#post-apiownerwebhookswebhook_idrestore) | Undo deleting a webhook | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/rotate-secret`](#post-apiownerwebhookswebhook_idrotate-secret) | Replace a webhook's signing secret | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/target`](#post-apiownerwebhookswebhook_idtarget) | Change a webhook's address and events | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/test`](#post-apiownerwebhookswebhook_idtest) | Send a test event | browser session only, the owner |

### GET /api/owner/webhooks

Webhooks

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep webhooks whose name or address contains this, in any case. |
| `sort` | query | string | no | one of `name`, `url`, `enabled` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |
| `webhooks` | array of [`Webhook`](#webhook) | yes |  |  |

### POST /api/owner/webhooks

Create a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of string | yes |  |  |
| `name` | string | yes | 1 to 80 characters |  |
| `url` | string | yes | 1 to 2000 characters |  |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `secret` | string | yes |  | Shown in this response only. |
| `url` | string | yes |  |  |

### GET /api/owner/webhooks/events

Events a webhook can ask for

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `events` | array of string | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/delete

Delete a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/webhooks/{webhook_id}/deliveries

Recent deliveries

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deliveries` | array of [`WebhookDelivery`](#webhookdelivery) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/deliveries/{delivery_id}/resend

Send a failed delivery again

A new delivery with the same body. The failed one stays listed.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |
| `delivery_id` | path | string | yes |  | The delivery's id, from GET /api/owner/webhooks/{webhook_id}/deliveries. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/enabled

Switch a webhook on or off

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/rename

Rename a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/restore

Undo deleting a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`Webhook`](#webhook).

### POST /api/owner/webhooks/{webhook_id}/rotate-secret

Replace a webhook's signing secret

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `secret` | string | yes |  | Shown only here. The old one has stopped working. |

### POST /api/owner/webhooks/{webhook_id}/target

Change a webhook's address and events

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of string | yes |  |  |
| `expect` | object or null | no |  | What you think it has now. Answers 409 if it has something else. |
| `expect.events` | array of string | yes |  |  |
| `expect.url` | string | yes |  |  |
| `url` | string | yes | 1 to 2000 characters | Checked like a new webhook's. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/test

Send a test event

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## Monitoring

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/api.json`](#get-apiapijson) | This document | browser session or API key, anyone signed in |
| GET | [`/api/api.md`](#get-apiapimd) | The API reference as Markdown tables for people | browser session or API key, anyone signed in |
| GET | [`/api/health`](#get-apihealth) | Is the process up | anyone |
| GET | [`/api/mcp.json`](#get-apimcpjson) | The MCP tools: every tool /mcp has, its arguments, and the route it stands for | browser session or API key, anyone signed in |
| GET | [`/api/mcp.md`](#get-apimcpmd) | The MCP tools as Markdown tables for people | browser session or API key, anyone signed in |
| GET | [`/api/ready`](#get-apiready) | Can the server do real work | anyone |
| GET | [`/mcp`](#get-mcp) | Refused: this server has no stream | anyone |
| POST | [`/mcp`](#post-mcp) | Model Context Protocol, at the key's role | API key only, anyone signed in |
| DELETE | [`/mcp`](#delete-mcp) | Refused: this server keeps no sessions | anyone |
| GET | [`/metrics`](#get-metrics) | Prometheus metrics | API key only, admins |

### GET /api/api.json

This document

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The API reference itself; GET /api/mcp.json is the MCP one. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

An empty object.

### GET /api/api.md

The API reference as Markdown tables for people

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The API reference itself, for people; GET /api/api.json is the same as JSON. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/markdown`.

### GET /api/health

Is the process up

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/mcp.json

The MCP tools: every tool /mcp has, its arguments, and the route it stands for

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The MCP reference itself; tools/list gives the same list. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

An empty object.

### GET /api/mcp.md

The MCP tools as Markdown tables for people

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The MCP reference itself, for people; tools/list gives the same list. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/markdown`.

### GET /api/ready

Can the server do real work

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /mcp

Refused: this server has no stream

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 404, 429, 503 |

**Reply 405**: Success

### POST /mcp

Model Context Protocol, at the key's role

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: The MCP endpoint itself. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

An empty object.

**Reply 200**: Success

An empty object.

### DELETE /mcp

Refused: this server keeps no sessions

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 404, 429, 503 |

**Reply 405**: Success

### GET /metrics

Prometheus metrics

|  |  |
|---|---|
| Who may call | API key only, admins |
| MCP tool | None, HTTP only: Scraped by Prometheus over HTTP. |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/plain`.

## Chat

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/chat/conversations`](#get-apichatconversations) | Your conversations | browser session or API key, anyone signed in |
| GET | [`/api/chat/stream`](#get-apichatstream) | Chat changes as they happen | browser session only, anyone signed in |
| GET | [`/api/chat/{channel}/messages`](#get-apichatchannelmessages) | Read a chat | browser session or API key, anyone signed in |
| POST | [`/api/chat/{channel}/messages`](#post-apichatchannelmessages) | Send a message | browser session or API key, anyone signed in |
| POST | [`/api/chat/{channel}/messages/{seq}/delete`](#post-apichatchannelmessagesseqdelete) | Delete a message | browser session or API key, anyone signed in |
| POST | [`/api/chat/{channel}/messages/{seq}/edit`](#post-apichatchannelmessagesseqedit) | Edit a message | browser session or API key, anyone signed in |
| POST | [`/api/chat/{channel}/read`](#post-apichatchannelread) | Mark a chat read | browser session or API key, anyone signed in |
| GET | [`/api/people`](#get-apipeople) | List people | browser session or API key, anyone signed in |
| GET | [`/api/people/{user_id}/avatar.png`](#get-apipeopleuser_idavatarpng) | Someone's avatar picture | browser session or API key, anyone signed in |

### GET /api/chat/conversations

Your conversations

Everyone you have a dm with, the most recent first, with unread counts; and how much of the global room you have not read.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_conversations`](mcp.md#list_conversations) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `conversations` | array of [`Conversation`](#conversation) | yes |  | Your dms, the most recent first. |
| `global_unread` | integer | yes |  | Unread messages in the global room, up to 100. |

### GET /api/chat/stream

Chat changes as they happen

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 401, 403, 429, 503 |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/chat/{channel}/messages

Read a chat

A page of one channel's messages, oldest first: the newest by default, older ones with before, newer ones with after. A deleted message stays in place with deleted_at set and no body.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_messages`](mcp.md#list_messages) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `channel` | path | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `before` | query | integer | no | at least 0 | Messages older than this seq: scrolling back. Default: the newest. |
| `after` | query | integer | no | at least 0 | Messages newer than this seq: catching up. Takes precedence over before. |
| `limit` | query | integer | no | 1 to 200; default `50` |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `may_moderate` | boolean | yes |  | Whether you may delete other people's messages here. |
| `may_post` | boolean | yes |  | Whether you may post here. |
| `messages` | array of [`Message`](#message) | yes |  | Oldest first. |
| `more` | boolean | yes |  | Whether there are older messages than these (or, with after, newer ones). |
| `read_seq` | integer | yes |  | The newest message you have marked read here. |

### POST /api/chat/{channel}/messages

Send a message

Posts to the global room, a table you are seated at, or a dm (dm:<a>-<b>, where you are a or b, lower id first). At most 8 messages in 10 seconds.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`send_message`](mcp.md#send_message) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `channel` | path | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `body` | string | yes | 1 to 2000 characters | Plain text, 1-2000 characters. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `message` | [`Message`](#message) | yes |  |  |

### POST /api/chat/{channel}/messages/{seq}/delete

Delete a message

Removes the text of a message you wrote; it stays in place marked deleted. An admin may delete anyone's message in the global room and table chats, never in a dm.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`delete_message`](mcp.md#delete_message) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `channel` | path | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `seq` | path | integer | yes | at least 1 | The message's seq. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `message` | [`Message`](#message) | yes |  |  |

### POST /api/chat/{channel}/messages/{seq}/edit

Edit a message

Changes the text of a message you wrote. A deleted message cannot be edited.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`edit_message`](mcp.md#edit_message) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `channel` | path | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `seq` | path | integer | yes | at least 1 | The message's seq. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `body` | string | yes | 1 to 2000 characters | The new text. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `message` | [`Message`](#message) | yes |  |  |

### POST /api/chat/{channel}/read

Mark a chat read

Moves how far you have read a channel on to seq. It never moves back.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`mark_chat_read`](mcp.md#mark_chat_read) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `channel` | path | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `seq` | integer | yes | at least 0 | The newest message you have seen. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/people

List people

Everyone with an active account, a page at a time: id, display name and avatar. Who you can message, and how to draw a seat or a message.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_people`](mcp.md#list_people) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `people` | array of [`Person`](#person) | yes |  |  |
| `total` | integer | yes |  |  |

### GET /api/people/{user_id}/avatar.png

Someone's avatar picture

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: An image: fetch it over HTTP with the same key. |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The person's id, from GET /api/people. |

**Reply 200**: A 128-pixel square PNG

Text, as `image/png`.

## Games

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/games`](#get-apigames) | List games | browser session or API key, anyone signed in |
| POST | [`/api/games`](#post-apigames) | Create a game | browser session or API key, anyone signed in |
| GET | [`/api/games/setup`](#get-apigamessetup) | See what a game can be made of | browser session or API key, anyone signed in |
| GET | [`/api/games/stream`](#get-apigamesstream) | Game changes as they happen | browser session only, anyone signed in |
| GET | [`/api/games/{game_id}`](#get-apigamesgame_id) | Get a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/act`](#post-apigamesgame_idact) | Make a move | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/advice`](#get-apigamesgame_idadvice) | Ask what to do and why | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/bots/add`](#post-apigamesgame_idbotsadd) | Add a bot | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/bots/remove`](#post-apigamesgame_idbotsremove) | Remove a bot | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/brief`](#get-apigamesgame_idbrief) | Hear how a game stands | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/delete`](#post-apigamesgame_iddelete) | Delete a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/end`](#post-apigamesgame_idend) | End a game | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/history`](#get-apigamesgame_idhistory) | List a game's moves | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/history/{version}`](#get-apigamesgame_idhistoryversion) | See a game as it was | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/join`](#post-apigamesgame_idjoin) | Join a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/leave`](#post-apigamesgame_idleave) | Leave a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/moves`](#post-apigamesgame_idmoves) | Make moves by name | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/redo`](#post-apigamesgame_idredo) | Put back a move taken back | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/rename`](#post-apigamesgame_idrename) | Rename a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/restore`](#post-apigamesgame_idrestore) | Undo deleting a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/resume`](#post-apigamesgame_idresume) | Let the bots go on | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/seat`](#post-apigamesgame_idseat) | Your options at a table | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/start`](#post-apigamesgame_idstart) | Start a game | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/state`](#get-apigamesgame_idstate) | See a game being played | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/takeback/answer`](#post-apigamesgame_idtakebackanswer) | Allow or refuse a take-back | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/takebacks`](#post-apigamesgame_idtakebacks) | Choose who may take back moves | browser session or API key, anyone signed in |
| GET | [`/api/games/{game_id}/theory`](#get-apigamesgame_idtheory) | Read strategy for a game | browser session or API key, anyone signed in |
| POST | [`/api/games/{game_id}/undo`](#post-apigamesgame_idundo) | Take back the latest move | browser session or API key, anyone signed in |

### GET /api/games

List games

Every game table, newest first, a page at a time.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_games`](mcp.md#list_games) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `games` | array of [`Game`](#game) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/games

Create a game

Opens a lobby with you in the first seat.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`create_game`](mcp.md#create_game) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `board` | string | no | one of `standard`, `large`, `huge` | Island size: standard (19 hexes), large (30) or huge (37). Default standard, or large for 5-6 seats. A sea map sizes itself and ignores this. |
| `building` | boolean | no |  | 5-6 player games: the special building phase of the older rules in place of paired turns. After each turn every other player in turn order may build and buy development cards, but not trade or play cards. Not with cities, a sea map or a scenario. |
| `cities` | boolean | no |  | Play with Cities & Knights, on a base board, any sea map, or any one scenario: cities also make paper, cloth and coin, which pay for improvements on three tracks; knights hold off barbarians; progress cards take the place of development cards. On a sea map knights also travel along ships and can chase the pirate, which stays off the board until the barbarians first land (in open, until it is first moved after that). In castaways a card found is a progress card of the track the finder chooses (choose with track). In corsairs each level of your active knights arms one ship of your line, the fleet arrives and a 7 robs only once the barbarians have landed, and taxation only draws cards. With a scenario the bandit lands with the barbarians' first attack: on the swamp in rivers, and in fishing and trains not before the next 7. With fishing 7 fish buy any one progress card left in a deck (spend_fish with card; legal.fish_cards). With rivers a seat about to lose a city may pay 5 gold instead (choose with answer pay), and a Diplomacy card takes up no bridge and costs 1 gold for a road at the river. With trains the votes are brick and wood (view trains.cards). With commerce there is no bandit: a ready knight may drive a barbarian off a side beside it (chase_raider), and taxation moves one. With barbarians the knights are those of Cities & Knights but stand on edges: recruited on the castle's sides, they march as that scenario has it, 5 sides only if ready (which puts them to sleep, with no grain) or onto a weaker rival within 3 (legal.siege.marches foes); the strength of the active ones must exceed a hex's barbarians to free it; there is no fleet and no scenario deck, a barbarian also lands on a ship face and after every improvement, a metropolis is never conquered, and 3 prisoners are a point. In the Explorers & Pirates scenarios it is played to 5 points more; the first settlement is a city, cities are built inland and harbor settlements on the coast, a forest of the home island is a fields hex, no bandit ever lands, medicine may make a harbor settlement instead of a city (play_card with answer harbor), taxation puts your pirate ship to sea, and commodities are sold for gold like resources. With duel the neutrals have knights too: see duel. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `discard_limit` | integer | no | 7 to 12; default `7` | Most cards a player may hold when a 7 is rolled without discarding half, 7-12. Default 7. |
| `duel` | boolean | no |  | Catan for Two: max_players must be 2, on the standard island, alone or with the scenario fishing, rivers, trains, barbarians or commerce. Two neutral colors start with a settlement each; building a road or settlement (not in setup) asks you to build one for a neutral too, and a neutral can hold the longest road, which then pays nobody. Every turn has two rolls with different totals. Players start with 5 trade tokens (view duel and legal.duel), earn more for settlements by the desert (2) or on the coast (1) and for a played knight handed in (2), and spend 1, or 2 when ahead, once a turn on forced_trade or send_robber. In fishing fish take the place of tokens, and the player behind pays a fish less. In trains a vote places two wagons. In barbarians there is a neutral knight, and in both it and commerce the tokens move a barbarian. With cities, on the standard island only, the neutrals have knights: each knight you recruit or promote asks you to do the same for a neutral (choose neutral_post, neutral_promotion), a neutral knight can be driven off, forced_trade takes resources only, or for twice the tokens any cards (take all), and cash_knight takes a knight of yours off the board for its level in tokens. Not with sea or fixed. |
| `events` | boolean | no |  | Event deck: a card is drawn in place of rolling the dice; it names the number that produces and may carry an event first. Base boards and Explorers & Pirates scenarios, which use only the numbers: not with sea or cities. |
| `fixed` | boolean | no |  | The beginner board: hexes, numbers and harbors in set places and every player's two settlements and roads already placed, so the game starts on the first roll. The 3-4 player board, or the 5-6 one for 5-6 seats; it sets the board size. With 5 seats one color is left out and its settlements stay on the board as neutral ones. Base game only: not with sea or cities. |
| `friendly_robber` | boolean | no |  | When true the bandit cannot be put next to, or rob, a player with 2 points or fewer. |
| `max_players` | integer | no | 2 to 6; default `4` | Seats at the table, 2-6. Default 4. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `paired` | boolean or null | no |  | 5-6 player games: give the player three seats on an action phase after each turn. Default true; ignored when building is true. |
| `ports` | boolean | no |  | Harbor masters: 2 points for whoever has the most points on harbor corners, 3 or more. Adds 1 to the default win_points. |
| `same_dice` | boolean | no |  | When true, a roll or a card drawn again after an undo comes out as it did the first time; by default it is new. |
| `scenarios` | array of string | no |  | The scenarios played, each with its own board and rules; leave out for none. Usually one; two of the first five, or all five, can be played together (last below; GET /api/games/setup lists what goes together). fishing: a lake and six fishing grounds pay hidden fish tokens, spent on taking the bandit off the island (2), a card from a player (3), a resource (4), a free road (5) or a development card (7); one token is the old boot, whose holder needs a point more and may pass it to a player with as many points. rivers: two rivers cross the island; roads and settlements on a river hex pay 1 gold, bridges over it 3; 2 gold buys a resource; the player with the most gold gets 1 point and those with the least lose 2. trains: a watering hole fills the middle of the island; a turn in which you build a settlement or city earns a wagon, and at its end every player may bid wool and grain on where it goes (a seat with more than half the votes picks, else the place with most votes, else the top bidder picks, else the player on turn); wagons form trains running out from the hole; a road under a wagon counts double for the longest route and a building where two wagons meet is worth 1 more point; played to 12. barbarians: a fixed island with a castle; every settlement or city built after setup lands up to three barbarians on the coastal hexes rolled (never a 7, never the same number twice); a hex with 3 is conquered: it stops producing, nothing is built on its corners or sides, and a building touching only conquered hexes is worth nothing and loses its harbor; the second setup building is a city; no robber, a 7 lets the roller rob anybody; the development cards are the scenario's own (capture, muster, rider, bribe), played the moment they are bought; knights stand on sides and march at the end of the turn, 3 sides or 5 for a grain, and a coastal hex with more knights round it than barbarians is freed at the end of the turn, its barbarians becoming prisoners worth a point a pair; gold buys resources; played to 12. commerce: three commodity hexes in the island's corners (quarry, glassworks, palace), each with a plaza in its middle reached by four paths roads may use, and three closed sides on the coast; every player has a wagon, parked on their starting city (the second setup building is a city), which may move at the end of the turn corner to corner on movement points (4 to 7 by level): 2 a side with no road, 1 on your own road, 1 and a gold to the owner on another player's road, 2 more past a barbarian; a grain adds 2 once a turn; entering a plaza ends the move, delivers the commodity carried if the hex takes it (a point, and gold by level) and picks up the hex's next one; upgrading the wagon (in the action phase) raises its movement, its gold a delivery and its chance of driving barbarians off, and the top level is worth a point; three barbarians stand on sides: a 7 or a knight card moves one, robbing the owner of a road it lands on; no robber, no longest route, a 2 or 12 is rolled again; development cards are 16 knights, 3 road building, 3 journey (the wagon moves once more this turn) and 3 victory points; players start with 5 gold, which buys resources; played to 13. land_ho (Explorers & Pirates, Land Ho!): a home island and sea, with face-down hexes to the east (north and south stacks); each player starts with a settlement and road, a harbor settlement, a ship carrying a settler, and 2 gold (with 2 players two neutral starts stand in the way); harbor settlements (2 grain and 2 ore, from a coastal settlement) are worth a point more and launch ships (a wood and a wool) and settlers (a settlement's cost); after building, ships sail along sea sides, 4 movement points a turn or 6 for a wool, one ship at a time, at most 2 on a side; a ship beside a face-down hex turns it over and stops: land takes a number disc and pays its resource, sea pays 2 gold; a ship carrying a settler founds a settlement on a face-up corner it touches; no robber or development cards, a 7 only makes players discard; 3:1 for a card or gold at best, 2 gold buys a resource twice a turn, and a roll that pays you nothing pays a gold; played to 8. pirate_lairs (Explorers & Pirates, Pirate Lairs): the land_ho board and rules on a different map, with these changes: the setup is three rounds, a harbor settlement on one of explorers.starts in turn order, a settlement anywhere on the home island in reverse order (paying its resources), then a road beside it and a ship carrying a settler beside the harbor settlement (with 2 players each also places a neutral harbor settlement and a neutral settlement); gold fields turned over hold pirate lairs (explorers.lairs), whose number stays hidden and whose corners and sides take no building until captured; crews (a wool and an ore, 9 each) are built on harbor settlements or ships beside one and take one carrying space (a settler takes both); three crews on a lair take it, and at the end of that turn everyone with a crew there takes 2 gold and moves a space on the pirate hunt track (explorers.track), the one with the best die plus crews (the hero) a space more and takes a crew home; the field then pays 2 gold to each building beside it on its number; the track pays 1, 1, 2, 2, 2, 3, 3 points by space and its leader (explorers.scourge) 1 more; a 7 asks the roller pirate_ship (hex, a sea hex away from the home island) and robs a rival with a ship on one of its sides (a card, or a gold from a player with none); ships pay 1 gold to the supply once a turn to sail along another player's pirate; played to 12. fish_for_catan (Explorers & Pirates, Fish for Catan): pirate_lairs with these changes: the home island's land hexes are shuffled (numbers stay), the face-down hexes hold no sea, the south one gold field fewer, and five fish shoals (board hex shoal, its die face, 2 of 1-3 in the north and 4-6 in the south) that pay 2 gold when found; the council hex (board hex council) east of the island has two docks (explorers.docks, its top and bottom corners); nothing is built on its sides away from land, ships included; once a turn, in the movement phase, cast_net rolls a die and puts a fish haul (explorers.hauls; 6 in all, explorers.haul_supply beside the board) on the shoal found with that face, unless one is there or the pirate is; a ship with both spaces empty takes a haul from a shoal it touches (it fills both) and delivers it from a side with an end at a dock, a space on the fish track (explorers.fish), whose leader (explorers.fisher) has 1 point more; a pirate ship put on a shoal sends its haul back; played to 15. spices_for_catan (Explorers & Pirates, Spices for Catan): fish_for_catan on a wider map with these changes: no gold fields, lairs or pirate hunt track; three shoals and a sea hex in each region; and three spice farms in each (terrain spice_farm, in explorers.farms once found, with their perk, sacks and crews), which pay 2 gold when found and hold a sack for each player; a ship touching a farm puts a crew on it (land_crew), once a player and for good, and takes a sack aboard in its place; only players with a crew there build on its corners and sides; each also has its perk: swift (a movement point more for every ship), pirate (the farm's face, 5 or 4, chases a pirate away as a 6 does) or fast_gold (sell_card: a card for a gold, once a turn in the action phase), one farm of each in each region, and two of a kind add up; a ship at a dock delivers its sacks (deliver_spice), a space each on the spice track (explorers.spice), whose leader (explorers.merchant) has 1 point more; played to 15. explorers_and_pirates (Explorers & Pirates, the scenario of that name): spices_for_catan on a map a hex wider again, with the gold fields, lairs and pirate hunt track of pirate_lairs as well: each region hides three gold fields, three shoals, three spice farms and a sea hex, land_crew puts a crew on a lair or a farm, and all three tracks count; played to 17. Each scenario has its own board and seats: land_ho 2-4, pirate_lairs, fish_for_catan, spices_for_catan and explorers_and_pirates 2-6, the others 3-6; not with fixed or building, with sea only fishing, rivers, trains and commerce, each on the maps sea names, and with cities any one of them. With 5-6 seated every one but land_ho uses a bigger map, with paired turns. fishing: 30 hexes, two lakes (board hex lake: the numbers it pays on, 2, 3, 11 and 12 or 4 and 10), eight grounds, 43 tokens and the boot. rivers: 30 hexes, three rivers, ten bridge sites. trains: 30 hexes, two watering holes with three starting sides each, 33 wagons; each part of a paired turn can earn one. barbarians: 30 hexes, two castles, 48 barbarians; the 5 and the 9 are each on two coastal hexes, and a roll lands a barbarian on both. commerce: 37 hexes, three quarries, three glassworks and one palace in the middle, all but two of them open (six paths and no closed side); the hexes of a kind share one stack; 2 and 12 are not rolled again; 37 development cards (22 knights, 6 road building, 6 journey, 3 victory points). The four Explorers & Pirates ones: a home island of 22 hexes, shuffled in all four, with 18 starting corners, 14, 16, 16 and 20 face-down hexes in each region, four gold fields a region where there are any, all six shoals, 8 lairs, 8 fish hauls and 36 sacks; with paired turns the paired player has an action and a movement phase (fish, gold, knights, the wagon or ships, as the scenario has them), without trading with players. On a sea map (not corsairs) fishing keeps the map's points and seats, 2-6: six grounds, or eight with 5-6 seated, lie in sea hexes off the islands, where ships pass freely; islets, divide and castaways have a lake on the main island in place of the desert or of the hex with the 2 or 12, and mist hides it among the face-down hexes, paying a token to whoever finds it; 5 fish also buy a ship (spend_fish ship; legal.fish_ships) and 2 send the pirate off the board (pirate), in weavers only for a player who may move it. With cities the five Explorers & Pirates ones are played to 13, 17, 20, 20 and 22. Fishing goes with any one of the five, for at most 4 seats and to its points: a lake and six grounds on and off the home island, and ships do what the bandit did not: 2 fish let your ships pass the pirate free for the turn (spend_fish pass), 7 send a ship that has moved on a second voyage (sail). Two others together: any two of fishing, rivers, trains, barbarians and commerce, in either order, for at most 4 seats; both sets of rules hold, but for these changes. Not with cities, duel, sea or fixed. Played to 10: fishing and rivers; 12: fishing and trains, fishing and barbarians, rivers and trains, rivers and barbarians, trains and barbarians; 13: fishing and commerce, rivers and commerce; 14: barbarians and commerce; 15: trains and commerce. With fishing there is no lake but with trains; with barbarians 2 fish move a knight up to 5 sides in place of sending the bandit away (spend_fish march; legal.fish_marches), with commerce they give the wagon what a grain does (boost), and with rivers 6 fish buy a bridge (bridge; legal.fish_bridges). With rivers a hex may have a second number; wagons of trains may go on bridge sites; with barbarians or commerce nobody loses points for the least gold; with commerce players start with 3 gold, a bridge pays 2, and a wagon pays 3 movement points to cross a river, or 1 over a bridge and 2 gold to another owner. Beside commerce the commodity hexes also make a resource (board hex yields), and 2 and 12 are not rolled again but with fishing. barbarians and commerce: every barbarian on a hex stands beside one of its paths (commerce.raiders, its hex in commerce.homes; -1 in the middle), chosen by the player on turn (choice post: edge); one driven off by a wagon goes to a hex the player picks (choice push: hex); a 7 moves none; the cards are those of barbarians. |
| `sea` | string | no | one of `islets`, `archipelago`, `mist`, `divide`, `castaways`, `weavers`, `corsairs`, `works`, `open` | Play on a sea map, with ships, gold fields and usually a pirate; leave out for the base game. islets: a main island and small ones worth 2 points each. archipelago: several islands, 2 points for each new one. mist: the middle is hidden until a route reaches it. divide: a desert wall with good land behind it. castaways: ships pick up points, cards and harbors. weavers: ships open trade for cloth, two a point. corsairs: a roaming fleet, and a stronghold to win back. works: great buildings in four levels. open: land scattered anywhere. The scenario fishing can be played on all but corsairs, and commerce on islets, divide and open: wagons then cross the sea too, 2 points a side or 1 along a ship (and a gold to its owner when it is another player's), barbarians also stand on sea sides and rob ships, there is no bandit or pirate, and it is played to 3 points more than the map. trains goes with islets, archipelago, divide, castaways and open: a watering hole (two with 5-6 seated) takes the place of a land hex, wagons are laid along roads, ships, coasts and open sea alike, the pirate does not stop them, a ship under a wagon counts double for the longest route, and it is played to 2 points more than the map; in castaways the bandit starts on the watering hole and may return to it. rivers goes with islets, mist, divide, castaways and open, to the map's own points: a ship on a side of a river hex pays 1 gold as a road does, move_ship away from the river costs 1 gold and onto it pays 1, no ship goes where a river meets the sea (a bridge site), and gold fields still give resources; in mist, castaways and, with up to 4 seats, islets a hex may have a second number (second). barbarians goes with islets, mist, divide, castaways, corsairs and works: the castle is on the home island (one on each in mist, two with 5-6 seated), barbarians land on its coast only and knights never leave it; there is no bandit or pirate; ships may go beside conquered hexes, but a ship is built or moved only if ships join it to an unconquered building of yours, and a conquered one breaks the longest route. In mist, corsairs and works no barbarian is there at first and an attack goes on until three have landed on three hexes: a number goes to its hex with the fewest, the builder choosing between equals (choice landing). In castaways a 2 or 12 lands on both its hexes, and a card found is played at once. In corsairs nobody starts with a city, a muster card also arms a ship, and a conquered home neither builds nor arms ships. In works the deserts count as conquered, and a work is built only while its condition holds. It is played to the map's points, 2 more in corsairs and works. |
| `takebacks` | string | no | one of `off`, `request`, `free` | What players other than the host may do about taking back moves: off (the default), request (ask the host each time) or free. The host, and a person playing alone against bots, always may. The host can change it later with POST /api/games/{game_id}/takebacks. |
| `win_points` | integer | no | 8 to 22 | Points that win, 8-22. Default 10, 13 with cities (15 with cities and trains), or the map's or scenario's own (8-17), 5 more in an Explorers & Pirates scenario with cities, 2 more on a sea map with cities or the scenario trains, or on corsairs and works with barbarians, and 3 more on one with the scenario commerce. |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### GET /api/games/setup

See what a game can be made of

The sea maps and scenarios with their usual points, the scenarios that can be played together, and the options that do not go together.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_game_setup`](mcp.md#get_game_setup) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `cities_points` | integer | yes |  | The same with cities. |
| `cities_sea_points` | integer | yes |  | What cities adds to a sea map's points. |
| `clashes` | array of object | yes |  | Options that do not go together. The parts are sea, cities, scenario (any), voyage (an Explorers & Pirates scenario), together (two scenarios or more), fixed, ports, events, friendly (friendly_robber), building and duel. |
| `clashes[].others` | array of string | yes |  |  |
| `clashes[].part` | string | yes |  |  |
| `duel_players` | integer | yes |  | The seats duel is for. |
| `max_points` | integer | yes |  |  |
| `min_points` | integer | yes |  |  |
| `points` | integer | yes |  | What the base game is usually played to. |
| `ports_points` | integer | yes |  | What ports adds to the usual points. |
| `scenarios` | array of object | yes |  |  |
| `scenarios[].cities_points` | integer | yes |  | What it is played to with cities, 0 when it does not go with them. |
| `scenarios[].id` | string | yes |  |  |
| `scenarios[].max_players` | integer | yes |  |  |
| `scenarios[].points` | integer | yes |  |  |
| `scenarios[].sea` | array of string | yes |  | The sea maps it can be played on, without cities; empty for none. |
| `scenarios[].sea_points` | map of integer | yes |  | What it adds to the points of each of those maps, by the map's id. |
| `scenarios[].voyage` | boolean | yes |  | Whether it is an Explorers & Pirates scenario. |
| `sea` | array of object | yes |  | The sea maps. |
| `sea[].id` | string | yes |  |  |
| `sea[].points` | integer | yes |  |  |
| `sets` | array of object | yes |  | The scenarios that can be played together. No others can. |
| `sets[].max_players` | integer | yes |  |  |
| `sets[].points` | integer | yes |  | What the set is usually played to. |
| `sets[].ports` | boolean | yes |  | Whether ports is always on with the set, and counted in its points. |
| `sets[].scenarios` | array of string | yes |  |  |

### GET /api/games/stream

Game changes as they happen

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 401, 403, 429, 503 |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/games/{game_id}

Get a game

One table: its seats, status and host.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_game`](mcp.md#get_game) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/act

Make a move

One move in a game you are playing, by board indexes. A move the rules do not allow now answers 409 with the reason. Replies with your new view.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The page's own form of a move, by board indexes; game_move makes the same moves from words. |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `answer` | string | no | one of `accept`, `decline`, `counter`, `pay`, `harbor` | play_card medicine in Explorers & Pirates: harbor makes the settlement a harbor settlement instead of a city, on a corner in the card's ports. respond_trade: your answer to the open offer. choose spy or turncoat: decline to take nothing. choose pillage: pay, when the choice has a gold price, to keep the city. |
| `card` | string | no | one of `knight`, `road_building`, `journey`, `year_of_plenty`, `monopoly`, `alchemy`, `crane`, `engineering`, `invention`, `irrigation`, `medicine`, `mining`, `smithing`, `commercial_harbor`, `guild_dues`, `merchant`, `merchant_fleet`, `resource_monopoly`, `trade_monopoly`, `diplomacy`, `encouragement`, `espionage`, `intrigue`, `sabotage`, `taxation`, `treason`, `wedding`, `printing`, `constitution` | spend_fish card with cities: the progress card taken, one of legal.fish_cards. play_card: which card; legal.knights.cards has what each progress card needs and may be aimed at. choose: the progress card dropped or taken. |
| `cargo` | string | no | one of `settler`, `crew`, `fish_haul`, `spice_sack` | Explorers & Pirates load and unload: the piece moved. |
| `choice` | integer | no | at least 0 | choose: the id of the choice answered, from legal.choice. Left out, your next one. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dice` | array of integer | no |  | play_card alchemy: the two dice you want, 1-6 each, the red one (which draws progress cards) first. |
| `edge` | integer | no | at least -1 | build_road, build_ship, build_bridge, place_harbor, repair_road, spend_fish road, bridge and march (where the knight goes), drive_off (-1 for the bandit, when legal.commerce.drive_bandit), chase_raider, choose quake, bid, wagon, muster, rider, raid_from, raid_to, drive and post, neutral_road, neutral_bridge and neutral_knight: a board.edges index. move_ship and sail: the edge the ship goes to. In Barbarian Attack with cities also recruit_knight, promote_knight, activate_knight, and choose retreat and desertion, whose knights stand on edges. move_knight in Barbarian Attack: the edge the knight goes to. play_card diplomacy: the road removed. |
| `fish` | string | no | one of `robber`, `pirate`, `march`, `boost`, `pass`, `sail`, `steal`, `resource`, `road`, `ship`, `bridge`, `card` | spend_fish: what the fish buy. robber (2 fish): the bandit leaves the island. On a sea map also pirate (2): the pirate leaves the board; and ship (5): a ship on edge, free. With a second scenario, in its place: march (2, with barbarians): your knight on from moves to edge, up to 5 sides; boost (2, with commerce): 2 more movement points for your wagon, in place of the grain; and with rivers bridge (6): a bridge on edge. steal (3): a random card from target. resource (4): one resource from the bank. road (5): a road on edge, free. card (7): a development card, free, or with cities the progress card named in card. With an Explorers & Pirates scenario there is no robber, pirate, ship or card, but pass (2): your ships sail past the pirate free this turn; and sail (7): a second voyage for ship, one that has moved, once a turn. |
| `from` | integer | no | at least 0 | move_ship: the board.edges index the ship leaves. spend_fish march: the board.edges index the knight leaves. move_knight: the board.vertices index the knight leaves, or in Barbarian Attack the board.edges index. |
| `give` | array of integer | no |  | discard, bank_trade, offer_trade, respond_trade counter, choose pass, gift and hand_over: cards given, five counts in resources order (wood, brick, wool, grain, ore); three more may follow, for paper, cloth and coin, and are 0 in a game without them. For a counter, what the offering player would give. |
| `give_gold` | integer | no | at least 0 | offer_trade, respond_trade counter, in a game with gold (gold_on): gold given beside the cards. For a counter, what the offering player would give. |
| `ground` | integer | no | at least 1 | move_robber with all five Traders & Barbarians scenarios: the fishing ground the bandit goes to in place of a hex, one of legal.berths, counted from 1. |
| `hex` | integer | no | at least 0 | move_robber, move_pirate, choose, send_robber, land_crew, board_crew, catch_fish, and play_card invention, merchant and taxation: a board.hexes index. |
| `hex2` | integer | no | at least 0 | play_card invention: the second hex whose number is swapped. |
| `resource` | string | no | one of `wood`, `brick`, `wool`, `grain`, `ore`, `paper`, `cloth`, `coin`, `any` | play_card monopoly, year_of_plenty or resource_monopoly: a resource; trade_monopoly: paper, cloth or coin; merchant_fleet: either. offer_harbor: the resource you offer. choose harbor: the commodity you give. place_harbor: which of your harbors, any for a 3:1. buy_resource and spend_fish resource: the resource bought. sell_card: the resource sold. |
| `resource2` | string | no | one of `wood`, `brick`, `wool`, `grain`, `ore` | play_card year_of_plenty: the second resource. |
| `ship` | integer | no | at least 0 | Explorers & Pirates: sail, boost_ship, load, unload, land_settler, land_crew, board_crew, chase_pirate, catch_fish, deliver_fish and deliver_spice, the ship moved; build_settler and build_crew, the ship the piece goes aboard; build_ship, with none in stock, the ship taken off the board. spend_fish sail, the ship that sails again. An id from legal.explorers.fleet or board ships, not an edge. |
| `take` | string | no | one of `cloth`, `all` | steal with the pirate: cloth takes a cloth instead of a card. forced_trade with cities: all takes from the whole hand, for twice the tokens. |
| `target` | integer | no | at least 0 | steal, choose rob: the seat to rob. choose neutral_road, neutral_bridge, neutral_settlement, neutral_post and neutral_promotion: the neutral color, 0 or 1. choose help: the seat given to. accept_trade: the seat whose answer you take. offer_harbor, spend_fish steal, pass_boot, and play_card guild_dues, espionage and treason: the other player; treason in a duel also takes 2 or 3, the neutral colors. |
| `track` | string | no | one of `science`, `trade`, `politics` | improve: the track. choose draw: the deck. |
| `type` | string | yes | one of `roll`, `build_road`, `build_settlement`, `build_city`, `buy_card`, `play_card`, `discard`, `move_robber`, `steal`, `bank_trade`, `offer_trade`, `respond_trade`, `accept_trade`, `cancel_trade`, `end_turn`, `build_ship`, `move_ship`, `move_pirate`, `choose`, `place_harbor`, `claim_work`, `build_work`, `build_wall`, `improve`, `recruit_knight`, `promote_knight`, `activate_knight`, `move_knight`, `chase_robber`, `chase_raider`, `offer_harbor`, `repair_road`, `buy_resource`, `build_bridge`, `spend_fish`, `pass_boot`, `upgrade_wagon`, `move_wagon`, `boost_wagon`, `drive_off`, `build_harbor`, `build_settler`, `sail`, `boost_ship`, `load`, `unload`, `land_settler`, `build_crew`, `land_crew`, `board_crew`, `chase_pirate`, `cast_net`, `catch_fish`, `deliver_fish`, `deliver_spice`, `sell_card`, `forced_trade`, `send_robber`, `cash_knight` | The move. choose answers legal.choice, which play waits for; its kind says which field answers. capture, bribe_from and bribe_to (Barbarian Attack cards): hex, one of the choice's spots (bribe moves count barbarians, from hexes first, then to others); landing (Barbarian Attack on a sea map): hex, one of its spots, where the barbarian rolled with the total count lands; muster and rider: edge, one of its spots, where your knight goes. With Traders & Barbarians as well, post: edge, one of its spots, the path of hex choice.other a barbarian stands beside, and push: hex, one of its spots, where a barbarian your wagon drove off goes. With all five scenarios, drive_bandit: hex, one of its spots, where the bandit your wagon drove off goes. bid (Merchant Trains voting round): give, only the two resources in view trains.cards (none passes; wool and grain, or with cities brick and wood), and edge, one of the choice's spots, the place the votes go to; wagon: edge, one of its spots, where the wagon goes. want, count cards: gold, science and bounty (from the bank), dues (from the hand in legal.knights.seen_hand). give, count cards: gift. give, one card: pass (to choice.other), help (with target, one of the choice's spots). target, one of its spots: rob (taken at random). edge, one of its spots: quake (your road that is damaged). vertex, one of the choice's spots: metropolis (the city that gets it), pillage (the city lost; or answer pay when the choice has gold, its price), retreat (where a knight driven off goes), desertion (the knight that leaves), turncoat (where one joins you, or answer decline), and in a duel neutral_retreat (where the neutral knight you drove off goes) and neutral_desertion (the neutral knight that leaves). hex, one of its spots: desert (where the bandit lands). track: draw (a deck to draw from). card: progress (one over the hand limit, asked once for each), spy (one of legal.knights.seen_cards, or answer decline). resource: harbor (the commodity you give). On sea maps also build_ship, move_ship (once a turn), move_pirate (in place of move_robber); place_harbor on the castaways map; claim_work and build_work (one level of your work) on the works map. With Cities & Knights also build_wall, improve (the next level of track), recruit_knight, promote_knight, activate_knight, move_knight (to an empty corner, or one with a weaker rival knight, which it drives off), chase_robber (a knight beside the bandit; then move_robber), in Traders & Barbarians chase_raider (vertex and edge: a knight and a barbarian beside it, from legal.knights.chase_raiders; then choose raid_to), on a sea map chase_pirate (vertex: one of legal.knights.chase_pirate, a knight beside the pirate; then move_pirate) and offer_harbor (after a commercial_harbor card, once to each player); legal.knights has the spots. With the event deck also repair_road (edge: one of legal.repairs; in place of a free road too). In a game with gold (gold_on) also buy_resource (resource: one resource for 2 gold, twice a turn at most; legal.can_buy_resource). In Rivers of Catan also build_bridge (edge: one of legal.bridges; 2 brick and a wood, pays 3 gold). In Fishing on Catan also spend_fish (fish: one of legal.fish_buys, paid with your tokens that waste the fewest fish; steal takes target from legal.fish_steal, resource takes resource, road takes edge from legal.fish_roads, bridge from legal.fish_bridges, march takes from and edge from legal.fish_marches, sail takes ship from legal.fish_sails) and pass_boot (target: one of legal.boot_to), on your own turn before or after the roll. In Barbarian Attack buy_card plays the card at once (any number a turn), and move_knight marches a knight (from: its edge; edge: one of legal.siege.marches near, or far for a grain); the first march ends building and trading for the turn, and end_turn is refused while legal.siege.bound has a knight on the castle. In Traders & Barbarians (scenario commerce; legal.commerce has the spots) also upgrade_wagon (in the action phase, legal.commerce.can_upgrade), move_wagon (vertex: the to of one of legal.commerce.steps), boost_wagon (a grain for 2 movement points, once a move) and drive_off (edge: one of legal.commerce.drives, a barbarian beside your wagon, tried once a turn); the first of the last three ends building and trading for the turn. A 7 and a knight card ask raid_from then raid_to, and a successful drive_off asks drive: edge, one of the choice's spots (raid_from: the barbarian moved; raid_to and drive: where it goes; raid_to robs the owner of a road there). In Land Ho! (scenario land_ho; legal.explorers has the spots) build_ship takes edge (one of legal.explorers.ships; with none in stock, ship names the empty one taken off the board), and there are also build_harbor (vertex: one of legal.explorers.ports), build_settler (vertex: one of legal.explorers.settler_ports, or ship: one of legal.explorers.settler_ships), and the ship moves, each with ship, the id of one in legal.explorers.fleet: sail (edge: one of its reach), boost_ship (a wool for 2 movement points, once a ship a turn), load and unload (vertex and cargo: one of its loads or unloads, a settler or a crew moved between the ship and a harbor settlement) and land_settler (vertex: one of its landings). In Pirate Lairs (scenario pirate_lairs) also build_crew (vertex: one of legal.explorers.crew_ports, or ship: one of legal.explorers.crew_ships), and with ship from legal.explorers.fleet: land_crew (hex: one of its raids, a lair it touches), board_crew (hex: one of its boards, a captured lair with your crew on it) and chase_pirate (when can_chase: a die, 6 sends the pirate home and asks you pirate_ship); choose pirate_ship takes hex, one of the choice's spots; the first ship move ends building for the turn, and moving another ship ends the one before. In Fish for Catan (scenario fish_for_catan) also cast_net (when legal.explorers.can_net: a die once a turn that puts a fish haul on the shoal with that face; it ends building and the move of the ship under way), and with ship from legal.explorers.fleet: catch_fish (hex: one of its catches) and deliver_fish (when deliver: the haul aboard goes to the council for a space on the fish track); load and unload also move a fish_haul. In Spices for Catan (scenario spices_for_catan) all of these but board_crew, and also land_crew on a spice farm (hex: one of its raids; the ship takes a sack of spice), deliver_spice (with ship, when deliver_spice: every sack aboard, a space on the spice track each) and sell_card (resource: a card for a gold, when legal.explorers.can_sell); load and unload also move a spice_sack. In explorers_and_pirates all of these, board_crew included. In Catan for Two (duel; legal.duel has what is open and what an action costs) also, before the first roll or in the action phase: forced_trade (once a turn with send_robber: two random cards from the other player, then choose hand_over gives count cards back), send_robber (the bandit to hex, one of legal.duel.send_to, left out when there is one; in Barbarian Attack and Traders & Barbarians it asks for a barbarian and its new place, as bribe and raid choices) and cash_knight (a played knight for 2 tokens, once a turn; with cities vertex, one of legal.duel.cash, your knight taken off the board for its level in tokens). With cities forced_trade takes resources only, and with take all, when legal.duel.can_trade_all, any cards for twice the cost. choose neutral_road and neutral_bridge take edge and neutral_settlement, neutral_post (a basic knight) and neutral_promotion vertex, each with target, the neutral color (0 or 1), from that color's list in the choice's sides; neutral_knight takes edge; hand_over takes give, count cards, resources only when the choice is plain. A bid there needs no edge. |
| `vertex` | integer | no | at least 0 | build_settlement, build_city, build_wall, the knight moves, choose, cash_knight with cities, and play_card engineering, medicine and intrigue: a board.vertices index. move_knight: where it goes. move_wagon: the corner the wagon goes to. build_harbor, build_settler, transfer and land_settler: the corner. |
| `want` | array of integer | no |  | bank_trade, offer_trade, respond_trade counter, choose: cards wanted, same order. For a counter, what the offering player would get. |
| `want_gold` | integer | no | at least 0 | bank_trade, offer_trade, respond_trade counter, in a game with gold (gold_on): gold wanted. The bank pays a coin for a set of cards at your rate, as for a card. Gold cannot go both ways in one trade. |
| `work` | string | no | one of `rampart`, `strait`, `column`, `stage`, `keep`, `beacon`, `archive` | claim_work: an id from legal.works. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### GET /api/games/{game_id}/advice

Ask what to do and why

What a strong player would do now in the player's seat, best first, with the reasons, from only what the player can see. For when they ask for help or want to learn; game_theory has the strategy behind it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_advice`](mcp.md#game_advice) |
| Errors | 400, 401, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |
| `limit` | query | integer | no | 1 to 5 | How many suggestions, the best first; 3 when left out. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `advice` | array of object | yes |  | The best first; none when the player has no move to make. |
| `advice[].answer` | string | no |  | accept, decline, counter, pay or harbor. |
| `advice[].at` | string | no |  | Where, by the tiles it touches: mountains 8 + hills 5. Or as the option says it (north, toward forest 3), or a board index, as in corner 16, side 40 or hex 7. |
| `advice[].card` | string | no |  | A development or progress card, by name. |
| `advice[].cargo` | string | no |  | What is loaded or unloaded. |
| `advice[].dice` | string | no |  | Two dice, 1 to 6, the red one first: 3 and 5. |
| `advice[].fish` | string | no |  | What the fish buy. |
| `advice[].from` | string | no |  | Where the piece moved stands now, named as at is. |
| `advice[].give` | string | no |  | Cards you give, as in 2 brick, 1 wool. Gold counts too, in a game that has it. |
| `advice[].goal` | string | no |  | What it works toward. |
| `advice[].other` | string | no |  | The second place, for a card that takes two. |
| `advice[].player` | string | no |  | The other player, by name, or a neutral color. |
| `advice[].resource` | string | no |  | A resource or commodity, by name. |
| `advice[].resource2` | string | no |  | The second resource, for a card that takes two. |
| `advice[].say` | string | yes |  | What the move does. |
| `advice[].ship` | string | no |  | Which ship, as in ship 3. |
| `advice[].take` | string | no |  | What is taken, where the option says. |
| `advice[].track` | string | no |  | science, trade or politics. |
| `advice[].type` | string | no |  | The move's type, for game_move with the fields beside it. Left out when the advice is to wait or save up. |
| `advice[].want` | string | no |  | Cards you get, as give. |
| `advice[].why` | array of string | no |  | The reasons, to explain it by. |
| `advice[].work` | string | no |  | A great work, by name. |
| `say` | string | yes |  | What the game waits for. |
| `your_move` | boolean | yes |  |  |

### POST /api/games/{game_id}/bots/add

Add a bot

The host seats a computer player in a game that has not started. It plays its own turns, makes and answers trade offers and discards on a 7.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`add_bot`](mcp.md#add_bot) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/bots/remove

Remove a bot

The host takes a computer player's seat away in a game that has not started.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`remove_bot`](mcp.md#remove_bot) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `user_id` | integer | yes | at least 1 | The bot's user_id, from the game's seats (seats with bot true). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### GET /api/games/{game_id}/brief

Hear how a game stands

The game in short, in words: what happened since the player's last turn, what waits on them (their turn, an offer to answer, a choice), their hand, and every open move, ready for game_move. With wait_seconds it answers when the player has something to do.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_brief`](mcp.md#game_brief) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |
| `wait_seconds` | query | integer | no | 0 to 20 | Wait up to this many seconds for the player to have something to do, and answer as soon as they have. Call again while your_move is false. |
| `since` | query | integer | no | at least 0 | Tell only news after this version. Left out: everything since the player's last turn. |
| `board` | query | boolean | no |  | Also list every tile and what stands on it. |

**Reply 200**: Success

[`GameBrief`](#gamebrief).

### POST /api/games/{game_id}/delete

Delete a game

The host, or an admin, removes a game and its chat for everyone, in any status. restore_game puts it back within 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`delete_game`](mcp.md#delete_game) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/games/{game_id}/end

End a game

The host stops a game being played. It is kept as finished with no winner.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`end_game`](mcp.md#end_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### GET /api/games/{game_id}/history

List a game's moves

Every version the game's state has been, oldest first, with the log entries each one added. Read one with GET /api/games/{game_id}/history/{version}.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_game_history`](mcp.md#get_game_history) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `steps` | array of object | yes |  | Every recorded version, oldest first. A game started before history was kept has none. |
| `steps[].at` | string (date-time) | yes |  |  |
| `steps[].log` | array of object | yes |  | The log entries the step added, as you may see them. |
| `steps[].log[].args` | object | no |  |  |
| `steps[].log[].kind` | string | yes |  |  |
| `steps[].log[].n` | integer | yes |  |  |
| `steps[].log[].only` | array of integer | no |  |  |
| `steps[].log[].private` | object | no |  |  |
| `steps[].log[].seat` | integer | yes |  |  |
| `steps[].log[].v` | integer | yes |  |  |
| `steps[].version` | integer | yes |  | The state version this step made. |

### GET /api/games/{game_id}/history/{version}

See a game as it was

Your view of the game at an earlier version, the same shape as GET /api/games/{game_id}/state. legal is what the seat could do then; nothing here can be played.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_game_version`](mcp.md#get_game_version) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |
| `version` | path | integer | yes | at least 0 | A version from GET /api/games/{game_id}/history. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/games/{game_id}/join

Join a game

Takes a free seat in a game that has not started.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`join_game`](mcp.md#join_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/leave

Leave a game

Gives up your seat in a game that has not started. The last player leaving removes it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`leave_game`](mcp.md#leave_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deleted` | boolean | yes |  | True when you were the last player, which removes the game. |
| `ok` | boolean | yes |  |  |

### POST /api/games/{game_id}/moves

Make moves by name

Make one or more moves in words: {type: build_road, at: north, toward forest 3}, {type: offer_trade, give: 1 brick, want: 1 wool}, {type: end_turn}. The open moves and their options come with every reply and with game_brief. An offer replies with the bots' answers. It stops at the first move that cannot be made and says why. Replies with what changed, the hand, whose turn it is and the open moves.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_move`](mcp.md#game_move) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `moves` | array of object | yes |  | Moves to make in order. Each is a type and the fields of one of its options in the brief, as many as tell it from the others. |
| `moves[].answer` | string | no |  | accept, decline, counter, pay or harbor. |
| `moves[].at` | string | no |  | Where, by the tiles it touches: mountains 8 + hills 5. Or as the option says it (north, toward forest 3), or a board index, as in corner 16, side 40 or hex 7. |
| `moves[].card` | string | no |  | A development or progress card, by name. |
| `moves[].cargo` | string | no |  | What is loaded or unloaded. |
| `moves[].dice` | string | no |  | Two dice, 1 to 6, the red one first: 3 and 5. |
| `moves[].fish` | string | no |  | What the fish buy. |
| `moves[].from` | string | no |  | Where the piece moved stands now, named as at is. |
| `moves[].give` | string | no |  | Cards you give, as in 2 brick, 1 wool. Gold counts too, in a game that has it. |
| `moves[].other` | string | no |  | The second place, for a card that takes two. |
| `moves[].player` | string | no |  | The other player, by name, or a neutral color. |
| `moves[].resource` | string | no |  | A resource or commodity, by name. |
| `moves[].resource2` | string | no |  | The second resource, for a card that takes two. |
| `moves[].ship` | string | no |  | Which ship, as in ship 3. |
| `moves[].take` | string | no |  | What is taken, where the option says. |
| `moves[].track` | string | no |  | science, trade or politics. |
| `moves[].type` | string | yes |  | The move's type, from the brief. |
| `moves[].want` | string | no |  | Cards you get, as give. |
| `moves[].work` | string | no |  | A great work, by name. |
| `wait_seconds` | integer | no | 0 to 20 | After the moves, wait up to this many seconds for the player to have something to do again: with end_turn, to hear what the others did. |

**Reply 200**: Success

[`GameBrief`](#gamebrief).

### POST /api/games/{game_id}/redo

Put back a move taken back

Make again the move the latest undo took back, exactly as it was. Who may is as for undo. Any new move in between clears what can be redone.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_redo`](mcp.md#game_redo) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `requested` | boolean | yes |  | true when the take-back waits for the host, who has been asked; false when it was made. |

### POST /api/games/{game_id}/rename

Rename a game

The host, or an admin, gives a table a new name.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`rename_game`](mcp.md#rename_game) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters | The table's new name, 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/restore

Undo deleting a game

Puts back a game deleted in the last 10 minutes, as it was, with its history and chat. Whoever deleted it, or an admin, may restore it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`restore_game`](mcp.md#restore_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/resume

Let the bots go on

After a take-back the bots wait, so they do not make the move again at once. This lets them play.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`resume_bots`](mcp.md#resume_bots) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/seat

Your options at a table

Turn autoplay on or off for your own seat, and choose how fast computer moves are shown at this table. Autoplay is a move of its own in the log. Replies with your new view.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_seat_options`](mcp.md#set_seat_options) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `autoplay` | boolean or null | no |  | true has the strongest bot play your seat for you until you turn it off; your hand stays yours to see. Only in a game being played. |
| `clear_pace` | boolean | no |  | true goes back to your account's pace at this table. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `pace_ms` | integer or null | no | one of `0`, `300`, `800`, `1500`, `2500` | This table's pace for you, in milliseconds (see POST /api/account/pace). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/games/{game_id}/start

Start a game

The host deals a random board for the players seated now (2-6) with the options chosen when it was made. Seats close.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`start_game`](mcp.md#start_game) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### GET /api/games/{game_id}/state

See a game being played

Your view of a started game. A spectator sees everything public; a player also sees their own cards and legal moves.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`get_game_state`](mcp.md#get_game_state) |
| Errors | 400, 401, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `view` | object | yes |  | The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources. |
| `view.actor` | integer | yes |  |  |
| `view.bank` | array of integer | yes |  |  |
| `view.board` | object | yes |  |  |
| `view.board.berth` | integer | no |  |  |
| `view.board.bridges` | array of integer | no |  |  |
| `view.board.edges` | array of object | yes |  |  |
| `view.board.edges[].a` | integer | yes |  |  |
| `view.board.edges[].b` | integer | yes |  |  |
| `view.board.edges[].damaged` | boolean | no |  |  |
| `view.board.edges[].hexes` | array of integer | yes |  |  |
| `view.board.edges[].kind` | string | no |  |  |
| `view.board.edges[].neutral` | boolean | no |  |  |
| `view.board.edges[].owner` | integer | yes |  |  |
| `view.board.edges[].side` | integer | no |  |  |
| `view.board.edges[].war` | boolean | no |  |  |
| `view.board.gifts` | array of object | no |  |  |
| `view.board.gifts[].edge` | integer | yes |  |  |
| `view.board.gifts[].kind` | string | yes |  |  |
| `view.board.gifts[].resource` | integer | yes |  |  |
| `view.board.grounds` | array of object | no |  |  |
| `view.board.grounds[].number` | integer | yes |  |  |
| `view.board.grounds[].vertices` | array of integer | yes |  |  |
| `view.board.grounds[].x` | integer | yes |  |  |
| `view.board.grounds[].y` | integer | yes |  |  |
| `view.board.harbors` | array of object | yes |  |  |
| `view.board.harbors[].edge` | integer | yes |  |  |
| `view.board.harbors[].resource` | integer | yes |  |  |
| `view.board.harbors[].x` | number | yes |  |  |
| `view.board.harbors[].y` | number | yes |  |  |
| `view.board.haven` | integer | no |  |  |
| `view.board.hexes` | array of object | yes |  |  |
| `view.board.hexes[].council` | boolean | no |  |  |
| `view.board.hexes[].lake` | array of integer | no |  |  |
| `view.board.hexes[].number` | integer | yes |  |  |
| `view.board.hexes[].region` | integer | no |  |  |
| `view.board.hexes[].river` | boolean | no |  |  |
| `view.board.hexes[].second` | integer | no |  |  |
| `view.board.hexes[].shoal` | integer | no |  |  |
| `view.board.hexes[].terrain` | string | yes |  |  |
| `view.board.hexes[].vertices` | array of integer | yes |  |  |
| `view.board.hexes[].x` | integer | yes |  |  |
| `view.board.hexes[].y` | integer | yes |  |  |
| `view.board.hexes[].yields` | string | no |  |  |
| `view.board.loop` | array of integer | no |  |  |
| `view.board.loop_at` | integer | no |  |  |
| `view.board.pirate` | integer | yes |  |  |
| `view.board.plazas` | array of object | no |  |  |
| `view.board.plazas[].hex` | integer | yes |  |  |
| `view.board.plazas[].kind` | string | yes |  |  |
| `view.board.plazas[].paths` | array of integer | yes |  |  |
| `view.board.plazas[].vertex` | integer | yes |  |  |
| `view.board.robber` | integer | yes |  |  |
| `view.board.start` | array of integer | no |  |  |
| `view.board.strongholds` | array of object | no |  |  |
| `view.board.strongholds[].home` | integer | yes |  |  |
| `view.board.strongholds[].lairs` | integer | yes |  |  |
| `view.board.strongholds[].landing` | integer | yes |  |  |
| `view.board.strongholds[].seat` | integer | yes |  |  |
| `view.board.strongholds[].vertex` | integer | yes |  |  |
| `view.board.vertices` | array of object | yes |  |  |
| `view.board.vertices[].bonus` | integer | no |  |  |
| `view.board.vertices[].cargo` | array of string | no |  |  |
| `view.board.vertices[].city` | boolean | yes |  |  |
| `view.board.vertices[].edges` | array of integer | yes |  |  |
| `view.board.vertices[].harbor` | integer | yes |  |  |
| `view.board.vertices[].hexes` | array of integer | yes |  |  |
| `view.board.vertices[].knight` | object or null | no |  |  |
| `view.board.vertices[].knight.active` | boolean | yes |  |  |
| `view.board.vertices[].knight.level` | integer | yes |  |  |
| `view.board.vertices[].knight.promoted` | boolean | no |  |  |
| `view.board.vertices[].knight.ready` | boolean | yes |  |  |
| `view.board.vertices[].knight.seat` | integer | yes |  |  |
| `view.board.vertices[].mark` | string | no |  |  |
| `view.board.vertices[].metropolis` | string | no |  |  |
| `view.board.vertices[].neutral` | boolean | no |  |  |
| `view.board.vertices[].owner` | integer | yes |  |  |
| `view.board.vertices[].port` | boolean | no |  |  |
| `view.board.vertices[].ruined` | boolean | no |  |  |
| `view.board.vertices[].side` | integer | no |  |  |
| `view.board.vertices[].wall` | boolean | no |  |  |
| `view.board.vertices[].x` | integer | yes |  |  |
| `view.board.vertices[].y` | integer | yes |  |  |
| `view.board.villages` | array of object | no |  |  |
| `view.board.villages[].cloth` | integer | yes |  |  |
| `view.board.villages[].number` | integer | yes |  |  |
| `view.board.villages[].vertex` | integer | yes |  |  |
| `view.building` | boolean | yes |  |  |
| `view.choices` | array of object | no |  |  |
| `view.choices[].count` | integer | yes |  |  |
| `view.choices[].gold` | integer | no |  |  |
| `view.choices[].id` | integer | yes |  |  |
| `view.choices[].kind` | string | yes |  |  |
| `view.choices[].knight` | object or null | no |  |  |
| `view.choices[].knight.active` | boolean | yes |  |  |
| `view.choices[].knight.level` | integer | yes |  |  |
| `view.choices[].knight.promoted` | boolean | no |  |  |
| `view.choices[].knight.ready` | boolean | yes |  |  |
| `view.choices[].knight.seat` | integer | yes |  |  |
| `view.choices[].other` | integer | yes |  |  |
| `view.choices[].plain` | boolean | no |  |  |
| `view.choices[].resource` | string | no |  |  |
| `view.choices[].seat` | integer | yes |  |  |
| `view.choices[].sides` | array of array of integer | no |  |  |
| `view.choices[].spots` | array of integer | no |  |  |
| `view.choices[].track` | string | no |  |  |
| `view.cities` | object or null | no |  |  |
| `view.cities.alchemy` | array of integer | yes |  |  |
| `view.cities.attacks` | integer | yes |  |  |
| `view.cities.chasing` | string | no |  |  |
| `view.cities.cranes` | integer | yes |  |  |
| `view.cities.decks` | array of integer | yes |  |  |
| `view.cities.defense` | integer | yes |  |  |
| `view.cities.event` | string | yes |  |  |
| `view.cities.fleet` | array of string | yes |  |  |
| `view.cities.knights_each` | integer | yes |  |  |
| `view.cities.merchant` | integer | yes |  |  |
| `view.cities.promotions` | integer | yes |  |  |
| `view.cities.rebuild` | string | no |  |  |
| `view.cities.ship` | integer | yes |  |  |
| `view.cities.ship_track` | integer | yes |  |  |
| `view.cities.strength` | integer | yes |  |  |
| `view.cities.tokens` | integer | yes |  |  |
| `view.cities.tracks` | array of string | yes |  |  |
| `view.cities.trader` | integer | yes |  |  |
| `view.cloth_stock` | integer | yes |  |  |
| `view.commerce` | object or null | no |  |  |
| `view.commerce.begun` | integer | no |  |  |
| `view.commerce.boosted` | boolean | no |  |  |
| `view.commerce.carts` | array of object | yes |  |  |
| `view.commerce.carts[].delivered` | integer | no |  |  |
| `view.commerce.carts[].level` | integer | yes |  |  |
| `view.commerce.carts[].load` | string | no |  |  |
| `view.commerce.carts[].vertex` | integer | yes |  |  |
| `view.commerce.homes` | array of integer | no |  |  |
| `view.commerce.leg` | boolean | no |  |  |
| `view.commerce.legs` | integer | yes |  |  |
| `view.commerce.moving` | boolean | no |  |  |
| `view.commerce.mp` | integer | yes |  |  |
| `view.commerce.piles` | array of integer | no |  |  |
| `view.commerce.posts` | array of integer | no |  |  |
| `view.commerce.raid` | object or null | no |  |  |
| `view.commerce.raid.from` | integer | yes |  |  |
| `view.commerce.raid.open` | boolean | no |  |  |
| `view.commerce.raid.seat` | integer | yes |  |  |
| `view.commerce.raid.steal` | boolean | no |  |  |
| `view.commerce.raiders` | array of integer | yes |  |  |
| `view.commerce.stacks` | array of array of string | no |  |  |
| `view.commerce.tolls` | integer | no |  |  |
| `view.commerce.tried` | array of integer | no |  |  |
| `view.costs` | object | yes |  |  |
| `view.costs.activate` | array of integer | yes |  |  |
| `view.costs.boost` | array of integer | yes |  |  |
| `view.costs.bridge` | array of integer | yes |  |  |
| `view.costs.card` | array of integer | yes |  |  |
| `view.costs.city` | array of integer | yes |  |  |
| `view.costs.crew` | array of integer | yes |  |  |
| `view.costs.knight` | array of integer | yes |  |  |
| `view.costs.port` | array of integer | yes |  |  |
| `view.costs.repair` | array of integer | yes |  |  |
| `view.costs.road` | array of integer | yes |  |  |
| `view.costs.settlement` | array of integer | yes |  |  |
| `view.costs.settler` | array of integer | yes |  |  |
| `view.costs.ship` | array of integer | yes |  |  |
| `view.costs.wall` | array of integer | yes |  |  |
| `view.deck_count` | integer | yes |  |  |
| `view.dice` | array of integer | yes |  |  |
| `view.duel` | object or null | no |  |  |
| `view.duel.cashed` | boolean | yes |  |  |
| `view.duel.first` | integer | yes |  |  |
| `view.duel.knight` | boolean | no |  |  |
| `view.duel.neutrals` | array of object | yes |  |  |
| `view.duel.neutrals[].bridges` | integer | no |  |  |
| `view.duel.neutrals[].color` | integer | yes |  |  |
| `view.duel.neutrals[].road_length` | integer | yes |  |  |
| `view.duel.neutrals[].roads` | integer | yes |  |  |
| `view.duel.neutrals[].settlements` | integer | yes |  |  |
| `view.duel.rolls` | integer | yes |  |  |
| `view.duel.route` | integer | yes |  |  |
| `view.duel.spent` | boolean | yes |  |  |
| `view.duel.supply` | integer | yes |  |  |
| `view.events` | object or null | no |  |  |
| `view.events.card` | object or null | no |  |  |
| `view.events.card.kind` | string | yes |  |  |
| `view.events.card.number` | integer | yes |  |  |
| `view.events.left` | integer | yes |  |  |
| `view.explorers` | object or null | no |  |  |
| `view.explorers.arrived` | array of integer | no |  |  |
| `view.explorers.captain` | integer | yes |  |  |
| `view.explorers.discs` | array of array of integer | no |  |  |
| `view.explorers.discs_left` | array of integer | no |  |  |
| `view.explorers.docks` | array of integer | no |  |  |
| `view.explorers.faces` | array of array of integer | no |  |  |
| `view.explorers.farms` | array of object | no |  |  |
| `view.explorers.farms[].crews` | array of integer | yes |  |  |
| `view.explorers.farms[].face` | integer | no |  |  |
| `view.explorers.farms[].hex` | integer | yes |  |  |
| `view.explorers.farms[].perk` | string | yes |  |  |
| `view.explorers.farms[].sacks` | integer | yes |  |  |
| `view.explorers.fish` | array of integer | no |  |  |
| `view.explorers.fish_arrived` | array of integer | no |  |  |
| `view.explorers.fisher` | integer | yes |  |  |
| `view.explorers.for_neutral` | boolean | no |  |  |
| `view.explorers.haul_supply` | integer | no |  |  |
| `view.explorers.hauls` | array of integer | no |  |  |
| `view.explorers.hidden` | array of string | no |  |  |
| `view.explorers.lairs` | array of object | no |  |  |
| `view.explorers.lairs[].captured` | boolean | no |  |  |
| `view.explorers.lairs[].crews` | array of integer | yes |  |  |
| `view.explorers.lairs[].hex` | integer | yes |  |  |
| `view.explorers.lairs[].number` | integer | no |  |  |
| `view.explorers.lairs[].taken` | boolean | no |  |  |
| `view.explorers.launch` | boolean | no |  |  |
| `view.explorers.merchant` | integer | yes |  |  |
| `view.explorers.moving` | boolean | no |  |  |
| `view.explorers.netted` | boolean | no |  |  |
| `view.explorers.neutral` | array of boolean | no |  |  |
| `view.explorers.next_id` | integer | yes |  |  |
| `view.explorers.pass` | boolean | no |  |  |
| `view.explorers.perks` | array of array of string | no |  |  |
| `view.explorers.pirate` | integer | yes |  |  |
| `view.explorers.round` | integer | no |  |  |
| `view.explorers.rounds` | array of integer | no |  |  |
| `view.explorers.sack_supply` | integer | no |  |  |
| `view.explorers.sailing` | integer | no |  |  |
| `view.explorers.scourge` | integer | yes |  |  |
| `view.explorers.ships` | array of object | yes |  |  |
| `view.explorers.ships[].again` | boolean | no |  |  |
| `view.explorers.ships[].boost` | boolean | no |  |  |
| `view.explorers.ships[].cargo` | array of string | no |  |  |
| `view.explorers.ships[].done` | boolean | no |  |  |
| `view.explorers.ships[].edge` | integer | yes |  |  |
| `view.explorers.ships[].fought` | boolean | no |  |  |
| `view.explorers.ships[].id` | integer | yes |  |  |
| `view.explorers.ships[].mp` | integer | yes |  |  |
| `view.explorers.ships[].paid` | boolean | no |  |  |
| `view.explorers.ships[].seat` | integer | yes |  |  |
| `view.explorers.ships[].swift` | integer | no |  |  |
| `view.explorers.sold` | integer | no |  |  |
| `view.explorers.spice` | array of integer | no |  |  |
| `view.explorers.spice_arrived` | array of integer | no |  |  |
| `view.explorers.stamp` | integer | no |  |  |
| `view.explorers.starts` | array of integer | no |  |  |
| `view.explorers.tokens` | array of integer | no |  |  |
| `view.explorers.tokens_left` | integer | no |  |  |
| `view.explorers.track` | array of integer | no |  |  |
| `view.free_roads` | integer | yes |  |  |
| `view.gold_bought` | integer | no |  |  |
| `view.gold_on` | boolean | no |  |  |
| `view.largest_army` | integer | yes |  |  |
| `view.legal` | object or null | no |  |  |
| `view.legal.berths` | array of integer | no |  |  |
| `view.legal.boot_to` | array of integer | yes |  |  |
| `view.legal.bridges` | array of integer | yes |  |  |
| `view.legal.can_bank_trade` | boolean | yes |  |  |
| `view.legal.can_bridge` | boolean | yes |  |  |
| `view.legal.can_buy` | boolean | yes |  |  |
| `view.legal.can_buy_resource` | boolean | yes |  |  |
| `view.legal.can_city` | boolean | yes |  |  |
| `view.legal.can_end` | boolean | yes |  |  |
| `view.legal.can_offer` | boolean | yes |  |  |
| `view.legal.can_repair` | boolean | yes |  |  |
| `view.legal.can_respond` | boolean | yes |  |  |
| `view.legal.can_road` | boolean | yes |  |  |
| `view.legal.can_roll` | boolean | yes |  |  |
| `view.legal.can_settlement` | boolean | yes |  |  |
| `view.legal.can_ship` | boolean | yes |  |  |
| `view.legal.can_work` | boolean | yes |  |  |
| `view.legal.choice` | object or null | no |  |  |
| `view.legal.choice.count` | integer | yes |  |  |
| `view.legal.choice.gold` | integer | no |  |  |
| `view.legal.choice.id` | integer | yes |  |  |
| `view.legal.choice.kind` | string | yes |  |  |
| `view.legal.choice.knight` | object or null | no |  |  |
| `view.legal.choice.knight.active` | boolean | yes |  |  |
| `view.legal.choice.knight.level` | integer | yes |  |  |
| `view.legal.choice.knight.promoted` | boolean | no |  |  |
| `view.legal.choice.knight.ready` | boolean | yes |  |  |
| `view.legal.choice.knight.seat` | integer | yes |  |  |
| `view.legal.choice.other` | integer | yes |  |  |
| `view.legal.choice.plain` | boolean | no |  |  |
| `view.legal.choice.resource` | string | no |  |  |
| `view.legal.choice.seat` | integer | yes |  |  |
| `view.legal.choice.sides` | array of array of integer | no |  |  |
| `view.legal.choice.spots` | array of integer | no |  |  |
| `view.legal.choice.track` | string | no |  |  |
| `view.legal.cities` | array of integer | yes |  |  |
| `view.legal.commerce` | object or null | no |  |  |
| `view.legal.commerce.can_boost` | boolean | yes |  |  |
| `view.legal.commerce.can_upgrade` | boolean | yes |  |  |
| `view.legal.commerce.drive_bandit` | boolean | no |  |  |
| `view.legal.commerce.drives` | array of integer | yes |  |  |
| `view.legal.commerce.steps` | array of object | yes |  |  |
| `view.legal.commerce.steps[].edge` | integer | yes |  |  |
| `view.legal.commerce.steps[].fresh` | boolean | no |  |  |
| `view.legal.commerce.steps[].gold` | integer | yes |  |  |
| `view.legal.commerce.steps[].mp` | integer | yes |  |  |
| `view.legal.commerce.steps[].to` | integer | yes |  |  |
| `view.legal.commerce.upgrade_cost` | array of integer or null | no |  |  |
| `view.legal.discard` | integer | yes |  |  |
| `view.legal.duel` | object or null | no |  |  |
| `view.legal.duel.can_cash` | boolean | yes |  |  |
| `view.legal.duel.can_send` | boolean | yes |  |  |
| `view.legal.duel.can_trade` | boolean | yes |  |  |
| `view.legal.duel.can_trade_all` | boolean | yes |  |  |
| `view.legal.duel.cash` | array of integer | no |  |  |
| `view.legal.duel.cost` | integer | yes |  |  |
| `view.legal.duel.send_to` | array of integer | yes |  |  |
| `view.legal.explorers` | object or null | no |  |  |
| `view.legal.explorers.can_crew` | boolean | yes |  |  |
| `view.legal.explorers.can_net` | boolean | yes |  |  |
| `view.legal.explorers.can_port` | boolean | yes |  |  |
| `view.legal.explorers.can_sell` | boolean | yes |  |  |
| `view.legal.explorers.can_settler` | boolean | yes |  |  |
| `view.legal.explorers.can_ship` | boolean | yes |  |  |
| `view.legal.explorers.crew_ports` | array of integer | yes |  |  |
| `view.legal.explorers.crew_ships` | array of integer | yes |  |  |
| `view.legal.explorers.fleet` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].boards` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].can_boost` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].can_chase` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].catches` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].deliver` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].deliver_spice` | boolean | yes |  |  |
| `view.legal.explorers.fleet[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].landings` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].left` | integer | yes |  |  |
| `view.legal.explorers.fleet[].loads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].loads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].loads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.fleet[].raids` | array of integer | yes |  |  |
| `view.legal.explorers.fleet[].reach` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].reach[].edge` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].explore` | boolean | no |  |  |
| `view.legal.explorers.fleet[].reach[].mp` | integer | yes |  |  |
| `view.legal.explorers.fleet[].reach[].tribute` | boolean | no |  |  |
| `view.legal.explorers.fleet[].ship` | integer | yes |  |  |
| `view.legal.explorers.fleet[].unloads` | array of object | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].cargo` | string | yes |  |  |
| `view.legal.explorers.fleet[].unloads[].vertex` | integer | yes |  |  |
| `view.legal.explorers.ports` | array of integer | yes |  |  |
| `view.legal.explorers.sales` | integer | yes |  |  |
| `view.legal.explorers.scrap` | boolean | no |  |  |
| `view.legal.explorers.settler_ports` | array of integer | yes |  |  |
| `view.legal.explorers.settler_ships` | array of integer | yes |  |  |
| `view.legal.explorers.ships` | array of integer | yes |  |  |
| `view.legal.fish_bridges` | array of integer | no |  |  |
| `view.legal.fish_buys` | array of string | yes |  |  |
| `view.legal.fish_cards` | array of string | no |  |  |
| `view.legal.fish_marches` | array of object | no |  |  |
| `view.legal.fish_marches[].far` | array of integer | yes |  |  |
| `view.legal.fish_marches[].foes` | array of integer | no |  |  |
| `view.legal.fish_marches[].from` | integer | yes |  |  |
| `view.legal.fish_marches[].near` | array of integer | yes |  |  |
| `view.legal.fish_prices` | map of integer | no |  |  |
| `view.legal.fish_roads` | array of integer | yes |  |  |
| `view.legal.fish_sails` | array of integer | no |  |  |
| `view.legal.fish_ships` | array of integer | no |  |  |
| `view.legal.fish_steal` | array of integer | yes |  |  |
| `view.legal.harbors` | array of integer | yes |  |  |
| `view.legal.knights` | object or null | no |  |  |
| `view.legal.knights.activate` | array of integer | yes |  |  |
| `view.legal.knights.can_activate` | boolean | yes |  |  |
| `view.legal.knights.can_promote` | boolean | yes |  |  |
| `view.legal.knights.can_recruit` | boolean | yes |  |  |
| `view.legal.knights.can_wall` | boolean | yes |  |  |
| `view.legal.knights.cards` | array of object | yes |  |  |
| `view.legal.knights.cards[].card` | string | yes |  |  |
| `view.legal.knights.cards[].needs` | string | yes |  |  |
| `view.legal.knights.cards[].ports` | array of integer | no |  |  |
| `view.legal.knights.cards[].spots` | array of integer | yes |  |  |
| `view.legal.knights.chase` | array of integer | yes |  |  |
| `view.legal.knights.chase_pirate` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders` | array of object | yes |  |  |
| `view.legal.knights.chase_raiders[].edges` | array of integer | yes |  |  |
| `view.legal.knights.chase_raiders[].from` | integer | yes |  |  |
| `view.legal.knights.improve` | array of string | yes |  |  |
| `view.legal.knights.improve_costs` | array of array of integer | yes |  |  |
| `view.legal.knights.moves` | array of object | yes |  |  |
| `view.legal.knights.moves[].foes` | array of integer | yes |  |  |
| `view.legal.knights.moves[].from` | integer | yes |  |  |
| `view.legal.knights.moves[].to` | array of integer | yes |  |  |
| `view.legal.knights.offers` | array of integer | yes |  |  |
| `view.legal.knights.promote` | array of integer | yes |  |  |
| `view.legal.knights.recruit` | array of integer | yes |  |  |
| `view.legal.knights.seen_cards` | array of string | no |  |  |
| `view.legal.knights.seen_hand` | array of integer or null | no |  |  |
| `view.legal.knights.walls` | array of integer | yes |  |  |
| `view.legal.pirate` | array of integer | yes |  |  |
| `view.legal.playable` | array of string | yes |  |  |
| `view.legal.rates` | array of integer | yes |  |  |
| `view.legal.repairs` | array of integer | yes |  |  |
| `view.legal.roads` | array of integer | yes |  |  |
| `view.legal.robber` | array of integer | yes |  |  |
| `view.legal.settlements` | array of integer | yes |  |  |
| `view.legal.ship_moves` | array of object | yes |  |  |
| `view.legal.ship_moves[].from` | integer | yes |  |  |
| `view.legal.ship_moves[].to` | array of integer | yes |  |  |
| `view.legal.ships` | array of integer | yes |  |  |
| `view.legal.siege` | object or null | no |  |  |
| `view.legal.siege.bound` | array of integer | yes |  |  |
| `view.legal.siege.marches` | array of object | yes |  |  |
| `view.legal.siege.marches[].far` | array of integer | yes |  |  |
| `view.legal.siege.marches[].foes` | array of integer | no |  |  |
| `view.legal.siege.marches[].from` | integer | yes |  |  |
| `view.legal.siege.marches[].near` | array of integer | yes |  |  |
| `view.legal.steal` | array of integer | yes |  |  |
| `view.legal.steal_cloth` | array of integer | yes |  |  |
| `view.legal.works` | array of string | yes |  |  |
| `view.log` | array of object | yes |  |  |
| `view.log[].args` | object | no |  |  |
| `view.log[].kind` | string | yes |  |  |
| `view.log[].n` | integer | yes |  |  |
| `view.log[].only` | array of integer | no |  |  |
| `view.log[].private` | object | no |  |  |
| `view.log[].seat` | integer | yes |  |  |
| `view.log[].v` | integer | yes |  |  |
| `view.longest_road` | integer | yes |  |  |
| `view.map` | object or null | no |  |  |
| `view.map.army` | boolean | yes |  |  |
| `view.map.bandit` | boolean | yes |  |  |
| `view.map.bonus` | integer | yes |  |  |
| `view.map.id` | string | yes |  |  |
| `view.map.pirate` | boolean | yes |  |  |
| `view.map.route` | boolean | yes |  |  |
| `view.options` | object | yes |  |  |
| `view.options.board` | string | yes |  |  |
| `view.options.building` | boolean | yes |  |  |
| `view.options.cities` | boolean | yes |  |  |
| `view.options.discard_limit` | integer | yes |  |  |
| `view.options.duel` | boolean | yes |  |  |
| `view.options.events` | boolean | yes |  |  |
| `view.options.fixed` | boolean | yes |  |  |
| `view.options.friendly_robber` | boolean | yes |  |  |
| `view.options.paired` | boolean | yes |  |  |
| `view.options.ports` | boolean | yes |  |  |
| `view.options.same_dice` | boolean | yes |  |  |
| `view.options.scenarios` | array of string | no |  |  |
| `view.options.sea` | string | yes |  |  |
| `view.options.takebacks` | string | yes |  |  |
| `view.options.win_points` | integer | yes |  |  |
| `view.paired` | boolean | yes |  |  |
| `view.phase` | string | yes |  |  |
| `view.pieces` | object | yes |  |  |
| `view.pieces.bridges` | integer | yes |  |  |
| `view.pieces.cities` | integer | yes |  |  |
| `view.pieces.roads` | integer | yes |  |  |
| `view.pieces.settlements` | integer | yes |  |  |
| `view.pieces.ships` | integer | yes |  |  |
| `view.pieces.walls` | integer | yes |  |  |
| `view.players` | array of object | yes |  |  |
| `view.players[].auto` | boolean | yes |  |  |
| `view.players[].boot` | boolean | no |  |  |
| `view.players[].bot` | boolean | yes |  |  |
| `view.players[].bridges` | integer | no |  |  |
| `view.players[].cards` | integer | yes |  |  |
| `view.players[].cities` | integer | yes |  |  |
| `view.players[].cloth` | integer | no |  |  |
| `view.players[].color` | integer | yes |  |  |
| `view.players[].crews` | integer | no |  |  |
| `view.players[].dev` | array of object | no |  |  |
| `view.players[].dev[].kind` | string | yes |  |  |
| `view.players[].dev[].turn` | integer | yes |  |  |
| `view.players[].dev_count` | integer | yes |  |  |
| `view.players[].discard` | integer | yes |  |  |
| `view.players[].finds` | integer | no |  |  |
| `view.players[].fish` | array of integer | no |  |  |
| `view.players[].fish_count` | integer | no |  |  |
| `view.players[].gold` | integer | no |  |  |
| `view.players[].hand` | array of integer or null | no |  |  |
| `view.players[].hand_limit` | integer | yes |  |  |
| `view.players[].harbors` | array of string | no |  |  |
| `view.players[].honors` | array of string | no |  |  |
| `view.players[].knights` | integer | yes |  |  |
| `view.players[].lairs` | integer | no |  |  |
| `view.players[].lances` | integer | no |  |  |
| `view.players[].levels` | array of integer | no |  |  |
| `view.players[].name` | string | yes |  |  |
| `view.players[].points` | integer | yes |  |  |
| `view.players[].poor` | boolean | no |  |  |
| `view.players[].port_points` | integer | no |  |  |
| `view.players[].ports` | integer | no |  |  |
| `view.players[].prisoners` | integer | no |  |  |
| `view.players[].progress` | array of string | no |  |  |
| `view.players[].progress_count` | integer | no |  |  |
| `view.players[].road_length` | integer | yes |  |  |
| `view.players[].roads` | integer | yes |  |  |
| `view.players[].seat` | integer | yes |  |  |
| `view.players[].settlements` | integer | yes |  |  |
| `view.players[].settlers` | integer | no |  |  |
| `view.players[].ships` | integer | yes |  |  |
| `view.players[].strength` | integer | no |  |  |
| `view.players[].tokens` | integer | no |  |  |
| `view.players[].trade_tokens` | integer | no |  |  |
| `view.players[].user_id` | integer | yes |  |  |
| `view.players[].villages` | array of integer | no |  |  |
| `view.players[].warships` | integer | no |  |  |
| `view.players[].wealthiest` | boolean | no |  |  |
| `view.players[].work` | string | no |  |  |
| `view.players[].work_level` | integer | no |  |  |
| `view.ports_holder` | integer | yes |  |  |
| `view.resources` | array of string | yes |  |  |
| `view.rolled` | boolean | yes |  |  |
| `view.ship_moved` | boolean | yes |  |  |
| `view.siege` | object or null | no |  |  |
| `view.siege.assault` | object or null | no |  |  |
| `view.siege.assault.dice` | array of integer | yes |  |  |
| `view.siege.assault.hit` | array of integer | yes |  |  |
| `view.siege.assault.rolled` | array of integer | yes |  |  |
| `view.siege.bribe` | object or null | no |  |  |
| `view.siege.bribe.carry` | integer | yes |  |  |
| `view.siege.bribe.from` | array of integer | yes |  |  |
| `view.siege.bribe.left` | integer | yes |  |  |
| `view.siege.bribe.seat` | integer | yes |  |  |
| `view.siege.bribe.to` | array of integer | yes |  |  |
| `view.siege.camps` | array of integer | yes |  |  |
| `view.siege.coast` | array of integer | yes |  |  |
| `view.siege.fallen` | array of integer | no |  |  |
| `view.siege.knights` | array of object | yes |  |  |
| `view.siege.knights[].active` | boolean | yes |  |  |
| `view.siege.knights[].edge` | integer | yes |  |  |
| `view.siege.knights[].level` | integer | yes |  |  |
| `view.siege.knights[].promoted` | boolean | no |  |  |
| `view.siege.knights[].ready` | boolean | yes |  |  |
| `view.siege.knights[].seat` | integer | yes |  |  |
| `view.siege.marching` | boolean | no |  |  |
| `view.siege.moved` | array of integer | no |  |  |
| `view.siege.spurred` | boolean | no |  |  |
| `view.siege.supply` | integer | yes |  |  |
| `view.siege.taken` | array of integer | no |  |  |
| `view.siege.used` | array of string | yes |  |  |
| `view.steal_by` | string | no |  |  |
| `view.trade` | object or null | yes |  |  |
| `view.trade.from` | integer | yes |  |  |
| `view.trade.give` | array of integer | yes |  |  |
| `view.trade.give_gold` | integer | no |  |  |
| `view.trade.id` | integer | yes |  |  |
| `view.trade.lapsed` | boolean | no |  |  |
| `view.trade.passed` | array of integer | no |  |  |
| `view.trade.responses` | array of object | yes |  |  |
| `view.trade.responses[].answer` | string | yes |  |  |
| `view.trade.responses[].give` | array of integer | yes |  |  |
| `view.trade.responses[].give_gold` | integer | no |  |  |
| `view.trade.responses[].want` | array of integer | yes |  |  |
| `view.trade.responses[].want_gold` | integer | no |  |  |
| `view.trade.until` | integer | no |  |  |
| `view.trade.want` | array of integer | yes |  |  |
| `view.trade.want_gold` | integer | no |  |  |
| `view.trade_ms` | integer | no |  |  |
| `view.trains` | object or null | no |  |  |
| `view.trains.barred` | integer | no |  |  |
| `view.trains.bids` | array of object | no |  |  |
| `view.trains.bids[].edge` | integer | yes |  |  |
| `view.trains.bids[].seat` | integer | yes |  |  |
| `view.trains.bids[].votes` | integer | yes |  |  |
| `view.trains.cards` | array of string | no |  |  |
| `view.trains.due` | array of integer | no |  |  |
| `view.trains.earned` | boolean | no |  |  |
| `view.trains.starts` | array of integer | yes |  |  |
| `view.trains.supply` | integer | yes |  |  |
| `view.trains.trains` | array of object | yes |  |  |
| `view.trains.trains[].edges` | array of integer | yes |  |  |
| `view.trains.trains[].front` | integer | yes |  |  |
| `view.trains.trains[].start` | integer | yes |  |  |
| `view.turn` | integer | yes |  |  |
| `view.turn_no` | integer | yes |  |  |
| `view.version` | integer | yes |  |  |
| `view.winner` | integer | yes |  |  |
| `view.winners` | array of integer | no |  |  |
| `view.works` | array of object | no |  |  |
| `view.works[].cost` | array of integer | yes |  |  |
| `view.works[].id` | string | yes |  |  |
| `view.works[].level` | integer | yes |  |  |
| `view.works[].owner` | integer | yes |  |  |
| `view.you` | integer | yes |  |  |

### POST /api/games/{game_id}/takeback/answer

Allow or refuse a take-back

The host's answer to the take-back a player asked for (takeback.request on the game).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`answer_takeback`](mcp.md#answer_takeback) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `allow` | boolean | yes |  | true makes the take-back; false refuses it. The player who asked may refuse their own, to withdraw it. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### POST /api/games/{game_id}/takebacks

Choose who may take back moves

The host sets what players other than the host may do about take-backs. A person playing alone against bots may always.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_takebacks`](mcp.md#set_takebacks) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `takebacks` | string | yes | one of `off`, `request`, `free` | What players other than the host may do: off, never; request, ask the host each time; free, undo and redo as they like. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |

### GET /api/games/{game_id}/theory

Read strategy for a game

The strategy notes that fit this game's map and expansions, to teach the player or to answer why: without section the list of sections, with one its text. Use it when the player asks to learn, not on every move.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_theory`](mcp.md#game_theory) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |
| `section` | query | string | no |  | The section to read, by its name in sections. Left out, only the names come back. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `section` | string | no |  |  |
| `sections` | array of string | yes |  | What there is to read for this game. |
| `text` | string | no |  | The section, as Markdown. |

### POST /api/games/{game_id}/undo

Take back the latest move

Put the game back to before its latest move, whoever made it. The host, an admin, and a person playing alone against bots may always; other players as the game's takebacks option says: free does it, request asks the host (requested is then true), off refuses. Bots wait afterwards until a person moves or POST /api/games/{game_id}/resume.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`game_undo`](mcp.md#game_undo) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `game_id` | path | string | yes |  | The game's id, from GET /api/games. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game` | [`Game`](#game) | yes |  |  |
| `requested` | boolean | yes |  | true when the take-back waits for the host, who has been asked; false when it was made. |

## Instances

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/owner/control`](#post-apiownercontrol) | Go back to the Instances screen | browser session only, the owner |
| GET | [`/api/owner/instances`](#get-apiownerinstances) | Every instance | browser session or API key, admins |
| POST | [`/api/owner/instances`](#post-apiownerinstances) | Create an instance | browser session or API key, admins |
| POST | [`/api/owner/instances/legacy-credentials/end`](#post-apiownerinstanceslegacy-credentialsend) | Stop credentials from before instances working | browser session only, the owner |
| GET | [`/api/owner/instances/{iid}/accounts`](#get-apiownerinstancesiidaccounts) | An instance's accounts | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/admins`](#post-apiownerinstancesiidadmins) | Appoint or remove an instance admin | browser session or API key, admins |
| POST | [`/api/owner/instances/{iid}/archive`](#post-apiownerinstancesiidarchive) | Archive an instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/auth-overrides`](#post-apiownerinstancesiidauth-overrides) | Tighten sign-in for one instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/enter`](#post-apiownerinstancesiidenter) | Go into an instance as its owner | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/export`](#post-apiownerinstancesiidexport) | Download one instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/limits`](#post-apiownerinstancesiidlimits) | Set an instance's limits | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/plays-with`](#post-apiownerinstancesiidplays-with) | Choose who an instance plays with | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/rename`](#post-apiownerinstancesiidrename) | Rename an instance | browser session or API key, admins |
| POST | [`/api/owner/instances/{iid}/restore`](#post-apiownerinstancesiidrestore) | Bring an archived instance back | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/users/{user_id}/move`](#post-apiownerinstancesiidusersuser_idmove) | Move an account to another instance | browser session or API key, admins |
| GET | [`/api/owner/storage`](#get-apiownerstorage) | The disk, and each instance's share | browser session only, the owner |

### POST /api/owner/control

Go back to the Instances screen

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### GET /api/owner/instances

Every instance

Every instance, for the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `instances` | array of [`Instance`](#instance) | yes |  |  |
| `legacy_credentials` | boolean | yes |  | Links, keys and browsers from before instances still work in the instance they were moved into. |
| `legacy_instance` | string | no |  | The instance they work in. |
| `legacy_used_30d` | integer or null | no |  | How many of them were used in the last 30 days: sessions, keys and links, each counted once. Only while they still work. |

### POST /api/owner/instances

Create an instance

Makes an instance and its first instance admin, and answers that admin's one-use login link. For the owner's session in control, or a service account's admin key in control (ProjectPortal's); a key also gets portal_key, an admin key for a service account of the same name inside the new instance, lasting as long as the calling key.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `admin_name` | string | no | at most 80 characters | Name of its first instance admin. Defaults to Instance admin. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters | The instance's name. Only the owner sees it. |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `admin_user_id` | integer | yes |  |  |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `iid` | string | yes |  |  |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `portal_key` | [`NewAPIKey`](#newapikey) or null | no |  | Only when a control key made the instance: an admin key, shown only now, for a service account of the same name inside it. |
| `unlimited` | boolean | yes |  |  |

### POST /api/owner/instances/legacy-credentials/end

Stop credentials from before instances working

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/instances/{iid}/accounts

An instance's accounts

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `users` | array of [`User`](#user) | yes |  |  |

### POST /api/owner/instances/{iid}/admins

Appoint or remove an instance admin

Makes an account of an instance its instance admin (on: true), or an admin again (on: false). For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  | true makes the account an instance admin; false makes it an admin. |
| `user_id` | integer | yes | at least 1 |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/archive

Archive an instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/auth-overrides

Tighten sign-in for one instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `api_keys_off` | boolean | no |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `invite_links_off` | boolean | no |  |  |
| `passwords_off` | boolean | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/enter

Go into an instance as its owner

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/export

Download one instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `include_key` | boolean | no |  | Put the instance's own key in the file, so it opens without this container. Never secret.key. |

**Reply 200**: Success

Text, as `application/gzip`.

### POST /api/owner/instances/{iid}/limits

Set an instance's limits

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `max_accounts` | integer | yes | at least 0 | Accounts allowed. 0 uses the server's default. |
| `requests_per_minute` | integer | yes | at least 0 | Requests per minute. 0 uses the server's default. |
| `storage_bytes` | integer | yes | at least 0 | File bytes allowed. 0 uses the server's default. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/plays-with

Choose who an instance plays with

Makes this instance and the ones listed one group, whose players share tables, chat, direct messages and the list of people without being told they are in different instances. The list is the whole group: one listed that was in another group moves to this one, and any left out of the old group stay together without this one. Players who no longer play together leave each other's tables at once: a bot takes their seat in a game being played. Accounts and settings are never shared.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `iids` | array of string | yes |  | The other instances it plays with, all of them. Empty: it plays on its own. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `plays_with` | array of string | yes |  | The other instances it now plays with. |

### POST /api/owner/instances/{iid}/rename

Rename an instance

Renames an instance. For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/restore

Bring an archived instance back

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/users/{user_id}/move

Move an account to another instance

Moves one account of instance iid, with everything it made, into instance to_iid of this container, in one step: the export and import of an account's data, inside the server, with no size cap. Records get new ids, names clash by on_name_clash, files are sealed again under the target's keys. Without into_user_id the move creates the receiving account; unless keep_source, the source account is deleted once the move has committed. 404 for an instance or account that is not there; 400 when to_iid is iid; 503 instance_offline, 410 instance_purged or 409 for an archived instance; 409 owner_seat for an owner seat, 409 for a service account, 409 instance_full past the target's max_accounts, 409 for a username the target already has; 413 instance_quota past its storage. For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 409, 410, 413, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |
| `user_id` | path | integer | yes | at least 1 | The account to move, in instance iid. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dry_run` | boolean | no |  | true runs the whole move and keeps nothing: nothing is created, imported or deleted. |
| `into_user_id` | integer | no |  | An account of to_iid to merge into. Left out, the move creates one with the source's display name, role, expiry and username. |
| `keep_source` | boolean | no |  | true leaves the source account where it is; by default it is deleted once the move has committed. |
| `on_name_clash` | string | no |  | A record whose name the receiving account already has: suffix (the default), merge or skip, as the import's. |
| `to_iid` | string | yes |  | The instance it moves to, another of this container's. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created` | boolean | yes |  | true when the move made the receiving account (or would have, on a dry run). |
| `dry_run` | boolean | yes |  |  |
| `not_transferred` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record that did not move, and why. |
| `parts` | array of [`TransferPart`](#transferpart) | yes |  | What each part imported, in the order the app registered them. |
| `source_deleted` | boolean | yes |  | false with keep_source, on a dry run, or when the delete after the move failed: then the account is in both instances until it is deleted. |
| `user_id` | integer | yes |  | The receiving account in to_iid; 0 on a dry run that would have created one. |

### GET /api/owner/storage

The disk, and each instance's share

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disk_free_bytes` | integer | no |  | Left out where the system will not say. |
| `disk_total_bytes` | integer | no |  | Left out where the system will not say. |
| `instances` | array of object | yes |  |  |
| `instances[].bytes` | integer | yes |  | Everything in the instance's folder: database, files and log. |
| `instances[].iid` | string | yes |  |  |

## Schemas

The shapes the routes above refer to by name.

### APIKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes |  |  |

### AdminGame

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `actor` | integer | yes |  | The seat that has to act now, or -1 before the game starts. |
| `created_at` | string (date-time) | yes |  |  |
| `host_id` | integer | yes |  |  |
| `id` | string | yes |  |  |
| `last_move_at` | string (date-time) | yes |  | When the game last changed. |
| `max_players` | integer | yes |  |  |
| `may_admin` | boolean | yes |  | Whether you have an admin's powers at this table. |
| `name` | string | yes |  |  |
| `options` | object | yes |  | House settings: board size (standard, large or huge), sea (a sea map's id, empty for the base game), win_points, discard_limit, friendly_robber, paired, building (special building phase), fixed (beginner board), cities, ports (harbor masters award), events (event deck in place of dice), duel (Catan for Two, with neutral colors and trade tokens), scenario (fishing, rivers, trains, barbarians, commerce, land_ho, pirate_lairs, fish_for_catan, spices_for_catan, explorers_and_pirates, or empty), takebacks (what players other than the host may undo: off, request or free) and same_dice (a roll or draw made again after an undo comes out the same). |
| `options.board` | string | yes |  |  |
| `options.building` | boolean | yes |  |  |
| `options.cities` | boolean | yes |  |  |
| `options.discard_limit` | integer | yes |  |  |
| `options.duel` | boolean | yes |  |  |
| `options.events` | boolean | yes |  |  |
| `options.fixed` | boolean | yes |  |  |
| `options.friendly_robber` | boolean | yes |  |  |
| `options.paired` | boolean | yes |  |  |
| `options.ports` | boolean | yes |  |  |
| `options.same_dice` | boolean | yes |  |  |
| `options.scenarios` | array of string | no |  |  |
| `options.sea` | string | yes |  |  |
| `options.takebacks` | string | yes |  |  |
| `options.win_points` | integer | yes |  |  |
| `phase` | string | yes |  | What the game is waiting for (roll, main, discard, ...), or empty before it starts. |
| `seats` | array of object | yes |  |  |
| `seats[].bot` | boolean | no |  |  |
| `seats[].color` | integer | yes |  |  |
| `seats[].human` | integer | no |  |  |
| `seats[].joined_at` | string (date-time) | yes |  |  |
| `seats[].name` | string | yes |  |  |
| `seats[].pace_ms` | integer or null | no |  |  |
| `seats[].user_id` | integer | yes |  |  |
| `status` | string | yes | one of `lobby`, `playing`, `finished` |  |
| `takeback` | object or null | no |  | Take-backs, once the game is dealt: whether a move can be undone or redone now, whether the bots wait after one, and a player's take-back waiting for the host. |
| `takeback.bot_waiting` | boolean | yes |  | A bot would move now but for held: POST /api/games/{game_id}/resume lets it. |
| `takeback.can_redo` | boolean | yes |  | A move was taken back and can be put back: any new move clears it. |
| `takeback.can_undo` | boolean | yes |  | There is a move to take back. |
| `takeback.held` | boolean | yes |  | The bots wait after a take-back until a person moves or someone resumes them. |
| `takeback.request` | object or null | no |  | A take-back waiting for the host to allow or refuse it. |
| `takeback.request.at` | string (date-time) | yes |  |  |
| `takeback.request.kind` | string | yes | one of `undo`, `redo` |  |
| `takeback.request.name` | string | yes |  |  |
| `takeback.request.seat` | integer | yes |  | The seat that asked. |
| `takeback.request.user_id` | integer | yes |  |  |
| `turn_no` | integer | yes |  | The turn the game is in: 0 until the game starts, and during setup. |
| `updated_at` | string (date-time) | yes |  |  |
| `version` | integer | yes |  | The rules state's version: 0 until the game starts. |

### AgentKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `api_doc_url` | string | no |  | The API reference as Markdown; read it with the same Authorization header. |
| `base_url` | string | yes |  | This server's address. Every route in the API reference is under it. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `credential` | string | yes |  | Shown in this response only, and never recoverable. |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoke_url` | string | yes |  | POST here with the new key, body {}, to revoke it when the job is done. |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `usage` | string | yes |  |  |
| `user_id` | integer | yes |  |  |

### BulkReply

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `done` | integer | yes |  | How many items worked. |
| `failed` | integer | yes |  | How many did not. |
| `results` | array of [`BulkResult`](#bulkresult) | yes |  | One per item, in the order they were sent. |

### BulkResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `error` | string | no |  | When it failed: the route's words for why. |
| `index` | integer | yes |  | The item's place in items, from 0. |
| `ok` | boolean | yes |  |  |
| `reply` | object | no |  | When it worked: the route's own reply, if it has one. |
| `request_id` | string | no |  | On a 5xx: the reference that finds this failure in the log. |
| `status` | integer | no |  | When it failed: the status the route would have answered. |

### Conversation

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes |  |  |
| `last_at` | string (date-time) or null | yes |  | When the newest message was sent. |
| `last_text` | string | yes |  | The start of the newest message. |
| `unread` | integer | yes |  | Messages from the other person you have not read, up to 100. |
| `with` | [`Person`](#person) | yes |  |  |

### Error

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | no | one of `not_authenticated`, `not_admin`, `view_only`, `session_only`, `owner_required`, `owner_protected`, `key_minting_off`, `service_account`, `not_found`, `invalid`, `conflict`, `rate_limited`, `forbidden`, `bad_bundle`, `format_unsupported`, `app_mismatch`, `unknown_part`, `too_large`, `maintenance` | On a 4xx: why, for a program to branch on (error is for a person). The list is closed. |
| `error` | string | yes |  |  |
| `field` | string | no |  | On a 400 about one field: its name. |
| `request_id` | string | no |  | On a 5xx: the reference that finds this failure in the log. |

### File

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### Game

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `host_id` | integer | yes |  |  |
| `id` | string | yes |  |  |
| `max_players` | integer | yes |  |  |
| `may_admin` | boolean | yes |  | Whether you have an admin's powers at this table. |
| `name` | string | yes |  |  |
| `options` | object | yes |  | House settings: board size (standard, large or huge), sea (a sea map's id, empty for the base game), win_points, discard_limit, friendly_robber, paired, building (special building phase), fixed (beginner board), cities, ports (harbor masters award), events (event deck in place of dice), duel (Catan for Two, with neutral colors and trade tokens), scenario (fishing, rivers, trains, barbarians, commerce, land_ho, pirate_lairs, fish_for_catan, spices_for_catan, explorers_and_pirates, or empty), takebacks (what players other than the host may undo: off, request or free) and same_dice (a roll or draw made again after an undo comes out the same). |
| `options.board` | string | yes |  |  |
| `options.building` | boolean | yes |  |  |
| `options.cities` | boolean | yes |  |  |
| `options.discard_limit` | integer | yes |  |  |
| `options.duel` | boolean | yes |  |  |
| `options.events` | boolean | yes |  |  |
| `options.fixed` | boolean | yes |  |  |
| `options.friendly_robber` | boolean | yes |  |  |
| `options.paired` | boolean | yes |  |  |
| `options.ports` | boolean | yes |  |  |
| `options.same_dice` | boolean | yes |  |  |
| `options.scenarios` | array of string | no |  |  |
| `options.sea` | string | yes |  |  |
| `options.takebacks` | string | yes |  |  |
| `options.win_points` | integer | yes |  |  |
| `seats` | array of object | yes |  |  |
| `seats[].bot` | boolean | no |  |  |
| `seats[].color` | integer | yes |  |  |
| `seats[].human` | integer | no |  |  |
| `seats[].joined_at` | string (date-time) | yes |  |  |
| `seats[].name` | string | yes |  |  |
| `seats[].pace_ms` | integer or null | no |  |  |
| `seats[].user_id` | integer | yes |  |  |
| `status` | string | yes | one of `lobby`, `playing`, `finished` |  |
| `takeback` | object or null | no |  | Take-backs, once the game is dealt: whether a move can be undone or redone now, whether the bots wait after one, and a player's take-back waiting for the host. |
| `takeback.bot_waiting` | boolean | yes |  | A bot would move now but for held: POST /api/games/{game_id}/resume lets it. |
| `takeback.can_redo` | boolean | yes |  | A move was taken back and can be put back: any new move clears it. |
| `takeback.can_undo` | boolean | yes |  | There is a move to take back. |
| `takeback.held` | boolean | yes |  | The bots wait after a take-back until a person moves or someone resumes them. |
| `takeback.request` | object or null | no |  | A take-back waiting for the host to allow or refuse it. |
| `takeback.request.at` | string (date-time) | yes |  |  |
| `takeback.request.kind` | string | yes | one of `undo`, `redo` |  |
| `takeback.request.name` | string | yes |  |  |
| `takeback.request.seat` | integer | yes |  | The seat that asked. |
| `takeback.request.user_id` | integer | yes |  |  |
| `updated_at` | string (date-time) | yes |  |  |

### GameBrief

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `answers` | array of string | no |  | What each player said to it. |
| `board` | array of string | no |  | Every tile, and the buildings at its corners. |
| `cards` | array of string | no |  | Development or progress cards held. |
| `game_id` | string | yes |  |  |
| `hand` | string | no |  |  |
| `moves` | array of object | yes |  | Every open move, for game_move. Empty when the player has none. |
| `moves[].more` | integer | no |  | How many options were left out. |
| `moves[].needs` | string | no |  | What to fill in yourself. |
| `moves[].options` | array of object | no |  | Send the type with one option's fields. |
| `moves[].options[].answer` | string | no |  | accept, decline, counter, pay or harbor. |
| `moves[].options[].at` | string | no |  | Where, by the tiles it touches: mountains 8 + hills 5. Or as the option says it (north, toward forest 3), or a board index, as in corner 16, side 40 or hex 7. |
| `moves[].options[].card` | string | no |  | A development or progress card, by name. |
| `moves[].options[].cargo` | string | no |  | What is loaded or unloaded. |
| `moves[].options[].dice` | string | no |  | Two dice, 1 to 6, the red one first: 3 and 5. |
| `moves[].options[].fish` | string | no |  | What the fish buy. |
| `moves[].options[].from` | string | no |  | Where the piece moved stands now, named as at is. |
| `moves[].options[].give` | string | no |  | Cards you give, as in 2 brick, 1 wool. Gold counts too, in a game that has it. |
| `moves[].options[].note` | string | no |  | What it is worth or costs. Not sent back. |
| `moves[].options[].other` | string | no |  | The second place, for a card that takes two. |
| `moves[].options[].player` | string | no |  | The other player, by name, or a neutral color. |
| `moves[].options[].resource` | string | no |  | A resource or commodity, by name. |
| `moves[].options[].resource2` | string | no |  | The second resource, for a card that takes two. |
| `moves[].options[].ship` | string | no |  | Which ship, as in ship 3. |
| `moves[].options[].take` | string | no |  | What is taken, where the option says. |
| `moves[].options[].track` | string | no |  | science, trade or politics. |
| `moves[].options[].want` | string | no |  | Cards you get, as give. |
| `moves[].options[].work` | string | no |  | A great work, by name. |
| `moves[].say` | string | yes |  | What it does. |
| `moves[].type` | string | yes |  | The type to send. |
| `name` | string | yes |  |  |
| `news` | array of string | yes |  | What happened, oldest first. |
| `offer` | string | no |  | The open trade offer. |
| `pieces` | array of string | no |  | Where the player's buildings stand. |
| `players` | array of object | no |  |  |
| `players[].name` | string | yes |  |  |
| `players[].points` | integer | yes |  | Points as this player may know them. |
| `players[].say` | string | yes |  | Their cards, knights, road and awards. |
| `say` | string | yes |  | What the game waits for. |
| `status` | string | yes | one of `lobby`, `playing`, `finished` |  |
| `stopped` | string | no |  | Why the later moves sent were not made. |
| `table` | array of string | no |  | The bandit, and what else moves on its own. |
| `version` | integer | yes |  | Send as since to hear only what is new. |
| `you` | string | no |  | The player's name in this game. |
| `your_move` | boolean | yes |  | Whether the game waits on the player. |

### IPNames

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `names` | array of object | yes |  |  |
| `names[].created_at` | string (date-time) | yes |  |  |
| `names[].name` | string | yes |  |  |
| `names[].target` | string | yes |  |  |

### Instance

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accounts` | integer or null | yes |  | Accounts in the instance, its owner seat left out. null when it is not active. |
| `archived_at` | string (date-time) or null | yes |  |  |
| `auth_overrides` | object | yes |  |  |
| `auth_overrides.api_keys_off` | boolean | no |  |  |
| `auth_overrides.invite_links_off` | boolean | no |  |  |
| `auth_overrides.passwords_off` | boolean | no |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `iid` | string | yes |  |  |
| `limits` | object | yes |  |  |
| `limits.max_accounts` | integer | yes | at least 0 | Accounts allowed. 0 uses the server's default. |
| `limits.requests_per_minute` | integer | yes | at least 0 | Requests per minute. 0 uses the server's default. |
| `limits.storage_bytes` | integer | yes | at least 0 | File bytes allowed. 0 uses the server's default. |
| `name` | string | yes |  |  |
| `number` | integer | no |  | A small number of the instance's own, never reused. |
| `play_group` | string | no |  | The same for every instance whose players see and play with each other. Absent when it plays on its own. |
| `status` | string | yes |  |  |

### InviteLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_by` | integer | yes |  |  |
| `created_by_name` | string | no |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `label` | string | yes |  |  |
| `live` | boolean | yes |  |  |
| `max_uses` | integer | yes |  |  |
| `remaining` | integer | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `role` | string | yes | one of `user`, `viewer` | The role each person who joins gets. |
| `used` | integer | yes |  |  |

### Job

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `interrupted` | boolean | yes |  |  |
| `interval_seconds` | integer | yes |  |  |
| `last_error` | string | no |  |  |
| `last_finished` | string (date-time) | no |  |  |
| `last_note` | string | no |  |  |
| `last_ok` | boolean or null | no |  |  |
| `last_started` | string (date-time) | no |  |  |
| `name` | string | yes |  |  |
| `next_due` | string (date-time) | yes |  |  |
| `running` | boolean | yes |  |  |
| `runs` | integer | yes |  |  |

### Joined

One of these:

1. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

2. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `two_factor` | boolean | yes |  |  |

### LogDay

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `date` | string | yes |  |  |
| `entries` | array of object | yes |  |  |
| `next` | integer or null | yes |  |  |

### LogDays

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | array of object | yes |  |  |
| `dropped` | integer | yes |  |  |
| `settings` | object or null | yes |  | config.yaml's logs settings, for the owner only; null for an instance admin. |
| `total_bytes` | integer | yes |  |  |

### LoginLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `last_used_at` | string (date-time) or null | yes |  |  |
| `max_uses` | integer | yes |  | Sign-ins it allows. 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `uses` | integer | yes |  | Sign-ins so far. |

### Maintenance

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes | one of `maintenance` |  |
| `error` | string | yes |  |  |
| `maintenance` | string | yes | one of `read_only`, `full` |  |

### Me

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `announcement` | string | yes |  | server.announcement. Empty when there is none. |
| `api_doc_url` | string | yes |  | Where to read the API reference as a page for people: config/api.md in app.repo, or /docs/api when there is no repo. |
| `api_key_id` | string | no |  | API keys only. |
| `api_key_name` | string | no |  | API keys only. |
| `api_keys_enabled` | boolean | yes |  |  |
| `auth` | string | yes |  |  |
| `authenticated` | boolean | yes |  |  |
| `avatar` | object or null | yes |  | Your avatar; null shows your initials. |
| `avatar.color` | integer | yes |  | Background color: an index into the page's palette of 12. |
| `avatar.emoji` | string | no |  | One emoji, for kind emoji. |
| `avatar.icon` | string | no |  | A Bootstrap icon name without bi-, for kind icon. |
| `avatar.image` | integer | no |  | For kind image: the picture's version, part of its address. |
| `avatar.kind` | string | yes | one of `icon`, `emoji`, `image` |  |
| `capabilities` | array of string | yes |  | The optional parts of that contract this app has on now: viewer_role, account_expiry, key_minting, invite_links, key_sign_in, service_accounts, key_grants, error_codes, key_rotation, admin_sessions, owner_sign_in, user_theme, instances, instance_admin_sign_in, user_data_copy, view_links, user_data_mirror, account_transfer, account_move. |
| `contract` | integer | yes |  | Which version of the portal contract this app speaks: the Portal contract section of the webserver skills' SKILL.md. |
| `csrf_token` | string | no |  | Browser sessions only. |
| `description` | string | yes |  | app.description. Empty when there is none. |
| `display_name` | string | yes |  |  |
| `files_enabled` | boolean | yes |  | files.enabled: whether the Files screen and routes are on. |
| `game_layout` | object or null | yes |  | Where you put the table screen's panels (see POST /api/account/layout). null: the default arrangement. |
| `has_password` | boolean | yes |  |  |
| `has_pin` | boolean | yes |  |  |
| `id` | integer | yes |  |  |
| `instance` | object or null | no |  | The instance this credential belongs to. Absent in control. |
| `instance.id` | string | yes |  |  |
| `instance.name` | string | no |  | The owner's name for it: for the owner only. |
| `invite_links_enabled` | boolean | yes |  | Whether invite links are on. |
| `is_owner` | boolean | yes |  |  |
| `key` | [`MeKey`](#mekey) | no |  | API keys only: what this key may do. |
| `kind` | string | yes | one of `person`, `service`, `owner` | person, or service for an account that only has API keys and is never signed into (ProjectPortal's own). |
| `login_link` | [`LoginLink`](#loginlink) or null | yes |  | Your own live login link, or null. |
| `logs_enabled` | boolean | yes |  |  |
| `logs_ui_clicks` | boolean | yes |  |  |
| `maintenance` | string | yes | one of `none`, `read_only`, `full` |  |
| `may_mint_keys` | boolean | no |  | API keys only: whether this key may make keys for other accounts. |
| `mcp_doc_url` | string | yes |  | Where to read the MCP tools as a page for people: config/mcp.md in app.repo, or /docs/mcp when there is no repo. |
| `mcp_enabled` | boolean | yes |  | server.mcp: whether POST /mcp answers. |
| `mcp_url` | string | yes |  | Where to read the MCP reference: config/mcp.json in app.repo, or /api/mcp.json when there is no repo. Only with server.mcp on. |
| `openapi_url` | string | yes |  | Where to read this API's reference: config/api.json in app.repo, or /api/api.json when there is no repo. |
| `owner` | boolean | yes |  | Whether this is the owner's account: the same as is_owner, under portal contract v3's name. |
| `pace_ms` | integer | yes |  | How long each computer move is shown at your tables, in milliseconds (POST /api/account/pace). |
| `password_blocked` | boolean | yes |  |  |
| `passwords_enabled` | boolean | yes |  |  |
| `possible_offers_only` | boolean | yes |  | Whether bots offer you only trades you have the cards for (POST /api/account/bot-offers). true unless you turned it off. |
| `repo` | string | yes |  | app.repo without a trailing / or .git: where the source lives. Empty when it is not set. |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` | The effective role: never higher than an API key's own. A viewer may read, and change nothing. |
| `scope` | string | yes |  | c for the owner's control session, else the id of the instance this credential belongs to. |
| `shortcuts` | map of string | yes |  | The keyboard shortcuts you changed, by action. Mod is Cmd on a Mac and Ctrl elsewhere. |
| `show_about` | boolean | yes |  | app.show_about: whether the menu has About. |
| `skill` | string | no |  | The webserver skill this app was scaffolded from (go-webserver or python-webserver), from its .skill-origin.yaml. Absent when that is not known. |
| `skill_commit` | string | no |  | The skill's commit this app was scaffolded from or last upgraded to, from its .skill-origin.yaml. Absent when that is not known. |
| `theme_id` | string | yes |  | The theme you use. Empty: the first. |
| `themes` | array of [`Theme`](#theme) or null | yes |  | Your themes (see the Theme schema): your own list, else the app's defaults, else null for the built-in ones. |
| `themes_builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes_custom` | boolean | yes |  | Whether you have your own list rather than following the defaults. |
| `trade_stays_open` | boolean | yes |  | Whether your trade window stays open after a trade goes through (POST /api/account/trade-window). false: it closes. |
| `two_factor` | boolean | yes |  |  |
| `two_factor_enabled` | boolean | yes |  |  |
| `username` | string | yes |  |  |
| `version` | string | yes |  | The running build. dev when none was stamped. |
| `viewing` | object or null | no |  | Only for a browser opened through a view link: this account is being shown read-only to whoever holds the link. |
| `viewing.label` | string | yes |  |  |
| `viewing.link_id` | string | yes |  |  |
| `viewing.show_banner` | boolean | yes |  |  |
| `webhooks_enabled` | boolean | yes |  | webhooks.enabled: whether webhooks are sent. |

### MeKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) | no |  | When the key stops working. Absent when it never does. |
| `id` | string | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `name` | string | yes |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` | The key's own role. The role it acts with is the lower of this and the account's. |

### Member

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `id` | integer | yes |  |  |

### Message

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `author_id` | integer | yes |  |  |
| `author_name` | string | yes |  |  |
| `body` | string | yes |  | Plain text. Empty once deleted. |
| `channel` | string | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `deleted_at` | string (date-time) or null | yes |  |  |
| `edited_at` | string (date-time) or null | yes |  |  |
| `seq` | integer | yes |  |  |

### Mirror

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | yes |  |  |
| `from_user_id` | integer | yes |  |  |
| `id` | integer | yes |  |  |
| `last_error` | string | yes |  |  |
| `last_report` | array of [`MirrorPart`](#mirrorpart) | yes |  |  |
| `last_sync_at` | string (date-time) or null | yes |  |  |
| `not_mirrored` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  |  |
| `on_name_clash` | string | yes |  |  |
| `to_user_id` | integer | yes |  |  |
| `two_way` | boolean | yes |  |  |

### MirrorPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `conflicts` | integer | yes |  | Two-way: records changed on both sides; the later change won. |
| `copied` | integer | yes |  | New records copied to the other side. |
| `deleted` | integer | yes |  | Copies deleted because their record was. |
| `name` | string | yes |  |  |
| `skipped` | integer | yes |  | Records left out: a name clash under skip, or one the part could not copy now. |
| `updated` | integer | yes |  | Copies brought up to date. |

### NewAPIKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `credential` | string | yes |  | Shown in this response only, and never recoverable. |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes |  |  |

### Person

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `avatar` | object or null | yes |  | null: the page shows initials. |
| `avatar.color` | integer | yes |  | Background color: an index into the page's palette of 12. |
| `avatar.emoji` | string | no |  | One emoji, for kind emoji. |
| `avatar.icon` | string | no |  | A Bootstrap icon name without bi-, for kind icon. |
| `avatar.image` | integer | no |  | For kind image: the picture's version, part of its address. |
| `avatar.kind` | string | yes | one of `icon`, `emoji`, `image` |  |
| `display_name` | string | yes |  |  |
| `id` | integer | yes |  |  |

### PortalAccount

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `id` | integer | yes |  |  |
| `keys` | array of [`APIKey`](#apikey) | yes |  | Its live keys, newest first. |
| `signs_in_owner` | boolean | yes |  | Whether it may sign you, the owner, in (owner_sign_in). |

### PruneResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `bytes_after` | integer | yes |  |  |
| `bytes_before` | integer | yes |  |  |
| `compressed` | integer | yes |  |  |
| `deleted` | integer | yes |  |  |

### Revoked

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `api_keys` | integer | yes |  |  |
| `login_links` | integer | yes |  |  |
| `passwords` | integer | yes |  |  |
| `sessions` | integer | yes |  |  |

### RotatedKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  | The key's new credential, shown in this response only. The old one stopped working. |

### Session

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `current` | boolean | yes |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `ip` | string | no |  |  |
| `ip_name` | string | no |  | What the owner calls this address on the Logs screen. The owner's own list only. |
| `label` | string | no |  | The name you gave this device. |
| `last_seen_at` | string (date-time) | no |  |  |
| `user_agent` | string | no |  |  |

### SettingsResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `applied` | array of string or null | yes |  |  |
| `changes` | array of object or null | yes |  |  |
| `restart` | array of string or null | yes |  |  |
| `scripts` | array of string or null | yes |  |  |
| `unchanged` | array of string or null | yes |  |  |
| `version` | string | yes |  |  |

### SettingsSnapshot

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `error` | object or null | yes |  |  |
| `error.at` | string (date-time) | yes |  |  |
| `error.message` | string | yes |  |  |
| `error.origin` | string | yes |  |  |
| `file` | string | yes |  |  |
| `in_container` | boolean | yes |  |  |
| `secret_file` | string | yes |  |  |
| `sections` | array of object | yes |  |  |
| `sections[].help` | string | yes |  |  |
| `sections[].keys` | array of object | yes |  |  |
| `sections[].keys[].apply` | string | yes |  |  |
| `sections[].keys[].default` | any | yes |  |  |
| `sections[].keys[].file_only` | boolean | yes |  | A path: change it in config.yaml, never here. |
| `sections[].keys[].help` | string | yes |  |  |
| `sections[].keys[].in_file` | boolean | yes |  |  |
| `sections[].keys[].key` | string | yes |  |  |
| `sections[].keys[].locked` | boolean | yes |  |  |
| `sections[].keys[].name` | string | yes |  |  |
| `sections[].keys[].pending_restart` | boolean | yes |  |  |
| `sections[].keys[].running` | any | yes |  |  |
| `sections[].keys[].type` | string | yes |  |  |
| `sections[].keys[].value` | any | yes |  |  |
| `sections[].name` | string | yes |  |  |
| `stale` | boolean | yes |  |  |
| `version` | string | yes |  | Send it back when saving: a changed file is refused with a 409. |
| `writable` | boolean | yes |  |  |

### SignIn

One of these:

1. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

2. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `two_factor` | boolean | yes |  |  |

### Theme

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accent` | string | yes |  | The main color: what you can press. |
| `background` | string | no |  | The page. Left out: the mode's own. |
| `button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `button.case` | string | no | one of `normal`, `upper` |  |
| `button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `dark.accent` | string | yes |  | The main color: what you can press. |
| `dark.background` | string | no |  | The page. Left out: the mode's own. |
| `dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `light.accent` | string | yes |  | The main color: what you can press. |
| `light.background` | string | no |  | The page. Left out: the mode's own. |
| `light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `mode` | string | yes | one of `light`, `dark` |  |
| `name` | string | yes |  | 1 to 60 characters. |
| `overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `surface` | string | no |  | Cards. Left out: the mode's own. |

### TransferPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `clashes` | array of string | yes |  | The bundle's names the account already had, at most 50; the counts cover the rest. |
| `imported` | integer | yes |  | Records imported as new ones. |
| `merged` | integer | yes |  | Records whose items went into the account's record of the same name (on_name_clash merge). |
| `name` | string | yes |  | The part: a kind of record, as the app registered it. |
| `skipped` | integer | yes |  | Records not imported: a name clash under skip, what the account already had of its own, or a file whose bytes the bundle does not hold. |

### User

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `disabled` | boolean | yes |  | Switched off, or its expiry has passed. |
| `display_name` | string | yes |  |  |
| `expired` | boolean | yes |  | Whether expires_at has passed. |
| `expires_at` | string (date-time) or null | yes |  | When the account stops working, or null for never. |
| `has_password` | boolean | yes |  |  |
| `id` | integer | yes |  |  |
| `kind` | string | yes | one of `person`, `service`, `owner` | person; service for an account with API keys only (ProjectPortal's own); owner for the owner's own account in an instance. |
| `login_link` | [`LoginLink`](#loginlink) or null | yes |  | The account's live login link, or null. |
| `owner` | boolean | yes |  |  |
| `password_blocked` | boolean | yes |  |  |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `two_factor` | boolean | yes |  |  |
| `username` | string | yes |  | Empty until a password is set. |

### UserDataNotCopied

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `reason` | string | yes |  |  |

### UserDataPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `clashes` | array of string | yes |  | The source's names the target already had, at most 50; the counts cover the rest. |
| `copied` | integer | yes |  | Records copied as new ones. |
| `merged` | integer | yes |  | Records whose items went into the target's record of the same name (on_name_clash merge). |
| `name` | string | yes |  | The part: a kind of record, as the app registered it. |
| `skipped` | integer | yes |  | Records not copied: a name clash under skip, or what the target already had of its own. |

### ViewLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | yes |  | Whether the view opens without the visitor pressing Open view. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | yes |  | Who made it: the account itself, or an admin. |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `id` | string | yes |  |  |
| `label` | string | yes |  |  |
| `last_used_at` | string (date-time) or null | yes |  |  |
| `live` | boolean | yes |  | Whether it still opens the account: not revoked, expired or used up. |
| `max_uses` | integer | yes |  | Visits it allows. 0 when unlimited. |
| `revoked_at` | string (date-time) or null | yes |  |  |
| `show_banner` | boolean | yes |  | Whether the visitor sees a banner saying this is a read-only view. |
| `user_id` | integer | yes |  |  |
| `uses` | integer | yes |  | Visits so far. |

### Webhook

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `url` | string | yes |  |  |

### WebhookDelivery

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `attempts` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `event` | string | yes |  |  |
| `finished_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_error` | string | no |  |  |
| `last_status` | integer | no |  |  |
| `next_attempt_at` | string (date-time) | yes |  |  |
| `status` | string | yes |  |  |
