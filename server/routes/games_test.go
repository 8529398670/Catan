package routes

import (
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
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
	bob_user , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	bob := fixture.signIn( t , bob_user.ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	game_id := gameIDOf( reply )
	base := "/api/games/" + game_id

	if status , _ := send( t , alice , base + "/end" , fiber.Map{} ); status != 409 { t.Errorf( "ending a lobby: %d" , status ) }
	if status , _ := send( t , bob , base + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join: %d" , status ) }
	if status , reply := send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }

	if status , _ := send( t , bob , base + "/end" , fiber.Map{} ); status != 403 { t.Errorf( "end by non-host: %d" , status ) }
	if status , _ := send( t , bob , base + "/delete" , fiber.Map{} ); status != 403 { t.Errorf( "delete by non-host: %d" , status ) }

	status , reply := send( t , alice , base + "/end" , fiber.Map{} )
	if status != 200 || reply[ "game" ].( map[ string ]any )[ "status" ] != "finished" { t.Fatalf( "end: %d %v" , status , reply ) }
	if status , _ = send( t , alice , base + "/end" , fiber.Map{} ); status != 409 { t.Errorf( "ending twice: %d" , status ) }
	if status , _ = send( t , bob , base + "/delete" , fiber.Map{} ); status != 403 { t.Errorf( "finished, delete by non-host: %d" , status ) }
	if status , _ = alice.get( t , base + "/state" ); status != 200 { t.Errorf( "state of an ended game: %d" , status ) }

	status , reply = send( t , alice , base + "/delete" , fiber.Map{} )
	if status != 200 || reply[ "ok" ] != true { t.Fatalf( "delete: %d %v" , status , reply ) }
	if status , _ = alice.get( t , base ); status != 404 { t.Errorf( "after delete: %d" , status ) }
	if status , _ = send( t , alice , base + "/delete" , fiber.Map{} ); status != 404 { t.Errorf( "deleting twice: %d" , status ) }

	// Undo: only whoever deleted it (or an admin) puts it back, once.
	if status , _ = send( t , bob , base + "/restore" , fiber.Map{} ); status != 403 { t.Errorf( "restore by someone else: %d" , status ) }
	if status , reply = send( t , alice , base + "/restore" , fiber.Map{} ); status != 200 { t.Fatalf( "restore: %d %v" , status , reply ) }
	if status , _ = alice.get( t , base ); status != 200 { t.Errorf( "after restore: %d" , status ) }
	if status , _ = send( t , alice , base + "/restore" , fiber.Map{} ); status != 404 { t.Errorf( "restoring twice: %d" , status ) }
	if status , _ = send( t , alice , base + "/delete" , fiber.Map{} ); status != 200 { t.Errorf( "delete again: %d" , status ) }

	// The host may delete a table that is still open, and an admin may delete
	// someone else's game while it is being played.
	_ , reply = send( t , alice , "/api/games" , fiber.Map{ "name": "Lobby" } )
	if status , reply := send( t , alice , "/api/games/" + gameIDOf( reply ) + "/delete" , fiber.Map{} ); status != 200 { t.Errorf( "host deletes a lobby: %d %v" , status , reply ) }
	_ , reply = send( t , alice , "/api/games" , fiber.Map{ "name": "Playing" } )
	playing := "/api/games/" + gameIDOf( reply )
	send( t , bob , playing + "/join" , fiber.Map{} )
	if status , _ := send( t , alice , playing + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d" , status ) }
	if status , reply := send( t , owner , playing + "/delete" , fiber.Map{} ); status != 200 { t.Errorf( "admin deletes a game in play: %d %v" , status , reply ) }
	if status , _ := alice.get( t , playing ); status != 404 { t.Errorf( "after admin delete: %d" , status ) }
}

func TestRenameGame( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	bob_user , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	bob := fixture.signIn( t , bob_user.ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	base := "/api/games/" + gameIDOf( reply )

	status , reply := send( t , alice , base + "/rename" , fiber.Map{ "name": "  Friday night  " } )
	if status != 200 || reply[ "game" ].( map[ string ]any )[ "name" ] != "Friday night" { t.Errorf( "host rename: %d %v" , status , reply ) }
	status , reply = send( t , owner , base + "/rename" , fiber.Map{ "name": "Saturday" } )
	if status != 200 || reply[ "game" ].( map[ string ]any )[ "name" ] != "Saturday" { t.Errorf( "admin rename: %d %v" , status , reply ) }
	if status , _ := send( t , bob , base + "/rename" , fiber.Map{ "name": "Mine" } ); status != 403 { t.Errorf( "rename by non-host: %d" , status ) }
	for name , value := range map[ string ]string{ "empty": "" , "blank": "   " , "long": strings.Repeat( "x" , 81 ) } {
		if status , _ := send( t , alice , base + "/rename" , fiber.Map{ "name": value } ); status != 400 { t.Errorf( "%s name: %d" , name , status ) }
	}
	if status , _ := send( t , alice , "/api/games/nope/rename" , fiber.Map{ "name": "X" } ); status != 404 { t.Errorf( "missing game: %d" , status ) }
	if _ , reply := alice.get( t , base ); reply[ "game" ].( map[ string ]any )[ "name" ] != "Saturday" { t.Errorf( "stored name: %v" , reply ) }
}
