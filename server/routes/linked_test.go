package routes

import (
	fmt "fmt"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "settlers/server/db"
	instances "settlers/server/instances"
	models "settlers/server/models"
	stream "settlers/server/stream"
)

// linkedFixture is two instances: the fixture's own, with Alice and an admin,
// Ada, and another with Zoe. Zoe has the id Alice has.
type linkedFixture struct {
	*authFixture
	other       instances.Instance
	other_store *db.Store
	zoe_user    *models.User
	alice , ada , seat , zoe , claire *browser
}

func newLinkedFixture( t *testing.T ) ( linked *linkedFixture ) {
	t.Helper()
	fixture := newAuthFixture( t )
	fixture.handlers.GameStreams , fixture.handlers.ChatStreams = stream.NewHubs( 10 ) , stream.NewHubs( 10 )
	linked = &linkedFixture{ authFixture: fixture }
	var err error
	if linked.other , err = fixture.handlers.Instances.Create( "Other" ); err != nil { t.Fatal( err ) }
	store , release , err := fixture.handlers.Instances.Acquire( linked.other.IID )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( release )
	linked.other_store = store
	if linked.zoe_user , err = models.CreateUser( store , "Zoe" , models.RoleUser ); err != nil { t.Fatal( err ) }
	if linked.zoe_user.ID != fixture.alice.ID { t.Fatalf( "Zoe is %d, Alice %d" , linked.zoe_user.ID , fixture.alice.ID ) }
	ada , err := models.CreateUser( fixture.store , "Ada" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	control := fixture.handlers.Instances.Control()
	owner , err := models.CreateUser( control , "Claire" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	linked.alice , linked.ada , linked.seat = fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , ada.ID ) , fixture.signIn( t , fixture.owner.ID )
	linked.zoe , linked.claire = linked.enter( t , store , linked.zoe_user.ID ) , linked.enter( t , control , owner.ID )
	return
}

func ( linked *linkedFixture ) enter( t *testing.T , store *db.Store , user_id uint64 ) ( client *browser ) {
	t.Helper()
	credential , err := models.IssueLoginToken( store , user_id , time.Hour )
	if err != nil { t.Fatal( err ) }
	client = linked.browser()
	if status , reply := client.post( t , "/api/login" , fiber.Map{ "credential": credential } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	return
}

func ( linked *linkedFixture ) playsWith( t *testing.T , iids ...string ) {
	t.Helper()
	if iids == nil { iids = []string{} }
	status , reply := send( t , linked.claire , "/api/owner/instances/" + linked.store.Scope() + "/plays-with" , fiber.Map{ "iids": iids } )
	if status != 200 || len( reply[ "plays_with" ].( []any ) ) != len( iids ) { t.Fatalf( "%d %v" , status , reply ) }
}

func want( t *testing.T , what string , expected int , status int , reply map[ string ]any ) {
	t.Helper()
	if status != expected { t.Fatalf( "%s: %d, want %d: %v" , what , status , expected , reply ) }
}

func gameOf( reply map[ string ]any ) ( game map[ string ]any ) { game , _ = reply[ "game" ].( map[ string ]any ); return }

func seatOf( game map[ string ]any , index int ) ( seat map[ string ]any ) {
	return game[ "seats" ].( []any )[ index ].( map[ string ]any )
}

func post( t *testing.T , client *browser , expected int , path string , body fiber.Map ) ( reply map[ string ]any ) {
	t.Helper()
	status , reply := send( t , client , path , body )
	want( t , path , expected , status , reply )
	return
}

func read( t *testing.T , client *browser , expected int , path string ) ( reply map[ string ]any ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , path , nil )
	want( t , path , expected , status , reply )
	return
}

func TestUnlinkedInstancesShareNothing( t *testing.T ) {
	linked := newLinkedFixture( t )
	id := gameOf( post( t , linked.zoe , 201 , "/api/games" , fiber.Map{ "name": "Theirs" } ) )[ "id" ].( string )
	post( t , linked.zoe , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "secret" } )
	if games := read( t , linked.alice , 200 , "/api/games" )[ "games" ].( []any ); len( games ) != 0 { t.Fatalf( "%v" , games ) }
	read( t , linked.alice , 404 , "/api/games/" + id )
	post( t , linked.alice , 404 , "/api/games/" + id + "/join" , fiber.Map{} )
	read( t , linked.alice , 404 , "/api/chat/game:" + id + "/messages" )
	post( t , linked.seat , 404 , "/api/games/" + id + "/delete" , fiber.Map{} )
	if text := fmt.Sprint( read( t , linked.alice , 200 , "/api/people" ) , read( t , linked.alice , 200 , "/api/chat/global/messages" ) ); strings.Contains( text , "Zoe" ) || strings.Contains( text , "secret" ) { t.Fatal( text ) }
	stranger := uint64( linked.other.Number ) << 32 | linked.zoe_user.ID
	post( t , linked.alice , 404 , "/api/chat/" + models.DMChannel( linked.authFixture.alice.ID , stranger ) + "/messages" , fiber.Map{ "body": "hi" } )
	// Only the owner, in control, links them.
	post( t , linked.seat , 404 , "/api/owner/instances/" + linked.store.Scope() + "/plays-with" , fiber.Map{ "iids": []string{ linked.other.IID } } )
}

func TestLinkedInstancesPlayTogether( t *testing.T ) {
	linked := newLinkedFixture( t )
	linked.playsWith( t , linked.other.IID )
	alice_id := float64( linked.authFixture.alice.ID )
	zoe_seen := float64( uint64( linked.other.Number ) << 32 | linked.zoe_user.ID )
	alice_seen := float64( uint64( 1 ) << 32 | linked.authFixture.alice.ID )

	id := gameOf( post( t , linked.zoe , 201 , "/api/games" , fiber.Map{ "name": "Theirs" , "takebacks": "request" } ) )[ "id" ].( string )
	path := "/api/games/" + id
	listed := read( t , linked.alice , 200 , "/api/games" )[ "games" ].( []any )
	if len( listed ) != 1 || listed[ 0 ].( map[ string ]any )[ "host_id" ] != zoe_seen { t.Fatalf( "%v" , listed ) }
	game := gameOf( post( t , linked.alice , 200 , path + "/join" , fiber.Map{} ) )
	if seatOf( game , 0 )[ "user_id" ] != zoe_seen || seatOf( game , 1 )[ "user_id" ] != alice_id || seatOf( game , 1 )[ "name" ] != "Alice" { t.Fatalf( "%v" , game ) }
	game = gameOf( read( t , linked.zoe , 200 , path ) )
	if game[ "host_id" ] != float64( linked.zoe_user.ID ) || seatOf( game , 1 )[ "user_id" ] != alice_seen { t.Fatalf( "%v" , game ) }

	// Alice is not the host though their account ids are the same.
	post( t , linked.alice , 403 , path + "/start" , fiber.Map{} )
	post( t , linked.zoe , 200 , path + "/start" , fiber.Map{} )
	mine , theirs := read( t , linked.alice , 200 , path + "/state" )[ "view" ].( map[ string ]any ) , read( t , linked.zoe , 200 , path + "/state" )[ "view" ].( map[ string ]any )
	if mine[ "you" ] == theirs[ "you" ] { t.Fatalf( "both have seat %v" , mine[ "you" ] ) }
	players := mine[ "players" ].( []any )
	if players[ 0 ].( map[ string ]any )[ "user_id" ] != zoe_seen || players[ 1 ].( map[ string ]any )[ "user_id" ] != alice_id { t.Fatalf( "%v" , players ) }

	// Whoever's turn it is plays, from either instance.
	mover , view := linked.zoe , theirs
	if mine[ "actor" ] == mine[ "you" ] { mover , view = linked.alice , mine }
	spot := view[ "legal" ].( map[ string ]any )[ "settlements" ].( []any )[ 0 ]
	post( t , mover , 200 , path + "/act" , fiber.Map{ "type": "build_settlement" , "vertex": spot } )
	if asked := post( t , linked.alice , 200 , path + "/undo" , fiber.Map{} ); asked[ "requested" ] != true || gameOf( asked )[ "takeback" ].( map[ string ]any )[ "request" ].( map[ string ]any )[ "user_id" ] != alice_id { t.Fatalf( "%v" , asked ) }
	post( t , linked.zoe , 200 , path + "/takeback/answer" , fiber.Map{ "allow": false } )
	read( t , linked.alice , 200 , path + "/history" )
	read( t , linked.alice , 200 , path + "/history/1" )

	// An admin runs their own instance's tables; the owner every one.
	if gameOf( read( t , linked.ada , 200 , path ) )[ "may_admin" ] != false { t.Fatal( "an admin next door" ) }
	post( t , linked.ada , 403 , path + "/rename" , fiber.Map{ "name": "Mine now" } )
	post( t , linked.ada , 403 , "/api/admin/games/" + id + "/end-turn" , fiber.Map{} )
	if games := read( t , linked.ada , 200 , "/api/admin/games" )[ "games" ].( []any ); len( games ) != 0 { t.Fatalf( "%v" , games ) }
	if games := read( t , linked.seat , 200 , "/api/admin/games" )[ "games" ].( []any ); len( games ) != 1 { t.Fatalf( "%v" , games ) }
	post( t , linked.seat , 200 , "/api/admin/games/" + id + "/end-turn" , fiber.Map{} )
	post( t , linked.seat , 200 , path + "/delete" , fiber.Map{} )
	read( t , linked.zoe , 404 , path )
	post( t , linked.seat , 200 , path + "/restore" , fiber.Map{} )
	read( t , linked.zoe , 200 , path )
}

func TestLinkedInstancesChat( t *testing.T ) {
	linked := newLinkedFixture( t )
	bodies := func( client *browser , channel string ) string { return fmt.Sprint( messageBodies( read( t , client , 200 , "/api/chat/" + channel + "/messages" ) ) ) }
	newest := func( client *browser , channel string ) ( message map[ string ]any ) {
		all := read( t , client , 200 , "/api/chat/" + channel + "/messages" )[ "messages" ].( []any )
		return all[ len( all ) - 1 ].( map[ string ]any )
	}
	line := func( channel string , message map[ string ]any , what string ) string { return fmt.Sprintf( "/api/chat/%s/messages/%.0f/%s" , channel , message[ "seq" ] , what ) }
	post( t , linked.zoe , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "before" } )
	linked.playsWith( t , linked.other.IID )
	zoe_seen := uint64( linked.other.Number ) << 32 | linked.zoe_user.ID
	alice_seen := uint64( 1 ) << 32 | linked.authFixture.alice.ID

	// The global room, both ways, with nothing from before.
	post( t , linked.alice , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "hello" } )
	post( t , linked.zoe , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "hi alice" } )
	if got := bodies( linked.alice , "global" ); got != "[hello hi alice]" { t.Fatal( got ) }
	if got := bodies( linked.zoe , "global" ); got != "[before hello hi alice]" { t.Fatal( got ) }
	copied := newest( linked.alice , "global" )
	if copied[ "author_id" ] != float64( zoe_seen ) || copied[ "author_name" ] != "Zoe" { t.Fatalf( "%v" , copied ) }
	if unread := read( t , linked.alice , 200 , "/api/chat/conversations" )[ "global_unread" ]; unread != float64( 1 ) { t.Fatalf( "%v unread" , unread ) }
	post( t , linked.alice , 403 , line( "global" , copied , "edit" ) , fiber.Map{ "body": "mine" } )
	post( t , linked.zoe , 200 , line( "global" , newest( linked.zoe , "global" ) , "edit" ) , fiber.Map{ "body": "hi all" } )
	if got := bodies( linked.alice , "global" ); got != "[hello hi all]" { t.Fatal( got ) }
	// An admin's delete of someone next door stays in their own copy; the
	// author's own goes everywhere.
	post( t , linked.ada , 200 , line( "global" , newest( linked.ada , "global" ) , "delete" ) , fiber.Map{} )
	if got := bodies( linked.zoe , "global" ); got != "[before hello hi all]" { t.Fatal( got ) }
	post( t , linked.zoe , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "oops" } )
	post( t , linked.zoe , 200 , line( "global" , newest( linked.zoe , "global" ) , "delete" ) , fiber.Map{} )
	if newest( linked.alice , "global" )[ "deleted_at" ] == nil { t.Fatal( "a deleted message is still in the copy" ) }

	// A dm: one conversation, named by each side's own ids.
	here , there := models.DMChannel( linked.authFixture.alice.ID , zoe_seen ) , models.DMChannel( linked.zoe_user.ID , alice_seen )
	if text := fmt.Sprint( read( t , linked.alice , 200 , "/api/people" ) ); strings.Contains( text , "Zoe" ) == false { t.Fatal( text ) }
	post( t , linked.alice , 201 , "/api/chat/" + here + "/messages" , fiber.Map{ "body": "psst" } )
	talks := read( t , linked.zoe , 200 , "/api/chat/conversations" )[ "conversations" ].( []any )
	if len( talks ) != 1 || talks[ 0 ].( map[ string ]any )[ "channel" ] != there || talks[ 0 ].( map[ string ]any )[ "unread" ] != float64( 1 ) || talks[ 0 ].( map[ string ]any )[ "with" ].( map[ string ]any )[ "display_name" ] != "Alice" { t.Fatalf( "%v" , talks ) }
	post( t , linked.zoe , 201 , "/api/chat/" + there + "/messages" , fiber.Map{ "body": "what" } )
	if got := bodies( linked.alice , here ); got != "[psst what]" { t.Fatal( got ) }
	read( t , linked.seat , 404 , "/api/chat/" + here + "/messages" )

	// A table's chat is with the table; only its players write.
	id := gameOf( post( t , linked.zoe , 201 , "/api/games" , fiber.Map{ "name": "Theirs" } ) )[ "id" ].( string )
	table := "game:" + id
	post( t , linked.alice , 403 , "/api/chat/" + table + "/messages" , fiber.Map{ "body": "let me in" } )
	post( t , linked.alice , 200 , "/api/games/" + id + "/join" , fiber.Map{} )
	post( t , linked.alice , 201 , "/api/chat/" + table + "/messages" , fiber.Map{ "body": "good luck" } )
	if got := newest( linked.zoe , table ); got[ "body" ] != "good luck" || got[ "author_id" ] != float64( alice_seen ) { t.Fatalf( "%v" , got ) }
	if got := newest( linked.alice , table ); got[ "author_id" ] != float64( linked.authFixture.alice.ID ) { t.Fatalf( "%v" , got ) }
	post( t , linked.ada , 403 , line( table , newest( linked.ada , table ) , "delete" ) , fiber.Map{} )
	post( t , linked.alice , 200 , "/api/chat/" + table + "/read" , fiber.Map{ "seq": 99 } )
	if got := read( t , linked.alice , 200 , "/api/chat/" + table + "/messages" ); got[ "read_seq" ] != float64( 99 ) || got[ "may_moderate" ] != false { t.Fatalf( "%v" , got ) }

	// Unlinked, both keep what was said and nobody can add to it.
	linked.playsWith( t )
	talks = read( t , linked.alice , 200 , "/api/chat/conversations" )[ "conversations" ].( []any )
	if len( talks ) != 1 || talks[ 0 ].( map[ string ]any )[ "with" ].( map[ string ]any )[ "display_name" ] != "Zoe" { t.Fatalf( "%v" , talks ) }
	if got := read( t , linked.alice , 200 , "/api/chat/" + here + "/messages" ); fmt.Sprint( messageBodies( got ) ) != "[psst what]" || got[ "may_post" ] != false { t.Fatalf( "%v" , got ) }
	post( t , linked.alice , 404 , "/api/chat/" + here + "/messages" , fiber.Map{ "body": "still there?" } )
	post( t , linked.alice , 201 , "/api/chat/global/messages" , fiber.Map{ "body": "alone" } )
	if strings.Contains( bodies( linked.zoe , "global" ) , "alone" ) { t.Fatal( "heard after unlinking" ) }
}

func TestUnlinkingTakesStrangersOut( t *testing.T ) {
	linked := newLinkedFixture( t )
	linked.playsWith( t , linked.other.IID )
	create := func( client *browser , name string ) string { return "/api/games/" + gameOf( post( t , client , 201 , "/api/games" , fiber.Map{ "name": name } ) )[ "id" ].( string ) }
	lobby , playing , passed , deleted := create( linked.zoe , "Lobby" ) , create( linked.zoe , "Playing" ) , create( linked.zoe , "Passed on" ) , create( linked.zoe , "Deleted" )
	for _ , path := range []string{ lobby , playing , passed , deleted } { post( t , linked.alice , 200 , path + "/join" , fiber.Map{} ) }
	post( t , linked.zoe , 200 , playing + "/start" , fiber.Map{} )
	// Zoe leaves her own table: Alice, a guest, is its host, and it goes with her.
	post( t , linked.zoe , 200 , passed + "/leave" , fiber.Map{} )
	post( t , linked.zoe , 200 , deleted + "/delete" , fiber.Map{} )
	linked.playsWith( t )
	if seats := gameOf( post( t , linked.zoe , 200 , deleted + "/restore" , fiber.Map{} ) )[ "seats" ].( []any ); len( seats ) != 1 { t.Fatalf( "restored with %v" , seats ) }
	if seats := gameOf( read( t , linked.zoe , 200 , lobby ) )[ "seats" ].( []any ); len( seats ) != 1 { t.Fatalf( "%v" , seats ) }
	read( t , linked.zoe , 404 , passed )
	game := gameOf( read( t , linked.zoe , 200 , playing ) )
	if seatOf( game , 1 )[ "bot" ] != true || seatOf( game , 0 )[ "bot" ] == true || game[ "status" ] != "playing" { t.Fatalf( "%v" , game ) }
	read( t , linked.alice , 404 , playing )
	other_seat , _ := models.OwnerID( linked.other_store )
	their_owner := linked.enter( t , linked.other_store , other_seat )
	give_back := "/api/admin/games/" + strings.TrimPrefix( playing , "/api/games/" ) + "/seats/1"
	post( t , their_owner , 409 , give_back , fiber.Map{ "bot": false } )
	// Going back to before Alice left leaves the bot in her seat.
	view := post( t , their_owner , 200 , strings.TrimSuffix( give_back , "/seats/1" ) + "/rollback" , fiber.Map{ "version": 0 } )[ "view" ].( map[ string ]any )
	if view[ "players" ].( []any )[ 1 ].( map[ string ]any )[ "bot" ] != true { t.Fatalf( "%v" , view[ "players" ] ) }
	linked.playsWith( t , linked.other.IID )
	post( t , their_owner , 200 , give_back , fiber.Map{ "bot": false } )
	if state := read( t , linked.alice , 200 , playing + "/state" ); state[ "view" ].( map[ string ]any )[ "you" ] != float64( 1 ) { t.Fatalf( "%v" , state[ "view" ] ) }

	// Archiving does the same.
	post( t , linked.claire , 200 , "/api/owner/instances/" + linked.store.Scope() + "/archive" , fiber.Map{} )
	if seatOf( gameOf( read( t , linked.zoe , 200 , playing ) ) , 1 )[ "bot" ] != true { t.Fatal( "an archived instance's player still has a seat" ) }
}

func TestPeopleAreHeardOfNextDoor( t *testing.T ) {
	linked := newLinkedFixture( t )
	linked.playsWith( t , linked.other.IID )
	post( t , linked.zoe , 200 , "/api/account/avatar" , fiber.Map{ "kind": "emoji" , "emoji": "🐸" , "color": 3 } )
	found := false
	for _ , item := range read( t , linked.alice , 200 , "/api/people" )[ "people" ].( []any ) {
		person := item.( map[ string ]any )
		if person[ "display_name" ] != "Zoe" { continue }
		found = person[ "id" ] == float64( uint64( linked.other.Number ) << 32 | linked.zoe_user.ID ) && person[ "avatar" ].( map[ string ]any )[ "emoji" ] == "🐸"
	}
	if found == false { t.Fatal( "Zoe and her avatar are not in the list" ) }
	if users := fmt.Sprint( read( t , linked.seat , 200 , "/api/admin/users" ) , read( t , linked.seat , 200 , "/api/team" ) ); strings.Contains( users , "Zoe" ) { t.Fatal( "accounts are shared" ) }
}
