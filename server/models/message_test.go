package models

import (
	engine "settlers/server/engine"
	errors "errors"
	fmt "fmt"
	strings "strings"
	testing "testing"
)

func mustChannel( t *testing.T , name string ) ( channel Channel ) {
	t.Helper()
	channel , err := ParseChannel( name )
	if err != nil { t.Fatalf( "%q: %v" , name , err ) }
	return
}

func TestParseChannelTakesOnlyTheThreeShapes( t *testing.T ) {
	for _ , good := range []string{ "global" , "game:abc_DEF-123" , "dm:1-2" , "dm:7-30" } {
		if _ , err := ParseChannel( good ); err != nil { t.Errorf( "%q refused: %v" , good , err ) }
	}
	for _ , bad := range []string{ "" , "Global" , "game:" , "game:a/b" , "game:a\x00b" , "dm:2-1" , "dm:1-1" , "dm:0-3" , "dm:01-2" , "dm:1-2-3" , "dm:a-b" , "lobby" } {
		if _ , err := ParseChannel( bad ); err == nil { t.Errorf( "%q accepted" , bad ) }
	}
	if DMChannel( 9 , 4 ) != "dm:4-9" { t.Fatal( DMChannel( 9 , 4 ) ) }
}

func TestMessagesPageBackwardsAndCatchUp( t *testing.T ) {
	store := testStore( t )
	global := mustChannel( t , ChannelGlobal )
	other := mustChannel( t , "game:abc" )
	seqs := []uint64{}
	for index := 0; index < 7; index++ {
		message , err := PostMessage( store , global , 1 , "Alice" , fmt.Sprintf( "hello %d" , index ) )
		if err != nil { t.Fatal( err ) }
		seqs = append( seqs , message.Seq )
		// Another channel's messages interleave and must never show up.
		if _ , err = PostMessage( store , other , 2 , "Bob" , "elsewhere" ); err != nil { t.Fatal( err ) }
	}
	newest , more , err := ListMessages( store , ChannelGlobal , 0 , 0 , 3 )
	if err != nil || more == false || len( newest ) != 3 { t.Fatalf( "%v %v %d" , err , more , len( newest ) ) }
	if newest[ 0 ].Body != "hello 4" || newest[ 2 ].Body != "hello 6" { t.Fatalf( "newest: %q .. %q" , newest[ 0 ].Body , newest[ 2 ].Body ) }
	older , more , _ := ListMessages( store , ChannelGlobal , newest[ 0 ].Seq , 0 , 10 )
	if more || len( older ) != 4 || older[ 0 ].Body != "hello 0" || older[ 3 ].Body != "hello 3" { t.Fatalf( "older: %v %d" , more , len( older ) ) }
	after , _ , _ := ListMessages( store , ChannelGlobal , 0 , seqs[ 4 ] , 10 )
	if len( after ) != 2 || after[ 0 ].Body != "hello 5" { t.Fatalf( "after: %d" , len( after ) ) }
	for _ , message := range append( newest , older... ) {
		if message.Channel != ChannelGlobal { t.Fatalf( "leaked %q" , message.Channel ) }
	}
	last , _ := LastMessage( store , ChannelGlobal )
	if last == nil || last.Seq != seqs[ 6 ] { t.Fatalf( "last: %v" , last ) }
	empty , more , _ := ListMessages( store , "game:none" , 0 , 0 , 10 )
	if len( empty ) != 0 || more { t.Fatal( "an empty channel had messages" ) }
}

func TestMessageBodyIsCleaned( t *testing.T ) {
	store := testStore( t )
	global := mustChannel( t , ChannelGlobal )
	message , err := PostMessage( store , global , 1 , "A" , "  hi\x07 there\r\nline two  " )
	if err != nil || message.Body != "hi there\nline two" { t.Fatalf( "%v %q" , err , message.Body ) }
	for _ , bad := range []string{ "" , "   \n " , strings.Repeat( "x" , MessageBodyMax + 1 ) } {
		if _ , err = PostMessage( store , global , 1 , "A" , bad ); errors.Is( err , ErrBadMessage ) == false { t.Errorf( "%d chars: %v" , len( bad ) , err ) }
	}
}

func TestEditAndDeleteRules( t *testing.T ) {
	store := testStore( t )
	global := mustChannel( t , ChannelGlobal )
	dm := mustChannel( t , DMChannel( 1 , 2 ) )
	message , _ := PostMessage( store , global , 1 , "Alice" , "first" )

	if _ , err := EditMessage( store , ChannelGlobal , message.Seq , 2 , "not mine" ); errors.Is( err , ErrNotAuthor ) == false { t.Fatalf( "someone else edited: %v" , err ) }
	edited , err := EditMessage( store , ChannelGlobal , message.Seq , 1 , "second" )
	if err != nil || edited.Body != "second" || edited.EditedAt == nil { t.Fatalf( "%v %+v" , err , edited ) }
	if _ , err = DeleteMessage( store , global , message.Seq , 2 , false ); errors.Is( err , ErrNotAuthor ) == false { t.Fatalf( "a stranger deleted: %v" , err ) }
	deleted , err := DeleteMessage( store , global , message.Seq , 3 , true )
	if err != nil || deleted.Body != "" || deleted.DeletedAt == nil || deleted.DeletedBy != 3 { t.Fatalf( "admin delete: %v %+v" , err , deleted ) }
	if _ , err = EditMessage( store , ChannelGlobal , message.Seq , 1 , "back" ); errors.Is( err , ErrMessageDeleted ) == false { t.Fatalf( "edited a tombstone: %v" , err ) }
	// The tombstone stays in the history.
	listed , _ , _ := ListMessages( store , ChannelGlobal , 0 , 0 , 10 )
	if len( listed ) != 1 || listed[ 0 ].DeletedAt == nil { t.Fatal( "the tombstone went" ) }

	private , _ := PostMessage( store , dm , 1 , "Alice" , "psst" )
	if _ , err = DeleteMessage( store , dm , private.Seq , 3 , true ); errors.Is( err , ErrNotAuthor ) == false { t.Fatalf( "an admin deleted a dm: %v" , err ) }
	if _ , err = DeleteMessage( store , dm , private.Seq , 1 , false ); err != nil { t.Fatal( err ) }
}

func TestReadMarkersAndUnread( t *testing.T ) {
	store := testStore( t )
	dm := mustChannel( t , DMChannel( 1 , 2 ) )
	if err := MarkRead( store , 1 , dm.Name , 5 ); err != nil { t.Fatal( err ) }
	if reads , _ := ListChatReads( store , 1 ); len( reads ) != 0 { t.Fatal( "reading started a dm" ) }

	first , _ := PostMessage( store , dm , 1 , "Alice" , "one" )
	PostMessage( store , dm , 1 , "Alice" , "two" )
	for _ , user_id := range []uint64{ 1 , 2 } {
		reads , _ := ListChatReads( store , user_id )
		if len( reads ) != 1 || reads[ 0 ].Channel != dm.Name { t.Fatalf( "user %d: %+v" , user_id , reads ) }
	}
	read , _ := GetChatRead( store , 2 , dm.Name )
	if count , _ := CountUnread( store , dm.Name , 2 , read.LastSeq , 99 ); count != 2 { t.Fatalf( "bob unread %d" , count ) }
	read , _ = GetChatRead( store , 1 , dm.Name )
	if count , _ := CountUnread( store , dm.Name , 1 , read.LastSeq , 99 ); count != 0 { t.Fatalf( "alice unread %d" , count ) }
	MarkRead( store , 2 , dm.Name , first.Seq )
	read , _ = GetChatRead( store , 2 , dm.Name )
	if count , _ := CountUnread( store , dm.Name , 2 , read.LastSeq , 99 ); count != 1 { t.Fatalf( "after reading one: %d" , count ) }
	// Never backwards.
	MarkRead( store , 2 , dm.Name , 0 )
	if again , _ := GetChatRead( store , 2 , dm.Name ); again.LastSeq != first.Seq { t.Fatal( "the marker went back" ) }
	// Someone else's markers are their own.
	if reads , _ := ListChatReads( store , 12 ); len( reads ) != 0 { t.Fatal( "user 12 sees user 1's or 2's" ) }
}

func TestTrimAndDeleteChannel( t *testing.T ) {
	store := testStore( t )
	global := mustChannel( t , ChannelGlobal )
	game := mustChannel( t , "game:t1" )
	for index := 0; index < 10; index++ {
		PostMessage( store , global , 1 , "A" , fmt.Sprintf( "m%d" , index ) )
		PostMessage( store , game , 1 , "A" , "g" )
	}
	removed , err := TrimChannel( store , ChannelGlobal , 4 )
	if err != nil || removed != 6 { t.Fatalf( "%v %d" , err , removed ) }
	kept , _ , _ := ListMessages( store , ChannelGlobal , 0 , 0 , 100 )
	if len( kept ) != 4 || kept[ 0 ].Body != "m6" { t.Fatalf( "kept %d" , len( kept ) ) }

	MarkRead( store , 1 , game.Name , 3 )
	if err = DeleteChannel( store , game.Name ); err != nil { t.Fatal( err ) }
	gone , _ , _ := ListMessages( store , game.Name , 0 , 0 , 100 )
	if len( gone ) != 0 { t.Fatal( "the table's chat outlived it" ) }
	if reads , _ := ListChatReads( store , 1 ); len( reads ) != 1 || reads[ 0 ].Channel != ChannelGlobal { t.Fatalf( "%+v" , reads ) }
	if still , _ , _ := ListMessages( store , ChannelGlobal , 0 , 0 , 100 ); len( still ) != 4 { t.Fatal( "deleting a table touched global" ) }
}

func TestLastPlayerLeavingDeletesTheTableChat( t *testing.T ) {
	store := testStore( t )
	game , _ := CreateGame( store , "Table" , 4 , engine.Options{} , 1 , "Alice" )
	PostMessage( store , mustChannel( t , GameChannel( game.ID ) ) , 1 , "Alice" , "gg" )
	if _ , deleted , err := LeaveGame( store , game.ID , 1 ); err != nil || deleted == false { t.Fatal( err ) }
	if left , _ , _ := ListMessages( store , GameChannel( game.ID ) , 0 , 0 , 10 ); len( left ) != 0 { t.Fatal( "chat outlived the game" ) }
}
