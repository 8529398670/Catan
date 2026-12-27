package models

import (
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	slices "slices"
	time "time"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// One computer move at a time. What a bot wants to do is worked out on a copy
// of the game, outside the database's one write transaction, and given only so
// long: a choice that panics, takes too long or is refused by the rules is
// replaced by a simple legal move, so that no bot can hold a table up. What went
// wrong is reported as a fault, for the log.

// BotThinkLimit is how long a bot may take to choose a move.
const BotThinkLimit = 5 * time.Second

var (
	// errNoBotMove leaves a game unwritten when no bot has a move.
	errNoBotMove = errors.New( "no bot move" )
	errBotSlow   = errors.New( "the bot took too long to choose a move" )

	// The bot itself and its time, changed by tests.
	botChoose     = engine.BotNext
	botThinkLimit = BotThinkLimit
)

// BotStep is BotMove for a caller that does not log faults.
func BotStep( store *db.Store , game_id string , ask_anyway ...uint64 ) ( game *Game , moved bool , err error ) {
	game , moved , _ , err = BotMove( store , game_id , ask_anyway )
	return
}

// BotMove makes one move for whichever bot has one now. moved is false when
// no bot is due: a person's turn, bots held after a take-back, the game over, or
// somebody moved meanwhile. ask_anyway is the people who want bots' offers even
// for cards they lack (AskAnyway). fault is why the bot's own choice was not
// played, nil when it was; the move made instead stands.
func BotMove( store *db.Store , game_id string , ask_anyway []uint64 ) ( game *Game , moved bool , fault error , err error ) {
	seen , err := GetGame( store , game_id )
	if err != nil { return }
	state , seat , due , err := seen.botState( ask_anyway )
	if err != nil || !due { return }
	version := state.Version
	action , fault := thinkFor( state )
	game , err = UpdateGame( store , game_id , func( found *Game ) ( step_err error ) {
		current , now , still , step_err := found.botState( ask_anyway )
		if step_err != nil { return }
		if !still || now != seat || current.Version != version { return errNoBotMove }
		if fault != nil {
			current , step_err = found.botInstead( ask_anyway , seat )
		} else if fault = found.botApply( current , seat , action ); fault != nil {
			fault = fmt.Errorf( "%s: %w" , action.Type , fault )
			current , step_err = found.botInstead( ask_anyway , seat )
		}
		if step_err != nil { return }
		if current.Phase == engine.PhaseFinished { found.Status = GameFinished }
		startOfferClock( current )
		found.State , step_err = json.Marshal( current )
		return
	} )
	if errors.Is( err , errNoBotMove ) {
		game , fault , err = nil , nil , nil
		return
	}
	if fault != nil { fault = fmt.Errorf( "seat %d, turn %d, phase %s: %w" , seat , state.TurnNo , state.Phase , fault ) }
	moved = err == nil
	return
}

// botState is a fresh copy of game's rules state, ready for a bot to look at,
// and the bot seat that is due.
func ( game *Game ) botState( ask_anyway []uint64 ) ( state *engine.State , seat int , due bool , err error ) {
	if game.Status != GamePlaying || game.BotsHeld() { return }
	if state , err = game.Engine(); err != nil { return }
	lapseOffer( state )
	state.AskAnyway = make( []bool , len( state.Players ) )
	for index , player := range state.Players { state.AskAnyway[ index ] = slices.Contains( ask_anyway , player.UserID ) }
	seat , due = engine.BotSeat( state , state.Bots() )
	return
}

// BotDue is whether a bot has a move to make in game now.
func ( game *Game ) BotDue() ( due bool ) {
	_ , _ , due , _ = game.botState( nil )
	return
}

// thinkFor asks the bot for its move. A bot still at it when the time is up is
// left to finish by itself: nobody else reads the state it was given.
func thinkFor( state *engine.State ) ( action engine.Action , fault error ) {
	type choice struct {
		action engine.Action
		err    error
	}
	// Read here, not in the goroutine, which may outlive a test that sets it.
	choose := botChoose
	chosen := make( chan choice , 1 )
	go func() {
		made := choice{}
		defer func() {
			if broke := recover(); broke != nil { made.err = fmt.Errorf( "the bot panicked: %v" , broke ) }
			chosen <- made
		}()
		var ok bool
		if _ , made.action , ok = choose( state , state.Bots() ); !ok { made.err = errors.New( "the bot found no move" ) }
	}()
	limit := time.NewTimer( botThinkLimit )
	defer limit.Stop()
	select {
	case made := <-chosen:
		action , fault = made.action , made.err
	case <-limit.C:
		fault = errBotSlow
	}
	return
}

// botApply makes one move, a panic in the rules becoming an error. After an
// error current may be half changed and is not to be kept.
func ( game *Game ) botApply( current *engine.State , seat int , action engine.Action ) ( err error ) {
	defer func() {
		if broke := recover(); broke != nil { err = fmt.Errorf( "the rules panicked: %v" , broke ) }
	}()
	err = engine.Apply( current , game.moveRNG( current ) , seat , action )
	return
}

// botInstead makes a simple legal move for seat: the bot's fallback (roll, end
// the turn, decline), and should even that be refused, the first open move of
// the seat that works.
func ( game *Game ) botInstead( ask_anyway []uint64 , seat int ) ( current *engine.State , err error ) {
	fresh := func() ( state *engine.State ) {
		state , _ , _ , err = game.botState( ask_anyway )
		return
	}
	if current = fresh(); err != nil { return }
	if err = game.botApply( current , seat , engine.BotFallback( current , seat ) ); err == nil { return }
	refused := err
	view := fresh().ViewFor( seat )
	for _ , move := range view.Moves() {
		if len( move.Needs ) > 0 { continue }
		action := engine.Action{}
		raw , raw_err := json.Marshal( move.Args )
		if raw_err != nil || json.Unmarshal( raw , &action ) != nil { continue }
		current = fresh()
		if err = game.botApply( current , seat , action ); err == nil { return }
	}
	err = fmt.Errorf( "no move could be made for seat %d: %w" , seat , refused )
	return
}
