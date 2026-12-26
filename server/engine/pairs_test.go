package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// pairKeys is the two scenarios of every pair with an island of its own.
func pairKeys() ( keys [][ 2 ]string ) {
	for _ , set := range ScenarioSets {
		if len( set.Scenarios ) == 2 && ( Options{ Scenarios: set.Scenarios } ).voyage() == "" { keys = append( keys , [ 2 ]string{ set.Scenarios[ 0 ] , set.Scenarios[ 1 ] } ) }
	}
	return
}

// pairMain is a four seat game of a pair past setup with an empty board, seat
// 0 in its main phase.
func pairMain( one string , two string ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( 4 ) , Options{ Scenarios: []string{ one , two } , Board: BoardStandard } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// landOf is the hex of this terrain.
func landOf( t *testing.T , state *State , terrain string ) ( index int ) {
	t.Helper()
	index = -1
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == terrain { index = i }
	}
	if index < 0 { t.Fatalf( "no %s" , terrain ) }
	return
}

// X-0.1: ten pairs, each with a board and its own points, whichever scenario
// is named first.
func TestPairOptions( t *testing.T ) {
	if len( pairKeys() ) != 10 { t.Fatalf( "%d pairs" , len( pairKeys() ) ) }
	for _ , set := range ScenarioSets {
		if len( set.Scenarios ) != 2 { continue }
		if _ , found := pairPlans[ setKey( set.Scenarios... ) ]; !found && ( Options{ Scenarios: set.Scenarios } ).voyage() == "" { t.Errorf( "%v has no board" , set.Scenarios ) }
		turned := []string{ set.Scenarios[ 1 ] , set.Scenarios[ 0 ] }
		for _ , options := range []Options{ { Scenarios: set.Scenarios } , { Scenarios: turned , Board: BoardStandard } } {
			if reason := Clash( options , 4 ); reason != "" { t.Errorf( "%v: %s" , set.Scenarios , reason ) }
			if points := UsualPoints( options ); points != set.Points { t.Errorf( "%v usually to %d" , set.Scenarios , points ) }
			got := options.Normalize( 4 )
			if !slices.Equal( got.Scenarios , set.Scenarios ) || got.WinPoints != set.Points { t.Errorf( "%v became %v to %d" , set.Scenarios , got.Scenarios , got.WinPoints ) }
		}
		// Normalize leaves the list it was given as it was.
		if turned[ 0 ] != set.Scenarios[ 1 ] { t.Errorf( "%v put in order in place" , turned ) }
	}
	for name , test := range map[ string ]struct {
		options Options
		seats   int
		left    []string
	}{
		"twice the same": { Options{ Scenarios: []string{ ScenarioRivers , ScenarioRivers } } , 4 , []string{ ScenarioRivers } },
		"a voyage":       { Options{ Scenarios: []string{ ScenarioRivers , ScenarioLandHo } } , 4 , []string{ ScenarioRivers } },
		"five players":   { Options{ Scenarios: []string{ ScenarioRivers , ScenarioFishing } } , 5 , []string{ ScenarioFishing } },
		"cities":         { Options{ Scenarios: []string{ ScenarioRivers , ScenarioFishing } , Cities: true } , 4 , []string{ ScenarioFishing } },
		"a sea map":      { Options{ Scenarios: []string{ ScenarioRivers , ScenarioFishing } , Sea: "islets" } , 4 , []string{ ScenarioFishing } },
		"a duel":         { Options{ Scenarios: []string{ ScenarioRivers , ScenarioFishing } , Duel: true } , 2 , []string{ ScenarioFishing , ScenarioRivers } },
		"three":          { Options{ Scenarios: []string{ ScenarioTrains , ScenarioRivers , ScenarioFishing } } , 4 , []string{ ScenarioFishing } },
	} {
		test.options.Board = BoardStandard
		if Clash( test.options , test.seats ) == "" { t.Errorf( "%s: allowed" , name ) }
		got := test.options.Normalize( test.seats )
		if !slices.Equal( got.Scenarios , test.left ) || got.Duel { t.Errorf( "%s: %+v" , name , got ) }
	}
}

// X-1 to X-10: what every island is made of, its numbers, and its harbors.
func TestPairBoards( t *testing.T ) {
	want := map[ [ 2 ]string ]map[ string ]int{
		{ ScenarioFishing , ScenarioRivers }:      { Hills: 3 , Forest: 4 , Pasture: 3 , Fields: 4 , Mountains: 3 , Swamp: 2 },
		{ ScenarioFishing , ScenarioTrains }:      { Hills: 3 , Forest: 3 , Pasture: 4 , Fields: 4 , Mountains: 3 , Lake: 1 , WateringHole: 1 },
		{ ScenarioFishing , ScenarioBarbarians }:  { Hills: 3 , Forest: 3 , Pasture: 4 , Fields: 4 , Mountains: 3 , Desert: 1 , CastleHex: 1 },
		{ ScenarioFishing , ScenarioCommerce }:    { Hills: 3 , Forest: 4 , Pasture: 3 , Fields: 3 , Mountains: 3 , Quarry: 1 , Palace: 1 , Glassworks: 1 },
		{ ScenarioRivers , ScenarioTrains }:       { Hills: 3 , Forest: 4 , Pasture: 3 , Fields: 3 , Mountains: 3 , Swamp: 2 , WateringHole: 1 },
		{ ScenarioRivers , ScenarioBarbarians }:   { Hills: 3 , Forest: 3 , Pasture: 3 , Fields: 4 , Mountains: 3 , Swamp: 2 , CastleHex: 1 },
		{ ScenarioRivers , ScenarioCommerce }:     { Hills: 3 , Forest: 3 , Pasture: 2 , Fields: 3 , Mountains: 3 , Swamp: 2 , Quarry: 1 , Palace: 1 , Glassworks: 1 },
		{ ScenarioTrains , ScenarioBarbarians }:   { Hills: 3 , Forest: 3 , Pasture: 4 , Fields: 4 , Mountains: 3 , WateringHole: 1 , CastleHex: 1 },
		{ ScenarioTrains , ScenarioCommerce }:     { Hills: 2 , Forest: 3 , Pasture: 3 , Fields: 4 , Mountains: 3 , WateringHole: 1 , Quarry: 1 , Palace: 1 , Glassworks: 1 },
		{ ScenarioBarbarians , ScenarioCommerce }: { Hills: 3 , Forest: 2 , Pasture: 3 , Fields: 4 , Mountains: 3 , CastleHex: 1 , Quarry: 1 , Palace: 1 , Glassworks: 1 },
	}
	// The numbers that share a hex, and the pairs whose numbers leave the 2
	// and the 12 out.
	shared := map[ [ 2 ]string ]map[ int ]int{
		{ ScenarioFishing , ScenarioRivers }:    { 2: 12 },
		{ ScenarioFishing , ScenarioTrains }:    { 12: 2 },
		{ ScenarioRivers , ScenarioTrains }:     { 2: 3 , 12: 3 },
		{ ScenarioRivers , ScenarioBarbarians }: { 2: 12 },
		{ ScenarioRivers , ScenarioCommerce }:   { 2: 12 },
	}
	for _ , pair := range pairKeys() {
		for seed := uint64( 1 ); seed <= 30; seed++ {
			board := NewPairBoard( rand.New( rand.NewPCG( seed , 21 ) ) , setKey( pair[ : ]... ) )
			name := fmt.Sprintf( "%v seed %d" , pair , seed )
			counted( t , &board , want[ pair ] )
			numbers , near := []int{} , board.neighbors()
			for i , hex := range board.Hexes {
				_ , produces := terrainResource[ hex.source() ]
				if produces != ( hex.Number > 0 ) { t.Errorf( "%s: %s has number %d" , name , hex.Terrain , hex.Number ) }
				if hex.Number > 0 { numbers = append( numbers , hex.Number ) }
				if hex.Second > 0 {
					numbers = append( numbers , hex.Second )
					if shared[ pair ][ hex.Second ] != hex.Number { t.Errorf( "%s: %d and %d share a hex" , name , hex.Second , hex.Number ) }
				}
				for _ , other := range near[ i ] {
					if red := []int{ 6 , 8 }; has( red , hex.Number ) && has( red , board.Hexes[ other ].Number ) { t.Errorf( "%s: red numbers side by side" , name ) }
				}
			}
			slices.Sort( numbers )
			expect := append( []int{} , standardLayout.numbers... )
			if pair == [ 2 ]string{ ScenarioFishing , ScenarioCommerce } { expect = append( []int{} , commerceSmall.discs... ) }
			if plan := pairPlans[ setKey( pair[ : ]... ) ]; plan.set != nil {
				expect = []int{}
				for _ , number := range plan.set { if number > 0 { expect = append( expect , number ) } }
			}
			slices.Sort( expect )
			if !sameInts( numbers , expect ) { t.Errorf( "%s: numbers %v, want %v" , name , numbers , expect ) }
			// No two harbors on a corner, none on a closed side or a ground.
			if len( board.Harbors ) != 9 { t.Errorf( "%s: %d harbors" , name , len( board.Harbors ) ) }
			corners := map[ int ]int{}
			for _ , harbor := range board.Harbors {
				edge := board.Edges[ harbor.Edge ]
				corners[ edge.A ]++
				corners[ edge.B ]++
				if board.closedSide( harbor.Edge ) { t.Errorf( "%s: a harbor on a closed side" , name ) }
				for _ , ground := range board.Grounds {
					if has( ground.Vertices , edge.A ) && has( ground.Vertices , edge.B ) { t.Errorf( "%s: a harbor on a ground" , name ) }
				}
			}
			for corner , count := range corners {
				if count > 1 { t.Errorf( "%s: %d harbors on corner %d" , name , count , corner ) }
			}
			if grounds := len( board.Grounds ); ( pair[ 0 ] == ScenarioFishing ) != ( grounds == 6 ) { t.Errorf( "%s: %d grounds" , name , grounds ) }
			for _ , ground := range board.Grounds {
				if len( ground.Vertices ) != 3 { t.Errorf( "%s: ground %+v" , name , ground ) }
				for _ , vertex := range ground.Vertices {
					if board.closedCorner( vertex ) { t.Errorf( "%s: a ground on a closed corner" , name ) }
				}
			}
			// Both rivers run hex to hex into the sea, apart from each other.
			if options := ( Options{ Scenarios: []string{ pair[ 0 ] , pair[ 1 ] } } ); options.Plays( ScenarioRivers ) {
				mouths := 0
				for _ , edge := range board.Bridges {
					if edge < 0 { t.Fatalf( "%s: bridge sites %v" , name , board.Bridges ) }
					if len( board.Edges[ edge ].Hexes ) == 1 { mouths++ }
				}
				joins := 0
				for i , hex := range board.Hexes {
					for _ , other := range near[ i ] {
						if hex.River && board.Hexes[ other ].River { joins++ }
					}
				}
				// Five sides within the strips, each seen from both hexes.
				if len( board.Bridges ) != 7 || mouths != 2 || joins != 10 { t.Errorf( "%s: %d sites, %d mouths, %d river hexes side by side" , name , len( board.Bridges ) , mouths , joins ) }
			}
		}
	}
}

// X-5: the lake lies beside the oasis. X-2: two places to start a train.
func TestPairOasis( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		board := NewPairBoard( rand.New( rand.NewPCG( seed , 22 ) ) , setKey( ScenarioFishing , ScenarioTrains ) )
		lake := -1
		for i , hex := range board.Hexes { if hex.Terrain == Lake { lake = i } }
		if !has( board.neighbors()[ middleHex ] , lake ) { t.Errorf( "seed %d: lake on %d" , seed , lake ) }
	}
	for pair , starts := range map[ [ 2 ]string ]int{ { ScenarioTrains , ScenarioBarbarians }: 2 , { ScenarioRivers , ScenarioTrains }: 3 , { ScenarioTrains , ScenarioCommerce }: 3 } {
		if state , _ := pairMain( pair[ 0 ] , pair[ 1 ] ); len( state.Trains.Starts ) != starts { t.Errorf( "%v: starts %v" , pair , state.Trains.Starts ) }
	}
}

// X-4: 2 fish move a knight up to 5 sides, at any time of the turn, and it may
// still march; a road beside a conquered hex is refused even for fish; a
// conquered building gets none.
func TestFishWithSiege( t *testing.T ) {
	state , rng := pairMain( ScenarioFishing , ScenarioBarbarians )
	state.placeLance( 0 , state.freeSides( true )[ 0 ] )
	from := state.Siege.Knights[ 0 ].Edge
	_ , far := state.marchSpots( from )
	state.Players[ 0 ].Fish = []int{ 2 , 2 }
	legal := state.ViewFor( 0 ).Legal
	if !contains( legal.FishBuys , FishMarch ) || contains( legal.FishBuys , FishRobber ) || len( legal.FishMarches ) != 1 { t.Fatalf( "legal %v %v" , legal.FishBuys , legal.FishMarches ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } ); err == nil { t.Error( "drove off a bandit there is none of" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishMarch , From: from , Edge: from } ); err == nil { t.Error( "moved a knight nowhere" ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishMarch , From: from , Edge: far[ 0 ] } )
	if state.Siege.Knights[ 0 ].Edge != far[ 0 ] || state.Siege.Marching || len( state.marches( 0 ) ) != 1 { t.Errorf( "siege %+v" , state.Siege ) }
	near , _ := state.marchSpots( far[ 0 ] )
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: far[ 0 ] , Edge: near[ 0 ] } )
	// Marching ends the rest of the turn, but not the help of fish.
	if buys := state.ViewFor( 0 ).Legal.FishBuys; !sameStrings( buys , []string{ FishMarch } ) { t.Errorf( "buys while marching: %v" , buys ) }
	near , _ = state.marchSpots( near[ 0 ] )
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishMarch , From: state.Siege.Knights[ 0 ].Edge , Edge: near[ 0 ] } )
	if len( state.marches( 0 ) ) != 0 { t.Error( "a knight that marched may march again after fish moved it" ) }

	state , rng = pairMain( ScenarioFishing , ScenarioBarbarians )
	hex := hexNumbered( t , state , 3 )
	corner := state.Board.Hexes[ hex ].Vertices[ 5 ]
	settle( state , 0 , corner , false )
	state.Siege.Camps[ hex ] = SiegeFull
	state.Players[ 0 ].Fish = []int{ 3 , 3 }
	side := -1
	for _ , edge := range state.Board.Vertices[ corner ].Edges { if has( state.Board.Edges[ edge ].Hexes , hex ) { side = edge } }
	if err := Apply( state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: side } ); err == nil { t.Error( "a road beside a conquered hex" ) }
	state.Board.Grounds = []Ground{ { Number: 4 , Vertices: []int{ corner } } }
	held := len( state.Players[ 0 ].Fish )
	state.produceFish( rng , 4 )
	if got := len( state.Players[ 0 ].Fish ); state.fallen( corner ) && got != held { t.Error( "a conquered settlement fished" ) }
	state.Siege.Camps[ hex ] = 0
	state.produceFish( rng , 4 )
	if len( state.Players[ 0 ].Fish ) == held && state.Fishing.Boot != 0 { t.Error( "a free settlement did not fish" ) }
}

// X-4: a card bought with fish is Barbarian Attack's, played at once.
func TestFishCardWithSiege( t *testing.T ) {
	state , rng := pairMain( ScenarioFishing , ScenarioBarbarians )
	state.Deck = []string{ CardMuster }
	state.Players[ 0 ].Fish = []int{ 3 , 3 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishCard } )
	if choice := state.choiceOf( 0 ); choice == nil || choice.Kind != ChoiceMuster { t.Fatalf( "choices %+v" , state.Choices ) }
	if len( state.Players[ 0 ].Dev ) != 0 { t.Error( "the card went to the hand" ) }
	if !contains( state.Siege.Used , CardMuster ) { t.Error( "the card is gone" ) }
}

// X-6: 6 fish buy a bridge, which pays its gold.
func TestFishBridge( t *testing.T ) {
	state , rng := pairMain( ScenarioFishing , ScenarioRivers )
	site := state.Board.Bridges[ 0 ]
	settle( state , 0 , state.Board.Edges[ site ].A , false )
	state.Players[ 0 ].Fish = []int{ 3 , 3 }
	gold := state.Players[ 0 ].Gold
	if legal := state.ViewFor( 0 ).Legal; !has( legal.FishBridges , site ) || legal.FishPrices[ FishBridge ] != 6 { t.Fatalf( "legal %+v" , legal ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishBridge , Edge: site } )
	player := state.Players[ 0 ]
	if edge := state.Board.Edges[ site ]; edge.Owner != 0 || edge.Kind != KindBridge || player.Bridges != PiecesBridges - 1 || player.Gold != gold + BridgeGold || len( player.Fish ) != 0 { t.Errorf( "edge %+v player %+v" , edge , player ) }
	// Elsewhere there is no such thing.
	state , rng = pairMain( ScenarioFishing , ScenarioTrains )
	state.Players[ 0 ].Fish = []int{ 3 , 3 }
	if err := Apply( state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishBridge } ); err == nil { t.Error( "a bridge with no river" ) }
}

// X-7: 2 fish do what a grain does for the wagon, once a turn between them.
func TestFishBoost( t *testing.T ) {
	state , rng := pairMain( ScenarioFishing , ScenarioCommerce )
	state.Commerce.Carts[ 0 ].Vertex = state.Board.Hexes[ middleHex ].Vertices[ 0 ]
	state.Players[ 0 ].Fish , state.Players[ 0 ].Hand = []int{ 1 , 1 , 2 } , Res{ 0 , 0 , 0 , 1 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishBoost } )
	if state.Commerce.MP != cartMoves[ 0 ] + BoostMP || !state.Commerce.Moving { t.Errorf( "commerce %+v" , state.Commerce ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBoostWagon } ); err == nil { t.Error( "boosted twice" ) }
	if buys := state.ViewFor( 0 ).Legal.FishBuys; len( buys ) != 0 { t.Errorf( "buys: %v" , buys ) }
}

// X-8: the castle, the desert's swamp and the 2's swamp; the 12's hex
// produces and is attacked on a 2 as well; the swamps are never attacked; no
// Poor tile.
func TestRiversWithSiege( t *testing.T ) {
	state , _ := pairMain( ScenarioRivers , ScenarioBarbarians )
	board := &state.Board
	if board.Hexes[ cornerHex ].Terrain != Swamp || board.Hexes[ 18 ].Terrain != Swamp || board.Robber != -1 { t.Errorf( "hexes %+v, bandit %d" , board.Hexes , board.Robber ) }
	if has( state.Siege.Coast , 18 ) || len( state.Siege.Coast ) != 9 { t.Errorf( "coast %v" , state.Siege.Coast ) }
	twelve := hexNumbered( t , state , 12 )
	if two := state.coastal( 2 ); !sameInts( two , []int{ twelve } ) || state.Siege.Camps[ twelve ] != 1 || state.Siege.Supply != SiegeBarbarians - 1 { t.Errorf( "2 on %v, camps %v" , two , state.Siege.Camps ) }
	state.land( [ 2 ]int{ 1 , 1 } )
	state.land( [ 2 ]int{ 6 , 6 } )
	if state.Siege.Camps[ twelve ] != 3 { t.Errorf( "camp of %d" , state.Siege.Camps[ twelve ] ) }
	state.Players[ 0 ].Gold = 4
	if rich , poor := state.wealth( 0 ); !rich || poor { t.Errorf( "wealth %v %v" , rich , poor ) }
	if _ , poor := state.wealth( 1 ); poor || state.Points( 1 , true ) != 0 { t.Errorf( "poor %v, %d points" , poor , state.Points( 1 , true ) ) }
	// Nothing is built beside a conquered hex, a bridge included.
	site := board.Bridges[ 0 ]
	settle( state , 0 , board.Edges[ site ].A , false )
	if !state.bridgeSpot( 0 , site ) { t.Fatal( "no bridge there to begin with" ) }
	state.Siege.Camps[ board.Edges[ site ].Hexes[ 0 ] ] = SiegeFull
	if state.bridgeSpot( 0 , site ) { t.Error( "a bridge beside a conquered hex" ) }
}

// X-9: a camel goes on a bridge site, bridge or not, and counts there.
func TestTrainsOnBridges( t *testing.T ) {
	state , _ := pairMain( ScenarioRivers , ScenarioTrains )
	site := -1
	for _ , start := range state.Trains.Starts { if state.Board.bridgeSite( start ) { site = start } }
	if site < 0 || !has( state.wagonSpots() , site ) { t.Fatalf( "starts %v, sites %v" , state.Trains.Starts , state.Board.Bridges ) }
	state.layWagon( site )
	state.Board.Edges[ site ].lay( 0 , KindBridge )
	if length := state.roadLength( 0 ); length != WagonRoute { t.Errorf( "length %d" , length ) }
}

// X-10: 3 gold to start, 2 for a bridge, what rivers and bridges cost a
// wagon, and the commodity hexes produce.
func TestRiversWithCommerce( t *testing.T ) {
	state , rng := pairMain( ScenarioRivers , ScenarioCommerce )
	if state.Players[ 0 ].Gold != 3 || state.Board.Robber != -1 || state.rerolls( [ 2 ]int{ 1 , 1 } ) || state.rerolls( [ 2 ]int{ 6 , 6 } ) { t.Errorf( "gold %d, bandit %d" , state.Players[ 0 ].Gold , state.Board.Robber ) }
	site := state.Board.Bridges[ 0 ]
	if mp , gold , payee := state.sideCost( 0 , site ); mp != 3 || gold != 0 || payee != -1 { t.Errorf( "open river %d %d %d" , mp , gold , payee ) }
	settle( state , 1 , state.Board.Edges[ site ].A , false )
	state.Actor , state.Players[ 1 ].Hand = 1 , Res{ 1 , 2 , 0 , 0 , 0 }
	apply( t , state , rng , 1 , Action{ Type: ActBuildBridge , Edge: site } )
	if state.Players[ 1 ].Gold != 5 { t.Errorf( "gold %d after a bridge" , state.Players[ 1 ].Gold ) }
	if mp , gold , _ := state.sideCost( 1 , site ); mp != 1 || gold != 0 { t.Errorf( "own bridge %d %d" , mp , gold ) }
	if mp , gold , payee := state.sideCost( 0 , site ); mp != 1 || gold != 2 || payee != 1 { t.Errorf( "rival bridge %d %d %d" , mp , gold , payee ) }
	if !has( state.raiderSpots() , site ) { t.Error( "no barbarian on a bridge" ) }
	if _ , poor := state.wealth( 0 ); poor { t.Error( "a Poor tile" ) }
	for terrain , resource := range map[ string ]int{ Palace: Wool , Quarry: Brick , Glassworks: Wood } {
		hex := state.Board.Hexes[ landOf( t , state , terrain ) ]
		for _ , vertex := range hex.Vertices {
			if state.Board.closedCorner( vertex ) || !state.Board.clearSpot( vertex ) { continue }
			settle( state , 2 , vertex , false )
			break
		}
		before := state.Players[ 2 ].Hand[ resource ]
		state.produce( hex.Number )
		if state.Players[ 2 ].Hand[ resource ] <= before { t.Errorf( "%s on %d paid nothing" , terrain , hex.Number ) }
	}
	// A river-side city of the setup earns its coin; a later upgrade does not.
	gold := state.Players[ 3 ].Gold
	state.Phase , state.SetupIndex , state.Actor = PhaseSetupSettlement , len( state.SetupOrder ) - 1 , 3
	for _ , vertex := range state.settlementSpots( 3 , true ) {
		if !state.Board.onRiver( state.Board.Vertices[ vertex ].Hexes ) { continue }
		apply( t , state , rng , 3 , Action{ Type: ActBuildSettlement , Vertex: vertex } )
		if !state.Board.Vertices[ vertex ].City || state.Players[ 3 ].Gold != gold + RiverGold { t.Errorf( "%+v, gold %d" , state.Board.Vertices[ vertex ] , state.Players[ 3 ].Gold ) }
		break
	}
}

// X-3: every number lies, the oasis between the commodity hexes, and a camel
// never goes down a closed side.
func TestTrainsWithCommerce( t *testing.T ) {
	state , _ := pairMain( ScenarioTrains , ScenarioCommerce )
	if state.rerolls( [ 2 ]int{ 1 , 1 } ) || state.Board.Robber != -1 || state.LongestRoad != -1 { t.Error( "a 2 is rolled again" ) }
	closed := -1
	for i := range state.Board.Edges { if state.Board.closedSide( i ) { closed = i ; break } }
	if has( state.trainEnds( make( []bool , len( state.Board.Edges ) ) , Train{ Front: state.Board.Edges[ closed ].A } ) , closed ) { t.Error( "a camel on a closed side" ) }
}

// postedSound is what holds in X-1 after every move: each barbarian on a hex
// has its entry, beside a path of that hex or in its middle, one to a path.
func postedSound( state *State ) ( err error ) {
	commerce := state.Commerce
	if len( commerce.Homes ) != len( commerce.Raiders ) { return fmt.Errorf( "%d homes for %d barbarians" , len( commerce.Homes ) , len( commerce.Raiders ) ) }
	camps , taken := make( []int , len( state.Board.Hexes ) ) , map[ int ]bool{}
	for i , home := range commerce.Homes {
		edge := commerce.Raiders[ i ]
		if home < 0 {
			if commerce.Raid == nil || commerce.Raid.From != i || edge >= 0 { return fmt.Errorf( "barbarian %d is nowhere" , i ) }
			continue
		}
		camps[ home ]++
		if edge < 0 { continue }
		if taken[ edge ] || state.Board.closedSide( edge ) || !has( state.Board.Edges[ edge ].Hexes , home ) { return fmt.Errorf( "barbarian %d of hex %d on side %d" , i , home , edge ) }
		taken[ edge ] = true
	}
	if !sameInts( camps , state.Siege.Camps ) { return fmt.Errorf( "camps %v, barbarians %v" , state.Siege.Camps , camps ) }
	for hex , camp := range camps {
		if camp > SiegeFull || ( camp > 0 && !has( state.field() , hex ) ) { return fmt.Errorf( "%d barbarians on hex %d" , camp , hex ) }
	}
	return
}

// X-1: one barbarian in the middle of the palace and one of the glassworks,
// the quarry without a number, the attack's deck, 5 gold and 14 points.
func TestSiegeWithCommerceStart( t *testing.T ) {
	state , rng := pairMain( ScenarioBarbarians , ScenarioCommerce )
	palace , glass := landOf( t , state , Palace ) , landOf( t , state , Glassworks )
	if !sameInts( state.Commerce.Raiders , []int{ -1 , -1 } ) || !has( state.Commerce.Homes , palace ) || !has( state.Commerce.Homes , glass ) { t.Errorf( "commerce %+v" , state.Commerce ) }
	if len( state.Deck ) != 26 || !contains( state.Deck , CardBribe ) || contains( state.Deck , Knight ) || state.Players[ 0 ].Gold != CommerceGold || state.Options.WinPoints != 14 { t.Errorf( "deck %v, options %+v" , state.Deck , state.Options ) }
	if err := postedSound( state ); err != nil { t.Error( err ) }
	if len( state.postSpots( palace ) ) != 7 || len( state.postSpots( middleHex ) ) != 6 { t.Errorf( "%d paths at the palace, %d inland" , len( state.postSpots( palace ) ) , len( state.postSpots( middleHex ) ) ) }
	// A 7 robs any player and moves no barbarian.
	state.Players[ 1 ].Hand , state.Players[ 2 ].Hand = Res{ 1 , 0 , 0 , 0 , 0 } , Res{ 0 , 1 , 0 , 0 , 0 }
	state.Bank = state.Bank.Minus( Res{ 1 , 1 , 0 , 0 , 0 } )
	state.Phase = PhaseSteps
	state.startRobbing( rng )
	if state.Phase != PhaseSteal || len( state.StealFrom ) != 2 || state.Commerce.Raid != nil { t.Errorf( "phase %s from %v" , state.Phase , state.StealFrom ) }
}

// X-1: after a building the barbarians that land wait for the builder to pick
// their paths, one at a time; a full hex's paths send one to the middle.
func TestBarbariansTakePaths( t *testing.T ) {
	state , rng := pairMain( ScenarioBarbarians , ScenarioCommerce )
	state.Phase = PhaseSteps
	state.queue( StepLanding , PhaseMain )
	state.proceed( rng )
	posts := 0
	for state.Phase == PhaseChoice {
		choice := state.choiceOf( 0 )
		if choice == nil || choice.Kind != ChoicePost { t.Fatalf( "choices %+v" , state.Choices ) }
		if err := Apply( state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Edge: state.Board.Plazas[ 0 ].Paths[ 0 ] } ); err == nil && !has( choice.Spots , state.Board.Plazas[ 0 ].Paths[ 0 ] ) { t.Error( "a path of another hex" ) }
		answer( t , state , rng , 0 , Action{ Edge: choice.Spots[ 0 ] } )
		posts++
	}
	if posts != 3 || state.Phase != PhaseMain || len( state.Commerce.Raiders ) != 5 { t.Errorf( "%d paths chosen, %+v" , posts , state.Commerce ) }
	if err := postedSound( state ); err != nil { t.Error( err ) }
	// Every path of a hex taken: the next stays in the middle.
	hex := hexNumbered( t , state , 3 )
	for _ , edge := range state.postSpots( hex ) {
		state.Commerce.Raiders = append( state.Commerce.Raiders , edge )
		state.Commerce.Homes = append( state.Commerce.Homes , state.Board.Edges[ edge ].Hexes[ 0 ] )
	}
	state.encamp( hex )
	if state.nextPost() || state.Commerce.Raiders[ len( state.Commerce.Raiders ) - 1 ] != -1 { t.Error( "a barbarian found a path on a full hex" ) }
}

// X-1: a wagon drives a barbarian to a hex of the player's choosing, inland
// too, then beside one of its paths; a knight frees an inland hex.
func TestPushInland( t *testing.T ) {
	for seed := uint64( 1 ); ; seed++ {
		if seed > 50 { t.Fatal( "no wagon ever drove one off" ) }
		state , _ := pairMain( ScenarioBarbarians , ScenarioCommerce )
		rng := rand.New( rand.NewPCG( seed , 5 ) )
		hex := hexNumbered( t , state , 3 )
		edge := state.postSpots( hex )[ 0 ]
		state.encamp( hex )
		state.Siege.Supply--
		state.Commerce.Raiders[ 2 ] , state.Commerce.Posts = edge , nil
		state.Commerce.Carts[ 0 ] = Cart{ Vertex: state.Board.Edges[ edge ].A , Level: CartTop }
		if mp , _ , _ := state.sideCost( 0 , edge ); mp != OpenMP + RaiderMP { t.Fatalf( "a side past a barbarian costs %d" , mp ) }
		apply( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: edge } )
		choice := state.choiceOf( 0 )
		if choice == nil { continue }
		castle := landOf( t , state , CastleHex )
		if choice.Kind != ChoicePush || !has( choice.Spots , middleHex ) || has( choice.Spots , castle ) { t.Fatalf( "choice %+v" , choice ) }
		if err := postedSound( state ); err != nil { t.Error( err ) }
		answer( t , state , rng , 0 , Action{ Hex: middleHex } )
		choice = state.choiceOf( 0 )
		if choice == nil || choice.Kind != ChoicePost || choice.Other != middleHex { t.Fatalf( "choice %+v" , choice ) }
		answer( t , state , rng , 0 , Action{ Edge: choice.Spots[ 0 ] } )
		if err := postedSound( state ); err != nil { t.Error( err ) }
		if state.Siege.Camps[ middleHex ] != 1 || state.Siege.Camps[ hex ] != 0 || barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "camps %v" , state.Siege.Camps ) }
		// Knights and wagon share the end of the turn.
		sides := state.Board.Hexes[ middleHex ].Vertices
		state.placeLance( 0 , state.Board.edgeBetween( sides[ 0 ] , sides[ 1 ] ) )
		state.placeLance( 0 , state.Board.edgeBetween( sides[ 2 ] , sides[ 3 ] ) )
		if len( state.marches( 0 ) ) == 0 { t.Error( "no knight may march once the wagon has moved" ) }
		apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
		if state.Siege.Camps[ middleHex ] != 0 || state.Players[ 0 ].Prisoners != 1 || len( state.Commerce.Raiders ) != 2 { t.Errorf( "camps %v, %d prisoners" , state.Siege.Camps , state.Players[ 0 ].Prisoners ) }
		return
	}
}

// X-1: Treason takes two barbarians from different hexes and puts them on
// others, each beside a path before the next is moved.
func TestTreasonTakesPaths( t *testing.T ) {
	state , rng := pairMain( ScenarioBarbarians , ScenarioCommerce )
	state.Deck = []string{ CardBribe }
	state.Players[ 0 ].Hand = CostCard
	state.Bank = state.Bank.Minus( CostCard )
	apply( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	kinds := []string{}
	for state.Phase == PhaseChoice {
		choice := *state.choiceOf( 0 )
		kinds = append( kinds , choice.Kind )
		action := state.anyChoice( choice )
		if choice.Kind == ChoiceBribeTo {
			if !has( choice.Spots , middleHex ) && len( kinds ) < 4 { t.Errorf( "no inland hex in %v" , choice.Spots ) }
			action.Hex = choice.Spots[ len( choice.Spots ) - 1 ]
		}
		apply( t , state , rng , 0 , action )
		if err := postedSound( state ); err != nil { t.Error( err ) }
	}
	if !sameStrings( kinds , []string{ ChoiceBribeFrom , ChoiceBribeTo , ChoicePost , ChoiceBribeTo , ChoicePost } ) { t.Errorf( "choices %v" , kinds ) }
	if barbariansCounted( state ) != SiegeBarbarians || state.Siege.Bribe != nil || state.Phase != PhaseMain { t.Errorf( "%d barbarians, %s" , barbariansCounted( state ) , state.Phase ) }
}


// Whole games by the bots of every pair, the pieces counted after every move.
func TestPairBotGames( t *testing.T ) {
	for _ , pair := range pairKeys() {
		t.Run( pair[ 0 ] + "+" + pair[ 1 ] , func( t *testing.T ) {
			t.Parallel()
			counts := map[ string ]int{}
			for seed := uint64( 1 ); seed <= 12; seed++ {
				rng := rand.New( rand.NewPCG( seed , 913 ) )
				seats := 2 + int( seed % 3 )
				state := New( rng , seatList( seats ) , Options{ Scenarios: []string{ pair[ 0 ] , pair[ 1 ] } , Board: BoardStandard , Events: seed % 4 == 0 , FriendlyRobber: seed % 5 == 0 , Ports: seed % 6 == 0 } )
				fish := 0
				if state.fishing() { fish = len( fishTokensHeld( state ) ) }
				bots := make( []bool , seats )
				for i := range bots { bots[ i ] = true }
				for moves := 0; state.Phase != PhaseFinished; moves++ {
					if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
					seat , action , ok := BotNext( state , bots )
					if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
					if choice := state.choiceOf( seat ); choice != nil && state.Phase == PhaseChoice { counts[ choice.Kind ]++ }
					if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err ) }
					counts[ action.Type + " " + action.Fish ]++
					if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
					if state.fishing() && len( fishTokensHeld( state ) ) != fish { t.Fatalf( "seed %d: lost a fish" , seed ) }
					if state.siege() && state.Commerce == nil && barbariansCounted( state ) != SiegeBarbarians { t.Fatalf( "seed %d: %d barbarians" , seed , barbariansCounted( state ) ) }
					if state.posted() {
						if err := postedSound( state ); err != nil { t.Fatalf( "seed %d turn %d after %+v: %v" , seed , state.TurnNo , action , err ) }
					}
				}
				if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
				counts[ "turns" ] += state.TurnNo
			}
			t.Logf( "12 games: %v" , counts )
		} )
	}
}
