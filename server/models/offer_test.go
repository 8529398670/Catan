package models

import (
	json "encoding/json"
	testing "testing"
	time "time"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// offerGame is a person and a bot, on the bot's turn with an offer out that
// waits for the person.
func offerGame( t *testing.T ) ( store *db.Store , game *Game ) {
	t.Helper()
	store = testStore( t )
	game , _ = CreateGame( store , "Table" , 2 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	on , off := true , false
	if _ , err := StartGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	// Autoplay gets both through setup.
	SeatOptions( store , game.ID , 1 , &on , nil , false )
	for steps := 0; steps < 8; steps++ {
		if _ , _ , err := BotStep( store , game.ID ); err != nil { t.Fatal( err ) }
	}
	SeatOptions( store , game.ID , 1 , &off , nil , false )
	editState( t , store , game.ID , func( state *engine.State ) {
		state.Turn , state.Actor , state.Phase , state.Rolled , state.Steps = 1 , 1 , engine.PhaseMain , true , nil
		state.Players[ 0 ].Hand = engine.Res{ 0 , 0 , 0 , 0 , 2 }
		state.Players[ 1 ].Hand = engine.Res{ 0 , 0 , 2 , 2 , 2 }
		state.Deck = nil
	} )
	game , moved , err := BotStep( store , game.ID )
	if err != nil || !moved { t.Fatalf( "no offer made: %v" , err ) }
	return
}

func editState( t *testing.T , store *db.Store , game_id string , change func( state *engine.State ) ) {
	t.Helper()
	_ , err := UpdateGame( store , game_id , func( found *Game ) ( edit_err error ) {
		state , edit_err := found.Engine()
		if edit_err != nil { return }
		change( state )
		found.State , edit_err = json.Marshal( state )
		return
	} )
	if err != nil { t.Fatal( err ) }
}

func TestBotOfferHasATimeLimit( t *testing.T ) {
	store , game := offerGame( t )
	state , _ := game.Engine()
	if state.Trade == nil || state.Trade.From != 1 { t.Fatalf( "no offer from the bot: %+v" , state.Trade ) }
	left , waiting := game.OfferLeft()
	if !waiting || left <= OfferWait - 5 * time.Second || left > OfferWait { t.Fatalf( "left %v waiting %v" , left , waiting ) }
	if view := state.ViewFor( 0 ); view.TradeMs <= 0 { t.Error( "the view does not say how long is left" ) }
	if _ , moved , _ := BotStep( store , game.ID ); moved || game.BotDue() { t.Fatal( "the bot did not wait" ) }
	// The time runs out: the bot goes on by itself.
	editState( t , store , game.ID , func( state *engine.State ) { state.Trade.Until = time.Now().Add( -time.Second ).UnixMilli() } )
	game , _ = GetGame( store , game.ID )
	if !game.BotDue() { t.Fatal( "a lapsed offer still holds the bot" ) }
	game , moved , err := BotStep( store , game.ID )
	if err != nil || !moved { t.Fatalf( "moved %v: %v" , moved , err ) }
	if state , _ = game.Engine(); state.Trade != nil { t.Errorf( "the offer is still open: %+v" , state.Trade ) }
}

func TestAnsweringABotsOfferLetsItGoOn( t *testing.T ) {
	store , game := offerGame( t )
	game , _ , err := PlayGame( store , game.ID , 1 , engine.Action{ Type: engine.ActRespondTrade , Answer: "accept" } )
	if err != nil { t.Fatal( err ) }
	if !game.BotDue() { t.Fatal( "the bot still waits" ) }
	game , _ , _ = BotStep( store , game.ID )
	state , _ := game.Engine()
	if last := state.Log[ len( state.Log ) - 1 ]; last.Kind != "trade" { t.Errorf( "log %+v" , last ) }
}

// Taking back an answer brings the offer up again, with its full time once
// the bots go on.
func TestTakebackRestartsTheOfferClock( t *testing.T ) {
	store , game := offerGame( t )
	if _ , _ , err := PlayGame( store , game.ID , 1 , engine.Action{ Type: engine.ActRespondTrade , Answer: "decline" } ); err != nil { t.Fatal( err ) }
	game , _ , err := TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo )
	if err != nil { t.Fatal( err ) }
	if _ , waiting := game.OfferLeft(); waiting { t.Error( "the clock runs while the bots are held" ) }
	editState( t , store , game.ID , func( state *engine.State ) { state.Trade.Until = 1 } )
	game , err = ResumeBots( store , game.ID , 1 , false )
	if err != nil { t.Fatal( err ) }
	if left , waiting := game.OfferLeft(); !waiting || left < OfferWait - 5 * time.Second { t.Errorf( "left %v waiting %v" , left , waiting ) }
}

func TestAskAnywayFollowsTheAccounts( t *testing.T ) {
	store := testStore( t )
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	game , _ := CreateGame( store , "Table" , 2 , engine.Options{} , alice.ID , "Alice" )
	AddBot( store , game.ID , alice.ID )
	game , _ = GetGame( store , game.ID )
	person := func( user_id uint64 ) ( user *User ) {
		user , _ = GetUser( store , user_id )
		return
	}
	if got := AskAnyway( game , person ); len( got ) != 0 { t.Errorf( "by default %v" , got ) }
	if err := SetAnyBotOffers( store , alice.ID , true ); err != nil { t.Fatal( err ) }
	if got := AskAnyway( game , person ); len( got ) != 1 || got[ 0 ] != alice.ID { t.Errorf( "turned off, got %v" , got ) }
}

// A seat given back to its person while a bot's offer is open is waited for,
// but only as long as anyone else.
func TestAPersonBackMidOfferGetsTheTimeLimit( t *testing.T ) {
	for _ , how := range []string{ "given back" , "undone" , "rolled back" } {
		store , game := offerGame( t )
		if _ , err := AdminSeatBot( store , game.ID , 0 , true , "Root" ); err != nil { t.Fatal( err ) }
		// The offer as made with only bots at the table: nobody to time.
		editState( t , store , game.ID , func( state *engine.State ) {
			state.Trade.Until = 0
			state.Version++
		} )
		if how == "given back" {
			game , _ = AdminSeatBot( store , game.ID , 0 , false , "Root" )
		} else {
			before , _ := GetGame( store , game.ID )
			state , _ := before.Engine()
			if _ , moved , err := BotStep( store , game.ID ); err != nil || !moved { t.Fatalf( "moved %v: %v" , moved , err ) }
			AdminSeatBot( store , game.ID , 0 , false , "Root" )
			var err error
			if how == "undone" {
				if _ , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo ); err != nil { t.Fatal( err ) }
				game , err = ResumeBots( store , game.ID , 1 , false )
			} else {
				game , err = RollbackGame( store , game.ID , state.Version , "Root" )
			}
			if err != nil { t.Fatal( err ) }
		}
		if state , _ := game.Engine(); state.Trade == nil || state.Trade.Responses[ 0 ] != nil { t.Fatalf( "%s: no open offer: %+v" , how , state.Trade ) }
		if left , waiting := game.OfferLeft(); !waiting || left < OfferWait - 5 * time.Second { t.Errorf( "%s: left %v waiting %v" , how , left , waiting ) }
	}
}
