package routes

import (
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
)

// A view link to a seated player shows the table as they see it, cards and
// all, but with no moves, and refuses every write a player could make.
func TestViewLinkWatchesGamesWithoutPlaying( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	bob_user , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	bob := fixture.signIn( t , bob_user.ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	game_id := gameIDOf( reply )
	_ , reply = send( t , alice , "/api/games" , fiber.Map{ "name": "Lobby" } )
	lobby_id := gameIDOf( reply )
	if status , reply := send( t , bob , "/api/games/" + game_id + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join %d %v" , status , reply ) }
	if status , reply := send( t , alice , "/api/games/" + game_id + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start %d %v" , status , reply ) }
	if _ , reply := alice.get( t , "/api/games/" + game_id + "/state" ); reply[ "view" ].( map[ string ]any )[ "legal" ] == nil {
		t.Fatal( "the player has no moves" )
	}

	credential , _ , err := models.IssueViewLink( fixture.store , fixture.alice.ID , fixture.alice.ID , models.ViewLinkRequest{} )
	if err != nil { t.Fatal( err ) }
	viewer := fixture.browser()
	if status , reply := viewer.post( t , "/api/view" , fiber.Map{ "credential": credential } ); status != 200 { t.Fatalf( "view %d %v" , status , reply ) }

	if status , reply := viewer.get( t , "/api/games" ); status != 200 || len( reply[ "games" ].( []any ) ) != 2 { t.Fatalf( "list %d %v" , status , reply ) }
	status , reply := viewer.get( t , "/api/games/" + game_id + "/state" )
	if status != 200 { t.Fatalf( "state %d %v" , status , reply ) }
	view := reply[ "view" ].( map[ string ]any )
	if view[ "legal" ] != nil { t.Fatalf( "a view link was offered moves: %v" , view[ "legal" ] ) }
	if seat , _ := view[ "you" ].( float64 ); view[ "you" ] == nil || seat < 0 { t.Fatalf( "the view is not the player's seat: %v" , view ) }
	if status , _ := viewer.get( t , "/api/chat/global/messages" ); status != 200 { t.Fatalf( "chat read %d" , status ) }

	for path , body := range map[ string ]fiber.Map{
		"/api/games":                             { "name": "Mine" },
		"/api/games/" + game_id + "/act":         { "type": "roll" },
		"/api/games/" + game_id + "/leave":       {},
		"/api/games/" + lobby_id + "/join":       {},
		"/api/games/" + lobby_id + "/bots/add":   {},
		"/api/games/" + lobby_id + "/start":      {},
		"/api/chat/global/messages":              { "body": "hello" },
		"/api/chat/global/read":                  { "seq": 1 },
		"/api/account/layout":                    { "layout": fiber.Map{} },
		"/api/account/avatar":                    { "kind": "emoji" , "emoji": "🐑" },
	} {
		if status , reply := send( t , viewer , path , body ); status != fiber.StatusForbidden || reply[ "code" ] != "view_only" {
			t.Errorf( "%s: %d %v" , path , status , reply )
		}
	}
}
