package models

import (
	json "encoding/json"
	errors "errors"
	strings "strings"
	testing "testing"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// position is a state without what every version changes (its number and
// its log), so two versions holding the same game compare equal.
func position( t *testing.T , game *Game ) ( result string ) {
	t.Helper()
	state , err := game.Engine()
	if err != nil { t.Fatal( err ) }
	state.Version , state.LogSeq , state.Log = 0 , 0 , nil
	raw , _ := json.Marshal( state )
	result = string( raw )
	return
}

// playOne makes the next move of the game: a bot's if one is due, else what
// a bot would play for the person whose move it is. by maps seats to users.
func playOne( t *testing.T , store *db.Store , game_id string , by map[ int ]uint64 ) ( game *Game ) {
	t.Helper()
	game , _ = GetGame( store , game_id )
	state , _ := game.Engine()
	bots := make( []bool , len( state.Players ) )
	for i := range bots { bots[ i ] = true }
	seat , action , ok := engine.BotNext( state , bots )
	if !ok { t.Fatal( "no move" ) }
	user , person := by[ seat ]
	if !person {
		if game.BotsHeld() {
			if _ , err := ResumeBots( store , game_id , by[ 0 ] , false ); err != nil { t.Fatal( err ) }
		}
		_ , moved , err := BotStep( store , game_id )
		if err != nil || !moved { t.Fatalf( "bot step: moved %v %v" , moved , err ) }
	} else if _ , _ , err := PlayGame( store , game_id , user , action ); err != nil {
		if _ , _ , err = PlayGame( store , game_id , user , engine.BotFallback( state , seat ) ); err != nil { t.Fatal( err ) }
	}
	game , _ = GetGame( store , game_id )
	return
}

func TestUndoRedoWalksTheLine( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Solo" , 3 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	AddBot( store , game.ID , 1 )
	game , err := StartGame( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	if !game.Solo( 1 ) { t.Fatal( "Alice alone against bots is not solo" ) }
	if game.CanUndo() { t.Error( "a game just dealt has a move to undo" ) }
	if _ , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo ); !errors.Is( err , ErrNothingToUndo ) {
		t.Errorf( "undo at the deal: %v" , err )
	}

	state , _ := game.Engine()
	seats := map[ int ]uint64{ state.SeatOf( 1 ): 1 }
	positions := []string{ position( t , game ) }
	for moves := 0; moves < 12; moves++ {
		game = playOne( t , store , game.ID , seats )
		positions = append( positions , position( t , game ) )
	}

	// Each undo takes back one move, bots' included.
	for back := 1; back <= 5; back++ {
		game , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo )
		if err != nil { t.Fatal( err ) }
		if got := position( t , game ); got != positions[ len( positions ) - 1 - back ] { t.Fatalf( "undo %d is not the position %d moves back" , back , back ) }
		if !game.BotsHeld() || !game.CanRedo() { t.Fatalf( "after undo %d: held %v redo %v" , back , game.BotsHeld() , game.CanRedo() ) }
	}
	// The bots wait.
	if _ , moved , _ := BotStep( store , game.ID ); moved { t.Error( "a bot moved while held" ) }
	last , _ := game.Engine()
	if entry := last.Log[ len( last.Log ) - 1 ]; entry.Kind != "undo" || entry.Args[ "by" ] != "Alice" { t.Errorf( "log entry %+v" , entry ) }

	// Redo puts the same moves back.
	for again := 1; again <= 3; again++ {
		game , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackRedo )
		if err != nil { t.Fatal( err ) }
		if got := position( t , game ); got != positions[ len( positions ) - 6 + again ] { t.Fatalf( "redo %d is not the position it undid" , again ) }
	}
	if len( game.Undo.Redo ) != 2 { t.Fatalf( "%d left to redo, want 2" , len( game.Undo.Redo ) ) }

	// A new move ends the redo.
	game = playOne( t , store , game.ID , seats )
	if game.CanRedo() { t.Error( "redo left after a new move" ) }
	if _ , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackRedo ); !errors.Is( err , ErrNothingToRedo ) { t.Errorf( "redo after a move: %v" , err ) }
	// And can itself be undone, back to where it was played from.
	before := positions[ len( positions ) - 3 ]
	if game , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo ); err != nil { t.Fatal( err ) }
	if position( t , game ) != before { t.Error( "undoing the new move did not go back to where it was made" ) }
}

func TestWhoMayTakeBack( t *testing.T ) {
	store := testStore( t )
	game := startedGame( t , store )
	if game.Solo( 1 ) || game.Solo( 2 ) { t.Error( "two people are not solo" ) }
	state , _ := game.Engine()
	seats := map[ int ]uint64{ state.SeatOf( 1 ): 1 , state.SeatOf( 2 ): 2 }
	game = playOne( t , store , game.ID , seats )
	game = playOne( t , store , game.ID , seats )
	moved := position( t , game )

	// Off: only the host.
	if _ , _ , err := TakeBack( store , game.ID , 2 , "Bob" , false , TakebackUndo ); !errors.Is( err , ErrTakebacksOff ) { t.Errorf( "Bob with take-backs off: %v" , err ) }
	if _ , _ , err := TakeBack( store , game.ID , 3 , "Cara" , false , TakebackUndo ); !errors.Is( err , ErrNotInGame ) { t.Errorf( "a spectator: %v" , err ) }
	if _ , err := SetTakebacks( store , game.ID , 2 , false , engine.TakebacksFree ); !errors.Is( err , ErrNotHostTakeback ) { t.Errorf( "Bob setting take-backs: %v" , err ) }

	// Request: Bob asks, the host answers.
	if _ , err := SetTakebacks( store , game.ID , 1 , false , engine.TakebacksRequest ); err != nil { t.Fatal( err ) }
	game , requested , err := TakeBack( store , game.ID , 2 , "Bob" , false , TakebackUndo )
	if err != nil || !requested { t.Fatalf( "Bob asking: requested %v %v" , requested , err ) }
	if position( t , game ) != moved { t.Error( "asking changed the game" ) }
	if game.Undo.Request == nil || game.Undo.Request.Name != "Bob" { t.Fatalf( "request %+v" , game.Undo.Request ) }
	if _ , err = AnswerTakeback( store , game.ID , 2 , false , true ); !errors.Is( err , ErrNotHostTakeback ) { t.Errorf( "Bob allowing his own: %v" , err ) }
	if game , err = AnswerTakeback( store , game.ID , 1 , false , false ); err != nil || game.Undo.Request != nil { t.Fatalf( "refusing: %v" , err ) }
	if position( t , game ) != moved { t.Error( "a refused take-back changed the game" ) }
	TakeBack( store , game.ID , 2 , "Bob" , false , TakebackUndo )
	if game , err = AnswerTakeback( store , game.ID , 1 , false , true ); err != nil { t.Fatal( err ) }
	if position( t , game ) == moved || game.Undo.Request != nil { t.Error( "an allowed take-back was not made" ) }
	last , _ := game.Engine()
	if entry := last.Log[ len( last.Log ) - 1 ]; entry.Args[ "by" ] != "Bob" { t.Errorf( "the log names %v, want Bob" , entry.Args[ "by" ] ) }

	// A move drops a waiting request.
	TakeBack( store , game.ID , 2 , "Bob" , false , TakebackRedo )
	game = playOne( t , store , game.ID , seats )
	if game.Undo.Request != nil { t.Error( "a request outlived a move" ) }

	// Free: Bob does it himself.
	if _ , err = SetTakebacks( store , game.ID , 1 , false , engine.TakebacksFree ); err != nil { t.Fatal( err ) }
	if _ , requested , err = TakeBack( store , game.ID , 2 , "Bob" , false , TakebackUndo ); err != nil || requested { t.Errorf( "Bob free: requested %v %v" , requested , err ) }
	if _ , err = SetTakebacks( store , game.ID , 1 , false , "sometimes" ); !errors.Is( err , ErrBadTakebackMode ) { t.Errorf( "bad mode: %v" , err ) }
}

func TestSameDiceAfterUndo( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Dice" , 4 , engine.Options{ SameDice: true } , 1 , "Alice" )
	JoinGame( store , game.ID , 2 , "Bob" )
	game , _ = StartGame( store , game.ID , 1 )
	state , _ := game.Engine()
	if len( state.Seed ) != 32 { t.Fatalf( "seed of %d bytes" , len( state.Seed ) ) }
	seats := map[ int ]uint64{ state.SeatOf( 1 ): 1 , state.SeatOf( 2 ): 2 }
	// Play until someone has just rolled.
	for moves := 0; ; moves++ {
		if moves > 200 { t.Fatal( "nobody rolled" ) }
		game = playOne( t , store , game.ID , seats )
		state , _ = game.Engine()
		if entry := state.Log[ len( state.Log ) - 1 ]; entry.Kind == "roll" { break }
	}
	rolled := position( t , game )
	roller := seats[ state.Log[ len( state.Log ) - 1 ].Seat ]
	game , _ , err := TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo )
	if err != nil { t.Fatal( err ) }
	if _ , _ , err = PlayGame( store , game.ID , roller , engine.Action{ Type: "roll" } ); err != nil { t.Fatal( err ) }
	game , _ = GetGame( store , game.ID )
	if position( t , game ) != rolled { t.Error( "rolling again after an undo gave a different result" ) }

	// The seed is never shown.
	state , _ = game.Engine()
	view , _ := json.Marshal( state.ViewFor( 0 ) )
	if strings.Contains( string( view ) , "seed" ) { t.Error( "the view carries the seed" ) }
}

func TestNewDiceKeepsNoSeed( t *testing.T ) {
	store := testStore( t )
	game := startedGame( t , store )
	state , _ := game.Engine()
	seats := map[ int ]uint64{ state.SeatOf( 1 ): 1 , state.SeatOf( 2 ): 2 }
	game = playOne( t , store , game.ID , seats )
	if state , _ = game.Engine(); state.Seed != nil { t.Error( "a game with new dice stored a seed" ) }
}

// Autoplay is who plays a seat, not a move: a take-back passes over it and
// never switches it.
func TestTakebackLeavesAutoplayAlone( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Solo" , 2 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	game , err := StartGame( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	on , off := true , false
	auto := func() ( result bool ) {
		state , _ := game.Engine()
		result = state.Players[ state.SeatOf( 1 ) ].Auto
		return
	}
	start := position( t , game )
	if game , err = SeatOptions( store , game.ID , 1 , &on , nil , false ); err != nil { t.Fatal( err ) }
	if game.CanUndo() { t.Error( "switching autoplay on is a move to undo" ) }
	if _ , moved , step_err := BotStep( store , game.ID ); step_err != nil || !moved { t.Fatalf( "moved %v: %v" , moved , step_err ) }
	if game , err = SeatOptions( store , game.ID , 1 , &off , nil , false ); err != nil { t.Fatal( err ) }
	played := position( t , game )
	// One undo takes back the move itself, and autoplay stays off.
	if game , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo ); err != nil { t.Fatal( err ) }
	if auto() { t.Error( "the undo switched autoplay back on" ) }
	if position( t , game ) != start { t.Error( "one undo did not take back the move" ) }
	// Switching autoplay keeps the redo, which does not switch it either.
	SeatOptions( store , game.ID , 1 , &on , nil , false )
	if game , err = SeatOptions( store , game.ID , 1 , &off , nil , false ); err != nil { t.Fatal( err ) }
	if game , _ , err = TakeBack( store , game.ID , 1 , "Alice" , false , TakebackRedo ); err != nil { t.Fatal( err ) }
	if auto() { t.Error( "the redo switched autoplay back on" ) }
	if position( t , game ) != played { t.Error( "the redo did not put the move back" ) }
}

func TestATakebackAskedForGoesWithItsSeat( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 2 , engine.Options{ Takebacks: engine.TakebacksRequest , Board: engine.BoardStandard } , 1 , "Alice" )
	JoinGame( store , game.ID , 2 , "Bob" )
	if _ , err := StartGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	seats := map[ int ]uint64{ 0: 1 , 1: 2 }
	playOne( t , store , game.ID , seats )
	if _ , requested , err := TakeBack( store , game.ID , 2 , "Bob" , false , TakebackUndo ); err != nil || !requested { t.Fatalf( "requested %v: %v" , requested , err ) }
	found , _ := GetGame( store , game.ID )
	game , err := AdminSeatBot( store , game.ID , found.SeatOf( 2 ) , true , "Root" )
	if err != nil { t.Fatal( err ) }
	if game.Undo.Request != nil { t.Errorf( "still asked for by %+v" , game.Undo.Request ) }
}

// An undo that goes back past switching autoplay on leaves it on, and the log,
// which goes back too, says so again. Being closed to trades stays as well.
func TestTakebackSaysAutoplayIsStillOn( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Solo" , 2 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	StartGame( store , game.ID , 1 )
	on := true
	SeatOptions( store , game.ID , 1 , &on , nil , false )
	if _ , moved , err := BotStep( store , game.ID ); err != nil || !moved { t.Fatalf( "moved %v: %v" , moved , err ) }
	if _ , _ , err := CloseSeats( store , 1 , true ); err != nil { t.Fatal( err ) }
	game , _ , err := TakeBack( store , game.ID , 1 , "Alice" , false , TakebackUndo )
	if err != nil { t.Fatal( err ) }
	state , _ := game.Engine()
	seat := state.SeatOf( 1 )
	if !state.Players[ seat ].Auto || !state.Players[ seat ].Closed { t.Errorf( "the undo changed a setting: %+v" , state.Players[ seat ] ) }
	if last := state.Log[ len( state.Log ) - 1 ]; last.Kind != "autoplay_on" || last.Seat != seat { t.Errorf( "the log does not say autoplay is on: %+v" , last ) }
}
