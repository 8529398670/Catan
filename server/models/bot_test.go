package models

import (
	errors "errors"
	testing "testing"

	engine "settlers/server/engine"
)

func TestAddAndRemoveBots( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 3 , engine.Options{} , 1 , "Alice" )
	if _ , err := AddBot( store , game.ID , 2 ); !errors.Is( err , ErrNotHostBots ) { t.Errorf( "non host add: %v" , err ) }
	game , err := AddBot( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	game , _ = AddBot( store , game.ID , 1 )
	if len( game.Seats ) != 3 || !game.Seats[ 1 ].Bot || game.Seats[ 2 ].Name != "Bot 2" || !IsBot( game.Seats[ 2 ].UserID ) {
		t.Fatalf( "seats %+v" , game.Seats )
	}
	if game.Seats[ 1 ].Color == game.Seats[ 2 ].Color { t.Errorf( "bots share a color" ) }
	if _ , err = AddBot( store , game.ID , 1 ); !errors.Is( err , ErrGameFull ) { t.Errorf( "full table: %v" , err ) }
	if _ , err = RemoveBot( store , game.ID , 1 , 1 ); !errors.Is( err , ErrNoSuchBot ) { t.Errorf( "removing a person: %v" , err ) }
	game , err = RemoveBot( store , game.ID , 1 , game.Seats[ 1 ].UserID )
	if err != nil || len( game.Seats ) != 2 || game.Seats[ 1 ].Name != "Bot 2" { t.Fatalf( "after remove %+v %v" , game.Seats , err ) }
	// The host leaving bots alone closes the table.
	_ , deleted , err := LeaveGame( store , game.ID , 1 )
	if err != nil || !deleted { t.Errorf( "host left bots: deleted %v err %v" , deleted , err ) }
}

func TestHostLeavingPassesToAPerson( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 4 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	JoinGame( store , game.ID , 2 , "Bob" )
	game , _ , err := LeaveGame( store , game.ID , 1 )
	if err != nil || game.HostID != 2 { t.Fatalf( "host %d err %v" , game.HostID , err ) }
}

func TestBotStepPlaysBotSeats( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 4 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	AddBot( store , game.ID , 1 )
	game , err := StartGame( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	state , _ := game.Engine()
	if !state.Players[ 1 ].Bot || state.Players[ 0 ].Bot { t.Fatalf( "bot flags %v" , state.Bots() ) }
	// Bots move until it is Alice's turn to place.
	for steps := 0; ; steps++ {
		if steps > 50 { t.Fatal( "bots never handed the turn to Alice" ) }
		_ , moved , err := BotStep( store , game.ID )
		if err != nil { t.Fatal( err ) }
		if !moved { break }
	}
	game , _ = GetGame( store , game.ID )
	state , _ = game.Engine()
	if state.Actor != 0 || state.Phase != engine.PhaseSetupSettlement { t.Fatalf( "actor %d phase %s" , state.Actor , state.Phase ) }
	if game.BotDue() { t.Errorf( "a bot is due on a person's turn" ) }
}
