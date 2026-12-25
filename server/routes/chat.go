package routes

import (
	errors "errors"
	sort "sort"
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "settlers/server/apidoc"
	db "settlers/server/db"
	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
	stream "settlers/server/stream"
)

// Chat: the global room, each table's own chat, and conversations between two
// people. Who may read and post where is decided in one place, chatChannel.
// Open pages hear about new messages on /api/chat/stream, which, like the
// games stream, only says which channel to look at again; a dm's nudge goes
// only to its two people.

const (
	chatPageDefault = 50
	chatPageMax     = 200
	// chatUnreadCap is as far as an unread count goes (the page shows 99+).
	chatUnreadCap = 100
	// chatBurst messages per chatWindow is how fast one person may post.
	chatBurst  = 8
	chatWindow = 10 * time.Second
)

// chatBudget is each person's recent posts, for the rate limit. It lives in
// this process only, which is all a rate limit needs. User ids repeat across
// instances, so a person is their instance's scope and id together
// (security.AccountKey).
type chatBudget struct {
	lock  sync.Mutex
	posts map[ models.ScopedID ][]time.Time
}

// spend reports whether user_id may post now, counting the post if so.
func ( budget *chatBudget ) spend( user_id models.ScopedID ) ( ok bool ) {
	budget.lock.Lock()
	defer budget.lock.Unlock()
	if budget.posts == nil { budget.posts = map[ models.ScopedID ][]time.Time{} }
	now := time.Now()
	recent := budget.posts[ user_id ][ :0 ]
	for _ , at := range budget.posts[ user_id ] {
		if now.Sub( at ) < chatWindow { recent = append( recent , at ) }
	}
	ok = len( recent ) < chatBurst
	if ok { recent = append( recent , now ) }
	if len( recent ) == 0 {
		delete( budget.posts , user_id )
	} else {
		budget.posts[ user_id ] = recent
	}
	return
}

type channelPath struct {
	Channel string `json:"channel" path:"channel" jsonschema_description:"global, game:<game_id> or dm:<lower user id>-<higher user id>."`
}

type messagePath struct {
	channelPath
	Seq uint64 `json:"seq" path:"seq" jsonschema:"minimum=1" jsonschema_description:"The message's seq." error:"bad message number"`
}

type messageRow struct {
	Seq        uint64     `json:"seq"`
	Channel    string     `json:"channel"`
	AuthorID   uint64     `json:"author_id"`
	AuthorName string     `json:"author_name"`
	Body       string     `json:"body" jsonschema_description:"Plain text. Empty once deleted."`
	CreatedAt  time.Time  `json:"created_at"`
	EditedAt   *time.Time `json:"edited_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}

func ( messageRow ) APIName() ( name string ) { name = "Message"; return }

func newMessageRow( message *models.Message ) ( row messageRow ) {
	row = messageRow{
		Seq: message.Seq , Channel: message.Channel , AuthorID: message.AuthorID , AuthorName: message.AuthorName ,
		Body: message.Body , CreatedAt: message.CreatedAt , EditedAt: message.EditedAt , DeletedAt: message.DeletedAt ,
	}
	return
}

// chatRefusal maps a model error to what the caller is told.
func chatRefusal( err error ) ( result error ) {
	switch {
	case errors.Is( err , db.ErrNotFound ):
		result = refuse( fiber.StatusNotFound , "no such message" )
	case errors.Is( err , models.ErrBadMessage ) , errors.Is( err , models.ErrDMSelf ):
		result = refuse( fiber.StatusBadRequest , err.Error() )
	case errors.Is( err , models.ErrNotAuthor ):
		result = refuse( fiber.StatusForbidden , err.Error() )
	case errors.Is( err , models.ErrMessageDeleted ):
		result = refuse( fiber.StatusConflict , err.Error() )
	default:
		result = err
	}
	return
}

// chatChannel is the one place that says who may read and post where:
//
//   global          anyone signed in reads and posts
//   game:<id>       anyone signed in reads (spectators too); its seated players post
//   dm:<a>-<b>      only a and b; posting needs the other to be an active person
//
// A dm someone is not part of answers 404, the same as one that does not
// exist, so nobody can find out who talks to whom. A viewer never gets this
// far with a post: the guard answers 403 view_only first.
//
// at is where the channel is: a table's chat is in the table's instance, and
// everything else in the caller's own.
func ( handlers *Handlers ) chatChannel( c fiber.Ctx , name string , write bool ) ( channel models.Channel , at *place , err error ) {
	user := security.UserFrom( c )
	at = handlers.ours( c )
	channel , parse_err := models.ParseChannel( name )
	if parse_err != nil {
		err = refuse( fiber.StatusNotFound , "no such channel" )
		return
	}
	switch channel.Kind {
	case models.ChannelKindGame:
		if at , err = handlers.tableOf( c , channel.GameID ); err != nil { return }
		game , get_err := models.GetGame( at.store , channel.GameID )
		switch {
		case errors.Is( get_err , db.ErrNotFound ):
			err = refuse( fiber.StatusNotFound , "no such channel" )
		case get_err != nil:
			err = get_err
		case write && game.SeatOf( at.me ) < 0:
			err = refuse( fiber.StatusForbidden , "only players at this table can post in its chat" )
		}
	case models.ChannelKindDM:
		if channel.Has( user.ID ) == false {
			err = refuse( fiber.StatusNotFound , "no such channel" )
			return
		}
		if write == false { return }
		other , get_err := handlers.accountIn( at.scope , at.store , channel.Other( user.ID ) )
		switch {
		case errors.Is( get_err , db.ErrNotFound ):
			err = refuse( fiber.StatusNotFound , "no such person" )
		case get_err != nil:
			err = get_err
		case other.Disabled() || other.IsService():
			err = refuse( fiber.StatusForbidden , "that account cannot receive messages" )
		}
	}
	return
}

// chatChangedIn tells the open pages that should know that a channel of
// scope's instance changed: only pages of that instance, where channel names
// and user ids mean what they mean there. A table's chat is one chat for
// every instance playing together, so their pages hear of it too; the global
// room and dms have a copy in each, told apart (eachCopy).
func ( handlers *Handlers ) chatChangedIn( scope string , channel models.Channel ) {
	if handlers.ChatStreams == nil || scope == "" { return }
	if channel.Kind == models.ChannelKindDM {
		handlers.ChatStreams.PublishTo( scope , channel.Users[ : ] , "chat" , channel.Name )
		return
	}
	handlers.ChatStreams.Publish( scope , "chat" , channel.Name )
	if channel.Kind != models.ChannelKindGame { return }
	for _ , there := range handlers.linkedTo( scope ) { handlers.ChatStreams.Publish( there.IID , "chat" , channel.Name ) }
}

type listMessagesRequest struct {
	channelPath
	Before uint64 `json:"before,omitempty" query:"before" jsonschema:"minimum=0" jsonschema_description:"Messages older than this seq: scrolling back. Default: the newest."`
	After  uint64 `json:"after,omitempty" query:"after" jsonschema:"minimum=0" jsonschema_description:"Messages newer than this seq: catching up. Takes precedence over before."`
	Limit  int    `json:"limit,omitempty" query:"limit" jsonschema:"minimum=1,maximum=200,default=50" error:"limit must be 1-200"`
}

type listMessagesReply struct {
	Messages []messageRow `json:"messages" jsonschema_description:"Oldest first."`
	More     bool         `json:"more" jsonschema_description:"Whether there are older messages than these (or, with after, newer ones)."`
	ReadSeq  uint64       `json:"read_seq" jsonschema_description:"The newest message you have marked read here."`
	MayPost  bool         `json:"may_post" jsonschema_description:"Whether you may post here."`
	MayModerate bool      `json:"may_moderate" jsonschema_description:"Whether you may delete other people's messages here."`
}

// @route("GET /api/chat/{channel}/messages", summary="Read a chat",
//     tag="Chat", errors=(404,),
//     description="A page of one channel's messages, oldest first: the newest by default, older ones with "
//         "before, newer ones with after. A deleted message stays in place with deleted_at set and no body.",
//     mcp="list_messages", read_only=True,
// )
func ( handlers *Handlers ) listMessages( c fiber.Ctx , in *listMessagesRequest ) ( reply *listMessagesReply , err error ) {
	channel , at , err := handlers.chatChannel( c , in.Channel , false )
	if err != nil { return }
	limit := in.Limit
	if limit == 0 { limit = chatPageDefault }
	if limit < 1 || limit > chatPageMax {
		err = refuse( fiber.StatusBadRequest , "limit must be 1-200" )
		return
	}
	messages , more , err := models.ListMessages( at.store , channel.Name , in.Before , in.After , limit )
	if err != nil { return }
	read , err := models.GetChatRead( at.store , at.me , channel.Name )
	if err != nil { return }
	reply = &listMessagesReply{ Messages: make( []messageRow , 0 , len( messages ) ) , More: more , ReadSeq: read.LastSeq }
	for _ , message := range messages { reply.Messages = append( reply.Messages , at.message( message ) ) }
	reply.MayModerate = at.admin && channel.Kind != models.ChannelKindDM
	_ , _ , post_err := handlers.chatChannel( c , in.Channel , true )
	reply.MayPost = post_err == nil && security.ActorFrom( c ).Role != models.RoleViewer
	return
}

type sendMessageRequest struct {
	channelPath
	Body string `json:"body" jsonschema:"minLength=1,maxLength=2000" jsonschema_description:"Plain text, 1-2000 characters." error:"a message must be 1-2000 characters"`
}

type messageReply struct {
	Message messageRow `json:"message"`
}

// @route("POST /api/chat/{channel}/messages", summary="Send a message",
//     tag="Chat", status=201, errors=(403, 404, 429),
//     description="Posts to the global room, a table you are seated at, or a dm (dm:<a>-<b>, where you are a "
//         "or b, lower id first). At most 8 messages in 10 seconds.",
//     mcp="send_message",
// )
func ( handlers *Handlers ) sendMessage( c fiber.Ctx , in *sendMessageRequest ) ( reply *messageReply , err error ) {
	channel , at , err := handlers.chatChannel( c , in.Channel , true )
	if err != nil { return }
	user := security.UserFrom( c )
	if handlers.chatPosts.spend( security.AccountKey( c , user.ID ) ) == false {
		err = refuse( fiber.StatusTooManyRequests , "slow down: too many messages at once" )
		return
	}
	message , err := models.PostMessage( at.store , channel , at.me , user.DisplayName , in.Body )
	if err != nil {
		err = chatRefusal( err )
		return
	}
	handlers.chatChangedIn( at.scope , channel )
	handlers.eachCopy( c , channel , func( there *place , theirs models.Channel ) error {
		return models.CopyMessage( there.store , theirs , there.towards( message ) )
	} )
	reply = &messageReply{ Message: at.message( message ) }
	return
}

type editMessageRequest struct {
	messagePath
	Body string `json:"body" jsonschema:"minLength=1,maxLength=2000" jsonschema_description:"The new text." error:"a message must be 1-2000 characters"`
}

// @route("POST /api/chat/{channel}/messages/{seq}/edit", summary="Edit a message",
//     tag="Chat", errors=(403, 404, 409),
//     description="Changes the text of a message you wrote. A deleted message cannot be edited.",
//     mcp="edit_message",
// )
func ( handlers *Handlers ) editMessage( c fiber.Ctx , in *editMessageRequest ) ( reply *messageReply , err error ) {
	channel , at , err := handlers.chatChannel( c , in.Channel , false )
	if err != nil { return }
	message , err := models.EditMessage( at.store , channel.Name , in.Seq , at.me , in.Body )
	if err != nil {
		err = chatRefusal( err )
		return
	}
	handlers.chatChangedIn( at.scope , channel )
	handlers.changeCopies( c , channel , message )
	reply = &messageReply{ Message: at.message( message ) }
	return
}

// @route("POST /api/chat/{channel}/messages/{seq}/delete", summary="Delete a message",
//     tag="Chat", errors=(403, 404),
//     description="Removes the text of a message you wrote; it stays in place marked deleted. An admin may "
//         "delete anyone's message in the global room and table chats, never in a dm.",
//     mcp="delete_message", destructive=True,
// )
func ( handlers *Handlers ) deleteMessage( c fiber.Ctx , in *messagePath ) ( reply *messageReply , err error ) {
	channel , at , err := handlers.chatChannel( c , in.Channel , false )
	if err != nil { return }
	message , err := models.DeleteMessage( at.store , channel , in.Seq , at.me , at.admin )
	if err != nil {
		err = chatRefusal( err )
		return
	}
	if message.AuthorID != at.me {
		handlers.audit( c , logs.KindAdmin , "chat message deleted" , fiber.Map{ "channel": channel.Name , "seq": message.Seq , "author_id": message.AuthorID } )
	}
	handlers.chatChangedIn( at.scope , channel )
	// An admin runs their own instance: what they delete of a linked one's
	// people goes from their own copy only, unless they are the owner.
	if models.LinkedNumber( message.AuthorID ) == 0 || security.UserFrom( c ).IsSeat() { handlers.changeCopies( c , channel , message ) }
	reply = &messageReply{ Message: at.message( message ) }
	return
}

// changeCopies brings the linked instances' copies of a message up to date
// with an edit or a delete.
func ( handlers *Handlers ) changeCopies( c fiber.Ctx , channel models.Channel , message *models.Message ) {
	handlers.eachCopy( c , channel , func( there *place , theirs models.Channel ) error {
		return models.ChangeCopy( there.store , theirs , there.towards( message ) )
	} )
}

type markReadRequest struct {
	channelPath
	Seq uint64 `json:"seq" jsonschema:"minimum=0" jsonschema_description:"The newest message you have seen."`
}

// @route("POST /api/chat/{channel}/read", summary="Mark a chat read",
//     tag="Chat", errors=(404,),
//     description="Moves how far you have read a channel on to seq. It never moves back.",
//     mcp="mark_chat_read",
// )
func ( handlers *Handlers ) markChatRead( c fiber.Ctx , in *markReadRequest ) ( reply *okReply , err error ) {
	channel , at , err := handlers.chatChannel( c , in.Channel , false )
	if err != nil { return }
	user := security.UserFrom( c )
	if err = models.MarkRead( at.store , at.me , channel.Name , in.Seq ); err != nil { return }
	// Your other tabs update their unread counts.
	if handlers.ChatStreams != nil { handlers.ChatStreams.PublishTo( security.ScopeFrom( c ) , []uint64{ user.ID } , "read" , channel.Name ) }
	reply = &okReply{ Ok: true }
	return
}

type conversationRow struct {
	Channel  string     `json:"channel"`
	With     personRow  `json:"with"`
	LastAt   *time.Time `json:"last_at" jsonschema_description:"When the newest message was sent."`
	LastText string     `json:"last_text" jsonschema_description:"The start of the newest message."`
	Unread   int        `json:"unread" jsonschema_description:"Messages from the other person you have not read, up to 100."`
}

func ( conversationRow ) APIName() ( name string ) { name = "Conversation"; return }

type conversationsReply struct {
	Conversations []conversationRow `json:"conversations" jsonschema_description:"Your dms, the most recent first."`
	GlobalUnread  int               `json:"global_unread" jsonschema_description:"Unread messages in the global room, up to 100."`
}

// @route("GET /api/chat/conversations", summary="Your conversations",
//     tag="Chat",
//     description="Everyone you have a dm with, the most recent first, with unread counts; and how much of the "
//         "global room you have not read.",
//     mcp="list_conversations", read_only=True,
// )
func ( handlers *Handlers ) listConversations( c fiber.Ctx , in *apidoc.None ) ( reply *conversationsReply , err error ) {
	user := security.UserFrom( c )
	reads , err := models.ListChatReads( handlers.store( c ) , user.ID )
	if err != nil { return }
	reply = &conversationsReply{ Conversations: []conversationRow{} }
	global_seen := uint64( 0 )
	for _ , read := range reads {
		if read.Channel == models.ChannelGlobal {
			global_seen = read.LastSeq
			continue
		}
		channel , parse_err := models.ParseChannel( read.Channel )
		if parse_err != nil || channel.Kind != models.ChannelKindDM { continue }
		with , found , with_err := handlers.talkedWith( c , channel )
		if with_err != nil {
			err = with_err
			return
		}
		if found == false { continue }
		row := conversationRow{ Channel: channel.Name , With: with }
		last , last_err := models.LastMessage( handlers.store( c ) , channel.Name )
		if last_err != nil {
			err = last_err
			return
		}
		if last != nil {
			at := last.CreatedAt
			row.LastAt = &at
			row.LastText = clip( last.Body , 80 )
		}
		if row.Unread , err = models.CountUnread( handlers.store( c ) , channel.Name , user.ID , read.LastSeq , chatUnreadCap ); err != nil { return }
		reply.Conversations = append( reply.Conversations , row )
	}
	sort.SliceStable( reply.Conversations , func( i int , j int ) bool {
		left , right := reply.Conversations[ i ].LastAt , reply.Conversations[ j ].LastAt
		if left == nil || right == nil { return right == nil && left != nil }
		return left.After( *right )
	} )
	reply.GlobalUnread , err = models.CountUnread( handlers.store( c ) , models.ChannelGlobal , user.ID , global_seen , chatUnreadCap )
	return
}

// talkedWith is the other person of one of the caller's dms. Someone whose
// instance is no longer linked goes by the name they last wrote under: the
// conversation stays, to read.
func ( handlers *Handlers ) talkedWith( c fiber.Ctx , channel models.Channel ) ( with personRow , found bool , err error ) {
	at := handlers.ours( c )
	other_id := channel.Other( at.me )
	other , get_err := handlers.accountIn( at.scope , at.store , other_id )
	if get_err == nil {
		with , found = newPersonRow( other ) , true
		return
	}
	if models.LinkedNumber( other_id ) == 0 { return }
	name , err := models.LastAuthorName( at.store , channel.Name , other_id )
	with , found = personRow{ ID: other_id , DisplayName: name } , name != ""
	return
}

// clip is at most length characters of text.
func clip( text string , length int ) ( clipped string ) {
	runes := []rune( text )
	clipped = text
	if len( runes ) > length { clipped = string( runes[ :length ] ) + "…" }
	return
}

// streamChat nudges open pages when a chat they can read changes: event
// "chat", data the channel; "read" when you read a channel in another tab;
// "person" when someone's name or avatar changes, data their id.
//
// @route("GET /api/chat/stream", summary="Chat changes as they happen",
//     tag="Chat", access=SESSION_ONLY, reply_type="text/event-stream",
// )
func ( handlers *Handlers ) streamChat( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	credential , cookie_err := handlers.Guard.DecryptCookie( c.Cookies( handlers.cfg().SessionCookieName() ) )
	scope := security.ScopeFrom( c )
	if cookie_err != nil || handlers.ChatStreams == nil || scope == "" {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	user := security.UserFrom( c )
	err = stream.ServeFor( c , handlers.ChatStreams.For( scope ) , user.ID , func() bool {
		return handlers.Guard.StillSignedInAs( credential )
	} )
	return
}
