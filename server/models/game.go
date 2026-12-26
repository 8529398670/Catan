package models

import (
	sha256 "crypto/sha256"
	json "encoding/json"
	errors "errors"
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
	strconv "strconv"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
	engine "settlers/server/engine"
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
	ErrNotHost       = errors.New( "only the host can start the game" )
	ErrTooFewPlayers = errors.New( "a game needs at least 2 players" )
	ErrNotPlaying    = errors.New( "this game is not being played" )
	ErrNotHostEnd    = errors.New( "only the host can end, rename or delete the game" )
	ErrNotHostBots   = errors.New( "only the host can add or remove bots" )
	ErrNoSuchBot     = errors.New( "there is no such bot at this table" )
	ErrNoSuchSeat    = errors.New( "there is no such seat at this table" )
	ErrSeatIsBot     = errors.New( "that seat is already played by a bot" )
	ErrSeatIsHuman   = errors.New( "that seat is already played by a person" )
	ErrHumanGone     = errors.New( "the person who had that seat cannot play here any more" )
	ErrNoHuman       = errors.New( "that seat was a bot's from the start: there is no person to give it back to" )
)

// BotUserBase is where the user ids of computer players start. Real
// accounts count up from 1 and never get near it; it stays below 2^53 so the
// page reads it exactly.
const BotUserBase uint64 = 1 << 52

// IsBot is whether user_id is a computer player's seat.
func IsBot( user_id uint64 ) ( result bool ) {
	result = user_id >= BotUserBase
	return
}

// Seat is one player at the table. Color is a seat index into the palette
// the page draws with, never a display word.
type Seat struct {
	UserID   uint64    `json:"user_id"`
	Name     string    `json:"name"`
	Color    int       `json:"color"`
	Bot      bool      `json:"bot,omitempty"`
	// Human is the person a seat belongs to while an admin has handed it to a
	// bot (UserID is then the bot's own id), so it can be handed back.
	Human    uint64    `json:"human,omitempty"`
	// PaceMs is how long this person wants each computer move shown at this
	// table; nil uses their account's pace (see pace.go).
	PaceMs   *int      `json:"pace_ms,omitempty"`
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
	Options    engine.Options  `json:"options"`
	State      json.RawMessage `json:"state,omitempty"`
	// Undo is the take-back bookkeeping (takeback.go); nil until the game
	// is dealt.
	Undo       *GameUndo       `json:"undo,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	// uncounted is set by a change that is not a move while it saves (an undo
	// or a redo, or who plays a seat), so UpdateGame does not count the
	// version it makes as a move to take back.
	uncounted  bool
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
// Options are normalized for max_players; a zero Options is the defaults.
func CreateGame( store *db.Store , name string , max_players int , options engine.Options , host_id uint64 , host_name string ) ( game *Game , err error ) {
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
		Options:    options.Normalize( max_players ),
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
// A change that moves the rules state to a new version also records that
// version in the game's history, in the same transaction.
func UpdateGame( store *db.Store , game_id string , mutate func( game *Game ) error ) ( game *Game , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found := &Game{}
		if tx_err = tx.Get( db.BucketGames , []byte( game_id ) , found ); tx_err != nil { return }
		before , had := markOf( found.State )
		if tx_err = mutate( found ); tx_err != nil { return }
		found.UpdatedAt = time.Now().UTC()
		after , has := markOf( found.State )
		changed := has && ( !had || after.Version != before.Version )
		if changed && !found.uncounted { found.moved( after.Version ) }
		if tx_err = tx.Put( db.BucketGames , []byte( game_id ) , found ); tx_err != nil { return }
		if changed {
			since := before.LogSeq
			if !had { since = 0 }
			if tx_err = recordHistory( tx , game_id , found.State , since ); tx_err != nil { return }
		}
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
			if found.HostID == user_id {
				// The next person, never a bot, becomes host. Bots alone
				// cannot keep a table: they go with the last person.
				found.HostID = 0
				for _ , seat := range found.Seats {
					if !seat.Bot {
						found.HostID = seat.UserID
						break
					}
				}
				if found.HostID == 0 { found.Seats = nil }
			}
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

// AddBot is the host seating a computer player in a lobby.
func AddBot( store *db.Store , game_id string , user_id uint64 ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( add_err error ) {
		switch {
		case found.HostID != user_id:
			add_err = ErrNotHostBots
			return
		case found.Status != GameLobby:
			add_err = ErrGameStarted
			return
		case len( found.Seats ) >= found.MaxPlayers:
			add_err = ErrGameFull
			return
		}
		used := map[ uint64 ]bool{}
		for _ , seat := range found.Seats { used[ seat.UserID ] = true }
		number := uint64( 1 )
		for used[ BotUserBase + number ] { number++ }
		found.Seats = append( found.Seats , Seat{
			UserID: BotUserBase + number , Name: "Bot " + strconv.FormatUint( number , 10 ) ,
			Color: found.freeColor() , Bot: true , JoinedAt: time.Now().UTC() ,
		} )
		return
	} )
	return
}

// RemoveBot is the host taking a computer player's seat away in a lobby.
func RemoveBot( store *db.Store , game_id string , user_id uint64 , bot_id uint64 ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( remove_err error ) {
		index := found.SeatOf( bot_id )
		switch {
		case found.HostID != user_id:
			remove_err = ErrNotHostBots
		case found.Status != GameLobby:
			remove_err = ErrGameStarted
		case index < 0 || !found.Seats[ index ].Bot:
			remove_err = ErrNoSuchBot
		default:
			found.Seats = append( found.Seats[ :index ] , found.Seats[ index + 1: ]... )
		}
		return
	} )
	return
}

// errNoBotMove leaves a game unwritten when no bot has a move.
var errNoBotMove = errors.New( "no bot move" )

// BotStep makes one move for whichever bot has one now. moved is false when
// no bot is due (a person's turn, or the game is over). A first choice the
// rules refuse is replaced by the bot's always-legal fallback. ask_anyway is
// the people who want bots' offers even for cards they lack (AskAnyway).
func BotStep( store *db.Store , game_id string , ask_anyway ...uint64 ) ( game *Game , moved bool , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( step_err error ) {
		if found.Status != GamePlaying {
			step_err = errNoBotMove
			return
		}
		current , step_err := found.Engine()
		if step_err != nil { return }
		lapseOffer( current )
		current.AskAnyway = make( []bool , len( current.Players ) )
		for index , player := range current.Players { current.AskAnyway[ index ] = slices.Contains( ask_anyway , player.UserID ) }
		seat , action , ok := engine.BotNext( current , current.Bots() )
		if !ok {
			step_err = errNoBotMove
			return
		}
		if found.Undo != nil && found.Undo.Held {
			step_err = errNoBotMove
			return
		}
		rng := found.moveRNG( current )
		if step_err = engine.Apply( current , rng , seat , action ); step_err != nil {
			if !engine.IsRule( step_err ) { return }
			if step_err = engine.Apply( current , rng , seat , engine.BotFallback( current , seat ) ); step_err != nil { return }
		}
		if current.Phase == engine.PhaseFinished { found.Status = GameFinished }
		startOfferClock( current )
		found.State , step_err = json.Marshal( current )
		return
	} )
	if errors.Is( err , errNoBotMove ) {
		game , err = nil , nil
		return
	}
	moved = err == nil
	return
}

// BotDue is whether a bot has a move to make in game now.
func ( game *Game ) BotDue() ( due bool ) {
	if game.Status != GamePlaying || game.BotsHeld() { return }
	state , err := game.Engine()
	if err != nil { return }
	lapseOffer( state )
	_ , _ , due = engine.BotNext( state , state.Bots() )
	return
}

// gameRNG is a fresh generator for one move, seeded from the system's secure
// source, so dice and shuffles cannot be predicted from earlier ones.
func gameRNG() ( rng *rand.Rand ) {
	var seed [ 32 ]byte
	copy( seed[ : ] , encryption.GenerateRandomBytes( 32 ) )
	rng = rand.New( rand.NewChaCha8( seed ) )
	return
}

// moveRNG is the generator for one move of game. With the same dice after
// an undo, it comes from the state's seed, which is then replaced by a fresh
// one for the move after: rewinding brings the old seed back, so the same
// move rolls and draws the same again. The seed never leaves the server, so
// the rolls still cannot be foreseen at the table. Otherwise each move gets a fresh one.
func ( game *Game ) moveRNG( state *engine.State ) ( rng *rand.Rand ) {
	if !game.Rules().SameDice {
		state.Seed = nil
		rng = gameRNG()
		return
	}
	var seed [ 32 ]byte
	if len( state.Seed ) == len( seed ) {
		copy( seed[ : ] , state.Seed )
	} else {
		copy( seed[ : ] , encryption.GenerateRandomBytes( 32 ) )
	}
	rng = rand.New( rand.NewChaCha8( seed ) )
	// The next seed follows from this one, so making the same move again
	// after an undo also leaves the same seed for the move after it.
	next := sha256.Sum256( append( []byte( "next move:" ) , seed[ : ]... ) )
	state.Seed = next[ : ]
	return
}

// Rules is the game's options, with defaults for a game made before options
// existed.
func ( game *Game ) Rules() ( options engine.Options ) {
	options = game.Options.Normalize( game.MaxPlayers )
	return
}

// Engine is the rules state of a game that has started.
func ( game *Game ) Engine() ( state *engine.State , err error ) {
	if len( game.State ) == 0 {
		err = ErrNotPlaying
		return
	}
	state = &engine.State{}
	if err = json.Unmarshal( game.State , state ); err != nil { state = nil }
	return
}

// StartGame is the host dealing the board for the players seated now.
func StartGame( store *db.Store , game_id string , user_id uint64 ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( start_err error ) {
		switch {
		case found.Status != GameLobby:
			start_err = ErrGameStarted
			return
		case found.HostID != user_id:
			start_err = ErrNotHost
			return
		case len( found.Seats ) < GameMinPlayers:
			start_err = ErrTooFewPlayers
			return
		}
		seats := make( []engine.SeatInfo , 0 , len( found.Seats ) )
		for _ , seat := range found.Seats {
			seats = append( seats , engine.SeatInfo{ UserID: seat.UserID , Name: seat.Name , Color: seat.Color , Bot: seat.Bot } )
		}
		state := engine.New( gameRNG() , seats , found.Rules() )
		if found.Rules().SameDice { state.Seed = encryption.GenerateRandomBytes( 32 ) }
		if found.State , start_err = json.Marshal( state ); start_err != nil { return }
		found.Status = GamePlaying
		return
	} )
	return
}

// PlayGame makes one move for user_id. A move the rules refuse is an
// *engine.RuleError and changes nothing.
func PlayGame( store *db.Store , game_id string , user_id uint64 , action engine.Action ) ( game *Game , state *engine.State , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( play_err error ) {
		if found.Status != GamePlaying {
			play_err = ErrNotPlaying
			return
		}
		current , play_err := found.Engine()
		if play_err != nil { return }
		seat := current.SeatOf( user_id )
		if seat < 0 {
			play_err = ErrNotInGame
			return
		}
		if play_err = engine.Apply( current , found.moveRNG( current ) , seat , action ); play_err != nil { return }
		// A person moving again lets the bots go on after an undo.
		if found.Undo != nil && found.Undo.Held {
			found.Undo.Held = false
			// An offer the undo brought up again gets its full time.
			if current.Trade != nil { current.Trade.Until , current.Trade.Lapsed = 0 , false }
		}
		startOfferClock( current )
		if current.Phase == engine.PhaseFinished { found.Status = GameFinished }
		if found.State , play_err = json.Marshal( current ); play_err != nil { return }
		state = current
		return
	} )
	if err != nil { state = nil }
	return
}

// EndGame is the host stopping a game being played. It is kept, finished
// with no winner, so the board can still be looked at.
func EndGame( store *db.Store , game_id string , user_id uint64 ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( end_err error ) {
		switch {
		case found.HostID != user_id:
			end_err = ErrNotHostEnd
			return
		case found.Status != GamePlaying:
			end_err = ErrNotPlaying
			return
		}
		current , end_err := found.Engine()
		if end_err != nil { return }
		engine.EndGame( current )
		if found.State , end_err = json.Marshal( current ); end_err != nil { return }
		found.Status = GameFinished
		return
	} )
	return
}

// DeletedGame is a game set aside by a delete: kept, with its history and
// chat, for RestoreWindow so the delete can be undone, then purged.
type DeletedGame struct {
	Game Game `json:"game"`
	SoftDelete
}

// DeleteGame is the host, or an admin, removing a game in any status. The
// game leaves the list at once; its record, history and chat are kept for
// RestoreWindow so RestoreGame can put it back.
func DeleteGame( store *db.Store , game_id string , user_id uint64 , admin bool ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found := &Game{}
		if tx_err = tx.Get( db.BucketGames , []byte( game_id ) , found ); tx_err != nil { return }
		if !admin && found.HostID != user_id {
			tx_err = ErrNotHostEnd
			return
		}
		tx_err = setAsideTx( tx , found , user_id )
		return
	} )
	return
}

// setAsideTx moves a game from the games bucket to the deleted one.
func setAsideTx( tx *db.Tx , game *Game , actor_id uint64 ) ( err error ) {
	deleted := &DeletedGame{ Game: *game }
	deleted.markDeleted( actor_id )
	if err = tx.Put( db.BucketDeletedGames , []byte( game.ID ) , deleted ); err != nil { return }
	err = tx.Delete( db.BucketGames , []byte( game.ID ) )
	return
}

// RestoreGame undoes DeleteGame within RestoreWindow: whoever deleted it, or
// an admin, puts the game back as it was, with its history and chat.
func RestoreGame( store *db.Store , game_id string , actor_id uint64 , actor_is_admin bool ) ( game *Game , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		deleted := &DeletedGame{}
		if tx_err = tx.Get( db.BucketDeletedGames , []byte( game_id ) , deleted ); tx_err != nil {
			if errors.Is( tx_err , db.ErrNotFound ) { tx_err = ErrRestoreGone }
			return
		}
		owner_id , tx_err := ownerIDTx( tx )
		if tx_err != nil { return }
		if tx_err = deleted.unmarkDeleted( actor_id , actor_is_admin , owner_id ); tx_err != nil { return }
		restored := deleted.Game
		restored.UpdatedAt = time.Now().UTC()
		if tx_err = tx.Put( db.BucketGames , []byte( game_id ) , &restored ); tx_err != nil { return }
		if tx_err = tx.Delete( db.BucketDeletedGames , []byte( game_id ) ); tx_err != nil { return }
		game = &restored
		return
	} )
	if err != nil { game = nil }
	return
}

// PurgeDeletedGames drops the games deleted longer than RestoreWindow ago,
// with their history and chat.
func PurgeDeletedGames( store *db.Store ) ( removed int , err error ) {
	doomed := []string{}
	err = store.ForEach( db.BucketDeletedGames ,
		func() any { return &DeletedGame{} } ,
		func( key []byte , item any ) bool {
			if item.( *DeletedGame ).deletedLongAgo() { doomed = append( doomed , string( key ) ) }
			return true
		} )
	if err != nil { return }
	for _ , game_id := range doomed {
		if err = deleteHistory( store , game_id ); err != nil { return }
		if err = DeleteChannel( store , GameChannel( game_id ) ); err != nil { return }
		if err = store.Delete( db.BucketDeletedGames , []byte( game_id ) ); err != nil { return }
		removed++
	}
	return
}

// RenameGame is the host, or an admin, giving a table a new name.
func RenameGame( store *db.Store , game_id string , user_id uint64 , admin bool , name string ) ( game *Game , err error ) {
	if ValidGameName( name ) == false {
		err = ErrBadGameName
		return
	}
	game , err = UpdateGame( store , game_id , func( found *Game ) ( rename_err error ) {
		if !admin && found.HostID != user_id {
			rename_err = ErrNotHostEnd
			return
		}
		found.Name = strings.TrimSpace( name )
		return
	} )
	return
}

// AdminEndGame is an admin stopping a game being played, whoever hosts it.
func AdminEndGame( store *db.Store , game_id string ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( end_err error ) {
		if found.Status != GamePlaying {
			end_err = ErrNotPlaying
			return
		}
		current , end_err := found.Engine()
		if end_err != nil { return }
		engine.EndGame( current )
		if found.State , end_err = json.Marshal( current ); end_err != nil { return }
		found.Status = GameFinished
		return
	} )
	return
}

// AdminDeleteGame is an admin removing a game in any status. Like
// DeleteGame it can be undone with RestoreGame for RestoreWindow.
func AdminDeleteGame( store *db.Store , game_id string , admin_id uint64 ) ( err error ) {
	err = DeleteGame( store , game_id , admin_id , true )
	return
}

// adminMove runs change on the rules state of a game being played and keeps
// the result, as one more version. The game is left alone when change fails.
func adminMove( store *db.Store , game_id string , change func( found *Game , current *engine.State ) error ) ( game *Game , err error ) {
	game , err = UpdateGame( store , game_id , func( found *Game ) ( move_err error ) {
		if found.Status != GamePlaying {
			move_err = ErrNotPlaying
			return
		}
		current , move_err := found.Engine()
		if move_err != nil { return }
		if move_err = change( found , current ); move_err != nil { return }
		if current.Phase == engine.PhaseFinished { found.Status = GameFinished }
		// A person given their seat back may be who a bot's offer waits for.
		startOfferClock( current )
		found.State , move_err = json.Marshal( current )
		return
	} )
	return
}

// AdminEditGame is an admin changing a seat's cards or the bandit's place.
func AdminEditGame( store *db.Store , game_id string , edit engine.Edit ) ( game *Game , err error ) {
	game , err = adminMove( store , game_id , func( found *Game , current *engine.State ) error {
		return engine.AdminEdit( current , edit )
	} )
	return
}

// AdminEndTurn is an admin pushing along the turn of a player who has gone
// away.
func AdminEndTurn( store *db.Store , game_id string , by string ) ( game *Game , err error ) {
	game , err = adminMove( store , game_id , func( found *Game , current *engine.State ) error {
		return engine.ForceEndTurn( current , found.moveRNG( current ) , by )
	} )
	return
}

// AdminSeatBot hands a seat of a game being played to a bot (bot true), or
// gives it back to the person it was taken from. The seat keeps its place and
// color; its user id becomes the bot's own while the bot has it.
func AdminSeatBot( store *db.Store , game_id string , seat int , bot bool , by string ) ( game *Game , err error ) {
	game , err = adminMove( store , game_id , func( found *Game , current *engine.State ) ( seat_err error ) {
		switch {
		case seat < 0 || seat >= len( found.Seats ) || seat >= len( current.Players ):
			seat_err = ErrNoSuchSeat
			return
		case bot && found.Seats[ seat ].Bot:
			seat_err = ErrSeatIsBot
			return
		case !bot && !found.Seats[ seat ].Bot:
			seat_err = ErrSeatIsHuman
			return
		case !bot && found.Seats[ seat ].Human == 0:
			seat_err = ErrNoHuman
			return
		}
		found.uncounted = true
		if bot {
			seat_err = found.seatToBot( current , seat , by )
			return
		}
		taken := &found.Seats[ seat ]
		taken.UserID , taken.Human , taken.Bot = taken.Human , 0 , false
		seat_err = engine.SetSeatBot( current , seat , false , taken.UserID , by )
		return
	} )
	return
}

// seatToBot has a bot play a person's seat from now on, remembering the
// person. by is the admin who did it, or "" when the person has left.
func ( game *Game ) seatToBot( current *engine.State , seat int , by string ) ( err error ) {
	used := map[ uint64 ]bool{}
	for _ , other := range game.Seats { used[ other.UserID ] = true }
	number := uint64( 1 )
	for used[ BotUserBase + number ] { number++ }
	taken := &game.Seats[ seat ]
	// A take-back they asked for goes with them.
	if game.Undo != nil && game.Undo.Request != nil && game.Undo.Request.UserID == taken.UserID { game.Undo.Request = nil }
	taken.Human , taken.UserID , taken.Bot = taken.UserID , BotUserBase + number , true
	err = engine.SetSeatBot( current , seat , true , taken.UserID , by )
	return
}
