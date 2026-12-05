package models

import (
	errors "errors"
	fmt "fmt"
	strings "strings"
	time "time"

	db "settlers/server/db"
)

// ChatRead is how far one person has read one channel. Its key is the user
// id, "/", and the channel, so one person's markers are one range of the
// bucket. A dm has a marker for both people from its first message on, which
// is also how someone's list of conversations is found.
type ChatRead struct {
	UserID  uint64 `json:"user_id"`
	Channel string `json:"channel"`
	// LastSeq is the newest message this person has seen.
	LastSeq uint64 `json:"last_seq"`
	// ActiveAt is when the channel last had a message this person was sent
	// or wrote: the order of a list of conversations.
	ActiveAt time.Time `json:"active_at"`
}

func chatReadPrefix( user_id uint64 ) ( prefix []byte ) {
	prefix = []byte( fmt.Sprintf( "%d/" , user_id ) )
	return
}

func chatReadKey( user_id uint64 , channel string ) ( key []byte ) {
	key = append( chatReadPrefix( user_id ) , []byte( channel )... )
	return
}

// touchReadTx makes sure user_id has a marker for channel, moves it on to
// seq when that is further, and notes the channel was active at.
func touchReadTx( tx *db.Tx , user_id uint64 , channel string , seq uint64 , at time.Time ) ( err error ) {
	key := chatReadKey( user_id , channel )
	read := &ChatRead{}
	get_err := tx.Get( db.BucketChatReads , key , read )
	if get_err != nil && errors.Is( get_err , db.ErrNotFound ) == false {
		err = get_err
		return
	}
	read.UserID = user_id
	read.Channel = channel
	if seq > read.LastSeq { read.LastSeq = seq }
	if at.After( read.ActiveAt ) { read.ActiveAt = at }
	err = tx.Put( db.BucketChatReads , key , read )
	return
}

// MarkRead moves user_id's marker for channel on to seq. It never moves back.
func MarkRead( store *db.Store , user_id uint64 , channel string , seq uint64 ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		key := chatReadKey( user_id , channel )
		read := &ChatRead{}
		get_err := tx.Get( db.BucketChatReads , key , read )
		switch {
		case get_err == nil:
		case errors.Is( get_err , db.ErrNotFound ):
			// A dm is joined by its first message, not by reading it.
			if strings.HasPrefix( channel , channelDMPrefix ) { return }
		default:
			tx_err = get_err
			return
		}
		if seq <= read.LastSeq && get_err == nil { return }
		tx_err = touchReadTx( tx , user_id , channel , seq , time.Time{} )
		return
	} )
	return
}

// GetChatRead is user_id's marker for channel: a zero one when there is none.
func GetChatRead( store *db.Store , user_id uint64 , channel string ) ( read *ChatRead , err error ) {
	read = &ChatRead{}
	err = store.Get( db.BucketChatReads , chatReadKey( user_id , channel ) , read )
	if errors.Is( err , db.ErrNotFound ) {
		read = &ChatRead{ UserID: user_id , Channel: channel }
		err = nil
	}
	return
}

// ListChatReads is every marker user_id has.
func ListChatReads( store *db.Store , user_id uint64 ) ( reads []*ChatRead , err error ) {
	reads = []*ChatRead{}
	err = store.ScanPrefix( db.BucketChatReads , chatReadPrefix( user_id ) , nil , false ,
		func() any { return &ChatRead{} } ,
		func( key []byte , item any ) bool {
			reads = append( reads , item.( *ChatRead ) )
			return true
		} )
	return
}
