package models

import (
	bytes "bytes"
	json "encoding/json"
	testing "testing"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

func importedPart( report ImportReport , name string ) ( part ImportedPart ) {
	for _ , each := range report.Parts {
		if each.Name == name { part = each }
	}
	return
}

func exportBundleOf( t *testing.T , store *db.Store , user_id uint64 ) ( bundle []byte ) {
	t.Helper()
	var written bytes.Buffer
	if err := ExportUserData( store , user_id , 0 , &written , func( manifest *TransferManifest ) {} ); err != nil { t.Fatal( err ) }
	bundle = written.Bytes()
	return
}

func TestTransferCarriesAvatarAndTableLayoutAndTheMovedDeleteRemovesThem( t *testing.T ) {
	source , target := testStore( t ) , testStore( t )
	alice , _ := CreateUser( source , "Alice" , RoleUser )
	layout := json.RawMessage( `{"zones":{"left":["chat"]}}` )
	if _ , err := SetAvatarImage( source , alice.ID , picture( t , "png" , 64 , 64 ) ); err != nil { t.Fatal( err ) }
	if err := SetGameLayout( source , alice.ID , layout ); err != nil { t.Fatal( err ) }
	shared , err := SaveSharedLayout( source , alice.ID , "Mine" , layout )
	if err != nil { t.Fatal( err ) }
	original , _ := GetAvatarImage( source , alice.ID )
	bundle := exportBundleOf( t , source , alice.ID )

	// Not transferred: games, chat and shared layouts stay behind.
	other , _ := CreateUser( target , "Alice" , RoleUser )
	report , err := ImportUserData( target , other.ID , 0 , bytes.NewReader( bundle ) , TransferImportOptions{ DryRun: true , MaxBytes: 1 << 30 , Room: -1 } )
	if err != nil || importedPart( report , "avatar" ).Imported != 1 || importedPart( report , "table_layout" ).Imported != 1 { t.Fatalf( "%v %+v" , err , report.Parts ) }
	if unchanged , _ := GetUser( target , other.ID ); unchanged.Avatar != nil || len( unchanged.GameLayout ) > 0 { t.Fatal( "a dry run wrote" ) }
	behind := map[ string ]bool{}
	for _ , part := range report.NotTransferred { behind[ part.Name ] = true }
	for _ , name := range []string{ "games" , "chat" , "shared_layouts" } {
		if behind[ name ] == false { t.Fatalf( "%s is not listed as not transferred: %+v" , name , report.NotTransferred ) }
	}

	report , err = ImportUserData( target , other.ID , 0 , bytes.NewReader( bundle ) , TransferImportOptions{ MaxBytes: 1 << 30 , Room: -1 } )
	if err != nil || importedPart( report , "avatar" ).Imported != 1 || importedPart( report , "table_layout" ).Imported != 1 { t.Fatalf( "%v %+v" , err , report.Parts ) }
	arrived , _ := GetUser( target , other.ID )
	if arrived.Avatar == nil || arrived.Avatar.Kind != AvatarImage || string( arrived.GameLayout ) != string( layout ) { t.Fatalf( "%+v %s" , arrived.Avatar , arrived.GameLayout ) }
	picture_there , err := GetAvatarImage( target , other.ID )
	if err != nil || len( picture_there ) == 0 { t.Fatalf( "the picture did not arrive: %v" , err ) }
	if bytes.Equal( picture_there , original ) == false { t.Fatal( "the picture changed on the way" ) }

	// An account with its own avatar and layout keeps them, as a copy does.
	own , _ := CreateUser( target , "Own" , RoleUser )
	SetAvatar( target , own.ID , Avatar{ Kind: AvatarEmoji , Emoji: "🐑" , Color: 1 } )
	SetGameLayout( target , own.ID , json.RawMessage( `{"zones":{}}` ) )
	report , err = ImportUserData( target , own.ID , 0 , bytes.NewReader( bundle ) , TransferImportOptions{ MaxBytes: 1 << 30 , Room: -1 } )
	if err != nil || importedPart( report , "avatar" ).Skipped != 1 || importedPart( report , "table_layout" ).Skipped != 1 { t.Fatalf( "%v %+v" , err , report.Parts ) }
	kept , _ := GetUser( target , own.ID )
	if kept.Avatar.Emoji != "🐑" || string( kept.GameLayout ) != `{"zones":{}}` { t.Fatalf( "an import replaced the account's own: %+v %s" , kept.Avatar , kept.GameLayout ) }

	// The move deletes the source: the picture goes with the account, and
	// the shared layout stays for the people holding its link.
	if _ , err := DeleteMovedUser( source , alice.ID , 0 ); err != nil { t.Fatal( err ) }
	if _ , err := GetUser( source , alice.ID ); err == nil { t.Fatal( "the account is still at the source" ) }
	var left avatarPicture
	if err := source.Get( db.BucketAvatars , encryption.Uint64ToBytes( alice.ID ) , &left ); err == nil { t.Fatal( "the avatar picture is still at the source" ) }
	if _ , err := GetSharedLayout( source , shared.ID ); err != nil { t.Fatalf( "the shared layout went: %v" , err ) }
}

func TestMoveCreatesTheAccountWithItsAvatarAndLayout( t *testing.T ) {
	source , target := testStore( t ) , testStore( t )
	alice , _ := CreateUser( source , "Alice" , RoleUser )
	if _ , err := SetAvatar( source , alice.ID , Avatar{ Kind: AvatarIcon , Icon: "star-fill" , Color: 3 } ); err != nil { t.Fatal( err ) }
	layout := json.RawMessage( `{"zones":{"right":["log"]}}` )
	if err := SetGameLayout( source , alice.ID , layout ); err != nil { t.Fatal( err ) }
	if err := CheckMove( source , alice.ID , target , MoveOptions{ Room: -1 } ); err != nil { t.Fatal( err ) }
	report , err := MoveUserData( source , alice.ID , target , MoveOptions{ Room: -1 } )
	if err != nil || report.Created == false { t.Fatalf( "%v %+v" , err , report ) }
	moved , _ := GetUser( target , report.UserID )
	if moved.Avatar == nil || moved.Avatar.Icon != "star-fill" || moved.Avatar.Color != 3 || string( moved.GameLayout ) != string( layout ) { t.Fatalf( "%+v %s" , moved.Avatar , moved.GameLayout ) }
	if _ , err := DeleteMovedUser( source , alice.ID , 0 ); err != nil { t.Fatal( err ) }
}
