package models

import (
	json "encoding/json"
	errors "errors"
	slices "slices"
	time "time"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
	engine "settlers/server/engine"
)

// A computer player's trade offer waits for the people at the table to answer,
// but only for OfferWait: after that the bot closes it with whoever agreed, or
// takes it back, and goes on with its turn.

// OfferWait is how long a computer player's offer stays open for people.
const OfferWait = 30 * time.Second

// startOfferClock gives a computer player's offer that waits for people its
// time limit, if it has none yet.
func startOfferClock( state *engine.State ) {
	if state.Trade == nil || state.Trade.Until > 0 || !engine.OfferWaits( state , state.Bots() ) { return }
	state.Trade.Until = time.Now().Add( OfferWait ).UnixMilli()
}

// AskAnyway is the people seated at game who want computer players' offers
// even for cards they lack. person finds an account by the id a seat has, nil
// when there is none.
func AskAnyway( game *Game , person func( user_id uint64 ) *User ) ( user_ids []uint64 ) {
	for _ , seat := range game.Seats {
		if seat.Bot { continue }
		if user := person( seat.UserID ); user != nil && user.AnyBotOffers { user_ids = append( user_ids , seat.UserID ) }
	}
	return
}

// SetAnyBotOffers sets whether computer players offer user_id trades for
// cards they lack.
func SetAnyBotOffers( store *db.Store , user_id uint64 , on bool ) ( err error ) {
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			item.( *User ).AnyBotOffers = on
			return
		} )
	return
}

// ClosedToTrades is the people seated at game who are not open to trades.
// person is as for AskAnyway.
func ClosedToTrades( game *Game , person func( user_id uint64 ) *User ) ( user_ids []uint64 ) {
	for _ , seat := range game.Seats {
		if seat.Bot { continue }
		if user := person( seat.UserID ); user != nil && user.ClosedToTrades { user_ids = append( user_ids , seat.UserID ) }
	}
	return
}

// SetClosedToTrades sets whether offers are declined for user_id. Their games
// being played each keep a copy: CloseSeats next.
func SetClosedToTrades( store *db.Store , user_id uint64 , closed bool ) ( err error ) {
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			item.( *User ).ClosedToTrades = closed
			return
		} )
	return
}

// errSeatSame leaves a game unwritten when its seat is set so already.
var errSeatSame = errors.New( "nothing to change" )

// CloseSeats carries user_id's setting into every game of store they are
// playing, one whose seat a bot has for now included, and declines an offer
// that waits for them. games is all of those games as they are then, and
// changed the ids of the ones that were not set so already.
func CloseSeats( store *db.Store , user_id uint64 , closed bool ) ( games []*Game , changed map[ string ]bool , err error ) {
	all , err := ListGames( store )
	if err != nil { return }
	seatIn := func( game *Game ) ( seat int ) {
		seat = -1
		if game.Status != GamePlaying { return }
		seat = slices.IndexFunc( game.Seats , func( seat Seat ) bool { return seat.UserID == user_id || seat.Human == user_id } )
		return
	}
	changed = map[ string ]bool{}
	due := []int{}
	for _ , game := range all {
		seat := seatIn( game )
		if seat < 0 { continue }
		state , state_err := game.Engine()
		if state_err != nil || seat >= len( state.Players ) { continue }
		games = append( games , game )
		if state.Players[ seat ].Closed != closed { due = append( due , len( games ) - 1 ) }
	}
	if len( due ) == 0 { return }
	// All in one transaction: each one is a write to the disk.
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		for _ , index := range due {
			game , seat_err := updateGameIn( tx , games[ index ].ID , func( found *Game ) ( seat_err error ) {
				seat := seatIn( found )
				if seat < 0 { return errSeatSame }
				current , seat_err := found.Engine()
				if seat_err != nil { return }
				if !engine.SetClosed( current , seat , closed ) { return errSeatSame }
				// A setting, not a move: an undo passes over it.
				found.uncounted = true
				found.State , seat_err = json.Marshal( current )
				return
			} )
			switch {
			case seat_err == nil: games[ index ] , changed[ game.ID ] = game , true
			case errors.Is( seat_err , db.ErrNotFound ) , errors.Is( seat_err , errSeatSame ):
			default: return seat_err
			}
		}
		return
	} )
	return
}

// lapseOffer marks an offer whose time is up.
func lapseOffer( state *engine.State ) {
	trade := state.Trade
	if trade != nil && trade.Until > 0 && time.Now().UnixMilli() >= trade.Until { trade.Lapsed = true }
}

// restartOfferClock gives an offer a take-back or a rollback brought up again
// its full time, once the bots go on.
func ( game *Game ) restartOfferClock() ( err error ) {
	if game.Status != GamePlaying { return }
	state , err := game.Engine()
	if err != nil { return }
	if state.Trade == nil { return }
	state.Trade.Until , state.Trade.Lapsed = 0 , false
	startOfferClock( state )
	game.State , err = json.Marshal( state )
	return
}

// OfferLeft is how long until a computer player stops waiting for people to
// answer its offer. waiting is false when no bot is waiting for that.
func ( game *Game ) OfferLeft() ( left time.Duration , waiting bool ) {
	if game.Status != GamePlaying || game.BotsHeld() { return }
	state , err := game.Engine()
	if err != nil || state.Trade == nil || state.Trade.Until == 0 { return }
	waiting = engine.OfferWaits( state , state.Bots() )
	left = max( 0 , time.Until( time.UnixMilli( state.Trade.Until ) ) )
	return
}
