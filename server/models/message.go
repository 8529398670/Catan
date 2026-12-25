package models

import (
	errors "errors"
	fmt "fmt"
	strconv "strconv"
	strings "strings"
	time "time"
	unicode "unicode"
	utf8 "unicode/utf8"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// Chat. A message belongs to one channel:
//
//   global            the room everyone signed in shares
//   game:<game_id>    one table's own chat
//   dm:<low>-<high>   two people, by user id, the lower first
//
// A message's key is its channel, a 0x00 byte and its sequence number as 20
// digits, so one channel is one contiguous range of the bucket in the order
// it was written: a page of history is a cursor scan, not a sort. The
// sequence comes from the bucket, so it is unique across every channel and a
// message is named by its channel and seq.
//
// Deleting leaves the message in place with its text gone (a tombstone), so a
// conversation still reads in order and everyone sees that something was
// removed.

const (
	ChannelGlobal = "global"

	channelGamePrefix = "game:"
	channelDMPrefix   = "dm:"

	MessageBodyMax = 2000
	// GlobalChatKeep is how many of the global room's newest messages the
	// hourly purge job keeps. Table chats go with their table and dms are
	// kept.
	GlobalChatKeep = 5000
	// gameIDMax bounds a table id in a channel name: GenerateURLToken( 9 )
	// is 12 characters, so this is room to spare.
	gameIDMax = 64
)

// Channel kinds, as ParseChannel names them.
const (
	ChannelKindGlobal = "global"
	ChannelKindGame   = "game"
	ChannelKindDM     = "dm"
)

var (
	ErrBadChannel      = errors.New( "no such channel" )
	ErrBadMessage      = errors.New( "a message must be 1-2000 characters" )
	ErrNotAuthor       = errors.New( "only whoever wrote a message may do that" )
	ErrMessageDeleted  = errors.New( "that message was deleted" )
	ErrDMSelf          = errors.New( "you cannot message yourself" )
)

// Channel is a parsed channel name.
type Channel struct {
	Name   string
	Kind   string
	GameID string
	// Users are the two people of a dm, the lower id first.
	Users [ 2 ]uint64
}

// DMChannel is the name of the conversation between two people.
func DMChannel( a uint64 , b uint64 ) ( name string ) {
	if b < a { a , b = b , a }
	name = fmt.Sprintf( "%s%d-%d" , channelDMPrefix , a , b )
	return
}

// GameChannel is the name of one table's chat.
func GameChannel( game_id string ) ( name string ) {
	name = channelGamePrefix + game_id
	return
}

// ParseChannel reads a channel name, refusing anything that is not exactly
// one of the three shapes: the name is part of every key, so a stray
// character must not be able to reach into another channel's range.
func ParseChannel( name string ) ( channel Channel , err error ) {
	channel.Name = name
	switch {
	case name == ChannelGlobal:
		channel.Kind = ChannelKindGlobal
	case strings.HasPrefix( name , channelGamePrefix ):
		channel.Kind = ChannelKindGame
		channel.GameID = strings.TrimPrefix( name , channelGamePrefix )
		if validGameID( channel.GameID ) == false { err = ErrBadChannel }
	case strings.HasPrefix( name , channelDMPrefix ):
		channel.Kind = ChannelKindDM
		low_text , high_text , found := strings.Cut( strings.TrimPrefix( name , channelDMPrefix ) , "-" )
		low , low_err := strconv.ParseUint( low_text , 10 , 64 )
		high , high_err := strconv.ParseUint( high_text , 10 , 64 )
		switch {
		case found == false || low_err != nil || high_err != nil || low == 0 || high == 0:
			err = ErrBadChannel
		case low >= high:
			err = ErrBadChannel
		// The canonical spelling only, so one pair never has two channels.
		case DMChannel( low , high ) != name:
			err = ErrBadChannel
		default:
			channel.Users = [ 2 ]uint64{ low , high }
		}
	default:
		err = ErrBadChannel
	}
	return
}

func validGameID( game_id string ) ( result bool ) {
	if game_id == "" || len( game_id ) > gameIDMax { return }
	for _ , character := range game_id {
		ok := ( character >= 'a' && character <= 'z' ) || ( character >= 'A' && character <= 'Z' ) ||
			( character >= '0' && character <= '9' ) || character == '-' || character == '_'
		if ok == false { return }
	}
	result = true
	return
}

// Has is whether user_id is one of a dm's two people.
func ( channel Channel ) Has( user_id uint64 ) ( result bool ) {
	result = channel.Kind == ChannelKindDM && ( channel.Users[ 0 ] == user_id || channel.Users[ 1 ] == user_id )
	return
}

// Other is the person in a dm who is not user_id.
func ( channel Channel ) Other( user_id uint64 ) ( other uint64 ) {
	other = channel.Users[ 0 ]
	if other == user_id { other = channel.Users[ 1 ] }
	return
}

type Message struct {
	Seq        uint64     `json:"seq"`
	Channel    string     `json:"channel"`
	AuthorID   uint64     `json:"author_id"`
	AuthorName string     `json:"author_name"`
	Body       string     `json:"body"`
	CreatedAt  time.Time  `json:"created_at"`
	EditedAt   *time.Time `json:"edited_at,omitempty"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
	DeletedBy  uint64     `json:"deleted_by,omitempty"`
	// Ref is the same on every linked instance's copy of a message in the
	// global room or a dm (linked.go), so an edit or a delete finds them. It
	// never leaves the server.
	Ref        string     `json:"ref,omitempty"`
}

func channelPrefix( channel string ) ( prefix []byte ) {
	prefix = append( []byte( channel ) , 0 )
	return
}

func messageKey( channel string , seq uint64 ) ( key []byte ) {
	key = append( channelPrefix( channel ) , []byte( fmt.Sprintf( "%020d" , seq ) )... )
	return
}

// CleanMessageBody trims a message and checks it: 1-2000 characters, with
// no control characters but line breaks and tabs.
func CleanMessageBody( body string ) ( cleaned string , err error ) {
	body = strings.ReplaceAll( body , "\r\n" , "\n" )
	var built strings.Builder
	for _ , character := range body {
		if character == utf8.RuneError { continue }
		if unicode.IsControl( character ) && character != '\n' && character != '\t' { continue }
		built.WriteRune( character )
	}
	cleaned = strings.TrimSpace( built.String() )
	length := utf8.RuneCountInString( cleaned )
	if length < 1 || length > MessageBodyMax {
		cleaned = ""
		err = ErrBadMessage
	}
	return
}

// PostMessage adds a message to a channel. Whether the author may post there
// is the caller's to decide. Posting to a dm also starts the conversation for
// both people (their read markers), and every post counts as read by its
// author.
func PostMessage( store *db.Store , channel Channel , author_id uint64 , author_name string , body string ) ( message *Message , err error ) {
	cleaned , err := CleanMessageBody( body )
	if err != nil { return }
	if channel.Kind == ChannelKindDM && channel.Users[ 0 ] == channel.Users[ 1 ] {
		err = ErrDMSelf
		return
	}
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		seq , tx_err := tx.NextSequence( db.BucketMessages )
		if tx_err != nil { return }
		message = &Message{
			Seq: seq , Channel: channel.Name , AuthorID: author_id , AuthorName: author_name ,
			Body: cleaned , CreatedAt: time.Now().UTC() ,
		}
		if channel.Kind != ChannelKindGame { message.Ref = encryption.GenerateURLToken( 9 ) }
		if tx_err = tx.Put( db.BucketMessages , messageKey( channel.Name , seq ) , message ); tx_err != nil { return }
		if channel.Kind == ChannelKindDM {
			other := channel.Other( author_id )
			// Someone in a linked instance has their marker there, with their
			// copy of the message.
			if LinkedNumber( other ) == 0 {
				if tx_err = touchReadTx( tx , other , channel.Name , 0 , message.CreatedAt ); tx_err != nil { return }
			}
		}
		tx_err = touchReadTx( tx , author_id , channel.Name , seq , message.CreatedAt )
		return
	} )
	if err != nil { message = nil }
	return
}

// GetMessage is db.ErrNotFound when there is no such message.
func GetMessage( store *db.Store , channel string , seq uint64 ) ( message *Message , err error ) {
	message = &Message{}
	if err = store.Get( db.BucketMessages , messageKey( channel , seq ) , message ); err != nil { message = nil }
	return
}

// ListMessages is up to limit messages of one channel, oldest first. With
// after, the ones after that seq (catching up); otherwise the newest ones
// before before, or the newest of all when before is 0 (scrolling back).
// more is whether there are older ones than the first returned (or, after,
// newer ones than the last).
func ListMessages( store *db.Store , channel string , before uint64 , after uint64 , limit int ) ( messages []*Message , more bool , err error ) {
	messages = []*Message{}
	prefix := channelPrefix( channel )
	visit := func( key []byte , item any ) bool {
		if len( messages ) == limit {
			more = true
			return false
		}
		messages = append( messages , item.( *Message ) )
		return true
	}
	make_item := func() any { return &Message{} }
	if after > 0 {
		err = store.ScanPrefix( db.BucketMessages , prefix , messageKey( channel , after + 1 ) , false , make_item , visit )
		return
	}
	var from []byte
	if before > 0 { from = messageKey( channel , before - 1 ) }
	if before == 1 { return }
	err = store.ScanPrefix( db.BucketMessages , prefix , from , true , make_item , visit )
	for left , right := 0 , len( messages ) - 1; left < right; left , right = left + 1 , right - 1 {
		messages[ left ] , messages[ right ] = messages[ right ] , messages[ left ]
	}
	return
}

// LastMessage is a channel's newest message, nil when it has none.
func LastMessage( store *db.Store , channel string ) ( message *Message , err error ) {
	err = store.ScanPrefix( db.BucketMessages , channelPrefix( channel ) , nil , true ,
		func() any { return &Message{} } ,
		func( key []byte , item any ) bool {
			message = item.( *Message )
			return false
		} )
	return
}

// CountUnread is how many messages in a channel after seq someone other than
// user_id wrote and nobody deleted, counting no further than limit.
func CountUnread( store *db.Store , channel string , user_id uint64 , seq uint64 , limit int ) ( count int , err error ) {
	err = store.ScanPrefix( db.BucketMessages , channelPrefix( channel ) , messageKey( channel , seq + 1 ) , false ,
		func() any { return &Message{} } ,
		func( key []byte , item any ) bool {
			message := item.( *Message )
			if message.AuthorID != user_id && message.DeletedAt == nil { count++ }
			return count < limit
		} )
	return
}

// EditMessage changes a message's text. Only its author may, and not once it
// is deleted.
func EditMessage( store *db.Store , channel string , seq uint64 , actor_id uint64 , body string ) ( message *Message , err error ) {
	cleaned , err := CleanMessageBody( body )
	if err != nil { return }
	err = store.UpdateValue( db.BucketMessages , messageKey( channel , seq ) ,
		func() any { return &Message{} } ,
		func( item any ) ( edit_err error ) {
			found := item.( *Message )
			switch {
			case found.AuthorID != actor_id:
				edit_err = ErrNotAuthor
			case found.DeletedAt != nil:
				edit_err = ErrMessageDeleted
			default:
				if found.Body != cleaned {
					now := time.Now().UTC()
					found.Body = cleaned
					found.EditedAt = &now
				}
				message = found
			}
			return
		} )
	if err != nil { message = nil }
	return
}

// DeleteMessage clears a message's text and marks it deleted. Its author may;
// so may an admin (as_admin), except in a dm. Deleting it again changes
// nothing.
func DeleteMessage( store *db.Store , channel Channel , seq uint64 , actor_id uint64 , as_admin bool ) ( message *Message , err error ) {
	err = store.UpdateValue( db.BucketMessages , messageKey( channel.Name , seq ) ,
		func() any { return &Message{} } ,
		func( item any ) ( delete_err error ) {
			found := item.( *Message )
			allowed := found.AuthorID == actor_id || ( as_admin && channel.Kind != ChannelKindDM )
			if allowed == false {
				delete_err = ErrNotAuthor
				return
			}
			if found.DeletedAt == nil {
				now := time.Now().UTC()
				found.Body = ""
				found.DeletedAt = &now
				found.DeletedBy = actor_id
			}
			message = found
			return
		} )
	if err != nil { message = nil }
	return
}

// DeleteChannel removes a channel's messages and everyone's read markers for
// it: what happens to a table's chat when the table goes.
func DeleteChannel( store *db.Store , channel string ) ( err error ) {
	if _ , err = store.DeletePrefix( db.BucketMessages , channelPrefix( channel ) , nil ); err != nil { return }
	_ , err = store.DeleteWhere( db.BucketChatReads , func() any { return &ChatRead{} } , func( key []byte , item any ) bool {
		return item.( *ChatRead ).Channel == channel
	} )
	return
}

// TrimChannel keeps the newest keep messages of a channel and removes the
// rest, reporting how many went.
func TrimChannel( store *db.Store , channel string , keep int ) ( removed int , err error ) {
	if keep < 1 { return }
	var cutoff []byte
	seen := 0
	err = store.ScanPrefix( db.BucketMessages , channelPrefix( channel ) , nil , true ,
		func() any { return &Message{} } ,
		func( key []byte , item any ) bool {
			seen++
			if seen == keep {
				cutoff = key
				return false
			}
			return true
		} )
	if err != nil || cutoff == nil { return }
	removed , err = store.DeletePrefix( db.BucketMessages , channelPrefix( channel ) , cutoff )
	return
}
