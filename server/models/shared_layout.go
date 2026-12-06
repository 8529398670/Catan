package models

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// A shared layout is one table layout saved under a short random id, so it
// can be passed around as /table-layout#share=<id> instead of a link that
// carries the whole layout. Anyone signed in who has the id can read it.
// Like the account layout, the server does not know the panels:
// static/js/layout.js cleans whatever it loads.
const (
	SharedLayoutNameMax = 60
	// SharedLayoutsPerUser is how many one account keeps; saving one more
	// drops that account's oldest.
	SharedLayoutsPerUser = 100
	sharedLayoutIDBytes  = 9
)

var (
	ErrSharedLayoutNotFound = errors.New( "no shared layout has that id" )
)

type SharedLayout struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Layout    json.RawMessage `json:"layout"`
	CreatedBy uint64          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
}

// cleanSharedLayoutName folds runs of whitespace and cuts to the limit, as
// Layout.cleanName does in the browser.
func cleanSharedLayoutName( name string ) ( result string ) {
	result = strings.Join( strings.Fields( name ) , " " )
	for utf8.RuneCountInString( result ) > SharedLayoutNameMax {
		_ , size := utf8.DecodeLastRuneInString( result )
		result = result[ :len( result ) - size ]
	}
	result = strings.TrimSpace( result )
	return
}

// SaveSharedLayout stores a layout for sharing and returns it. The same
// person sharing the same name and layout again gets the id they already had.
func SaveSharedLayout( store *db.Store , user_id uint64 , name string , layout json.RawMessage ) ( shared *SharedLayout , err error ) {
	if len( layout ) == 0 || string( layout ) == "null" {
		err = errors.New( "the layout must be a JSON object" )
		return
	}
	if err = ValidGameLayout( layout ); err != nil { return }
	name = cleanSharedLayoutName( name )
	var mine []*SharedLayout
	err = store.ForEach( db.BucketSharedLayouts , func() any { return &SharedLayout{} } , func( key []byte , item any ) bool {
		entry := item.( *SharedLayout )
		if entry.CreatedBy == user_id { mine = append( mine , entry ) }
		return true
	} )
	if err != nil { return }
	for _ , entry := range mine {
		if entry.Name == name && bytes.Equal( entry.Layout , layout ) {
			shared = entry
			return
		}
	}
	sort.Slice( mine , func( a , b int ) bool { return mine[ a ].CreatedAt.Before( mine[ b ].CreatedAt ) } )
	for index := 0 ; index <= len( mine ) - SharedLayoutsPerUser ; index++ {
		if err = store.Delete( db.BucketSharedLayouts , []byte( mine[ index ].ID ) ); err != nil { return }
	}
	shared = &SharedLayout{
		ID:        encryption.GenerateURLToken( sharedLayoutIDBytes ),
		Name:      name,
		Layout:    layout,
		CreatedBy: user_id,
		CreatedAt: time.Now().UTC(),
	}
	err = store.Put( db.BucketSharedLayouts , []byte( shared.ID ) , shared )
	return
}

func GetSharedLayout( store *db.Store , id string ) ( shared *SharedLayout , err error ) {
	shared = &SharedLayout{}
	if err = store.Get( db.BucketSharedLayouts , []byte( id ) , shared ); errors.Is( err , db.ErrNotFound ) {
		err = ErrSharedLayoutNotFound
	}
	if err != nil { shared = nil }
	return
}
