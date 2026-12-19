package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// riversGame is a new Rivers of Catan game in its setup.
func riversGame( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioRivers } } )
	return
}

// riversMain is riversGame past setup with an empty board, seat 0 in its
// main phase.
func riversMain( n int ) ( state *State , rng *rand.Rand ) {
	state , rng = riversGame( n )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// T-8.1: the rivers in their places, no desert, the swamps without numbers,
// the 2 on the 12's hex and the robber on a swamp.
func TestRiversBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		board := NewRiversBoard( rand.New( rand.NewPCG( seed , 8 ) ) , 4 )
		if len( board.Hexes ) != 19 { t.Fatalf( "%d hexes" , len( board.Hexes ) ) }
		terrains := map[ string ]int{}
		rivers , numbers , twos := 0 , 0 , 0
		for i , hex := range board.Hexes {
			terrains[ hex.Terrain ]++
			if hex.River { rivers++ }
			if hex.Terrain == Swamp && ( hex.Number != 0 || !hex.River ) { t.Errorf( "swamp %d: number %d river %v" , i , hex.Number , hex.River ) }
			if hex.Terrain != Swamp && hex.Number == 0 { t.Errorf( "hex %d (%s) has no number" , i , hex.Terrain ) }
			if hex.Number > 0 { numbers++ }
			if hex.Number == 2 { t.Errorf( "a 2 disc dealt on its own" ) }
			if hex.Second != 0 {
				twos++
				if hex.Number != 12 || hex.Second != 2 { t.Errorf( "hex %d numbers %d and %d" , i , hex.Number , hex.Second ) }
			}
		}
		want := map[ string ]int{ Forest: 4 , Pasture: 3 , Fields: 4 , Hills: 3 , Mountains: 3 , Swamp: 2 }
		for name , count := range want {
			if terrains[ name ] != count { t.Errorf( "seed %d: %d %s, want %d" , seed , terrains[ name ] , name , count ) }
		}
		if terrains[ Desert ] != 0 || rivers != 7 || numbers != 17 || twos != 1 { t.Errorf( "seed %d: desert %d rivers %d numbers %d twos %d" , seed , terrains[ Desert ] , rivers , numbers , twos ) }
		if board.Hexes[ board.Robber ].Terrain != Swamp { t.Errorf( "robber on %s" , board.Hexes[ board.Robber ].Terrain ) }
		if len( board.Harbors ) != 9 { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
		// Seven bridge sites, one where the river leaves each river hex.
		seen := map[ int ]bool{}
		for _ , edge := range board.Bridges {
			if seen[ edge ] || edge < 0 { t.Fatalf( "bridge sites %v" , board.Bridges ) }
			seen[ edge ] = true
			if !board.onRiver( board.Edges[ edge ].Hexes ) { t.Errorf( "bridge site %d is off the river" , edge ) }
		}
		if len( seen ) != 7 { t.Errorf( "%d bridge sites" , len( seen ) ) }
	}
}

// The scenario takes a base board, or the larger one past four seats, and
// plays to 10.
func TestRiversOptions( t *testing.T ) {
	base := Options{ Board: BoardLarge , Scenarios: []string{ ScenarioRivers } }
	if got := base.Normalize( 4 ); !got.Plays( ScenarioRivers ) || got.Board != BoardStandard || got.WinPoints != 10 { t.Errorf( "4 seats: %+v" , got ) }
	for _ , options := range []Options{
		{ Board: BoardStandard , Scenarios: []string{ ScenarioRivers } , Sea: "islets" } ,
		{ Board: BoardStandard , Scenarios: []string{ ScenarioRivers } , Fixed: true } ,
		{ Board: BoardStandard , Scenarios: []string{ "nowhere" } } ,
	} {
		if got := options.Normalize( 4 ); len( got.Scenarios ) > 0 { t.Errorf( "%+v kept scenarios %q" , options , got.Scenarios ) }
	}
	if got := base.Normalize( 5 ); !got.Plays( ScenarioRivers ) || got.Board != BoardLarge { t.Errorf( "5 seats: %+v" , got ) }
	state , _ := riversGame( 3 )
	if !state.GoldOn || state.Players[ 2 ].Bridges != PiecesBridges || state.Board.Hexes[ state.Board.Robber ].Terrain != Swamp { t.Errorf( "start: gold %v bridges %d" , state.GoldOn , state.Players[ 2 ].Bridges ) }
	plain , _ := newGame( 3 )
	if plain.GoldOn || plain.Players[ 0 ].Bridges != 0 || len( plain.Board.Bridges ) != 0 { t.Error( "rivers pieces in a base game" ) }
}

// T-8.2: no road on a bridge site; a settlement or road on a river hex pays 1.
func TestRiversSetupGold( t *testing.T ) {
	state , rng := riversGame( 3 )
	board := &state.Board
	// A corner on a river hex with a bridge site and an ordinary river side.
	vertex := -1
	for v , corner := range board.Vertices {
		if !board.onRiver( corner.Hexes ) || !board.clearSpot( v ) { continue }
		site , plain := false , false
		for _ , e := range corner.Edges {
			if board.bridgeSite( e ) { site = true } else if board.onRiver( board.Edges[ e ].Hexes ) { plain = true }
		}
		if site && plain {
			vertex = v
			break
		}
	}
	if vertex < 0 { t.Fatal( "no corner beside a bridge site" ) }
	seat := state.Actor
	apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: vertex } )
	if state.Players[ seat ].Gold != RiverGold { t.Fatalf( "settlement on the river paid %d" , state.Players[ seat ].Gold ) }
	roads := state.ViewFor( seat ).Legal.Roads
	for _ , e := range board.Vertices[ vertex ].Edges {
		if board.bridgeSite( e ) {
			if has( roads , e ) { t.Errorf( "bridge site %d offered for a road" , e ) }
			refused( t , state , rng , seat , Action{ Type: ActBuildRoad , Edge: e } )
		}
	}
	for _ , e := range roads {
		if board.onRiver( board.Edges[ e ].Hexes ) {
			apply( t , state , rng , seat , Action{ Type: ActBuildRoad , Edge: e } )
			break
		}
	}
	if state.Players[ seat ].Gold != 2 * RiverGold { t.Fatalf( "road on the river: gold %d" , state.Players[ seat ].Gold ) }
	// A settlement away from the rivers pays nothing.
	next := state.Actor
	for _ , spot := range state.ViewFor( next ).Legal.Settlements {
		if !board.onRiver( board.Vertices[ spot ].Hexes ) {
			apply( t , state , rng , next , Action{ Type: ActBuildSettlement , Vertex: spot } )
			break
		}
	}
	if state.Players[ next ].Gold != 0 { t.Errorf( "dry settlement paid %d" , state.Players[ next ].Gold ) }
	playSetup( t , state , rng )
	for _ , edge := range board.Bridges {
		if board.Edges[ edge ].Owner >= 0 { t.Errorf( "a road on bridge site %d" , edge ) }
	}
}

// The hex with the 12 produces on a 2 as well (T-8.1); a swamp never does.
func TestRiversSecondNumber( t *testing.T ) {
	state , _ := riversMain( 3 )
	twelve := -1
	for i , hex := range state.Board.Hexes {
		if hex.Second == 2 { twelve = i }
	}
	if twelve < 0 { t.Fatal( "no hex with a second number" ) }
	if state.Board.Robber == twelve { state.Board.Robber = -1 }
	settle( state , 1 , state.Board.Hexes[ twelve ].Vertices[ 0 ] , false )
	resource := terrainResource[ state.Board.Hexes[ twelve ].Terrain ]
	for _ , sum := range []int{ 2 , 12 } {
		before := state.Players[ 1 ].Hand[ resource ]
		state.produce( sum )
		if state.Players[ 1 ].Hand[ resource ] != before + 1 { t.Errorf( "a %d paid %d" , sum , state.Players[ 1 ].Hand[ resource ] - before ) }
	}
	if state.Board.Hexes[ twelve ].pips() != 2 { t.Errorf( "pips %d" , state.Board.Hexes[ twelve ].pips() ) }
}

// T-8.5: the most gold, alone, holds the Wealthiest tile; everyone tied for
// the least holds a Poor tile.
func TestRiversWealth( t *testing.T ) {
	state , _ := riversMain( 3 )
	for seat := range state.Players {
		if rich , poor := state.wealth( seat ); rich || !poor || state.Points( seat , true ) != -PoorWorth { t.Errorf( "all at 0: seat %d rich %v poor %v points %d" , seat , rich , poor , state.Points( seat , true ) ) }
	}
	state.Players[ 0 ].Gold , state.Players[ 1 ].Gold , state.Players[ 2 ].Gold = 5 , 2 , 2
	if state.Points( 0 , true ) != WealthiestWorth || state.Points( 1 , true ) != -PoorWorth || state.Points( 2 , true ) != -PoorWorth { t.Errorf( "points %d %d %d" , state.Points( 0 , true ) , state.Points( 1 , true ) , state.Points( 2 , true ) ) }
	state.Players[ 1 ].Gold = 5
	view := state.ViewFor( 2 )
	if view.Players[ 0 ].Wealthiest || view.Players[ 1 ].Wealthiest || !view.Players[ 2 ].Poor || view.Players[ 0 ].Poor { t.Errorf( "tie for most: %+v" , view.Players ) }
	if state.Points( 0 , true ) != 0 { t.Errorf( "tied for most: %d points" , state.Points( 0 , true ) ) }
	plain , _ := mainGame( 3 )
	if plain.Points( 0 , true ) != 0 { t.Error( "wealth tiles in a base game" ) }
}

// T-8.3: a bridge goes on an open bridge site joined to the builder, costs 2
// brick and a wood, pays 3 gold and counts as a road.
func TestBuildBridge( t *testing.T ) {
	state , rng := riversMain( 3 )
	board := &state.Board
	site := board.Bridges[ 0 ]
	a , b := board.Edges[ site ].A , board.Edges[ site ].B
	state.Players[ 0 ].Hand = Res{ 2 , 4 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } ) // not joined
	// A road into the far end of the site, off the river where it can be.
	var into int = -1
	for _ , e := range board.Vertices[ a ].Edges {
		if e != site && !board.bridgeSite( e ) { into = e }
	}
	if into < 0 { t.Fatal( "no road beside the site" ) }
	road( state , 0 , into )
	plain := -1
	for e := range board.Edges {
		if !board.bridgeSite( e ) && board.Edges[ e ].Owner < 0 && e != into { plain = e }
	}
	refused( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: plain } ) // not a site
	view := state.ViewFor( 0 )
	if !has( view.Legal.Bridges , site ) || !view.Legal.CanBridge { t.Fatalf( "legal bridges %v can %v" , view.Legal.Bridges , view.Legal.CanBridge ) }
	refused( t , state , rng , 1 , Action{ Type: ActBuildBridge , Edge: site } ) // not their turn
	apply( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
	player := state.Players[ 0 ]
	if player.Hand != ( Res{ 1 , 2 } ) || player.Gold != BridgeGold || player.Bridges != PiecesBridges - 1 || board.Edges[ site ].Kind != KindBridge {
		t.Fatalf( "after the bridge: hand %v gold %d bridges %d kind %q" , player.Hand , player.Gold , player.Bridges , board.Edges[ site ].Kind )
	}
	if state.Players[ 0 ].RoadLength != 2 { t.Errorf( "route %d, want 2 with the bridge" , state.Players[ 0 ].RoadLength ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } ) // taken
	// A road joins on across the bridge.
	beyond := -1
	for _ , e := range board.Vertices[ b ].Edges {
		if e != site && state.roadSpot( 0 , e , -1 ) { beyond = e }
	}
	if beyond < 0 { t.Fatal( "no road on from the bridge" ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: beyond } )
	// Bridges are not built in the road building card's phase, nor without
	// bridges left.
	state.Phase , state.FreeRoads = PhaseRoadBuilding , 2
	refused( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: board.Bridges[ 1 ] } )
	state.Phase , state.FreeRoads = PhaseMain , 0
	state.Players[ 0 ].Bridges = 0
	if state.ViewFor( 0 ).Legal.CanBridge { t.Error( "CanBridge with no bridges left" ) }
	// No bridges in a base game.
	base , rng2 := mainGame( 3 )
	base.Players[ 0 ].Hand = Res{ 2 , 4 }
	refused( t , base , rng2 , 0 , Action{ Type: ActBuildBridge , Edge: 0 } )
}

// A rival's building on the near end stops a bridge, as it stops a road.
func TestBridgePastRival( t *testing.T ) {
	state , rng := riversMain( 3 )
	board := &state.Board
	site := board.Bridges[ 0 ]
	a := board.Edges[ site ].A
	into := -1
	for _ , e := range board.Vertices[ a ].Edges {
		if e != site && !board.bridgeSite( e ) { into = e }
	}
	road( state , 0 , into )
	settle( state , 1 , a , false )
	state.Players[ 0 ].Hand = Res{ 1 , 2 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
}

// Bot games of Rivers of Catan finish, with gold changing hands only by the
// rules and bridges built now and then.
func TestRiversBotGames( t *testing.T ) {
	bridges := 0
	for seed := uint64( 1 ); seed <= 10; seed++ {
		rng := rand.New( rand.NewPCG( seed , 88 ) )
		seats := 3 + int( seed % 2 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioRivers } , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			for _ , player := range state.Players {
				if player.Gold < 0 || player.Bridges < 0 { t.Fatalf( "seed %d: gold %d bridges %d" , seed , player.Gold , player.Bridges ) }
			}
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		for _ , edge := range state.Board.Edges {
			if edge.Kind == KindBridge { bridges++ }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
	}
	if bridges == 0 { t.Error( "no bot ever built a bridge" ) }
	t.Logf( "%d bridges in 10 games" , bridges )
}
