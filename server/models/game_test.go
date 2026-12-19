package models

import (
	json "encoding/json"
	errors "errors"
	reflect "reflect"
	testing "testing"
	time "time"

	db "settlers/server/db"
	engine "settlers/server/engine"
)

// startedGame is a two player game, host Alice (1) and Bob (2), already
// started.
func startedGame( t *testing.T , store *db.Store ) ( game *Game ) {
	t.Helper()
	game , err := CreateGame( store , "Table" , 4 , engine.Options{} , 1 , "Alice" )
	if err != nil { t.Fatal( err ) }
	if _ , err = JoinGame( store , game.ID , 2 , "Bob" ); err != nil { t.Fatal( err ) }
	if game , err = StartGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	return
}

func TestCreateGameStoresNormalizedOptions( t *testing.T ) {
	store := testStore( t )
	game , err := CreateGame( store , "Table" , 3 , engine.Options{} , 1 , "Alice" )
	if err != nil { t.Fatal( err ) }
	want := engine.DefaultOptions( 3 )
	if !reflect.DeepEqual( game.Options , want ) { t.Errorf( "options %+v want %+v" , game.Options , want ) }
	big , _ := CreateGame( store , "Big" , 6 , engine.Options{} , 1 , "Alice" )
	if big.Options.Board != engine.BoardLarge { t.Errorf( "6 seats board %q" , big.Options.Board ) }
	odd , _ := CreateGame( store , "Odd" , 4 , engine.Options{ Board: engine.BoardHuge , WinPoints: 99 , DiscardLimit: 1 , FriendlyRobber: true } , 1 , "Alice" )
	if odd.Options.Board != engine.BoardHuge || odd.Options.WinPoints != engine.WinMax || odd.Options.DiscardLimit != engine.HandLimit || !odd.Options.FriendlyRobber {
		t.Errorf( "clamped options %+v" , odd.Options )
	}
	stored , _ := GetGame( store , odd.ID )
	if !reflect.DeepEqual( stored.Options , odd.Options ) || !reflect.DeepEqual( stored.Rules() , odd.Options ) { t.Errorf( "stored %+v" , stored.Options ) }
	if _ , err = StartGame( store , startedGame( t , store ).ID , 1 ); !errors.Is( err , ErrGameStarted ) { t.Errorf( "starting twice: %v" , err ) }
}

func TestStartedGameUsesOptions( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 3 , engine.Options{ Board: engine.BoardHuge , WinPoints: 12 } , 1 , "Alice" )
	JoinGame( store , game.ID , 2 , "Bob" )
	game , err := StartGame( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	state , err := game.Engine()
	if err != nil { t.Fatal( err ) }
	if len( state.Board.Hexes ) != 37 || state.Rules().WinPoints != 12 { t.Errorf( "hexes %d rules %+v" , len( state.Board.Hexes ) , state.Rules() ) }
}

func TestEndGame( t *testing.T ) {
	store := testStore( t )
	lobby , _ := CreateGame( store , "Lobby" , 4 , engine.Options{} , 1 , "Alice" )
	if _ , err := EndGame( store , lobby.ID , 1 ); !errors.Is( err , ErrNotPlaying ) { t.Errorf( "lobby game: %v" , err ) }

	game := startedGame( t , store )
	if _ , err := EndGame( store , game.ID , 2 ); !errors.Is( err , ErrNotHostEnd ) { t.Errorf( "non host: %v" , err ) }
	if after , _ := GetGame( store , game.ID ); after.Status != GamePlaying { t.Errorf( "refused end changed status to %s" , after.Status ) }

	ended , err := EndGame( store , game.ID , 1 )
	if err != nil { t.Fatal( err ) }
	if ended.Status != GameFinished { t.Errorf( "status %s" , ended.Status ) }
	state := &engine.State{}
	if err = json.Unmarshal( ended.State , state ); err != nil { t.Fatal( err ) }
	if state.Phase != engine.PhaseFinished || state.Winner != -1 { t.Errorf( "phase %s winner %d" , state.Phase , state.Winner ) }
	if _ , err = EndGame( store , game.ID , 1 ); !errors.Is( err , ErrNotPlaying ) { t.Errorf( "ending twice: %v" , err ) }
}

func TestDeleteGame( t *testing.T ) {
	store := testStore( t )
	game := startedGame( t , store )
	if err := DeleteGame( store , game.ID , 2 , false ); !errors.Is( err , ErrNotHostEnd ) { t.Errorf( "non host, playing: %v" , err ) }
	if _ , err := EndGame( store , game.ID , 1 ); err != nil { t.Fatal( err ) }
	if err := DeleteGame( store , game.ID , 2 , false ); !errors.Is( err , ErrNotHostEnd ) { t.Errorf( "non host, finished: %v" , err ) }
	if _ , err := GetGame( store , game.ID ); err != nil { t.Fatalf( "refused delete removed the game: %v" , err ) }
	PostMessage( store , mustChannel( t , GameChannel( game.ID ) ) , 1 , "Alice" , "gg" )
	if err := DeleteGame( store , game.ID , 1 , false ); err != nil { t.Fatal( err ) }
	if _ , err := GetGame( store , game.ID ); !errors.Is( err , db.ErrNotFound ) { t.Errorf( "after delete: %v" , err ) }
	if err := DeleteGame( store , game.ID , 1 , false ); !errors.Is( err , db.ErrNotFound ) { t.Errorf( "deleting a missing game: %v" , err ) }

	// Within the window it comes back as it was, chat and all; only whoever
	// deleted it, or an admin, may restore it.
	if _ , err := RestoreGame( store , game.ID , 2 , false ); !errors.Is( err , ErrRestoreForbidden ) { t.Errorf( "someone else restoring: %v" , err ) }
	restored , err := RestoreGame( store , game.ID , 1 , false )
	if err != nil { t.Fatal( err ) }
	if restored.Status != GameFinished || restored.Name != game.Name { t.Errorf( "restored %+v" , restored ) }
	if _ , err := GetGame( store , game.ID ); err != nil { t.Errorf( "after restore: %v" , err ) }
	if left , _ , _ := ListMessages( store , GameChannel( game.ID ) , 0 , 0 , 10 ); len( left ) != 1 { t.Error( "restore lost the chat" ) }
	if _ , err := RestoreGame( store , game.ID , 1 , false ); !errors.Is( err , ErrRestoreGone ) { t.Errorf( "restoring twice: %v" , err ) }

	// Past the window it cannot come back, and the purge takes the chat.
	if err := DeleteGame( store , game.ID , 1 , false ); err != nil { t.Fatal( err ) }
	if removed , err := PurgeDeletedGames( store ); err != nil || removed != 0 { t.Errorf( "purge inside the window: %d %v" , removed , err ) }
	ageDeletedGame( t , store , game.ID )
	if _ , err := RestoreGame( store , game.ID , 1 , false ); !errors.Is( err , ErrRestoreExpired ) { t.Errorf( "restoring too late: %v" , err ) }
	if removed , err := PurgeDeletedGames( store ); err != nil || removed != 1 { t.Errorf( "purge: %d %v" , removed , err ) }
	if left , _ , _ := ListMessages( store , GameChannel( game.ID ) , 0 , 0 , 10 ); len( left ) != 0 { t.Error( "chat outlived the purge" ) }
	if _ , err := RestoreGame( store , game.ID , 1 , false ); !errors.Is( err , ErrRestoreGone ) { t.Errorf( "restoring a purged game: %v" , err ) }
}

// ageDeletedGame moves a deleted game's mark back past RestoreWindow.
func ageDeletedGame( t *testing.T , store *db.Store , game_id string ) {
	t.Helper()
	err := store.UpdateValue( db.BucketDeletedGames , []byte( game_id ) , func() any { return &DeletedGame{} } , func( item any ) error {
		long_ago := time.Now().UTC().Add( -RestoreWindow - time.Minute )
		item.( *DeletedGame ).DeletedAt = &long_ago
		return nil
	} )
	if err != nil { t.Fatal( err ) }
}

func TestDeleteAndRenameAnyStatus( t *testing.T ) {
	store := testStore( t )
	game := startedGame( t , store )
	if _ , err := RenameGame( store , game.ID , 2 , false , "Mine" ); !errors.Is( err , ErrNotHostEnd ) { t.Errorf( "non host rename: %v" , err ) }
	if _ , err := RenameGame( store , game.ID , 1 , false , " " ); !errors.Is( err , ErrBadGameName ) { t.Errorf( "blank rename: %v" , err ) }
	renamed , err := RenameGame( store , game.ID , 2 , true , " Later " )
	if err != nil || renamed.Name != "Later" { t.Fatalf( "admin rename: %v %v" , renamed , err ) }
	if err := DeleteGame( store , game.ID , 2 , true ); err != nil { t.Errorf( "admin delete while playing: %v" , err ) }
	if _ , err := GetGame( store , game.ID ); !errors.Is( err , db.ErrNotFound ) { t.Errorf( "after delete: %v" , err ) }
}
