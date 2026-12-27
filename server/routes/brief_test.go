package routes

import (
	fmt "fmt"
	json "encoding/json"
	http "net/http"
	url "net/url"
	os "os"
	strconv "strconv"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	language "settlers/server/language"
)

// words gives the fixture the app's own texts.
func ( fixture *authFixture ) words( t *testing.T ) {
	t.Helper()
	raw , err := os.ReadFile( "../../config/language.yaml" )
	if err != nil { t.Fatal( err ) }
	if fixture.handlers.Language , err = language.Parse( raw ); err != nil { t.Fatal( err ) }
}

// spoken is a two-player table, started, with the game's own words.
func spoken( t *testing.T ) ( fixture *authFixture , alice *browser , owner *browser , base string ) {
	t.Helper()
	fixture = newAuthFixture( t )
	fixture.words( t )
	alice , owner = fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , fixture.owner.ID )
	status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Voice" , "max_players": 2 } )
	if status != 201 { t.Fatalf( "create: %d %v" , status , reply ) }
	base = "/api/games/" + gameIDOf( reply )
	if status , reply = alice.get( t , base + "/brief" ); status != 200 || !strings.Contains( reply[ "say" ].( string ) , "1 of 2" ) { t.Errorf( "lobby: %d %v" , status , reply ) }
	if status , reply = send( t , alice , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "roll" } } } ); status != 409 { t.Errorf( "a move in a lobby: %d %v" , status , reply ) }
	if status , reply = send( t , owner , base + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join: %d %v" , status , reply ) }
	if status , reply = send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }
	return
}

func groupOf( reply map[ string ]any , kind string ) ( group map[ string ]any ) {
	for _ , one := range reply[ "moves" ].( []any ) {
		if one.( map[ string ]any )[ "type" ] == kind { group = one.( map[ string ]any ) }
	}
	return
}

// A game begun and played by words alone.
func TestPlayByWords( t *testing.T ) {
	_ , alice , owner , base := spoken( t )
	players := []*browser{ alice , owner }
	mover := 0
	for step := 0; step < 8; step++ {
		var reply map[ string ]any
		for mover = range players {
			if _ , reply = players[ mover ].get( t , base + "/brief" ); reply[ "your_move" ] == true { break }
		}
		moves := reply[ "moves" ].( []any )
		if len( moves ) != 1 { t.Fatalf( "setup offers %v" , moves ) }
		group := moves[ 0 ].( map[ string ]any )
		option := group[ "options" ].( []any )[ 0 ].( map[ string ]any )
		if _ , help := players[ mover ].get( t , base + "/advice" ); len( help[ "advice" ].( []any ) ) == 0 || help[ "advice" ].( []any )[ 0 ].( map[ string ]any )[ "type" ] != group[ "type" ] { t.Errorf( "advice for %v: %v" , group[ "type" ] , help ) }
		if _ , help := players[ 1 - mover ].get( t , base + "/advice" ); len( help[ "advice" ].( []any ) ) != 0 { t.Errorf( "advice out of turn: %v" , help ) }
		status , after := send( t , players[ mover ] , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": group[ "type" ] , "at": option[ "at" ] } } } )
		if status != 200 { t.Fatalf( "%v at %v: %d %v" , group[ "type" ] , option[ "at" ] , status , after ) }
		if news := fmt.Sprint( after[ "news" ] ); !strings.Contains( news , "built a" ) { t.Errorf( "news of the setup: %v" , news ) }
	}
	for mover = range players {
		if _ , reply := players[ mover ].get( t , base + "/brief" ); reply[ "your_move" ] == true { break }
	}
	now , other := players[ mover ] , players[ 1 - mover ]
	status , reply := send( t , now , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "end_turn" } } } )
	if status != 409 || !strings.Contains( reply[ "error" ].( string ) , "roll" ) { t.Errorf( "ending before the roll: %d %v" , status , reply ) }
	if status , _ = send( t , other , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "roll" } } } ); status != 409 { t.Errorf( "rolling out of turn: %d" , status ) }
	if status , _ = send( t , now , base + "/moves" , fiber.Map{ "moves": []fiber.Map{} } ); status != 400 { t.Errorf( "no moves: %d" , status ) }

	// The other player waits and hears of it as the turn passes on.
	type heard struct { status int; reply map[ string ]any }
	waiting := make( chan heard , 1 )
	go func() {
		status , reply := other.get( t , base + "/brief?wait_seconds=8" )
		waiting <- heard{ status , reply }
	}()
	time.Sleep( 200 * time.Millisecond )
	if status , reply = send( t , now , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "roll" } } } ); status != 200 { t.Fatalf( "roll: %d %v" , status , reply ) }
	for tries := 0; tries < 6 && groupOf( reply , "end_turn" ) == nil && reply[ "your_move" ] == true; tries++ {
		group := reply[ "moves" ].( []any )[ 0 ].( map[ string ]any )
		option := group[ "options" ].( []any )[ 0 ].( map[ string ]any )
		option[ "type" ] = group[ "type" ]
		delete( option , "note" )
		if status , reply = send( t , now , base + "/moves" , fiber.Map{ "moves": []any{ option } } ); status != 200 { t.Fatalf( "%v: %d %v" , option , status , reply ) }
	}
	if groupOf( reply , "end_turn" ) != nil {
		// What comes after a move that fails is not made.
		status , reply = send( t , now , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "end_turn" } , { "type": "roll" } } } )
		if status != 200 || !strings.Contains( reply[ "stopped" ].( string ) , "1 of 2" ) { t.Errorf( "two moves, the second refused: %d %v" , status , reply ) }
	}
	got := <-waiting
	if got.status != 200 || got.reply[ "your_move" ] != true { t.Errorf( "waited for the turn and got %d %v" , got.status , got.reply ) }
	since := int( got.reply[ "version" ].( float64 ) )
	if _ , reply = other.get( t , base + "/brief?since=" + strconv.Itoa( since ) ); len( reply[ "news" ].( []any ) ) != 0 { t.Errorf( "old news: %v" , reply[ "news" ] ) }
	if _ , reply = other.get( t , base + "/brief?board=true" ); len( reply[ "board" ].( []any ) ) != 19 { t.Errorf( "board: %v" , reply[ "board" ] ) }
}

// The strategy notes: what fits the game, and nothing about our own bots.
func TestTheoryFitsTheGame( t *testing.T ) {
	fixture := newAuthFixture( t )
	fixture.handlers.Theory = os.DirFS( "../../theory" )
	alice := fixture.signIn( t , fixture.alice.ID )
	for _ , table := range []struct { options fiber.Map; has string; lacks string }{
		{ fiber.Map{} , "base game: " , "sea maps: " } ,
		{ fiber.Map{ "sea": "islets" } , "sea maps: " , "cities and knights: " } ,
		{ fiber.Map{ "scenarios": []string{ "fishing" } } , "traders and barbarians: Fishing on Catan" , "Rivers of Catan" } ,
	} {
		table.options[ "name" ] = "T"
		_ , reply := send( t , alice , "/api/games" , table.options )
		base := "/api/games/" + gameIDOf( reply ) + "/theory"
		status , reply := alice.get( t , base )
		names := fmt.Sprint( reply[ "sections" ] )
		if status != 200 || !strings.Contains( names , table.has ) || strings.Contains( names , table.lacks ) || strings.Contains( names , "bot" ) || strings.Contains( names , "Results" ) { t.Errorf( "%v: %d %s" , table.options , status , names ) }
		for _ , name := range reply[ "sections" ].( []any ) {
			status , one := alice.get( t , base + "?section=" + url.QueryEscape( name.( string ) ) )
			if status != 200 || one[ "section" ] != name || len( one[ "text" ].( string ) ) < 40 { t.Errorf( "%v: %d %v" , name , status , one ) }
		}
		if status , _ = alice.get( t , base + "?section=nothing+like+it" ); status != 404 { t.Errorf( "an unknown section: %d" , status ) }
	}
}

// The same through /mcp, as an agent plays.
func TestPlayOverMCP( t *testing.T ) {
	fixture , alice , owner , base := spoken( t )
	fixture.cfg.MCPEnabled = true
	call := func( key string , tool string , args fiber.Map ) ( failed bool , reply map[ string ]any ) {
		t.Helper()
		status , answer := fixture.withKey( t , key , http.MethodPost , "/mcp" , fiber.Map{ "jsonrpc": "2.0" , "id": 1 , "method": "tools/call" , "params": fiber.Map{ "name": tool , "arguments": args } } )
		result , _ := answer[ "result" ].( map[ string ]any )
		if status != 200 || result == nil { t.Fatalf( "%s: %d %v" , tool , status , answer ) }
		failed , _ = result[ "isError" ].( bool )
		text := result[ "content" ].( []any )[ 0 ].( map[ string ]any )[ "text" ].( string )
		if json.Unmarshal( []byte( text ) , &reply ) != nil { reply = map[ string ]any{ "text": text } }
		return
	}
	starter := fixture.alice.ID
	if _ , brief := alice.get( t , base + "/brief" ); brief[ "your_move" ] != true { starter = fixture.owner.ID }
	_ , minted := mintFor( t , owner , starter , "user" )
	key , _ := minted[ "credential" ].( string )
	if key == "" { t.Fatal( "no key" ) }
	id := strings.TrimPrefix( base , "/api/games/" )
	_ , brief := call( key , "game_brief" , fiber.Map{ "game_id": id } )
	if brief[ "your_move" ] != true { t.Fatalf( "brief: %v" , brief ) }
	at := groupOf( brief , "build_settlement" )[ "options" ].( []any )[ 0 ].( map[ string ]any )[ "at" ]
	if failed , reply := call( key , "game_move" , fiber.Map{ "game_id": id , "moves": []fiber.Map{ { "type": "build_settlement" , "at": "atlantis 7" } } } ); !failed || !strings.Contains( fmt.Sprint( reply ) , "atlantis" ) { t.Errorf( "a place that is not there: %v" , reply ) }
	if failed , reply := call( key , "game_move" , fiber.Map{ "game_id": id , "moves": []fiber.Map{ { "type": "build_settlement" , "at": at } } } ); failed || groupOf( reply , "build_road" ) == nil { t.Errorf( "built and got %v" , reply ) }
	if failed , reply := call( key , "game_advice" , fiber.Map{ "game_id": id } ); failed || len( reply[ "advice" ].( []any ) ) == 0 { t.Errorf( "advice: %v" , reply ) }
}
