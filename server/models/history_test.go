package models

import (
	json "encoding/json"
	errors "errors"
	testing "testing"

	engine "settlers/server/engine"
)

func TestHistoryRecordsEveryVersion( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 4 , engine.Options{} , 1 , "Alice" )
	AddBot( store , game.ID , 1 )
	AddBot( store , game.ID , 1 )
	if _ , err := StartGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	// Bots move for themselves; Alice plays what a bot would, for 30 moves.
	for moves := 0; moves < 30; moves++ {
		_ , moved , err := BotStep( store , game.ID )
		if err != nil { t.Fatal( err ) }
		if moved { continue }
		game , _ = GetGame( store , game.ID )
		state , _ := game.Engine()
		seat , action , ok := engine.BotNext( state , []bool{ true , true , true } )
		if !ok || seat != 0 { t.Fatalf( "no move for Alice (seat %d)" , seat ) }
		if _ , _ , err = PlayGame( store , game.ID , 1 , action ); err != nil {
			if _ , _ , err = PlayGame( store , game.ID , 1 , engine.BotFallback( state , 0 ) ); err != nil { t.Fatal( err ) }
		}
	}
	game , _ = GetGame( store , game.ID )
	live , _ := game.Engine()
	steps , err := GameHistory( store , game.ID )
	if err != nil { t.Fatal( err ) }
	if len( steps ) != live.Version + 1 { t.Fatalf( "%d versions recorded for version %d" , len( steps ) , live.Version ) }
	for i , step := range steps {
		if step.Version != i { t.Fatalf( "step %d is version %d" , i , step.Version ) }
		for _ , entry := range step.Log {
			if entry.V != step.Version { t.Errorf( "entry %d (%s) stamped %d in version %d" , entry.N , entry.Kind , entry.V , step.Version ) }
		}
	}
	// The newest snapshot is the live state, log included.
	latest , err := GameSnapshot( store , game.ID , live.Version )
	if err != nil { t.Fatal( err ) }
	want , _ := json.Marshal( live )
	got , _ := json.Marshal( latest )
	if string( want ) != string( got ) { t.Errorf( "snapshot differs from live state\nwant %s\ngot  %s" , want , got ) }
	if _ , err = GameSnapshot( store , game.ID , live.Version + 5 ); !errors.Is( err , ErrNoSuchVersion ) { t.Errorf( "missing version: %v" , err ) }

	// Rolling back to version 1 is one more version, with version 1's board.
	early , err := GameSnapshot( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	game , err = RollbackGame( store , game.ID , 1 , "admin" )
	if err != nil { t.Fatal( err ) }
	rolled , _ := game.Engine()
	if rolled.Version != live.Version + 1 { t.Errorf( "version after rollback %d, want %d" , rolled.Version , live.Version + 1 ) }
	if rolled.LogSeq != live.LogSeq + 1 { t.Errorf( "log seq after rollback %d, want %d" , rolled.LogSeq , live.LogSeq + 1 ) }
	last := rolled.Log[ len( rolled.Log ) - 1 ]
	if last.Kind != "rollback" || last.V != rolled.Version { t.Errorf( "last entry %+v" , last ) }
	if rolled.Actor != early.Actor || rolled.Phase != early.Phase || rolled.Players[ 1 ].Settlements != early.Players[ 1 ].Settlements {
		t.Errorf( "rollback did not restore version 1" )
	}
	if steps , _ = GameHistory( store , game.ID ); len( steps ) != rolled.Version + 1 { t.Errorf( "history after rollback %d" , len( steps ) ) }

	// Deleting the game keeps its history for undo; the purge removes it.
	EndGame( store , game.ID , 1 )
	if err = DeleteGame( store , game.ID , 1 , false ); err != nil { t.Fatal( err ) }
	if steps , _ = GameHistory( store , game.ID ); len( steps ) == 0 { t.Error( "delete dropped the history before the undo window ended" ) }
	ageDeletedGame( t , store , game.ID )
	if _ , err = PurgeDeletedGames( store ); err != nil { t.Fatal( err ) }
	if steps , _ = GameHistory( store , game.ID ); len( steps ) != 0 { t.Errorf( "%d versions left after delete" , len( steps ) ) }
}
