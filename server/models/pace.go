package models

import (
	json "encoding/json"
	errors "errors"
	time "time"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
	engine "settlers/server/engine"
)

// The pace of a table: how long each computer move (a bot's, or a seat on
// autoplay) is shown before the next one is made. Each person picks one for
// their account and may pick another for one table; the bot runner waits
// for the slowest pace among the people seated, so every one of them can
// follow the moves at the speed they chose.

// PaceSteps are the paces offered, in milliseconds: instant, fast, normal,
// slow and very slow.
var PaceSteps = []int{ 0 , 2500 , 4000 , 6000 , 9000 }

const (
	// DefaultPaceMs is the pace of someone who never chose one.
	DefaultPaceMs = 4000
	// MinBotPause keeps an instant table from hammering the database and
	// the pages watching it.
	MinBotPause = 150 * time.Millisecond
)

var ErrBadPace = errors.New( "pace_ms must be 0, 2500, 4000, 6000 or 9000" )

// ValidPace is whether ms is one of PaceSteps.
func ValidPace( ms int ) ( valid bool ) {
	for _ , step := range PaceSteps {
		if step == ms { valid = true }
	}
	return
}

// AccountPace is the pace a person chose for their tables, or the default.
func AccountPace( user *User ) ( ms int ) {
	ms = DefaultPaceMs
	// A pace from before the steps changed counts as the default.
	if user != nil && user.PaceMs != nil && ValidPace( *user.PaceMs ) { ms = *user.PaceMs }
	return
}

// SetAccountPace sets the pace of user_id's tables.
func SetAccountPace( store *db.Store , user_id uint64 , ms int ) ( err error ) {
	if !ValidPace( ms ) {
		err = ErrBadPace
		return
	}
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			value := ms
			item.( *User ).PaceMs = &value
			return
		} )
	return
}

// SetTradeStaysOpen sets whether user_id's trade window stays open after a
// trade goes through.
func SetTradeStaysOpen( store *db.Store , user_id uint64 , on bool ) ( err error ) {
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			item.( *User ).TradeStaysOpen = on
			return
		} )
	return
}

// SeatOptions changes what a person chose for their own seat at one table:
// autoplay (nil leaves it), and the table's pace (nil leaves it; clear_pace
// goes back to the account's).
func SeatOptions( store *db.Store , game_id string , user_id uint64 , autoplay *bool , pace_ms *int , clear_pace bool ) ( game *Game , err error ) {
	if pace_ms != nil && !ValidPace( *pace_ms ) {
		err = ErrBadPace
		return
	}
	game , err = UpdateGame( store , game_id , func( found *Game ) ( seat_err error ) {
		index := found.SeatOf( user_id )
		if index < 0 {
			seat_err = ErrNotInGame
			return
		}
		seat := &found.Seats[ index ]
		switch {
		case clear_pace:
			seat.PaceMs = nil
		case pace_ms != nil:
			value := *pace_ms
			seat.PaceMs = &value
		}
		if autoplay == nil { return }
		if found.Status != GamePlaying {
			seat_err = ErrNotPlaying
			return
		}
		current , seat_err := found.Engine()
		if seat_err != nil { return }
		if seat_err = engine.SetAuto( current , current.SeatOf( user_id ) , *autoplay ); seat_err != nil { return }
		startOfferClock( current )
		found.State , seat_err = json.Marshal( current )
		return
	} )
	return
}

// BotPause is how long the bot runner waits before game's next computer
// move: the slowest pace among the people seated.
func BotPause( store *db.Store , game *Game ) ( pause time.Duration ) {
	slowest := -1
	for _ , seat := range game.Seats {
		if seat.Bot { continue }
		ms := DefaultPaceMs
		if seat.PaceMs != nil && ValidPace( *seat.PaceMs ) {
			ms = *seat.PaceMs
		} else if user , user_err := GetUser( store , seat.UserID ); user_err == nil {
			ms = AccountPace( user )
		}
		if ms > slowest { slowest = ms }
	}
	if slowest < 0 { slowest = DefaultPaceMs }
	pause = time.Duration( slowest ) * time.Millisecond
	if pause < MinBotPause { pause = MinBotPause }
	return
}
