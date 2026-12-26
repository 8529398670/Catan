package models

import (
	json "encoding/json"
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

// lapseOffer marks an offer whose time is up.
func lapseOffer( state *engine.State ) {
	trade := state.Trade
	if trade != nil && trade.Until > 0 && time.Now().UnixMilli() >= trade.Until { trade.Lapsed = true }
}

// restartOfferClock gives an offer a take-back brought up again its full time
// once the bots go on.
func ( game *Game ) restartOfferClock() ( err error ) {
	if game.Status != GamePlaying { return }
	state , err := game.Engine()
	if err != nil { return }
	if state.Trade == nil || state.Trade.Until == 0 { return }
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
