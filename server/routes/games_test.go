package routes

import (
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

func gameIDOf( reply map[ string ]any ) ( id string ) {
	id , _ = reply[ "game" ].( map[ string ]any )[ "id" ].( string )
	return
}

func TestCreateGameOptions( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Big" , "board": "huge" , "win_points": 12 , "discard_limit": 9 , "friendly_robber": true } )
	if status != 201 { t.Fatalf( "%d %v" , status , reply ) }
	options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
	if options[ "board" ] != "huge" || options[ "win_points" ] != float64( 12 ) || options[ "discard_limit" ] != float64( 9 ) || options[ "friendly_robber" ] != true {
		t.Errorf( "options %v" , options )
	}
	// The same options come back from a read.
	_ , again := alice.get( t , "/api/games/" + gameIDOf( reply ) )
	if again[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )[ "board" ] != "huge" { t.Errorf( "read back %v" , again )  }

	status , reply = send( t , alice , "/api/games" , fiber.Map{ "name" : "Plain" } )
	options = reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
	if status != 201 || options[ "board" ] != "standard" || options[ "win_points" ] != float64( 10 ) || options[ "paired" ] != true { t.Errorf( "defaults %d %v" , status , options ) }
	_ , reply = send( t , alice , "/api/games" , fiber.Map{ "name": "Six" , "max_players": 6 , "paired": false } )
	options = reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
	if options[ "board" ] != "large" || options[ "paired" ] != false { t.Errorf( "6 seats %v" , options ) }
}

func TestCreateGameRejectsBadOptions( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for name , body := range map[ string ]fiber.Map{
		"win 20":     { "name": "T" , "win_points": 20 },
		"win 5":      { "name": "T" , "win_points": 5 },
		"board tiny": { "name": "T" , "board": "tiny" },
		"discard 3":  { "name": "T" , "discard_limit": 3 },
		"discard 13": { "name": "T" , "discard_limit": 13 },
	} {
		if status , reply := send( t , alice , "/api/games" , body ); status != 400 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	if _ , reply := alice.get( t , "/api/games" ); len( reply[ "games" ].( []any ) ) != 0 { t.Error( "a refused create made a game" ) }
}

func TestEndAndDeleteGame( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	game_id := gameIDOf( reply )
	base := "/api/games/" + game_id

	if status , _ := send( t , alice , base + "/end" , fiber.Map{} ); status != 409 { t.Errorf( "ending a lobby: %d" , status ) }
	if status , _ := send( t , owner , base + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join: %d" , status ) }
	if status , reply := send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }

	if status , _ := send( t , owner , base + "/end" , fiber.Map{} ); status != 403 { t.Errorf( "end by non-host: %d" , status ) }
	if status , _ := send( t , alice , base + "/delete" , fiber.Map{} ); status != 409 { t.Errorf( "delete while playing: %d" , status ) }
	if status , _ := send( t , owner , base + "/delete" , fiber.Map{} ); status != 403 { t.Errorf( "delete by non-host: %d" , status ) }

	status , reply := send( t , alice , base + "/end" , fiber.Map{} )
	if status != 200 || reply[ "game" ].( map[ string ]any )[ "status" ] != "finished" { t.Fatalf( "end: %d %v" , status , reply ) }
	if status , _ = send( t , alice , base + "/end" , fiber.Map{} ); status != 409 { t.Errorf( "ending twice: %d" , status ) }
	if status , _ = send( t , owner , base + "/delete" , fiber.Map{} ); status != 403 { t.Errorf( "finished, delete by non-host: %d" , status ) }
	if status , _ = alice.get( t , base + "/state" ); status != 200 { t.Errorf( "state of an ended game: %d" , status ) }

	status , reply = send( t , alice , base + "/delete" , fiber.Map{} )
	if status != 200 || reply[ "ok" ] != true { t.Fatalf( "delete: %d %v" , status , reply ) }
	if status , _ = alice.get( t , base ); status != 404 { t.Errorf( "after delete: %d" , status ) }
	if status , _ = send( t , alice , base + "/delete" , fiber.Map{} ); status != 404 { t.Errorf( "deleting twice: %d" , status ) }
}
