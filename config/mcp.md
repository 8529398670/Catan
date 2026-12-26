# Settlers MCP tools

This file is generated: do not edit it. Change the tools next to their handlers and run `scripts/api_docs.sh`. Every route is in [api.md](api.md).

Every tool POST /mcp offers. Written by scripts/api_docs.sh from the registered tools; do not edit by hand. A key sees the tools its role allows (adminOnly ones need an admin key), and a tool whose feature is switched off answers like one that does not exist. route is the HTTP route the tool stands for, with the same rules; http_only are the routes a key may call that have no tool, and why.

|  |  |
|---|---|
| Endpoint | `POST /mcp` |
| Transport | Streamable HTTP, stateless: one JSON-RPC message per POST, a JSON reply |
| Auth | Authorization: Bearer <API key> |

| Tool | Route | Who | What |
|---|---|---|---|
| [`add_bot`](#add_bot) | [`POST /api/games/{game_id}/bots/add`](api.md#post-apigamesgame_idbotsadd) | any key | Add a bot |
| [`admin_cancel_login_link`](#admin_cancel_login_link) | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) | admin keys | Stop an account's login link working (admin) |
| [`admin_cancel_login_link_bulk`](#admin_cancel_login_link_bulk) | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) | admin keys | Stop an account's login link working, for many at once (admin) |
| [`admin_copy_user_data`](#admin_copy_user_data) | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) | admin keys | Copy another account's data into this one (admin) |
| [`admin_create_invite_link`](#admin_create_invite_link) | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) | admin keys | Create an invite link (admin) |
| [`admin_create_mirror`](#admin_create_mirror) | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) | admin keys | Mirror one account's data into another (admin) |
| [`admin_create_user`](#admin_create_user) | [`POST /api/admin/users`](api.md#post-apiadminusers) | admin keys | Create an account (admin) |
| [`admin_create_view_link`](#admin_create_view_link) | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) | admin keys | Make a view link to an account (admin) |
| [`admin_delete_game`](#admin_delete_game) | [`DELETE /api/admin/games/{game_id}`](api.md#delete-apiadmingamesgame_id) | admin keys | Delete any game (admin) |
| [`admin_delete_invite_link`](#admin_delete_invite_link) | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) | admin keys | Delete an invite link (admin) |
| [`admin_delete_invite_link_bulk`](#admin_delete_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) | admin keys | Delete an invite link, for many at once (admin) |
| [`admin_delete_mirror`](#admin_delete_mirror) | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) | admin keys | End a mirror (admin) |
| [`admin_delete_user`](#admin_delete_user) | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) | admin keys | Delete an account (admin) |
| [`admin_delete_user_bulk`](#admin_delete_user_bulk) | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) | admin keys | Delete an account, for many at once (admin) |
| [`admin_edit_game`](#admin_edit_game) | [`POST /api/admin/games/{game_id}/edit`](api.md#post-apiadmingamesgame_idedit) | admin keys | Change a player's cards, the bandit or the pirate (admin) |
| [`admin_end_game`](#admin_end_game) | [`POST /api/admin/games/{game_id}/end`](api.md#post-apiadmingamesgame_idend) | admin keys | End any game (admin) |
| [`admin_end_turn`](#admin_end_turn) | [`POST /api/admin/games/{game_id}/end-turn`](api.md#post-apiadmingamesgame_idend-turn) | admin keys | Force the turn to end (admin) |
| [`admin_get_theme_defaults`](#admin_get_theme_defaults) | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) | admin keys | Default themes (admin) |
| [`admin_list_files`](#admin_list_files) | [`GET /api/admin/files`](api.md#get-apiadminfiles) | admin keys | List everyone's files (admin) |
| [`admin_list_games`](#admin_list_games) | [`GET /api/admin/games`](api.md#get-apiadmingames) | admin keys | List every game with its progress (admin) |
| [`admin_list_invite_links`](#admin_list_invite_links) | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) | admin keys | List invite links (admin) |
| [`admin_list_mirrors`](#admin_list_mirrors) | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) | admin keys | Mirrors between accounts (admin) |
| [`admin_list_user_sessions`](#admin_list_user_sessions) | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) | admin keys | An account's signed-in devices (admin) |
| [`admin_list_users`](#admin_list_users) | [`GET /api/admin/users`](api.md#get-apiadminusers) | admin keys | List users (admin) |
| [`admin_list_view_links`](#admin_list_view_links) | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) | admin keys | An account's view links (admin) |
| [`admin_reissue_login`](#admin_reissue_login) | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) | admin keys | A new login link for an account (admin) |
| [`admin_rename_invite_link`](#admin_rename_invite_link) | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) | admin keys | Rename an invite link (admin) |
| [`admin_rename_user`](#admin_rename_user) | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) | admin keys | Rename someone (admin) |
| [`admin_reset_two_factor`](#admin_reset_two_factor) | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) | admin keys | Turn off an account's two-factor (admin) |
| [`admin_reset_two_factor_bulk`](#admin_reset_two_factor_bulk) | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) | admin keys | Turn off an account's two-factor, for many at once (admin) |
| [`admin_restore_invite_link`](#admin_restore_invite_link) | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) | admin keys | Undo deleting an invite link (admin) |
| [`admin_restore_invite_link_bulk`](#admin_restore_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) | admin keys | Undo deleting an invite link, for many at once (admin) |
| [`admin_revoke_access`](#admin_revoke_access) | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) | admin keys | Revoke a user's access (admin) |
| [`admin_revoke_access_bulk`](#admin_revoke_access_bulk) | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) | admin keys | Revoke a user's access, for many at once (admin) |
| [`admin_revoke_invite_link`](#admin_revoke_invite_link) | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) | admin keys | Switch off an invite link (admin) |
| [`admin_revoke_invite_link_bulk`](#admin_revoke_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) | admin keys | Switch off an invite link, for many at once (admin) |
| [`admin_revoke_user_session`](#admin_revoke_user_session) | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) | admin keys | Sign out one of an account's devices (admin) |
| [`admin_revoke_user_session_bulk`](#admin_revoke_user_session_bulk) | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) | admin keys | Sign out one of an account's devices, for many at once (admin) |
| [`admin_revoke_view_link`](#admin_revoke_view_link) | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) | admin keys | Stop an account's view link (admin) |
| [`admin_rollback_game`](#admin_rollback_game) | [`POST /api/admin/games/{game_id}/rollback`](api.md#post-apiadmingamesgame_idrollback) | admin keys | Rewind a game (admin) |
| [`admin_seat_bot`](#admin_seat_bot) | [`POST /api/admin/games/{game_id}/seats/{seat}`](api.md#post-apiadmingamesgame_idseatsseat) | admin keys | Hand a seat to a bot, or back (admin) |
| [`admin_set_invite_link_limits`](#admin_set_invite_link_limits) | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) | admin keys | Change an invite link's places and expiry (admin) |
| [`admin_set_theme_defaults`](#admin_set_theme_defaults) | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) | admin keys | Replace the default themes (admin) |
| [`admin_set_user_disabled`](#admin_set_user_disabled) | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) | admin keys | Disable or enable a user (admin) |
| [`admin_set_user_disabled_bulk`](#admin_set_user_disabled_bulk) | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) | admin keys | Disable or enable a user, for many at once (admin) |
| [`admin_set_user_expiry`](#admin_set_user_expiry) | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) | admin keys | Set when an account expires (admin) |
| [`admin_set_user_role`](#admin_set_user_role) | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) | admin keys | Change an account's role (admin) |
| [`admin_set_user_role_bulk`](#admin_set_user_role_bulk) | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) | admin keys | Change an account's role, for many at once (admin) |
| [`admin_set_user_theme`](#admin_set_user_theme) | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) | admin keys | Give an account a theme (admin) |
| [`admin_storage`](#admin_storage) | [`GET /api/admin/storage`](api.md#get-apiadminstorage) | admin keys | Storage for everyone (admin) |
| [`admin_switch_on_invite_link`](#admin_switch_on_invite_link) | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) | admin keys | Switch an invite link back on (admin) |
| [`admin_switch_on_invite_link_bulk`](#admin_switch_on_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) | admin keys | Switch an invite link back on, for many at once (admin) |
| [`admin_sync_mirror`](#admin_sync_mirror) | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) | admin keys | Bring a mirror up to date now (admin) |
| [`answer_takeback`](#answer_takeback) | [`POST /api/games/{game_id}/takeback/answer`](api.md#post-apigamesgame_idtakebackanswer) | any key | Allow or refuse a take-back |
| [`cancel_my_login_link`](#cancel_my_login_link) | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) | any key | Stop your own login link working |
| [`clear_avatar`](#clear_avatar) | [`POST /api/account/avatar/clear`](api.md#post-apiaccountavatarclear) | any key | Remove your avatar |
| [`create_game`](#create_game) | [`POST /api/games`](api.md#post-apigames) | any key | Create a game |
| [`create_my_login_link`](#create_my_login_link) | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) | any key | A login link for yourself |
| [`delete_game`](#delete_game) | [`POST /api/games/{game_id}/delete`](api.md#post-apigamesgame_iddelete) | any key | Delete a game |
| [`delete_message`](#delete_message) | [`POST /api/chat/{channel}/messages/{seq}/delete`](api.md#post-apichatchannelmessagesseqdelete) | any key | Delete a message |
| [`edit_message`](#edit_message) | [`POST /api/chat/{channel}/messages/{seq}/edit`](api.md#post-apichatchannelmessagesseqedit) | any key | Edit a message |
| [`end_game`](#end_game) | [`POST /api/games/{game_id}/end`](api.md#post-apigamesgame_idend) | any key | End a game |
| [`files_delete`](#files_delete) | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) | any key | Delete a file |
| [`files_delete_bulk`](#files_delete_bulk) | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) | any key | Delete a file, for many at once |
| [`files_download_url`](#files_download_url) | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) | any key | Where to download a file |
| [`files_finish_upload`](#files_finish_upload) | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) | any key | Finish an upload |
| [`files_get`](#files_get) | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) | any key | One of your files |
| [`files_list`](#files_list) | [`GET /api/files`](api.md#get-apifiles) | any key | List your files |
| [`files_rename`](#files_rename) | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) | any key | Rename a file |
| [`files_restore`](#files_restore) | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) | any key | Restore a deleted file |
| [`files_restore_bulk`](#files_restore_bulk) | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) | any key | Restore a deleted file, for many at once |
| [`files_start_upload`](#files_start_upload) | [`POST /api/files`](api.md#post-apifiles) | any key | Start uploading a file |
| [`game_move`](#game_move) | [`POST /api/games/{game_id}/act`](api.md#post-apigamesgame_idact) | any key | Make a move |
| [`game_redo`](#game_redo) | [`POST /api/games/{game_id}/redo`](api.md#post-apigamesgame_idredo) | any key | Put back a move taken back |
| [`game_undo`](#game_undo) | [`POST /api/games/{game_id}/undo`](api.md#post-apigamesgame_idundo) | any key | Take back the latest move |
| [`get_game`](#get_game) | [`GET /api/games/{game_id}`](api.md#get-apigamesgame_id) | any key | Get a game |
| [`get_game_history`](#get_game_history) | [`GET /api/games/{game_id}/history`](api.md#get-apigamesgame_idhistory) | any key | List a game's moves |
| [`get_game_setup`](#get_game_setup) | [`GET /api/games/setup`](api.md#get-apigamessetup) | any key | See what a game can be made of |
| [`get_game_state`](#get_game_state) | [`GET /api/games/{game_id}/state`](api.md#get-apigamesgame_idstate) | any key | See a game being played |
| [`get_game_version`](#get_game_version) | [`GET /api/games/{game_id}/history/{version}`](api.md#get-apigamesgame_idhistoryversion) | any key | See a game as it was |
| [`get_shared_game_layout`](#get_shared_game_layout) | [`GET /api/layouts/shared/{layout_id}`](api.md#get-apilayoutssharedlayout_id) | any key | Open a shared table layout |
| [`join_game`](#join_game) | [`POST /api/games/{game_id}/join`](api.md#post-apigamesgame_idjoin) | any key | Join a game |
| [`label_my_session`](#label_my_session) | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) | any key | Name one of your devices |
| [`leave_game`](#leave_game) | [`POST /api/games/{game_id}/leave`](api.md#post-apigamesgame_idleave) | any key | Leave a game |
| [`list_conversations`](#list_conversations) | [`GET /api/chat/conversations`](api.md#get-apichatconversations) | any key | Your conversations |
| [`list_games`](#list_games) | [`GET /api/games`](api.md#get-apigames) | any key | List games |
| [`list_messages`](#list_messages) | [`GET /api/chat/{channel}/messages`](api.md#get-apichatchannelmessages) | any key | Read a chat |
| [`list_my_sessions`](#list_my_sessions) | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) | any key | Your signed-in devices |
| [`list_people`](#list_people) | [`GET /api/people`](api.md#get-apipeople) | any key | List people |
| [`list_team`](#list_team) | [`GET /api/team`](api.md#get-apiteam) | any key | List team |
| [`mark_chat_read`](#mark_chat_read) | [`POST /api/chat/{channel}/read`](api.md#post-apichatchannelread) | any key | Mark a chat read |
| [`mint_api_key`](#mint_api_key) | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) | any key | Make a short-lived key for an agent |
| [`my_storage`](#my_storage) | [`GET /api/account/storage`](api.md#get-apiaccountstorage) | any key | Your storage |
| [`remove_bot`](#remove_bot) | [`POST /api/games/{game_id}/bots/remove`](api.md#post-apigamesgame_idbotsremove) | any key | Remove a bot |
| [`rename_account`](#rename_account) | [`POST /api/account/rename`](api.md#post-apiaccountrename) | any key | Rename your account |
| [`rename_game`](#rename_game) | [`POST /api/games/{game_id}/rename`](api.md#post-apigamesgame_idrename) | any key | Rename a game |
| [`restore_game`](#restore_game) | [`POST /api/games/{game_id}/restore`](api.md#post-apigamesgame_idrestore) | any key | Undo deleting a game |
| [`resume_bots`](#resume_bots) | [`POST /api/games/{game_id}/resume`](api.md#post-apigamesgame_idresume) | any key | Let the bots go on |
| [`revoke_my_other_sessions`](#revoke_my_other_sessions) | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) | any key | Sign out all your devices |
| [`revoke_my_session`](#revoke_my_session) | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) | any key | Sign out one of your devices |
| [`revoke_my_session_bulk`](#revoke_my_session_bulk) | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) | any key | Sign out one of your devices, for many at once |
| [`send_message`](#send_message) | [`POST /api/chat/{channel}/messages`](api.md#post-apichatchannelmessages) | any key | Send a message |
| [`set_avatar`](#set_avatar) | [`POST /api/account/avatar`](api.md#post-apiaccountavatar) | any key | Set your avatar |
| [`set_bot_offers`](#set_bot_offers) | [`POST /api/account/bot-offers`](api.md#post-apiaccountbot-offers) | any key | Choose which trades bots offer you |
| [`set_game_layout`](#set_game_layout) | [`POST /api/account/layout`](api.md#post-apiaccountlayout) | any key | Save your table layout |
| [`set_play_pace`](#set_play_pace) | [`POST /api/account/pace`](api.md#post-apiaccountpace) | any key | Set how fast computer moves are shown |
| [`set_seat_options`](#set_seat_options) | [`POST /api/games/{game_id}/seat`](api.md#post-apigamesgame_idseat) | any key | Your options at a table |
| [`set_shortcuts`](#set_shortcuts) | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) | any key | Change your keyboard shortcuts |
| [`set_takebacks`](#set_takebacks) | [`POST /api/games/{game_id}/takebacks`](api.md#post-apigamesgame_idtakebacks) | any key | Choose who may take back moves |
| [`set_theme`](#set_theme) | [`POST /api/account/theme`](api.md#post-apiaccounttheme) | any key | Pick your theme |
| [`set_themes`](#set_themes) | [`POST /api/account/themes`](api.md#post-apiaccountthemes) | any key | Replace your own themes |
| [`set_trade_window`](#set_trade_window) | [`POST /api/account/trade-window`](api.md#post-apiaccounttrade-window) | any key | Keep the trade window open after a trade |
| [`share_game_layout`](#share_game_layout) | [`POST /api/layouts/shared`](api.md#post-apilayoutsshared) | any key | Share a table layout |
| [`start_game`](#start_game) | [`POST /api/games/{game_id}/start`](api.md#post-apigamesgame_idstart) | any key | Start a game |
| [`whoami`](#whoami) | [`GET /api/me`](api.md#get-apime) | any key | Who am I |

## add_bot

The host seats a computer player in a game that has not started. It plays its own turns, makes and answers trade offers and discards on a 7.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/bots/add`](api.md#post-apigamesgame_idbotsadd) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## admin_cancel_login_link

Void an account's live login link without making a new one: a link that went somewhere it should not have. Devices it already signed in stay signed in; admin_revoke_access ends those too. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_cancel_login_link_bulk

Runs admin_cancel_login_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_copy_user_data

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_create_invite_link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days. Answers with join_url (shown only now) and the link's details. Revoking or deleting this API key switches the link off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

## admin_create_mirror

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

## admin_create_user

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users`](api.md#post-apiadminusers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

## admin_create_view_link

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_game

Removes a game in any status, with its history and its chat, for everyone. POST /api/games/{game_id}/restore puts it back within 10 minutes.

|  |  |
|---|---|
| Route | [`DELETE /api/admin/games/{game_id}`](api.md#delete-apiadmingamesgame_id) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## admin_delete_invite_link

Take an invite link off the list and stop it working. The accounts it made stay. admin_restore_invite_link undoes it for a few minutes.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_delete_invite_link_bulk

Runs admin_delete_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_delete_mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

## admin_delete_user

Remove an account for good, with its sessions, login link and API keys. Cannot be undone: admin_set_user_disabled is the reversible version. Only the owner deletes an admin; nobody deletes the owner or themselves.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_user_bulk

Runs admin_delete_user once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

## admin_edit_game

Sets a seat's hand and development cards, and the bandit's or the pirate's hex, in a game being played. Cards move to and from the bank and the deck, so there are never more of any card than the game has; a change they cannot cover is refused with 409 and nothing changes. The log tells the table what was changed and how many cards the seat now holds, not which. Recorded as one more version.

|  |  |
|---|---|
| Route | [`POST /api/admin/games/{game_id}/edit`](api.md#post-apiadmingamesgame_idedit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dev` | array of string or null | no |  | The development cards the seat holds, one entry per card: knight, road_building, year_of_plenty, monopoly or victory_point; with Cities & Knights its progress cards instead, all but the two worth a point. [] takes them all. Cards come from and go back to the deck, which must have them; new ones can be played at once. |
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `hand` | array of integer or null | no |  | The seat's whole hand, five counts in resources order (wood, brick, wool, grain, ore), and three more for paper, cloth and coin in a game that has them. The difference goes to or comes from the bank, which must be able to cover it. |
| `pirate` | integer or null | no | at least 0 | On sea maps, a sea hex (a board.hexes index) to put the pirate on. |
| `robber` | integer or null | no | at least 0 | A board.hexes index to put the bandit on. |
| `seat` | integer | yes | at least 0 | The seat to change: an index into the game's seats. |

## admin_end_game

Stops a game being played, whoever hosts it. It is kept as finished with no winner.

|  |  |
|---|---|
| Route | [`POST /api/admin/games/{game_id}/end`](api.md#post-apiadmingamesgame_idend) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## admin_end_turn

For a player who has gone away: settles whatever the game is waiting for with the simplest allowed moves (everyone owing a discard discards, the dice are rolled, the bandit is moved, an open offer is withdrawn; in setup the placements owed are made), then ends the turn. In a game with paired turns the paired player's phase may need the same again. Recorded in the log.

|  |  |
|---|---|
| Route | [`POST /api/admin/games/{game_id}/end-turn`](api.md#post-apiadmingamesgame_idend-turn) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## admin_get_theme_defaults

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Route | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_list_files

Every account's files, a page at a time, with whose each one is (user_id, user_name). next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/files`](api.md#get-apiadminfiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name or owner contains this, in any case. |
| `sort` | string | no | one of `name`, `user_name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_games

Every game table, newest first, a page at a time: the same rows as GET /api/games, with the state version, turn, phase, the seat that has to act and when the game last changed.

|  |  |
|---|---|
| Route | [`GET /api/admin/games`](api.md#get-apiadmingames) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## admin_list_invite_links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_mirrors

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Route | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | no | at least 0 | Only the mirrors this account is on, either side. |

## admin_list_user_sessions

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_list_users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/users`](api.md#get-apiadminusers) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_view_links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reissue_login

For someone who lost their device or their link: a fresh login link for their account. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_rename_invite_link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_rename_user

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor_bulk

Runs admin_reset_two_factor once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_restore_invite_link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_restore_invite_link_bulk

Runs admin_restore_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once. The account stays enabled; admin_reissue_login lets its owner back in. The owner and your own account cannot be revoked.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_access_bulk

Runs admin_revoke_access once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_invite_link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_revoke_invite_link_bulk

Runs admin_revoke_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_user_session

End one of an account's sessions, rather than all of them with admin_revoke_access.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_user_session_bulk

Runs admin_revoke_user_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_view_link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_rollback_game

Make an earlier version of a game its current state. The rewind is recorded as one more version, with a log entry naming who did it, so it can itself be rewound. A finished game rewound to before its end is being played again.

|  |  |
|---|---|
| Route | [`POST /api/admin/games/{game_id}/rollback`](api.md#post-apiadmingamesgame_idrollback) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `version` | integer | yes | at least 0 | The version to go back to, from GET /api/games/{game_id}/history. |

## admin_seat_bot

In a game being played, bot true has a bot play the seat from now on (the person is remembered and sees the table as a spectator), and bot false gives it back. A seat that was a bot's from the start cannot be given back. Recorded as one more version.

|  |  |
|---|---|
| Route | [`POST /api/admin/games/{game_id}/seats/{seat}`](api.md#post-apiadmingamesgame_idseatsseat) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `bot` | boolean or null | yes |  | true hands the seat to a bot; false gives it back to the person it was taken from. |
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `seat` | integer | yes | at least 0 | The seat: an index into the game's seats. |

## admin_set_invite_link_limits

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

## admin_set_theme_defaults

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Route | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `themes` | array of object or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## admin_set_user_disabled

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disabled` | boolean | yes |  |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_disabled_bulk

Runs admin_set_user_disabled once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

## admin_set_user_expiry

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role_bulk

Runs admin_set_user_role once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

## admin_set_user_theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme` | object | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |
| `theme.accent` | string | yes |  | The main color: what you can press. |
| `theme.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `theme.button.case` | string | no | one of `normal`, `upper` |  |
| `theme.button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `theme.button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `theme.button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `theme.dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `theme.dark.accent` | string | yes |  | The main color: what you can press. |
| `theme.dark.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `theme.light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `theme.light.accent` | string | yes |  | The main color: what you can press. |
| `theme.light.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.mode` | string | yes | one of `light`, `dark` |  |
| `theme.name` | string | yes |  | 1 to 60 characters. |
| `theme.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.surface` | string | no |  | Cards. Left out: the mode's own. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_storage

How many bytes everyone's files use together, and this instance's storage limit (0 for none).

|  |  |
|---|---|
| Route | [`GET /api/admin/storage`](api.md#get-apiadminstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_switch_on_invite_link

Undo admin_revoke_invite_link: anyone still holding the link can use it again. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_switch_on_invite_link_bulk

Runs admin_switch_on_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_sync_mirror

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

## answer_takeback

The host's answer to the take-back a player asked for (takeback.request on the game).

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/takeback/answer`](api.md#post-apigamesgame_idtakebackanswer) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `allow` | boolean | yes |  | true makes the take-back; false refuses it. The player who asked may refuse their own, to withdraw it. |
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## cancel_my_login_link

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## clear_avatar

Back to your initials.

|  |  |
|---|---|
| Route | [`POST /api/account/avatar/clear`](api.md#post-apiaccountavatarclear) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## create_game

Opens a lobby with you in the first seat.

|  |  |
|---|---|
| Route | [`POST /api/games`](api.md#post-apigames) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `board` | string | no | one of `standard`, `large`, `huge` | Island size: standard (19 hexes), large (30) or huge (37). Default standard, or large for 5-6 seats. A sea map sizes itself and ignores this. |
| `building` | boolean | no |  | 5-6 player games: the special building phase of the older rules in place of paired turns. After each turn every other player in turn order may build and buy development cards, but not trade or play cards. Not with cities, a sea map or a scenario. |
| `cities` | boolean | no |  | Play with Cities & Knights, on a base board, any sea map, or any one scenario: cities also make paper, cloth and coin, which pay for improvements on three tracks; knights hold off barbarians; progress cards take the place of development cards. On a sea map knights also travel along ships and can chase the pirate, which stays off the board until the barbarians first land (in open, until it is first moved after that). In castaways a card found is a progress card of the track the finder chooses (choose with track). In corsairs each level of your active knights arms one ship of your line, the fleet arrives and a 7 robs only once the barbarians have landed, and taxation only draws cards. With a scenario the bandit lands with the barbarians' first attack: on the swamp in rivers, and in fishing and trains not before the next 7. With fishing 7 fish buy any one progress card left in a deck (spend_fish with card; legal.fish_cards). With rivers a seat about to lose a city may pay 5 gold instead (choose with answer pay), and a Diplomacy card takes up no bridge and costs 1 gold for a road at the river. With trains the votes are brick and wood (view trains.cards). With commerce there is no bandit: a ready knight may drive a barbarian off a side beside it (chase_raider), and taxation moves one. With barbarians the knights are those of Cities & Knights but stand on edges: recruited on the castle's sides, they march as that scenario has it, 5 sides only if ready (which puts them to sleep, with no grain) or onto a weaker rival within 3 (legal.siege.marches foes); the strength of the active ones must exceed a hex's barbarians to free it; there is no fleet and no scenario deck, a barbarian also lands on a ship face and after every improvement, a metropolis is never conquered, and 3 prisoners are a point. In the Explorers & Pirates scenarios it is played to 5 points more; the first settlement is a city, cities are built inland and harbor settlements on the coast, a forest of the home island is a fields hex, no bandit ever lands, medicine may make a harbor settlement instead of a city (play_card with answer harbor), taxation puts your pirate ship to sea, and commodities are sold for gold like resources. With duel the neutrals have knights too: see duel. |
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

## create_my_login_link

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes. Only works if this key was allowed to make sign-in links, on the API keys card. Answers with login_url (open it to sign in; it works once, for at most 15 minutes), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

## delete_game

The host, or an admin, removes a game and its chat for everyone, in any status. restore_game puts it back within 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/delete`](api.md#post-apigamesgame_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## delete_message

Removes the text of a message you wrote; it stays in place marked deleted. An admin may delete anyone's message in the global room and table chats, never in a dm.

|  |  |
|---|---|
| Route | [`POST /api/chat/{channel}/messages/{seq}/delete`](api.md#post-apichatchannelmessagesseqdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `seq` | integer | yes | at least 1 | The message's seq. |

## edit_message

Changes the text of a message you wrote. A deleted message cannot be edited.

|  |  |
|---|---|
| Route | [`POST /api/chat/{channel}/messages/{seq}/edit`](api.md#post-apichatchannelmessagesseqedit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `body` | string | yes | 1 to 2000 characters | The new text. |
| `channel` | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `seq` | integer | yes | at least 1 | The message's seq. |

## end_game

The host stops a game being played. It is kept as finished with no winner.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/end`](api.md#post-apigamesgame_idend) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## files_delete

Move one of your files to the bin. It can be restored for ten minutes; after that it is gone. files_restore brings it back.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_delete_bulk

Runs files_delete once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_download_url

The address of one of your files. GET it over HTTP with the same Authorization: Bearer header this MCP connection uses; the bytes do not come through MCP.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_finish_upload

Seal an upload once every piece has arrived; the file is then ready to download. Asked again, it answers the same. If pieces are missing it says how many arrived (received).

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_get

One file: its details, and for an unfinished upload how many pieces have arrived (received), which is where to resume.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_list

Your uploaded files, a page at a time: id, name, type, size, state (always ready: a file still uploading is not listed) and when. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/files`](api.md#get-apifiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name contains this, in any case. |
| `sort` | string | no | one of `name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## files_rename

Give one of your files a new name. expect, when given, is the name you think it has now; a rename made meanwhile is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

## files_restore

Bring back a file you deleted, while it is still in the bin and your storage quota has room.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_restore_bulk

Runs files_restore once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_start_upload

Reserve room for a file and get where to send it. The bytes do not go through MCP: POST each piece of chunk_bytes bytes (the last may be shorter), in order from index 0, as the raw body (Content-Type: application/octet-stream) to chunk_url with {index} filled in and the same Authorization: Bearer header this MCP connection uses. curl is a shell recipe that does all of it. Then call files_finish_upload.

|  |  |
|---|---|
| Route | [`POST /api/files`](api.md#post-apifiles) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `size` | integer | yes | at least 0 |  |
| `type` | string | no |  | Shown in the list. Downloads are always application/octet-stream. |

## game_move

One move in a game you are playing. A move the rules do not allow now answers 409 with the reason. Replies with your new view.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/act`](api.md#post-apigamesgame_idact) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `answer` | string | no | one of `accept`, `decline`, `counter`, `pay`, `harbor` | play_card medicine in Explorers & Pirates: harbor makes the settlement a harbor settlement instead of a city, on a corner in the card's ports. respond_trade: your answer to the open offer. choose spy or turncoat: decline to take nothing. choose pillage: pay, when the choice has a gold price, to keep the city. |
| `card` | string | no | one of `knight`, `road_building`, `journey`, `year_of_plenty`, `monopoly`, `alchemy`, `crane`, `engineering`, `invention`, `irrigation`, `medicine`, `mining`, `smithing`, `commercial_harbor`, `guild_dues`, `merchant`, `merchant_fleet`, `resource_monopoly`, `trade_monopoly`, `diplomacy`, `encouragement`, `espionage`, `intrigue`, `sabotage`, `taxation`, `treason`, `wedding`, `printing`, `constitution` | spend_fish card with cities: the progress card taken, one of legal.fish_cards. play_card: which card; legal.knights.cards has what each progress card needs and may be aimed at. choose: the progress card dropped or taken. |
| `cargo` | string | no | one of `settler`, `crew`, `fish_haul`, `spice_sack` | Explorers & Pirates load and unload: the piece moved. |
| `choice` | integer | no | at least 0 | choose: the id of the choice answered, from legal.choice. Left out, your next one. |
| `dice` | array of integer | no |  | play_card alchemy: the two dice you want, 1-6 each, the red one (which draws progress cards) first. |
| `edge` | integer | no | at least -1 | build_road, build_ship, build_bridge, place_harbor, repair_road, spend_fish road, bridge and march (where the knight goes), drive_off (-1 for the bandit, when legal.commerce.drive_bandit), chase_raider, choose quake, bid, wagon, muster, rider, raid_from, raid_to, drive and post, neutral_road, neutral_bridge and neutral_knight: a board.edges index. move_ship and sail: the edge the ship goes to. In Barbarian Attack with cities also recruit_knight, promote_knight, activate_knight, and choose retreat and desertion, whose knights stand on edges. move_knight in Barbarian Attack: the edge the knight goes to. play_card diplomacy: the road removed. |
| `fish` | string | no | one of `robber`, `pirate`, `march`, `boost`, `pass`, `sail`, `steal`, `resource`, `road`, `ship`, `bridge`, `card` | spend_fish: what the fish buy. robber (2 fish): the bandit leaves the island. On a sea map also pirate (2): the pirate leaves the board; and ship (5): a ship on edge, free. With a second scenario, in its place: march (2, with barbarians): your knight on from moves to edge, up to 5 sides; boost (2, with commerce): 2 more movement points for your wagon, in place of the grain; and with rivers bridge (6): a bridge on edge. steal (3): a random card from target. resource (4): one resource from the bank. road (5): a road on edge, free. card (7): a development card, free, or with cities the progress card named in card. With an Explorers & Pirates scenario there is no robber, pirate, ship or card, but pass (2): your ships sail past the pirate free this turn; and sail (7): a second voyage for ship, one that has moved, once a turn. |
| `from` | integer | no | at least 0 | move_ship: the board.edges index the ship leaves. spend_fish march: the board.edges index the knight leaves. move_knight: the board.vertices index the knight leaves, or in Barbarian Attack the board.edges index. |
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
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

## game_redo

Make again the move the latest undo took back, exactly as it was. Who may is as for undo. Any new move in between clears what can be redone.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/redo`](api.md#post-apigamesgame_idredo) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## game_undo

Put the game back to before its latest move, whoever made it. The host, an admin, and a person playing alone against bots may always; other players as the game's takebacks option says: free does it, request asks the host (requested is then true), off refuses. Bots wait afterwards until a person moves or POST /api/games/{game_id}/resume.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/undo`](api.md#post-apigamesgame_idundo) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## get_game

One table: its seats, status and host.

|  |  |
|---|---|
| Route | [`GET /api/games/{game_id}`](api.md#get-apigamesgame_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## get_game_history

Every version the game's state has been, oldest first, with the log entries each one added. Read one with GET /api/games/{game_id}/history/{version}.

|  |  |
|---|---|
| Route | [`GET /api/games/{game_id}/history`](api.md#get-apigamesgame_idhistory) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## get_game_setup

The sea maps and scenarios with their usual points, the scenarios that can be played together, and the options that do not go together.

|  |  |
|---|---|
| Route | [`GET /api/games/setup`](api.md#get-apigamessetup) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## get_game_state

Your view of a started game. A spectator sees everything public; a player also sees their own cards and legal moves.

|  |  |
|---|---|
| Route | [`GET /api/games/{game_id}/state`](api.md#get-apigamesgame_idstate) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## get_game_version

Your view of the game at an earlier version, the same shape as GET /api/games/{game_id}/state. legal is what the seat could do then; nothing here can be played.

|  |  |
|---|---|
| Route | [`GET /api/games/{game_id}/history/{version}`](api.md#get-apigamesgame_idhistoryversion) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `version` | integer | yes | at least 0 | A version from GET /api/games/{game_id}/history. |

## get_shared_game_layout

The name and layout saved under a share id, for anyone signed in who has the link.

|  |  |
|---|---|
| Route | [`GET /api/layouts/shared/{layout_id}`](api.md#get-apilayoutssharedlayout_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `layout_id` | string | yes |  | A shared layout's id, from a share link. |

## join_game

Takes a free seat in a game that has not started.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/join`](api.md#post-apigamesgame_idjoin) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## label_my_session

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## leave_game

Gives up your seat in a game that has not started. The last player leaving removes it.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/leave`](api.md#post-apigamesgame_idleave) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## list_conversations

Everyone you have a dm with, the most recent first, with unread counts; and how much of the global room you have not read.

|  |  |
|---|---|
| Route | [`GET /api/chat/conversations`](api.md#get-apichatconversations) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## list_games

Every game table, newest first, a page at a time.

|  |  |
|---|---|
| Route | [`GET /api/games`](api.md#get-apigames) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_messages

A page of one channel's messages, oldest first: the newest by default, older ones with before, newer ones with after. A deleted message stays in place with deleted_at set and no body.

|  |  |
|---|---|
| Route | [`GET /api/chat/{channel}/messages`](api.md#get-apichatchannelmessages) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `after` | integer | no | at least 0 | Messages newer than this seq: catching up. Takes precedence over before. |
| `before` | integer | no | at least 0 | Messages older than this seq: scrolling back. Default: the newest. |
| `channel` | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `limit` | integer | no | 1 to 200; default `50` |  |

## list_my_sessions

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_people

Everyone with an active account, a page at a time: id, display name and avatar. Who you can message, and how to draw a seat or a message.

|  |  |
|---|---|
| Route | [`GET /api/people`](api.md#get-apipeople) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_team

People with an active account, a page at a time: id and display name. Use the id wherever another tool asks for a user. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/team`](api.md#get-apiteam) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## mark_chat_read

Moves how far you have read a channel on to seq. It never moves back.

|  |  |
|---|---|
| Route | [`POST /api/chat/{channel}/read`](api.md#post-apichatchannelread) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |
| `seq` | integer | yes | at least 0 | The newest message you have seen. |

## mint_api_key

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Route | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

## my_storage

How many bytes your files use, and your quota (files.quota_bytes_per_user, always above 0).

|  |  |
|---|---|
| Route | [`GET /api/account/storage`](api.md#get-apiaccountstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## remove_bot

The host takes a computer player's seat away in a game that has not started.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/bots/remove`](api.md#post-apigamesgame_idbotsremove) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `user_id` | integer | yes | at least 1 | The bot's user_id, from the game's seats (seats with bot true). |

## rename_account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Route | [`POST /api/account/rename`](api.md#post-apiaccountrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

## rename_game

The host, or an admin, gives a table a new name.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/rename`](api.md#post-apigamesgame_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `name` | string | yes | 1 to 80 characters | The table's new name, 1-80 characters. |

## restore_game

Puts back a game deleted in the last 10 minutes, as it was, with its history and chat. Whoever deleted it, or an admin, may restore it.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/restore`](api.md#post-apigamesgame_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## resume_bots

After a take-back the bots wait, so they do not make the move again at once. This lets them play.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/resume`](api.md#post-apigamesgame_idresume) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## revoke_my_other_sessions

End every session your account has: through an API key there is no current device to keep, so every browser signs in again. API keys keep working. Answers with how many were removed.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## revoke_my_session

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## revoke_my_session_bulk

Runs revoke_my_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## send_message

Posts to the global room, a table you are seated at, or a dm (dm:<a>-<b>, where you are a or b, lower id first). At most 8 messages in 10 seconds.

|  |  |
|---|---|
| Route | [`POST /api/chat/{channel}/messages`](api.md#post-apichatchannelmessages) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `body` | string | yes | 1 to 2000 characters | Plain text, 1-2000 characters. |
| `channel` | string | yes |  | global, game:<game_id> or dm:<lower user id>-<higher user id>. |

## set_avatar

An icon (from the list the account screen offers) or an emoji, on one of 12 colors. Replaces any picture.

|  |  |
|---|---|
| Route | [`POST /api/account/avatar`](api.md#post-apiaccountavatar) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `color` | integer | yes | 0 to 11 | Background color, 0-11. |
| `emoji` | string | no |  | For kind emoji: one emoji. |
| `icon` | string | no |  | For kind icon: a Bootstrap icon name without bi-, from the avatar list. |
| `kind` | string | yes | one of `icon`, `emoji` |  |

## set_bot_offers

By default a bot's offer passes you over when you do not have the cards it wants: it counts as declined and you are not asked. Turn that off to be asked either way, for example to make counter-offers. Applies at every table, from the next offer on.

|  |  |
|---|---|
| Route | [`POST /api/account/bot-offers`](api.md#post-apiaccountbot-offers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `possible_only` | boolean | yes |  | true has bots offer you only trades you have the cards for (the default); false has them ask you either way. |

## set_game_layout

Replace where your panels (players, chat, log, options) and pieces (status, dice, trade, roll, hand, ...) sit on the game screen: one JSON object of at most 64 KB. null puts the default arrangement back. whoami shows the current layout.

|  |  |
|---|---|
| Route | [`POST /api/account/layout`](api.md#post-apiaccountlayout) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `layout` | object or null | yes |  | Your table layout: one JSON object of at most 64 KB. The browser (static/js/layout.js) writes and cleans it: v, preset, zones (left, right, bottom, the board slots board_top_left, board_top_center, board_top_right, board_left, board_left_2, board_left_foot, board_right, board_bottom_left, board_bottom and board_bottom_right, bar_left, bar_center, bar_right, hidden, each with panels (players, chat, log and options may also float in a board slot) and, for the first three, mode tabs\|stack and a width or height), autohide, side_hidden, resizable (zone edges draggable outside customizing), and saved (named layouts, each {id, name, layout}). null puts the default arrangement back. |

## set_play_pace

Your pace for every table: how long each move by a bot, or by a seat on autoplay, is shown before the next. A table where you chose another pace (POST /api/games/{game_id}/seat) keeps it. The bots wait for the slowest pace among the people seated.

|  |  |
|---|---|
| Route | [`POST /api/account/pace`](api.md#post-apiaccountpace) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `pace_ms` | integer | yes | one of `0`, `300`, `800`, `1500`, `2500` | How long each computer move is shown, in milliseconds: 0 instant, 300 fast, 800 normal, 1500 slow, 2500 very slow. |

## set_seat_options

Turn autoplay on or off for your own seat, and choose how fast computer moves are shown at this table. Autoplay is a move of its own in the log. Replies with your new view.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/seat`](api.md#post-apigamesgame_idseat) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `autoplay` | boolean or null | no |  | true has the strongest bot play your seat for you until you turn it off; your hand stays yours to see. Only in a game being played. |
| `clear_pace` | boolean | no |  | true goes back to your account's pace at this table. |
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `pace_ms` | integer or null | no | one of `0`, `300`, `800`, `1500`, `2500` | This table's pace for you, in milliseconds (see POST /api/account/pace). |

## set_shortcuts

Replace your changed keyboard shortcuts: action name to binding, such as "search": "Mod+K" (Mod is Cmd on a Mac, Ctrl elsewhere). Send the whole set; an empty binding switches a key off, and {} puts every key back to its default. whoami shows the current set.

|  |  |
|---|---|
| Route | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `shortcuts` | map of string | yes |  | Action name to binding, such as "search": "Mod+K". Mod is Cmd on a Mac and Ctrl elsewhere. Only changed shortcuts are listed; an empty binding switches that key off. Replaces the whole set; {} puts every key back to its default. |

## set_takebacks

The host sets what players other than the host may do about take-backs. A person playing alone against bots may always.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/takebacks`](api.md#post-apigamesgame_idtakebacks) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |
| `takebacks` | string | yes | one of `off`, `request`, `free` | What players other than the host may do: off, never; request, ask the host each time; free, undo and redo as they like. |

## set_theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Route | [`POST /api/account/theme`](api.md#post-apiaccounttheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

## set_themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb. whoami shows the current list.

|  |  |
|---|---|
| Route | [`POST /api/account/themes`](api.md#post-apiaccountthemes) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of object or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## set_trade_window

On a wide screen the trade window stays open while an offer is out. This chooses whether it also stays open once a trade goes through. Applies at every table.

|  |  |
|---|---|
| Route | [`POST /api/account/trade-window`](api.md#post-apiaccounttrade-window) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `stays_open` | boolean | yes |  | true keeps the trade window open after a trade goes through, ready for the next one; false closes it (the default). |

## share_game_layout

Saves a table layout under a short random id, so it can be shared as /table-layout#share=<id>. Sharing the same name and layout again returns the same id. Each account keeps its 100 newest.

|  |  |
|---|---|
| Route | [`POST /api/layouts/shared`](api.md#post-apilayoutsshared) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `layout` | object | yes |  | The layout to share: one JSON object of at most 64 KB, the core of a table layout (v, preset, zones, autohide, side_hidden). The browser cleans it when it is opened. |
| `name` | string | yes |  | What the layout is called; at most 60 characters. |

## start_game

The host deals a random board for the players seated now (2-6) with the options chosen when it was made. Seats close.

|  |  |
|---|---|
| Route | [`POST /api/games/{game_id}/start`](api.md#post-apigamesgame_idstart) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  | The game's id, from GET /api/games. |

## whoami

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Route | [`GET /api/me`](api.md#get-apime) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## HTTP only

Routes an API key may call that have no tool, and why.

| Route | Why |
|---|---|
| [`GET /api/admin/users/{user_id}/keys`](api.md#get-apiadminusersuser_idkeys) | Manages API keys, which no MCP tool does. |
| [`GET /api/api.json`](api.md#get-apiapijson) | The API reference itself; GET /api/mcp.json is the MCP one. |
| [`GET /api/api.md`](api.md#get-apiapimd) | The API reference itself, for people; GET /api/api.json is the same as JSON. |
| [`GET /api/mcp.json`](api.md#get-apimcpjson) | The MCP reference itself; tools/list gives the same list. |
| [`GET /api/mcp.md`](api.md#get-apimcpmd) | The MCP reference itself, for people; tools/list gives the same list. |
| [`GET /api/owner/instances`](api.md#get-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`GET /api/people/{user_id}/avatar.png`](api.md#get-apipeopleuser_idavatarpng) | An image: fetch it over HTTP with the same key. |
| [`GET /metrics`](api.md#get-metrics) | Scraped by Prometheus over HTTP. |
| [`POST /api/account/avatar/image`](api.md#post-apiaccountavatarimage) | Picture bytes: MCP messages are JSON. Send the file to this address with the same key. |
| [`POST /api/admin/keys/{key_id}/revoke`](api.md#post-apiadminkeyskey_idrevoke) | Manages API keys, which no MCP tool does. |
| [`POST /api/admin/users/{user_id}/export`](api.md#post-apiadminusersuser_idexport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/import`](api.md#post-apiadminusersuser_idimport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/keys`](api.md#post-apiadminusersuser_idkeys) | Makes an API key, which no MCP tool does. |
| [`POST /api/files/{file_id}/chunks/{index}`](api.md#post-apifilesfile_idchunksindex) | File bytes: MCP messages are JSON, and clients cap their size. files_start_upload says where to send each piece, with the same key. |
| [`POST /api/keys/self/revoke`](api.md#post-apikeysselfrevoke) | Revokes the calling key: over MCP it would end the connection's own key. |
| [`POST /api/keys/self/rotate`](api.md#post-apikeysselfrotate) | Makes an API key's credential, which no MCP tool does. |
| [`POST /api/logout`](api.md#post-apilogout) | Ends a browser session; a key has none to end. |
| [`POST /api/logs/events`](api.md#post-apilogsevents) | The browser's own activity reports (track.js), not an action. |
| [`POST /api/owner/instances`](api.md#post-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/admins`](api.md#post-apiownerinstancesiidadmins) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/rename`](api.md#post-apiownerinstancesiidrename) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/users/{user_id}/move`](api.md#post-apiownerinstancesiidusersuser_idmove) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/portal/owner-login-link`](api.md#post-apiportalowner-login-link) | ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| [`POST /mcp`](api.md#post-mcp) | The MCP endpoint itself. |
