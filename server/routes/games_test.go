package routes

import (
	reflect "reflect"
	slices "slices"
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
	models "settlers/server/models"
)

func gameIDOf( reply map[ string ]any ) ( id string ) {
	id , _ = reply[ "game" ].( map[ string ]any )[ "id" ].( string )
	return
}

// Scenarios take 4 seats, and 6 where there is a map for them (E-22).
func TestCreateScenarioSeats( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for _ , id := range []string{ "fishing" , "rivers" , "trains" , "barbarians" , "commerce" , "pirate_lairs" , "fish_for_catan" , "spices_for_catan" , "explorers_and_pirates" } {
		status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": id , "scenarios": []string{ id } , "max_players": 6 } )
		if status != 201 { t.Fatalf( "%s: %d %v" , id , status , reply ) }
		options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
		board := "large"
		if id == "commerce" { board = "huge" }
		if len( options[ "scenarios" ].( []any ) ) != 1 || options[ "scenarios" ].( []any )[ 0 ] != id || options[ "board" ] != board || options[ "paired" ] != true { t.Errorf( "%s: %v" , id , options ) }
	}
	if status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Land" , "scenarios": []string{ "land_ho" } , "max_players": 5 } ); status != 400 { t.Errorf( "land_ho with 5 seats: %d %v" , status , reply ) }
	for _ , id := range []string{ "rivers" , "pirate_lairs" } {
		if status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Phase" , "scenarios": []string{ id } , "max_players": 6 , "building": true } ); status != 400 { t.Errorf( "%s with special building: %d %v" , id , status , reply ) }
	}
}

// What the Games screen is told is what the engine plays by.
func TestGameSetup( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	status , reply := alice.get( t , "/api/games/setup" )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	for list , want := range map[ string ]int{ "sea": len( engine.SeaMaps ) , "scenarios": len( engine.Scenarios ) , "sets": len( engine.ScenarioSets ) } {
		if rows := reply[ list ].( []any ); len( rows ) != want { t.Errorf( "%s: %d rows" , list , len( rows ) ) }
	}
	for _ , row := range reply[ "clashes" ].( []any ) {
		if one := row.( map[ string ]any ); one[ "part" ] == "" || len( one[ "others" ].( []any ) ) == 0 { t.Errorf( "clash %v" , one ) }
	}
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
		"win 23":     { "name": "T" , "win_points": 23 },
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

func TestCitiesGame( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	if status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "T" , "cities": true , "scenarios": []string{ "fishing" , "land_ho" } } ); status != 400 { t.Errorf( "cities on a voyage with fishing: %d %v" , status , reply ) }
	for sea , points := range map[ string ]float64{ "islets": 16 , "mist": 14 , "corsairs": 12 } {
		status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "T" , "cities": true , "sea": sea } )
		if status != 201 { t.Errorf( "cities on %s: %d %v" , sea , status , reply ); continue }
		options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
		if options[ "cities" ] != true || options[ "sea" ] != sea || options[ "win_points" ] != points { t.Errorf( "cities on %s: options %v" , sea , options ) }
	}
	status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Knights" , "cities": true , "max_players": 2 } )
	if status != 201 { t.Fatalf( "create: %d %v" , status , reply ) }
	options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
	if options[ "cities" ] != true || options[ "win_points" ] != float64( 13 ) { t.Errorf( "options %v" , options ) }
	id := gameIDOf( reply )
	base := "/api/games/" + id
	if status , reply = send( t , owner , base + "/join" , fiber.Map{} ); status != 200 { t.Fatalf( "join: %d %v" , status , reply ) }
	if status , reply = send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }

	// Setup, always on the first spot offered.
	players := []*browser{ alice , owner }
	var view map[ string ]any
	for move := 0; move < 8; move++ {
		_ , reply = alice.get( t , base + "/state" )
		seat := int( viewOf( reply )[ "actor" ].( float64 ) )
		_ , reply = players[ seat ].get( t , base + "/state" )
		view = viewOf( reply )
		legal := view[ "legal" ].( map[ string ]any )
		action := fiber.Map{ "type": "build_road" }
		if view[ "phase" ] == "setup_settlement" {
			action = fiber.Map{ "type": "build_settlement" , "vertex": legal[ "settlements" ].([]any)[ 0 ] }
		} else { action[ "edge" ] = legal[ "roads" ].([]any)[ 0 ] }
		if status , reply = send( t , players[ seat ] , base + "/act" , action ); status != 200 { t.Fatalf( "setup %d: %d %v" , move , status , reply ) }
	}
	_ , reply = alice.get( t , base + "/state" )
	view = viewOf( reply )
	if view[ "phase" ] != "roll" || view[ "cities" ] == nil || len( view[ "resources" ].([]any) ) != 8 { t.Fatalf( "after setup %v" , view[ "phase" ] ) }
	first := int( view[ "actor" ].( float64 ) )
	mover := players[ first ]

	// The admin's edit takes commodities and progress cards; the card and an
	// improvement then go through the same move route.
	edit := fiber.Map{ "seat": first , "hand": []int{ 0 , 0 , 0 , 0 , 0 , 1 , 1 , 1 } , "dev": []string{ "alchemy" , "crane" } }
	if status , reply = send( t , owner , "/api/admin/games/" + id + "/edit" , edit ); status != 200 { t.Fatalf( "edit: %d %v" , status , reply ) }
	if status , reply = send( t , mover , base + "/act" , fiber.Map{ "type": "play_card" , "card": "alchemy" , "dice": []int{ 2 , 1 } } ); status != 200 { t.Fatalf( "alchemy: %d %v" , status , reply ) }
	if status , reply = send( t , mover , base + "/act" , fiber.Map{ "type": "roll" } ); status != 200 { t.Fatalf( "roll: %d %v" , status , reply ) }
	view = viewOf( reply )
	if dice := view[ "dice" ].([]any); dice[ 0 ] != float64( 2 ) || dice[ 1 ] != float64( 1 ) { t.Errorf( "dice %v" , dice ) }
	if status , reply = send( t , mover , base + "/act" , fiber.Map{ "type": "improve" , "track": "science" } ); status != 200 { t.Fatalf( "improve: %d %v" , status , reply ) }
	if levels := viewOf( reply )[ "players" ].([]any)[ first ].( map[ string ]any )[ "levels" ].([]any); levels[ 0 ] != float64( 1 ) { t.Errorf( "levels %v" , levels ) }
	if status , _ = send( t , mover , base + "/act" , fiber.Map{ "type": "improve" , "track": "alchemy" } ); status != 400 { t.Errorf( "unknown track: %d" , status ) }
}

// Cities & Knights goes with some scenarios, to their own points; a pairing
// that does not work is refused with the reason Clash gives.
func TestCreateCombinations( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for id , points := range engine.CitiesScenarios {
		more := 1
		// An Explorers & Pirates scenario has no harbor masters award.
		if engine.ExplorersScenario( id ) { more = 0 }
		for _ , seats := range []int{ 4 , 6 } {
			if seats > engine.ScenarioMaxSeats( id ) { continue }
			status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": id , "scenarios": []string{ id } , "cities": true , "ports": true , "max_players": seats } )
			if status != 201 { t.Fatalf( "%s: %d %v" , id , status , reply ) }
			options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
			if options[ "cities" ] != true || len( options[ "scenarios" ].( []any ) ) != 1 || options[ "scenarios" ].( []any )[ 0 ] != id || options[ "win_points" ] != float64( points + more ) { t.Errorf( "%s for %d: %v" , id , seats , options ) }
		}
	}
	for _ , body := range []fiber.Map{
		{ "scenarios": []string{ "fishing" , "explorers_and_pirates" } , "cities": true } , { "scenarios": []string{ "land_ho" } , "cities": true , "duel": true , "max_players": 2 } ,
		{ "scenarios": []string{ "rivers" } , "cities": true , "fixed": true } , { "scenarios": []string{ "rivers" } , "cities": true , "sea": "islets" } ,
		{ "scenarios": []string{ "rivers" } , "cities": true , "events": true } , { "scenarios": []string{ "rivers" } , "cities": true , "building": true , "max_players": 6 } ,
		{ "scenarios": []string{ "rivers" } , "cities": true , "duel": true , "max_players": 2 } ,
	} {
		body[ "name" ] = "T"
		if status , reply := send( t , alice , "/api/games" , body ); status != 400 { t.Errorf( "%v: %d %v" , body , status , reply ) }
	}
}

// Fishing on Catan or Rivers of Catan on a sea map, to the map's own points,
// Traders & Barbarians to 3 more, Merchant Trains to 2 more, and Barbarian
// Attack to 2 more on corsairs and works; a game of each starts. No
// other scenario goes to sea, and no map takes a third expansion.
func TestCreateScenariosAtSea( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	fishing , commerce , trains , rivers := []string{ "fishing" } , []string{ "commerce" } , []string{ "trains" } , []string{ "rivers" }
	barbarians := []string{ "barbarians" }
	type pick struct{ sea , scenario string ; more int }
	picks := []pick{}
	for _ , sea := range engine.SeaScenarios[ "fishing" ] { picks = append( picks , pick{ sea , "fishing" , 0 } ) }
	for _ , sea := range engine.SeaScenarios[ "commerce" ] { picks = append( picks , pick{ sea , "commerce" , 3 } ) }
	for _ , sea := range engine.SeaScenarios[ "trains" ] { picks = append( picks , pick{ sea , "trains" , 2 } ) }
	for _ , sea := range engine.SeaScenarios[ "rivers" ] { picks = append( picks , pick{ sea , "rivers" , 0 } ) }
	for _ , sea := range engine.SeaScenarios[ "barbarians" ] { picks = append( picks , pick{ sea , "barbarians" , map[ string ]int{ "corsairs": 2 , "works": 2 }[ sea ] } ) }
	for _ , one := range picks {
		sea := one.sea
		status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "T" , "sea": sea , "scenarios": []string{ one.scenario } } )
		if status != 201 { t.Fatalf( "%s: %d %v" , sea , status , reply ) }
		options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
		want := engine.UsualPoints( engine.Options{ Sea: sea } ) + one.more
		if options[ "sea" ] != sea || !reflect.DeepEqual( options[ "scenarios" ] , []any{ one.scenario } ) || options[ "win_points" ] != float64( want ) { t.Errorf( "%s: %v" , sea , options ) }
		base := "/api/games/" + gameIDOf( reply )
		if status , reply = send( t , alice , base + "/bots/add" , fiber.Map{} ); status != 200 && status != 201 { t.Fatalf( "bot: %d %v" , status , reply ) }
		if status , reply = send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "%s start: %d %v" , sea , status , reply ) }
	}
	for _ , body := range []fiber.Map{
		{ "sea": "corsairs" , "scenarios": fishing } , { "sea": "islets" , "scenarios": fishing , "cities": true } ,
		{ "sea": "works" , "scenarios": rivers } , { "sea": "archipelago" , "scenarios": rivers } , { "sea": "islets" , "scenarios": rivers , "cities": true } , { "sea": "archipelago" , "scenarios": barbarians } , { "sea": "weavers" , "scenarios": barbarians } , { "sea": "islets" , "scenarios": barbarians , "cities": true } , { "sea": "islets" , "scenarios": []string{ "fishing" , "rivers" } } ,
		{ "sea": "mist" , "scenarios": commerce } , { "sea": "islets" , "scenarios": commerce , "cities": true } ,
		{ "sea": "islets" , "scenarios": []string{ "fishing" , "commerce" } } ,
		{ "sea": "mist" , "scenarios": trains } , { "sea": "works" , "scenarios": trains } , { "sea": "islets" , "scenarios": trains , "cities": true } ,
	} {
		body[ "name" ] = "T"
		if status , reply := send( t , alice , "/api/games" , body ); status != 400 { t.Errorf( "%v: %d %v" , body , status , reply ) }
	}
}

// Two scenarios together, or all five, whichever is named first, to the pair's own points;
// and a game of every set starts.
func TestCreateScenarioPairs( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for _ , set := range engine.ScenarioSets {
		points := set.Points
		backwards := slices.Clone( set.Scenarios )
		slices.Reverse( backwards )
		names := []any{}
		for _ , id := range set.Scenarios { names = append( names , id ) }
		for _ , body := range []fiber.Map{ { "scenarios": set.Scenarios } , { "scenarios": backwards , "ports": true , "board": "huge" } } {
			body[ "name" ] = "Pair"
			status , reply := send( t , alice , "/api/games" , body )
			if status != 201 { t.Fatalf( "%v: %d %v" , body , status , reply ) }
			options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
			// An Explorers & Pirates scenario has no harbor masters award.
			voyage := slices.ContainsFunc( set.Scenarios , engine.ExplorersScenario )
			want := points
			if body[ "ports" ] == true && !set.Ports && !voyage { want++ }
			if options[ "ports" ] != ( ( body[ "ports" ] == true && !voyage ) || set.Ports ) { t.Errorf( "%v ports: %v" , body , options ) }
			if !reflect.DeepEqual( options[ "scenarios" ] , names ) || options[ "board" ] != "standard" || options[ "win_points" ] != float64( want ) { t.Errorf( "%v: %v" , body , options ) }
			base := "/api/games/" + gameIDOf( reply )
			for i := 0; i < 3; i++ {
				if status , reply = send( t , alice , base + "/bots/add" , fiber.Map{} ); status != 200 && status != 201 { t.Fatalf( "bot: %d %v" , status , reply ) }
			}
			if status , reply = send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "%v start: %d %v" , body , status , reply ) }
		}
	}
	for _ , body := range []fiber.Map{
		{ "scenarios": []string{ "rivers" , "rivers" } } , { "scenarios": []string{ "rivers" , "islands" } } , { "scenarios": []string{ "rivers" , "land_ho" } } ,
		{ "scenarios": []string{ "rivers" , "trains" } , "max_players": 5 } , { "scenarios": []string{ "rivers" , "trains" } , "cities": true } ,
		{ "scenarios": []string{ "rivers" , "trains" } , "duel": true , "max_players": 2 } , { "scenarios": []string{ "rivers" , "trains" } , "sea": "islets" } ,
		{ "scenarios": []string{ "rivers" , "trains" } , "fixed": true } , { "scenarios": []string{ "fishing" , "rivers" , "trains" } } ,
		{ "scenarios": []string{ "fishing" , "rivers" , "trains" , "barbarians" , "commerce" } , "cities": true } ,
	} {
		body[ "name" ] = "T"
		if status , reply := send( t , alice , "/api/games" , body ); status != 400 { t.Errorf( "%v: %d %v" , body , status , reply ) }
	}
}

// Catan for Two is for two seats, on the base island or one of its scenarios.
func TestCreateDuel( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for _ , scenario := range []string{ "" , "fishing" , "rivers" , "trains" , "barbarians" , "commerce" } {
		body := fiber.Map{ "name": "Duel" , "duel": true , "max_players": 2 , "board": "huge" , "events": true }
		if scenario != "" { body[ "scenarios" ] = []string{ scenario } }
		status , reply := send( t , alice , "/api/games" , body )
		if status != 201 { t.Fatalf( "%q: %d %v" , scenario , status , reply ) }
		options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
		if options[ "duel" ] != true || options[ "board" ] != "standard" { t.Errorf( "%q: %v" , scenario , options ) }
	}
	status , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Duel" , "duel": true , "max_players": 2 , "cities": true } )
	if status != 201 { t.Fatalf( "cities: %d %v" , status , reply ) }
	options := reply[ "game" ].( map[ string ]any )[ "options" ].( map[ string ]any )
	if options[ "duel" ] != true || options[ "cities" ] != true || options[ "win_points" ] != float64( 13 ) { t.Errorf( "cities: %v" , options ) }
	for name , body := range map[ string ]fiber.Map{
		"three seats": { "name": "T" , "duel": true , "max_players": 3 },
		"a sea map":   { "name": "T" , "duel": true , "max_players": 2 , "sea": "islets" },
		"cities and a scenario": { "name": "T" , "duel": true , "max_players": 2 , "cities": true , "scenarios": []string{ "fishing" } },
		"fixed":       { "name": "T" , "duel": true , "max_players": 2 , "fixed": true },
		"land_ho":     { "name": "T" , "duel": true , "max_players": 2 , "scenarios": []string{ "land_ho" } },
	} {
		if status , reply := send( t , alice , "/api/games" , body ); status != 400 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
}
