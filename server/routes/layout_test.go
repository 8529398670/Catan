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

func TestSharedLayouts( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )

	layout := fiber.Map{ "v": 1 , "preset": "compact" }
	status , reply := send( t , alice , "/api/layouts/shared" , fiber.Map{ "name": "  My   setup " , "layout": layout } )
	if status != 200 { t.Fatalf( "share: %d %v" , status , reply ) }
	id , _ := reply[ "id" ].( string )
	if len( id ) < 10 { t.Fatalf( "share id %q" , id ) }
	if reply[ "name" ] != "My setup" { t.Errorf( "name not cleaned: %v" , reply[ "name" ] ) }

	// The same layout shared again keeps its id; a different one gets a new one.
	_ , again := send( t , alice , "/api/layouts/shared" , fiber.Map{ "name": "My setup" , "layout": layout } )
	if again[ "id" ] != id { t.Errorf( "re-share gave %v, want %s" , again[ "id" ] , id ) }
	_ , other := send( t , alice , "/api/layouts/shared" , fiber.Map{ "name": "Other" , "layout": layout } )
	if other[ "id" ] == id { t.Error( "a different name reused the id" ) }

	// Someone else with the link can open it.
	status , read := owner.get( t , "/api/layouts/shared/" + id )
	if status != 200 { t.Fatalf( "read: %d %v" , status , read ) }
	got , _ := read[ "layout" ].( map[ string ]any )
	if read[ "name" ] != "My setup" || got == nil || got[ "preset" ] != "compact" { t.Errorf( "read back %v" , read ) }

	if status , _ := owner.get( t , "/api/layouts/shared/nope" ); status != 404 { t.Errorf( "unknown id: %d" , status ) }
	if status , _ := send( t , alice , "/api/layouts/shared" , fiber.Map{ "name": "x" , "layout": nil } ); status != 400 { t.Errorf( "null layout: %d" , status ) }
	big := fiber.Map{ "v": 1 , "pad": strings.Repeat( "x" , 70000 ) }
	if status , _ := send( t , alice , "/api/layouts/shared" , fiber.Map{ "name": "x" , "layout": big } ); status != 400 { t.Errorf( "too big: %d" , status ) }
}
