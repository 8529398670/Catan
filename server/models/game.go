package models

import (
	json "encoding/json"
	errors "errors"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// Game status values. A game is created in the lobby, where players take
// seats; the host starts it; it ends finished. The rules engine (pass 2)
// lives in State and moves between these.
const (
	GameLobby    = "lobby"
	GamePlaying  = "playing"
	GameFinished = "finished"

	GameNameMax    = 80
	GameMinPlayers = 2
	GameMaxPlayers = 6
)

var (
	ErrBadGameName   = errors.New( "name must be 1-80 characters" )
	ErrGameFull      = errors.New( "every seat in this game is taken" )
	ErrGameStarted   = errors.New( "this game has already started" )
	ErrNotInGame     = errors.New( "you are not seated in this game" )
	ErrAlreadyInGame = errors.New( "you are already seated in this game" )
)

// Seat is one player at the table. Color is a seat index into the palette
// the page draws with, never a display word.
type Seat struct {
	UserID   uint64    `json:"user_id"`
	Name     string    `json:"name"`
	Color    int       `json:"color"`
	JoinedAt time.Time `json:"joined_at"`
}

// Game is one table. State is the rules engine's own record, opaque here.
type Game struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	HostID     uint64          `json:"host_id"`
	MaxPlayers int             `json:"max_players"`
	Status     string          `json:"status"`
	Seats      []Seat          `json:"seats"`
	State      json.RawMessage `json:"state,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func ValidGameName( name string ) ( result bool ) {
	length := utf8.RuneCountInString( strings.TrimSpace( name ) )
	result = length >= 1 && length <= GameNameMax
	return
}

// SeatOf is the index of user_id's seat, or -1.
func ( game *Game ) SeatOf( user_id uint64 ) ( index int ) {
	index = -1
	for i , seat := range game.Seats {
		if seat.UserID == user_id {
			index = i
			return
		}
	}
	return
}

// freeColor is the lowest seat color nobody at the table has.
func ( game *Game ) freeColor() ( color int ) {
	taken := map[ int ]bool{}
	for _ , seat := range game.Seats { taken[ seat.Color ] = true }
	for taken[ color ] { color++ }
	return
}

// CreateGame opens a lobby with its host in the first seat.
func CreateGame( store *db.Store , name string , max_players int , host_id uint64 , host_name string ) ( game *Game , err error ) {
	if ValidGameName( name ) == false {
		err = ErrBadGameName
		return
	}
	now := time.Now().UTC()
	game = &Game{
		ID:         encryption.GenerateURLToken( 9 ),
		Name:       strings.TrimSpace( name ),
		HostID:     host_id,
		MaxPlayers: max_players,
		Status:     GameLobby,
		Seats:      []Seat{ { UserID: host_id , Name: host_name , Color: 0 , JoinedAt: now } },
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err = store.Put( db.BucketGames , []byte( game.ID ) , game ); err != nil { game = nil }
	return
}

// GetGame is db.ErrNotFound when there is no such game.
func GetGame( store *db.Store , game_id string ) ( game *Game , err error ) {
	game = &Game{}
	if err = store.Get( db.BucketGames , []byte( game_id ) , game ); err != nil { game = nil }
	return
}

// ListGames is every game, newest first.
func ListGames( store *db.Store ) ( games []*Game , err error ) {
	games = []*Game{}
	err = store.ForEach( db.BucketGames ,
		func() any { return &Game{} } ,
		func( key []byte , item any ) bool {
			games = append( games , item.( *Game ) )
			return true
		} )
	sort.SliceStable( games , func( i int , j int ) bool {
		return games[ i ].CreatedAt.After( games[ j ].CreatedAt )
	} )
	return
}

// UpdateGame changes one game atomically. mutate returns an error to leave it
// as it was.
func UpdateGame( store *db.Store , game_id string , mutate func( game *Game ) error ) ( game *Game , err error ) {
	err = store.UpdateValue( db.BucketGames , []byte( game_id ) ,
		func() any { return &Game{} } ,
		func( item any ) ( mutate_err error ) {
			found := item.( *Game )
			if mutate_err = mutate( found ); mutate_err != nil { return }
			found.UpdatedAt = time.Now().UTC()
			game = found
			return
		} )
	if err != nil { game = nil }
	return
}

// JoinGame takes a free seat in a lobby.
func JoinGame( store *db.Store , game_id string , user_id uint64 , name string ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( join_err error ) {
		switch {
		case found.SeatOf( user_id ) >= 0:
			join_err = ErrAlreadyInGame
		case found.Status != GameLobby:
			join_err = ErrGameStarted
		case len( found.Seats ) >= found.MaxPlayers:
			join_err = ErrGameFull
		default:
			found.Seats = append( found.Seats , Seat{ UserID: user_id , Name: name , Color: found.freeColor() , JoinedAt: time.Now().UTC() } )
		}
		return
	} )
	return
}

// LeaveGame gives up a lobby seat. The host leaving hands the game to the next
// seat; the last player leaving deletes it (deleted reports that).
func LeaveGame( store *db.Store , game_id string , user_id uint64 ) ( game *Game , deleted bool , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( leave_err error ) {
		index := found.SeatOf( user_id )
		switch {
		case index < 0:
			leave_err = ErrNotInGame
		case found.Status != GameLobby:
			leave_err = ErrGameStarted
		default:
			found.Seats = append( found.Seats[ :index ] , found.Seats[ index + 1: ]... )
			if found.HostID == user_id && len( found.Seats ) > 0 { found.HostID = found.Seats[ 0 ].UserID }
		}
		return
	} )
	if err == nil && len( game.Seats ) == 0 {
		err = store.Delete( db.BucketGames , []byte( game_id ) )
		deleted = err == nil
		// The table's chat goes with it.
		if deleted { err = DeleteChannel( store , GameChannel( game_id ) ) }
	}
	return
}
