package models

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	time "time"

	db "settlers/server/db"
)

// People and messages of linked instances (instances/play_groups.go). Every
// instance counts its accounts from 1, so the same id is someone else in
// each. An instance knows its own people by their account id and everyone
// else by number<<32 | account id, where number is their instance's
// (Instance.Number). An id is translated (Toward) whenever it goes from one
// instance to another; server/routes/linked.go is where that happens. A
// computer player's id means the same everywhere and is never translated.

const (
	linkedShift = 32
	linkedMask  = 1<<linkedShift - 1
	// copySlack is how far a copy may be from its original in a channel's
	// order: two people in two instances can write at the same moment.
	copySlack = time.Minute
)

// LinkedNumber is the number of the instance a person belongs to, as another
// instance knows them; 0 for the instance's own people and for bots.
func LinkedNumber( user_id uint64 ) ( number uint32 ) {
	if IsBot( user_id ) == false { number = uint32( user_id >> linkedShift ) }
	return
}

// LinkedAccount is a person's account id in their own instance.
func LinkedAccount( user_id uint64 ) ( account uint64 ) {
	account = user_id & linkedMask
	return
}

// Toward translates a person's id as instance from knows them into the one
// instance to knows them by.
func Toward( from uint32 , to uint32 , user_id uint64 ) ( result uint64 ) {
	result = user_id
	if user_id == 0 || IsBot( user_id ) || from == to { return }
	number := LinkedNumber( user_id )
	if number == 0 { number = from }
	result = LinkedAccount( user_id )
	if number != to { result |= uint64( number ) << linkedShift }
	return
}

// TowardChannel is channel as instance to names it. Only a dm's name holds
// people; its lower id comes first, so the two can change places.
func TowardChannel( from uint32 , to uint32 , channel Channel ) ( result Channel ) {
	result = channel
	if channel.Kind != ChannelKindDM { return }
	a , b := Toward( from , to , channel.Users[ 0 ] ) , Toward( from , to , channel.Users[ 1 ] )
	result.Users = [ 2 ]uint64{ min( a , b ) , max( a , b ) }
	result.Name = DMChannel( a , b )
	return
}

// CopyMessage adds a message written in a linked instance to this one's copy
// of the channel. Its ids are already this instance's. It counts as unread
// to everyone here.
func CopyMessage( store *db.Store , channel Channel , original Message ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		seq , tx_err := tx.NextSequence( db.BucketMessages )
		if tx_err != nil { return }
		original.Seq , original.Channel = seq , channel.Name
		if tx_err = tx.Put( db.BucketMessages , messageKey( channel.Name , seq ) , &original ); tx_err != nil { return }
		if channel.Kind == ChannelKindDM { tx_err = touchReadTx( tx , channel.Other( original.AuthorID ) , channel.Name , 0 , original.CreatedAt ) }
		return
	} )
	return
}

// ChangeCopy gives this instance's copy of a message the text, edit and
// deletion the original has now. Without a copy (the instances were not
// linked yet, or it was trimmed) nothing happens. A copy deleted here stays
// deleted.
func ChangeCopy( store *db.Store , channel Channel , original Message ) ( err error ) {
	if original.Ref == "" { return }
	var found []byte
	err = store.ScanPrefix( db.BucketMessages , channelPrefix( channel.Name ) , nil , true ,
		func() any { return &Message{} } ,
		func( key []byte , item any ) bool {
			message := item.( *Message )
			if message.Ref == original.Ref {
				found = bytes.Clone( key )
				return false
			}
			return message.CreatedAt.Before( original.CreatedAt.Add( -copySlack ) ) == false
		} )
	if err != nil || found == nil { return }
	err = store.UpdateValue( db.BucketMessages , found , func() any { return &Message{} } , func( item any ) error {
		copied := item.( *Message )
		if copied.DeletedAt != nil { return nil }
		copied.Body , copied.EditedAt , copied.DeletedAt , copied.DeletedBy = original.Body , original.EditedAt , original.DeletedAt , original.DeletedBy
		return nil
	} )
	return
}

// LastAuthorName is the name user_id last wrote under in a channel, or "":
// what is left of someone whose instance is no longer linked.
func LastAuthorName( store *db.Store , channel string , user_id uint64 ) ( name string , err error ) {
	err = store.ScanPrefix( db.BucketMessages , channelPrefix( channel ) , nil , true ,
		func() any { return &Message{} } ,
		func( key []byte , item any ) bool {
			message := item.( *Message )
			if message.AuthorID == user_id { name = message.AuthorName }
			return name == ""
		} )
	return
}

// HasGame is whether a game is here, one deleted but still restorable
// included.
func HasGame( store *db.Store , game_id string ) ( found bool , err error ) {
	for _ , bucket := range []string{ db.BucketGames , db.BucketDeletedGames } {
		// Both kinds of row decode into it: only their being there matters.
		get_err := store.Get( bucket , []byte( game_id ) , &json.RawMessage{} )
		if get_err == nil {
			found = true
			return
		}
		if errors.Is( get_err , db.ErrNotFound ) == false {
			err = get_err
			return
		}
	}
	return
}

// errNoStrangers leaves a game unwritten when everyone at it still belongs.
var errNoStrangers = errors.New( "no strangers" )

// RemoveStrangers takes the people stranger names out of a game, once their
// instance is no longer linked: out of their seat in a lobby, and in a game
// being played a bot takes the seat over, which an admin can give back
// should they be linked again. If the host was one, the next person is host. A
// lobby left without people is deleted. changed is false when nobody had to
// go.
func RemoveStrangers( store *db.Store , game_id string , stranger func( user_id uint64 ) bool ) ( game *Game , changed bool , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( remove_err error ) {
		gone := 0
		switch found.Status {
		case GameLobby:
			kept := []Seat{}
			for _ , seat := range found.Seats {
				if seat.Bot == false && stranger( seat.UserID ) {
					gone++
					continue
				}
				kept = append( kept , seat )
			}
			found.Seats = kept
		case GamePlaying:
			current , engine_err := found.Engine()
			if engine_err != nil {
				remove_err = engine_err
				return
			}
			for index , seat := range found.Seats {
				if seat.Bot || stranger( seat.UserID ) == false || index >= len( current.Players ) { continue }
				if remove_err = found.seatToBot( current , index , "" ); remove_err != nil { return }
				gone++
			}
			if gone > 0 {
				found.uncounted = true
				if found.State , remove_err = json.Marshal( current ); remove_err != nil { return }
			}
		}
		if stranger( found.HostID ) {
			gone++
			found.HostID = 0
			for _ , seat := range found.Seats {
				if seat.Bot == false && stranger( seat.UserID ) == false {
					found.HostID = seat.UserID
					break
				}
			}
			if found.HostID == 0 && found.Status == GameLobby { found.Seats = nil }
		}
		if gone == 0 { remove_err = errNoStrangers }
		return
	} )
	if errors.Is( err , errNoStrangers ) {
		err = nil
		return
	}
	if err != nil { return }
	changed = true
	if game.Status == GameLobby && len( game.Seats ) == 0 {
		if err = store.Delete( db.BucketGames , []byte( game_id ) ); err != nil { return }
		err = DeleteChannel( store , GameChannel( game_id ) )
	}
	return
}
