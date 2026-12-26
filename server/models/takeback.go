package models

import (
	errors "errors"
	time "time"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// Take-backs: undoing the latest move of a game, and redoing it again.
//
// Each undo or redo puts an earlier version of the state back (as
// RollbackGame does), as one more version, so the history keeps everything.
// GameUndo is what the game needs to know on top of the history:
//
//   - Line is the versions the game as it stands is made of, one per move,
//     oldest first; its last one holds the position now. An undo steps back
//     to the one before it, a redo forward to the one an undo left. Who
//     plays a seat (autoplay, a bot in a person's place) is not a move: it
//     is not on the line, and neither an undo nor a redo changes it.
//   - Redo is the versions undone, newest last. Any move clears it.
//   - Held stops the bots after an undo or redo, or they would make the
//     move again at once. A person's move, or Resume, lets them go on.
//   - Request is a player's take-back waiting for the host to allow it.
//
// Who may: the host and site admins always; a person playing alone against
// bots always; anyone else seated as the game's Takebacks option says.

type GameUndo struct {
	Line    []int     `json:"line,omitempty"`
	Redo    []int     `json:"redo,omitempty"`
	Held    bool      `json:"held,omitempty"`
	Request *Takeback `json:"request,omitempty"`
}

// Takeback is a take-back a player asked the host for.
type Takeback struct {
	Seat   int       `json:"seat"`
	UserID uint64    `json:"user_id"`
	Name   string    `json:"name"`
	Kind   string    `json:"kind"`
	At     time.Time `json:"at"`
}

// The two kinds of take-back.
const (
	TakebackUndo = "undo"
	TakebackRedo = "redo"
)

// undoLineMax is how many moves back a game can be undone.
const undoLineMax = 1000

var (
	ErrTakebacksOff     = errors.New( "the host has not let players take back moves in this game" )
	ErrNothingToUndo    = errors.New( "there is no move to take back" )
	ErrNothingToRedo    = errors.New( "there is no move to put back" )
	ErrTakebackPending  = errors.New( "another take-back is already waiting for the host" )
	ErrNoTakeback       = errors.New( "no take-back is waiting" )
	ErrTakebackMoved    = errors.New( "the game moved on while the take-back was made; try again" )
	ErrNotHostTakeback  = errors.New( "only the host can allow a take-back or change who may ask" )
	ErrBadTakebackMode  = errors.New( "takebacks must be off, request or free" )
	ErrBadTakebackKind  = errors.New( "a take-back is undo or redo" )
)

// moved notes a move that made version: a new step on the line, and nothing
// left to redo or waiting to be allowed.
func ( game *Game ) moved( version int ) {
	if game.Undo == nil { game.Undo = &GameUndo{} }
	undo := game.Undo
	undo.Line = append( undo.Line , version )
	if len( undo.Line ) > undoLineMax { undo.Line = append( []int{} , undo.Line[ len( undo.Line ) - undoLineMax: ]... ) }
	undo.Redo = nil
	undo.Request = nil
}

// BotsHeld is whether the bots are waiting after a take-back.
func ( game *Game ) BotsHeld() ( held bool ) {
	held = game.Undo != nil && game.Undo.Held
	return
}

// people is how many seats are played by a person.
func ( game *Game ) people() ( count int ) {
	for _ , seat := range game.Seats {
		if !seat.Bot || seat.Human != 0 { count++ }
	}
	return
}

// Solo is whether user_id is the only person at the table, the rest bots.
func ( game *Game ) Solo( user_id uint64 ) ( solo bool ) {
	solo = game.SeatOf( user_id ) >= 0 && game.people() == 1
	return
}

// TakebackRight is what user_id may do about a take-back: direct, make it
// now; ask, ask the host; neither, nothing (err says why).
func ( game *Game ) TakebackRight( user_id uint64 , admin bool ) ( direct bool , ask bool , err error ) {
	if admin || game.HostID == user_id || game.Solo( user_id ) {
		direct = true
		return
	}
	if game.SeatOf( user_id ) < 0 {
		err = ErrNotInGame
		return
	}
	switch game.Rules().Takebacks {
	case engine.TakebacksFree:
		direct = true
	case engine.TakebacksRequest:
		ask = true
	default:
		err = ErrTakebacksOff
	}
	return
}

// CanUndo and CanRedo are whether there is a move to take back or put back.
func ( game *Game ) CanUndo() ( result bool ) {
	result = game.Status != GameLobby && len( game.State ) > 0 && ( game.Undo == nil || len( game.Undo.Line ) != 1 )
	return
}

func ( game *Game ) CanRedo() ( result bool ) {
	result = game.Undo != nil && len( game.Undo.Redo ) > 0
	return
}

// TakeBack undoes or redoes the latest move of a game for user_id, named
// name, or asks the host to when the game says so (requested is then true).
func TakeBack( store *db.Store , game_id string , user_id uint64 , name string , admin bool , kind string ) ( game *Game , requested bool , err error ) {
	if kind != TakebackUndo && kind != TakebackRedo {
		err = ErrBadTakebackKind
		return
	}
	found , err := GetGame( store , game_id )
	if err != nil { return }
	if found.Status == GameLobby {
		err = ErrNotPlaying
		return
	}
	_ , ask , err := found.TakebackRight( user_id , admin )
	if err != nil { return }
	if ask {
		game , err = askTakeback( store , game_id , user_id , kind )
		requested = err == nil
		return
	}
	game , err = takeBack( store , game_id , name , kind )
	return
}

func askTakeback( store *db.Store , game_id string , user_id uint64 , kind string ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( ask_err error ) {
		switch {
		case kind == TakebackUndo && !found.CanUndo():
			ask_err = ErrNothingToUndo
			return
		case kind == TakebackRedo && !found.CanRedo():
			ask_err = ErrNothingToRedo
			return
		}
		if found.Undo == nil { found.Undo = &GameUndo{} }
		if waiting := found.Undo.Request; waiting != nil && waiting.UserID != user_id {
			ask_err = ErrTakebackPending
			return
		}
		seat := found.SeatOf( user_id )
		found.Undo.Request = &Takeback{ Seat: seat , UserID: user_id , Name: found.Seats[ seat ].Name , Kind: kind , At: time.Now().UTC() }
		return
	} )
	return
}

// takeBack makes an undo or a redo, by name.
func takeBack( store *db.Store , game_id string , by string , kind string ) ( game *Game , err error ) {
	found , err := GetGame( store , game_id )
	if err != nil { return }
	line , err := undoLine( store , found )
	if err != nil { return }
	var target , leaving int
	switch kind {
	case TakebackUndo:
		if len( line ) < 2 {
			err = ErrNothingToUndo
			return
		}
		target , leaving = line[ len( line ) - 2 ] , line[ len( line ) - 1 ]
	default:
		if !found.CanRedo() {
			err = ErrNothingToRedo
			return
		}
		target = found.Undo.Redo[ len( found.Undo.Redo ) - 1 ]
	}
	snapshot , err := GameSnapshot( store , game_id , target )
	if err != nil { return }
	seen , _ := markOf( found.State )
	game , err = UpdateGame( store , game_id , func( current *Game ) ( take_err error ) {
		// Someone moved between the look above and now: what was worked out
		// is not the latest move any more.
		if now , _ := markOf( current.State ); now.Version != seen.Version {
			take_err = ErrTakebackMoved
			return
		}
		if take_err = current.restore( snapshot , target , by , kind ); take_err != nil { return }
		current.uncounted = true
		if current.Undo == nil { current.Undo = &GameUndo{} }
		undo := current.Undo
		if kind == TakebackUndo {
			undo.Line = append( []int{} , line[ :len( line ) - 1 ]... )
			undo.Redo = append( undo.Redo , leaving )
		} else {
			undo.Line = append( append( []int{} , line... ) , target )
			undo.Redo = undo.Redo[ :len( undo.Redo ) - 1 ]
		}
		undo.Held = true
		undo.Request = nil
		return
	} )
	return
}

// undoLine is the game's line of moves. A game dealt before take-backs
// existed has none, and gets the last two versions in its history: enough
// for one undo.
func undoLine( store *db.Store , game *Game ) ( line []int , err error ) {
	if game.Undo != nil && len( game.Undo.Line ) > 0 {
		line = game.Undo.Line
		return
	}
	steps , err := GameHistory( store , game.ID )
	if err != nil { return }
	for _ , step := range steps[ max( len( steps ) - 2 , 0 ): ] { line = append( line , step.Version ) }
	return
}

// AnswerTakeback is the host (or an admin) allowing or refusing the
// take-back a player asked for. The player who asked may take it back
// themself, by refusing it.
func AnswerTakeback( store *db.Store , game_id string , user_id uint64 , admin bool , allow bool ) ( game *Game , err error ) {
	found , err := GetGame( store , game_id )
	if err != nil { return }
	if found.Undo == nil || found.Undo.Request == nil {
		err = ErrNoTakeback
		return
	}
	request := *found.Undo.Request
	host := admin || found.HostID == user_id
	if !host && !( request.UserID == user_id && !allow ) {
		err = ErrNotHostTakeback
		return
	}
	if allow {
		game , err = takeBack( store , game_id , request.Name , request.Kind )
		return
	}
	game , err = UpdateGame( store , game_id , func( current *Game ) ( answer_err error ) {
		if current.Undo == nil || current.Undo.Request == nil || current.Undo.Request.At != request.At {
			answer_err = ErrNoTakeback
			return
		}
		current.Undo.Request = nil
		return
	} )
	return
}

// ResumeBots lets the bots go on after a take-back. Anyone seated may, and
// the host and admins.
func ResumeBots( store *db.Store , game_id string , user_id uint64 , admin bool ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( resume_err error ) {
		if !admin && found.HostID != user_id && found.SeatOf( user_id ) < 0 {
			resume_err = ErrNotInGame
			return
		}
		if found.Undo == nil || !found.Undo.Held { return }
		found.Undo.Held = false
		resume_err = found.restartOfferClock()
		return
	} )
	return
}

// SetTakebacks is the host changing what other players may do. Switching
// take-backs off drops one waiting.
func SetTakebacks( store *db.Store , game_id string , user_id uint64 , admin bool , mode string ) ( game *Game , err error ) {
	if !engine.ValidTakebacks( mode ) {
		err = ErrBadTakebackMode
		return
	}
	game , err = UpdateGame( store , game_id , func( found *Game ) ( set_err error ) {
		if !admin && found.HostID != user_id {
			set_err = ErrNotHostTakeback
			return
		}
		found.Options.Takebacks = mode
		if mode != engine.TakebacksRequest && found.Undo != nil { found.Undo.Request = nil }
		return
	} )
	return
}

// BotWaiting is whether a bot would move now but for a take-back holding
// it: the table offers Resume.
func ( game *Game ) BotWaiting() ( waiting bool ) {
	if !game.BotsHeld() || game.Status != GamePlaying { return }
	state , err := game.Engine()
	if err != nil { return }
	_ , _ , waiting = engine.BotNext( state , state.Bots() )
	return
}
