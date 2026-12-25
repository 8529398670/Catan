package models

import (
	errors "errors"
	testing "testing"
	time "time"

	engine "settlers/server/engine"
)

func TestAutoplayPlaysAPersonsSeat( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 2 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	on , off := true , false
	if _ , err := SeatOptions( store , game.ID , 1 , &on , nil , false ); !errors.Is( err , ErrNotPlaying ) { t.Errorf( "autoplay in a lobby: %v" , err ) }
	if _ , err := StartGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	if _ , err := SeatOptions( store , game.ID , 9 , &on , nil , false ); !errors.Is( err , ErrNotInGame ) { t.Errorf( "a stranger's autoplay: %v" , err ) }
	game , err := SeatOptions( store , game.ID , 1 , &on , nil , false )
	if err != nil { t.Fatal( err ) }
	state , _ := game.Engine()
	if !state.Players[ 0 ].Auto || !state.Bots()[ 0 ] { t.Fatalf( "autoplay not on: %v" , state.Bots() ) }
	if last := state.Log[ len( state.Log ) - 1 ]; last.Kind != "autoplay_on" || last.Seat != 0 { t.Errorf( "log %+v" , last ) }
	// The computer plays both seats now: the whole setup goes by.
	for steps := 0; steps < 40; steps++ {
		if _ , _ , err = BotStep( store , game.ID ); err != nil { t.Fatal( err ) }
	}
	game , _ = GetGame( store , game.ID )
	state , _ = game.Engine()
	if state.Phase == engine.PhaseSetupSettlement || state.Phase == engine.PhaseSetupRoad { t.Fatalf( "still in setup: %s" , state.Phase ) }
	game , err = SeatOptions( store , game.ID , 1 , &off , nil , false )
	if err != nil { t.Fatal( err ) }
	state , _ = game.Engine()
	if state.Players[ 0 ].Auto { t.Error( "autoplay still on" ) }
	// Off and Alice's turn: no bot is due.
	for steps := 0; steps < 200 && game.BotDue(); steps++ {
		BotStep( store , game.ID )
		game , _ = GetGame( store , game.ID )
	}
	state , _ = game.Engine()
	if state.Phase != engine.PhaseFinished && state.Actor != 0 && !state.Players[ state.Actor ].Bot { t.Errorf( "actor %d" , state.Actor ) }
	if game.BotDue() { t.Error( "a bot is due with autoplay off on a person's turn" ) }
}

func TestPaceSetsTheBotPause( t *testing.T ) {
	store := testStore( t )
	person := func( user_id uint64 ) ( user *User ) {
		user , _ = GetUser( store , user_id )
		return
	}
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	game , _ := CreateGame( store , "Table" , 3 , engine.Options{} , alice.ID , "Alice" )
	AddBot( store , game.ID , alice.ID )
	if got := BotPause( game , person ); got != time.Duration( DefaultPaceMs ) * time.Millisecond { t.Errorf( "default pause %v" , got ) }
	if err := SetAccountPace( store , alice.ID , 42 ); !errors.Is( err , ErrBadPace ) { t.Errorf( "odd pace: %v" , err ) }
	if err := SetAccountPace( store , alice.ID , 0 ); err != nil { t.Fatal( err ) }
	game , _ = GetGame( store , game.ID )
	if got := BotPause( game , person ); got != MinBotPause { t.Errorf( "instant pause %v" , got ) }
	slow := 2500
	game , err := SeatOptions( store , game.ID , alice.ID , nil , &slow , false )
	if err != nil { t.Fatal( err ) }
	if got := BotPause( game , person ); got != 2500 * time.Millisecond { t.Errorf( "table pace %v" , got ) }
	game , _ = SeatOptions( store , game.ID , alice.ID , nil , nil , true )
	if game.Seats[ 0 ].PaceMs != nil { t.Error( "table pace not cleared" ) }
}
