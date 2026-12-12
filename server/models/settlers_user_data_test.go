package models

import (
	bytes "bytes"
	json "encoding/json"
	testing "testing"
)

func partOf( report CopyReport , name string ) ( part PartReport ) {
	for _ , each := range report.Parts {
		if each.Name == name { part = each }
	}
	return
}

func TestCopyingAvatarAndTableLayout( t *testing.T ) {
	store := testStore( t )
	alice , _ := CreateUser( store , "Alice" , RoleUser )
	bob , _ := CreateUser( store , "Bob" , RoleUser )
	carol , _ := CreateUser( store , "Carol" , RoleUser )
	if _ , err := SetAvatarImage( store , alice.ID , picture( t , "png" , 64 , 64 ) ); err != nil { t.Fatal( err ) }
	layout := json.RawMessage( `{"zones":{"left":["chat"]}}` )
	if err := SetGameLayout( store , alice.ID , layout ); err != nil { t.Fatal( err ) }
	if _ , err := SetAvatar( store , carol.ID , Avatar{ Kind: AvatarEmoji , Emoji: "🐑" , Color: 1 } ); err != nil { t.Fatal( err ) }

	dry , err := CopyUserData( store , bob.ID , alice.ID , alice.ID , CopyOptions{ OnNameClash: ClashSuffix , DryRun: true } )
	if err != nil || partOf( dry , "avatar" ).Copied != 1 || partOf( dry , "table_layout" ).Copied != 1 { t.Fatalf( "%v %+v" , err , dry.Parts ) }
	if unchanged , _ := GetUser( store , bob.ID ); unchanged.Avatar != nil || len( unchanged.GameLayout ) > 0 { t.Fatal( "a dry run wrote" ) }

	report , err := CopyUserData( store , bob.ID , alice.ID , alice.ID , CopyOptions{ OnNameClash: ClashSuffix } )
	if err != nil || partOf( report , "avatar" ).Copied != 1 || partOf( report , "table_layout" ).Copied != 1 { t.Fatalf( "%v %+v" , err , report.Parts ) }
	copied , _ := GetUser( store , bob.ID )
	if copied.Avatar == nil || copied.Avatar.Kind != AvatarImage || string( copied.GameLayout ) != string( layout ) { t.Fatalf( "%+v %s" , copied.Avatar , copied.GameLayout ) }
	theirs , _ := GetAvatarImage( store , alice.ID )
	mine , err := GetAvatarImage( store , bob.ID )
	if err != nil || bytes.Equal( theirs , mine ) == false { t.Fatal( "the picture was not copied" ) }

	// Carol has an avatar of her own: it stays.
	report , err = CopyUserData( store , carol.ID , alice.ID , alice.ID , CopyOptions{ OnNameClash: ClashSuffix } )
	if err != nil || partOf( report , "avatar" ).Skipped != 1 { t.Fatalf( "%v %+v" , err , report.Parts ) }
	kept , _ := GetUser( store , carol.ID )
	if kept.Avatar.Emoji != "🐑" { t.Fatal( "a copy replaced the target's own avatar" ) }

	listed := map[ string ]bool{}
	for _ , part := range report.NotCopied { listed[ part.Name ] = true }
	for _ , name := range []string{ "games" , "chat" , "shared_layouts" } {
		if listed[ name ] == false { t.Fatalf( "%s is not listed as not copied: %+v" , name , report.NotCopied ) }
	}
}
