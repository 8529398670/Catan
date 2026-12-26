package models

import (
	bytes "bytes"
	gzip "compress/gzip"
	binary "encoding/binary"
	json "encoding/json"
	errors "errors"
	io "io"
	time "time"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// GameVersion is one version of a game's state, written in the same
// transaction as the move that made it. Log is the entries that move added;
// the state itself is kept without its log, gzipped, because every move
// writes one and the log is rebuilt from the versions before it.
type GameVersion struct {
	Version int               `json:"version"`
	At      time.Time         `json:"at"`
	Log     []engine.LogEntry `json:"log"`
	State   []byte            `json:"state"`
}

// HistoryStep is a version without its state: what a history list shows.
type HistoryStep struct {
	Version int               `json:"version"`
	At      time.Time         `json:"at"`
	Log     []engine.LogEntry `json:"log"`
}

var ErrNoSuchVersion = errors.New( "that version of the game is not in its history" )

func historyPrefix( game_id string ) ( prefix []byte ) {
	prefix = append( []byte( game_id ) , 0 )
	return
}

func historyKey( game_id string , version int ) ( key []byte ) {
	key = binary.BigEndian.AppendUint64( historyPrefix( game_id ) , uint64( version ) )
	return
}

// stateMark is the version and log count of a stored state, without
// decoding the rest of it.
type stateMark struct {
	Version int `json:"version"`
	LogSeq  int `json:"log_seq"`
}

func markOf( raw json.RawMessage ) ( mark stateMark , ok bool ) {
	if len( raw ) == 0 { return }
	ok = json.Unmarshal( raw , &mark ) == nil
	return
}

// recordHistory writes the version raw is, with the log entries numbered
// after since.
func recordHistory( tx *db.Tx , game_id string , raw json.RawMessage , since int ) ( err error ) {
	state := &engine.State{}
	if err = json.Unmarshal( raw , state ); err != nil { return }
	record := GameVersion{ Version: state.Version , At: time.Now().UTC() , Log: []engine.LogEntry{} }
	for _ , entry := range state.Log {
		if entry.N > since {
			// One save can make several versions (an admin forcing a turn
			// over); only the last is recorded, so its entries point there.
			entry.V = state.Version
			record.Log = append( record.Log , entry )
		}
	}
	state.Log = nil
	plain , err := json.Marshal( state )
	if err != nil { return }
	var packed bytes.Buffer
	writer := gzip.NewWriter( &packed )
	if _ , err = writer.Write( plain ); err != nil { return }
	if err = writer.Close(); err != nil { return }
	record.State = packed.Bytes()
	err = tx.Put( db.BucketGameHistory , historyKey( game_id , state.Version ) , &record )
	return
}

func unpackState( packed []byte ) ( state *engine.State , err error ) {
	reader , err := gzip.NewReader( bytes.NewReader( packed ) )
	if err != nil { return }
	plain , err := io.ReadAll( reader )
	if err != nil { return }
	state = &engine.State{}
	if err = json.Unmarshal( plain , state ); err != nil { state = nil }
	return
}

// GameHistory is every recorded version of a game, oldest first, with the
// full log entries (private parts included: callers filter for a seat).
func GameHistory( store *db.Store , game_id string ) ( steps []HistoryStep , err error ) {
	steps = []HistoryStep{}
	err = store.ScanPrefix( db.BucketGameHistory , historyPrefix( game_id ) , nil , false ,
		func() any { return &GameVersion{} } ,
		func( key []byte , item any ) bool {
			found := item.( *GameVersion )
			steps = append( steps , HistoryStep{ Version: found.Version , At: found.At , Log: found.Log } )
			return true
		} )
	return
}

// GameSnapshot is a game's whole state as it was at version, its log rebuilt
// from the versions up to it.
func GameSnapshot( store *db.Store , game_id string , version int ) ( state *engine.State , err error ) {
	var found *GameVersion
	log := []engine.LogEntry{}
	err = store.ScanPrefix( db.BucketGameHistory , historyPrefix( game_id ) , nil , false ,
		func() any { return &GameVersion{} } ,
		func( key []byte , item any ) bool {
			record := item.( *GameVersion )
			if record.Version > version { return false }
			log = append( log , record.Log... )
			if record.Version == version { found = record }
			return true
		} )
	if err != nil { return }
	if found == nil {
		err = ErrNoSuchVersion
		return
	}
	if state , err = unpackState( found.State ); err != nil { return }
	if len( log ) > engine.LogKeep { log = log[ len( log ) - engine.LogKeep: ] }
	state.Log = append( []engine.LogEntry{} , log... )
	return
}

// RollbackGame makes the state at version the game's current state, as one
// more version, so the rewind is itself in the history and can be undone.
func RollbackGame( store *db.Store , game_id string , version int , by string ) ( game *Game , err error ) {
	target , err := GameSnapshot( store , game_id , version )
	if err != nil { return }
	game , err = UpdateGame( store , game_id , func( found *Game ) error {
		if restore_err := found.restore( target , version , by , "rollback" ); restore_err != nil { return restore_err }
		return found.restartOfferClock()
	} )
	return
}

// restore puts target, the state at version, in place of game's current
// state, as one more version whose log entry of kind names who did it.
func ( game *Game ) restore( target *engine.State , version int , by string , kind string ) ( err error ) {
	current , err := game.Engine()
	if err != nil { return }
	restored := engine.Restore( current , target , version , by , kind )
	// Who plays a seat is not part of a move: a seat handed to a bot, given
	// back, or put on or off autoplay since that version stays so.
	now := map[ uint64 ]bool{}
	for _ , player := range current.Players { now[ player.UserID ] = player.Auto }
	for index , seat := range game.Seats {
		if index >= len( restored.Players ) { break }
		restored.Players[ index ].UserID , restored.Players[ index ].Bot = seat.UserID , seat.Bot
		restored.Players[ index ].Auto = now[ seat.UserID ]
	}
	if game.State , err = json.Marshal( restored ); err != nil { return }
	game.Status = GamePlaying
	if restored.Phase == engine.PhaseFinished { game.Status = GameFinished }
	return
}

func deleteHistory( store *db.Store , game_id string ) ( err error ) {
	_ , err = store.DeletePrefix( db.BucketGameHistory , historyPrefix( game_id ) , nil )
	return
}
