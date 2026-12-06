package models

import (
	json "encoding/json"
	errors "errors"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// The table screen's layout is kept per account, so the panels someone moved
// follow them to every browser. The server does not know the panels or the
// zones (static/js/layout.js owns them, and cleans whatever it loads); it
// keeps one JSON object and refuses anything that is not one or is too big.
const (
	MaxGameLayoutBytes = 64 * 1024
)

// ValidGameLayout checks a layout as it arrives: empty or null clears it,
// anything else must be one JSON object of at most MaxGameLayoutBytes.
func ValidGameLayout( layout json.RawMessage ) ( err error ) {
	if len( layout ) > MaxGameLayoutBytes {
		err = errors.New( "the layout is too big" )
		return
	}
	if len( layout ) == 0 || string( layout ) == "null" { return }
	var object map[string]json.RawMessage
	if json.Unmarshal( layout , &object ) != nil || object == nil {
		err = errors.New( "the layout must be a JSON object" )
	}
	return
}

// SetGameLayout replaces the account's table layout; empty or null removes it.
func SetGameLayout( store *db.Store , user_id uint64 , layout json.RawMessage ) ( err error ) {
	if err = ValidGameLayout( layout ); err != nil { return }
	if string( layout ) == "null" { layout = nil }
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			item.( *User ).GameLayout = layout
			return
		} )
	return
}
