package routes

import (
	http "net/http"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

// startedTable is a game alice hosts with the owner in the second seat,
// started, and an admin who is not at it.
func startedTable( t *testing.T , fixture *authFixture ) ( alice *browser , admin *browser , base string ) {
	t.Helper()
	alice = fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	admin = fixture.signIn( t , secondAdmin( t , fixture ).ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	base = "/api/games/" + gameIDOf( reply )
	if status , _ := send( t , owner , base + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join: %d" , status ) }
	if status , reply := send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }
	return
}

func viewOf( reply map[ string ]any ) ( view map[ string ]any ) {
	view , _ = reply[ "view" ].( map[ string ]any )
	return
}

func TestAdminGameRoutesRefuseNonAdmins( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , _ , base := startedTable( t , fixture )
	admin_base := "/api/admin/games/" + base[ len( "/api/games/" ): ]
	if status , _ := alice.get( t , "/api/admin/games" ); status != 403 { t.Errorf( "list: %d" , status ) }
	for path , body := range map[ string ]fiber.Map{
		admin_base + "/end":      {},
		admin_base + "/end-turn": {},
		admin_base + "/edit":     { "seat": 0 , "hand": []int{ 1 , 0 , 0 , 0 , 0 } },
		admin_base + "/seats/1":  { "bot": true },
	} {
		if status , reply := send( t , alice , path , body ); status != 403 { t.Errorf( "%s: %d %v" , path , status , reply ) }
	}
	body := fiber.Map{ "csrf_token": alice.csrf( t ) }
	if status , _ := alice.do( t , http.MethodDelete , admin_base , body ); status != 403 { t.Errorf( "delete: %d" , status ) }
	// The host's own end still works, and the game is still there.
	if status , _ := alice.get( t , base ); status != 200 { t.Errorf( "the refused delete removed the game: %d" , status ) }
}

func TestAdminListGames( t *testing.T ) {
	fixture := newAuthFixture( t )
	_ , admin , base := startedTable( t , fixture )
	status , reply := admin.get( t , "/api/admin/games" )
	if status != 200 { t.Fatalf( "list: %d %v" , status , reply ) }
	games := reply[ "games" ].([]any)
	if len( games ) != 1 { t.Fatalf( "games %v" , games )  }
	row := games[ 0 ].( map[ string ]any )
	if row[ "id" ] != base[ len( "/api/games/" ): ] || row[ "status" ] != "playing" || row[ "phase" ] != "setup_settlement" || row[ "actor" ] == float64( -1 ) || row[ "last_move_at" ] == nil {
		t.Errorf( "row %v" , row )
	}
}

func TestAdminEditRoundTrip( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , admin , base := startedTable( t , fixture )
	edit := "/api/admin" + base[ len( "/api" ): ] + "/edit"
	_ , before := alice.get( t , base + "/state" )
	robber := viewOf( before )[ "board" ].( map[ string ]any )[ "robber" ].( float64 )
	hexes := len( viewOf( before )[ "board" ].( map[ string ]any )[ "hexes" ].([]any) )
	to := int( robber + 1 ) % hexes

	status , reply := send( t , admin , edit , fiber.Map{ "seat": 0 , "hand": []int{ 2 , 0 , 1 , 0 , 3 } , "dev": []string{ "knight" , "monopoly" } , "robber": to } )
	if status != 200 { t.Fatalf( "edit: %d %v" , status , reply ) }
	_ , after := alice.get( t , base + "/state" )
	view := viewOf( after )
	players := view[ "players" ].([]any)
	mine := players[ 0 ].( map[ string ]any )
	if hand := mine[ "hand" ].([]any); hand[ 0 ] != float64( 2 ) || hand[ 2 ] != float64( 1 ) || hand[ 4 ] != float64( 3 ) { t.Errorf( "hand %v" , hand ) }
	if mine[ "dev_count" ] != float64( 2 ) || len( mine[ "dev" ].([]any) ) != 2 { t.Errorf( "dev %v" , mine ) }
	if view[ "board" ].( map[ string ]any )[ "robber" ] != float64( to ) { t.Errorf( "robber %v" , view[ "board" ].( map[ string ]any )[ "robber" ] ) }
	if view[ "bank" ].([]any)[ 0 ] != float64( 17 ) || view[ "deck_count" ] != float64( 23 ) { t.Errorf( "bank %v deck %v" , view[ "bank" ] , view[ "deck_count" ] ) }
	if view[ "version" ] != viewOf( before )[ "version" ].( float64 ) + 1 { t.Errorf( "version %v" , view[ "version" ] ) }
	log := view[ "log" ].([]any)
	last := log[ len( log ) - 1 ].( map[ string ]any )
	if last[ "kind" ] != "admin_edit" || last[ "args" ].( map[ string ]any )[ "cards" ] != float64( 6 ) { t.Errorf( "log %v" , last ) }
	// The other player sees counts only.
	owner := fixture.signIn( t , fixture.owner.ID )
	_ , theirs := owner.get( t , base + "/state" )
	if seen := viewOf( theirs )[ "players" ].([]any)[ 0 ].( map[ string ]any ); seen[ "hand" ] != nil || seen[ "cards" ] != float64( 6 ) { t.Errorf( "what the table sees %v" , seen ) }

	// It is in the history, and a game the bank cannot cover is refused whole.
	_ , history := alice.get( t , base + "/history" )
	if steps := history[ "steps" ].([]any); steps[ len( steps ) - 1 ].( map[ string ]any )[ "version" ] != view[ "version" ] { t.Errorf( "history %v" , steps ) }
	if status , _ = send( t , admin , edit , fiber.Map{ "seat": 0 , "hand": []int{ 40 , 0 , 0 , 0 , 0 } } ); status != 409 { t.Errorf( "bank cannot cover: %d" , status ) }
	if status , _ = send( t , admin , edit , fiber.Map{ "seat": 9 , "hand": []int{ 0 , 0 , 0 , 0 , 0 } } ); status != 409 { t.Errorf( "no such seat: %d" , status ) }
	if status , _ = send( t , admin , edit , fiber.Map{ "seat": 0 } ); status != 409 { t.Errorf( "nothing to change: %d" , status ) }
	_ , again := alice.get( t , base + "/state" )
	if viewOf( again )[ "version" ] != view[ "version" ] { t.Error( "a refused edit changed the game" ) }
}

func TestAdminSeatToBotAndBack( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , admin , base := startedTable( t , fixture )
	_ , state := alice.get( t , base + "/state" )
	// Not the seat that has to act, so no bot starts playing under the test.
	seat := 0
	if viewOf( state )[ "actor" ] == float64( 0 ) { seat = 1 }
	path := "/api/admin" + base[ len( "/api" ): ] + "/seats/" + string( rune( '0' + seat ) )
	version := viewOf( state )[ "version" ].( float64 )

	if status , _ := send( t , admin , path , fiber.Map{} ); status != 400 { t.Errorf( "no bot field: %d" , status ) }
	if status , _ := send( t , admin , path , fiber.Map{ "bot": false } ); status != 409 { t.Errorf( "giving back a person's seat: %d" , status ) }
	status , reply := send( t , admin , path , fiber.Map{ "bot": true } )
	if status != 200 { t.Fatalf( "to bot: %d %v" , status , reply ) }
	row := reply[ "game" ].( map[ string ]any )[ "seats" ].([]any)[ seat ].( map[ string ]any )
	taken := row[ "user_id" ].( float64 )
	person := fixture.alice.ID
	if seat == 1 { person = fixture.owner.ID }
	if row[ "bot" ] != true || row[ "human" ] != float64( person ) || taken < float64( uint64( 1 ) << 52 ) { t.Errorf( "seat %v" , row )  }
	player := viewOf( reply )[ "players" ].([]any)[ seat ].( map[ string ]any )
	if player[ "bot" ] != true || player[ "user_id" ] != taken || viewOf( reply )[ "version" ] != version + 1 { t.Errorf( "engine seat %v" , player ) }
	if status , _ = send( t , admin , path , fiber.Map{ "bot": true } ); status != 409 { t.Errorf( "handing a bot to a bot: %d" , status ) }
	// The person no longer has the seat.
	person_client := alice
	if seat == 1 { person_client = fixture.signIn( t , fixture.owner.ID ) }
	_ , seen := person_client.get( t , base + "/state" )
	if viewOf( seen )[ "you" ] != float64( -1 ) { t.Errorf( "the person still has a seat: %v" , viewOf( seen )[ "you" ] ) }

	status , reply = send( t , admin , path , fiber.Map{ "bot": false } )
	if status != 200 { t.Fatalf( "back: %d %v" , status , reply ) }
	row = reply[ "game" ].( map[ string ]any )[ "seats" ].([]any)[ seat ].( map[ string ]any )
	if row[ "bot" ] == true || row[ "user_id" ] != float64( person ) || row[ "human" ] != nil { t.Errorf( "seat after %v" , row ) }
	player = viewOf( reply )[ "players" ].([]any)[ seat ].( map[ string ]any )
	if player[ "bot" ] == true || player[ "user_id" ] != float64( person ) || viewOf( reply )[ "version" ] != version + 2 { t.Errorf( "engine seat after %v" , player ) }
	_ , seen = person_client.get( t , base + "/state" )
	if viewOf( seen )[ "you" ] != float64( seat ) { t.Errorf( "the person did not get the seat back: %v" , viewOf( seen )[ "you" ] ) }
	if status , _ = send( t , admin , "/api/admin" + base[ len( "/api" ): ] + "/seats/5" , fiber.Map{ "bot": true } ); status != 400 { t.Errorf( "no such seat: %d" , status ) }
}

func TestAdminEndTurnEndAndDelete( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , admin , base := startedTable( t , fixture )
	admin_base := "/api/admin" + base[ len( "/api" ): ]
	_ , state := alice.get( t , base + "/state" )
	actor := viewOf( state )[ "actor" ]

	status , reply := send( t , admin , admin_base + "/end-turn" , fiber.Map{} )
	if status != 200 { t.Fatalf( "end turn: %d %v" , status , reply )  }
	if viewOf( reply )[ "actor" ] == actor && viewOf( reply )[ "version" ] == viewOf( state )[ "version" ] { t.Errorf( "nothing moved: %v" , viewOf( reply )[ "actor" ] ) }
	log := viewOf( reply )[ "log" ].([]any)
	forced := false
	for _ , entry := range log {
		if entry.( map[ string ]any )[ "kind" ] == "admin_end_turn" { forced = true }
	}
	if !forced { t.Errorf( "log %v" , log ) }

	if status , reply = send( t , admin , admin_base + "/end" , fiber.Map{} ); status != 200 || reply[ "game" ].( map[ string ]any )[ "status" ] != "finished" { t.Fatalf( "end: %d %v" , status , reply ) }
	if status , _ = send( t , admin , admin_base + "/end" , fiber.Map{} ); status != 409 { t.Errorf( "ending twice: %d" , status ) }
	if status , _ = send( t , admin , admin_base + "/end-turn" , fiber.Map{} ); status != 409 { t.Errorf( "end turn of a finished game: %d" , status ) }

	if status , reply = admin.do( t , http.MethodDelete , admin_base , fiber.Map{ "csrf_token": admin.csrf( t ) } ); status != 200 || reply[ "ok" ] != true { t.Fatalf( "delete: %d %v" , status , reply ) }
	if status , _ = alice.get( t , base ); status != 404 { t.Errorf( "after delete: %d" , status ) }
	if status , _ = alice.get( t , base + "/history" ); status != 404 { t.Errorf( "history after delete: %d" , status ) }
	if status , _ = admin.do( t , http.MethodDelete , admin_base , fiber.Map{ "csrf_token": admin.csrf( t ) } ); status != 404 { t.Errorf( "deleting twice: %d" , status ) }
}

// An admin may delete a game still being played, and one still in its lobby.
func TestAdminDeleteGameInAnyStatus( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , admin , base := startedTable( t , fixture )
	_ , lobby := send( t , alice , "/api/games" , fiber.Map{ "name": "Lobby" } )
	for _ , id := range []string{ base[ len( "/api/games/" ): ] , gameIDOf( lobby ) } {
		path := "/api/admin/games/" + id
		if status , reply := admin.do( t , http.MethodDelete , path , fiber.Map{ "csrf_token": admin.csrf( t ) } ); status != 200 { t.Errorf( "delete %s: %d %v" , id , status , reply ) }
	}
	if _ , reply := admin.get( t , "/api/admin/games" ); len( reply[ "games" ].([]any) ) != 0 { t.Errorf( "games left: %v" , reply[ "games" ] ) }
}
