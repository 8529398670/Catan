package routes

import (
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

func TestSetMyLayout( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )

	_ , me := alice.get( t , "/api/me" )
	if me[ "game_layout" ] != nil { t.Errorf( "layout before saving: %v" , me[ "game_layout" ] ) }

	layout := fiber.Map{ "v": 1 , "preset": "compact" , "zones": fiber.Map{ "right": fiber.Map{ "mode": "tabs" , "panels": []string{ "players" , "options" } } } }
	if status , reply := send( t , alice , "/api/account/layout" , fiber.Map{ "layout": layout } ); status != 200 { t.Fatalf( "save: %d %v" , status , reply ) }
	_ , me = alice.get( t , "/api/me" )
	saved , _ := me[ "game_layout" ].( map[ string ]any )
	if saved == nil || saved[ "preset" ] != "compact" { t.Errorf( "read back %v" , me[ "game_layout" ] ) }

	// Someone else's layout is their own.
	owner := fixture.signIn( t , fixture.owner.ID )
	_ , me = owner.get( t , "/api/me" )
	if me[ "game_layout" ] != nil { t.Errorf( "layout leaked to another account: %v" , me[ "game_layout" ] ) }

	big := fiber.Map{ "v": 1 , "pad": strings.Repeat( "x" , 70000 ) }
	if status , _ := send( t , alice , "/api/account/layout" , fiber.Map{ "layout": big } ); status != 400 { t.Errorf( "too big: %d" , status ) }
	if status , _ := send( t , alice , "/api/account/layout" , fiber.Map{ "layout": []int{ 1 } } ); status == 200 { t.Errorf( "an array was accepted" ) }
	_ , me = alice.get( t , "/api/me" )
	if me[ "game_layout" ] == nil { t.Error( "a refused save cleared the layout" ) }

	if status , reply := send( t , alice , "/api/account/layout" , fiber.Map{ "layout": nil } ); status != 200 { t.Fatalf( "clear: %d %v" , status , reply ) }
	_ , me = alice.get( t , "/api/me" )
	if me[ "game_layout" ] != nil { t.Errorf( "layout after clearing: %v" , me[ "game_layout" ] ) }
}
