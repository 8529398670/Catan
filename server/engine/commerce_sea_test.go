package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Tests of Traders & Barbarians on a sea map (docs/spec/06-combinations.md,
// X-12).

func tradeSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.WinPoints = 0
	options.Scenarios = []string{ ScenarioCommerce }
	return
}

// tradeSea is seat 0 in its main phase on an empty board, every wagon on cart.
func tradeSea( sea string , seats int , seed uint64 , cart int ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , tradeSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	for i := range state.Commerce.Carts { state.Commerce.Carts[ i ].Vertex = cart }
	return
}

// The sheet's table: three maps, to 3 points more than their own, with no third
// expansion.
func TestCommerceSeaOptions( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			options := Options{ Board: BoardStandard , Sea: sea , Scenarios: []string{ ScenarioCommerce } }
			reason , got := Clash( options , seats ) , options.Normalize( seats )
			if !slices.Contains( []string{ "islets" , "divide" , "open" } , sea ) {
				if reason == "" || got.Sea != sea || len( got.Scenarios ) != 0 || got.WinPoints != seaModes[ sea ].win { t.Errorf( "%s: %q, %+v" , sea , reason , got ) }
				continue
			}
			if reason != "" || got.Sea != sea || !got.Plays( ScenarioCommerce ) { t.Errorf( "%s, %d seats: %q, %+v" , sea , seats , reason , got ) }
			if want := seaModes[ sea ].win + 3; got.WinPoints != want { t.Errorf( "%s plays to %d, want %d" , sea , got.WinPoints , want ) }
		}
	}
	for _ , options := range []Options{
		{ Sea: "islets" , Cities: true , Scenarios: []string{ ScenarioCommerce } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioCommerce , ScenarioFishing } } ,
	} {
		if Clash( options , 4 ) == "" { t.Errorf( "%+v is allowed" , options ) }
	}
}

// What every board has: the commodity hexes with their paths and closed sides,
// the numbers, the harbors, the barbarians, and no bandit or pirate.
func TestCommerceSeaMaps( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioCommerce ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					state , _ := tradeSea( sea , seats , seed , -1 )
					checkCommerceSea( t , sea , seats , state )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

func checkCommerceSea( t *testing.T , sea string , seats int , state *State ) {
	board := &state.Board
	near := board.neighbors()
	if board.Robber != -1 || board.Pirate != -1 { t.Errorf( "bandit on %d, pirate on %d" , board.Robber , board.Pirate ) }
	want := map[ string ]int{ Quarry: 1 , Glassworks: 1 , Palace: 1 }
	if seats > 4 { want = map[ string ]int{ Quarry: 3 , Glassworks: 3 , Palace: 1 } }
	kinds , numbers , doubles := map[ string ]int{} , map[ int ]int{} , 0
	for i , hex := range board.Hexes {
		if commodityHex( hex.Terrain ) {
			kinds[ hex.Terrain ]++
			if hex.Number != 0 || hex.Region == 0 { t.Errorf( "%s is %+v" , hex.Terrain , hex ) }
			for _ , next := range near[ i ] {
				if commodityHex( board.Hexes[ next ].Terrain ) { t.Errorf( "commodity hexes %d and %d touch" , i , next ) }
			}
		} else if hex.land() && hex.Terrain != Desert && hex.Number == 0 { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
		if hex.Region == 1 { numbers[ hex.Number ]++ }
		if hex.Second != 0 {
			doubles++
			if hex.Number != 12 || hex.Second != 2 || hex.Region != 1 { t.Errorf( "two numbers on %+v" , hex ) }
		}
		if red( hex.Number ) {
			for _ , next := range near[ i ] {
				if red( board.Hexes[ next ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , next ) }
			}
		}
	}
	for kind , count := range want {
		if kinds[ kind ] != count { t.Errorf( "commodity hexes %v" , kinds ) }
	}
	switch sea {
	case "islets":
		if seats <= 4 && numbers[ 2 ] + numbers[ 12 ] != 0 { t.Errorf( "main island numbers %v" , numbers ) }
		if size := 19; seats <= 4 && regionSize( board , 1 ) != size { t.Errorf( "the main island has %d hexes" , regionSize( board , 1 ) ) }
		if size := 37; seats > 4 && regionSize( board , 1 ) != size { t.Errorf( "the main island has %d hexes" , regionSize( board , 1 ) ) }
	case "divide":
		if doubles != 1 || numbers[ 2 ] != 0 || numbers[ 12 ] != 1 { t.Errorf( "%d hexes with two numbers, main island %v" , doubles , numbers ) }
	}
	for _ , plaza := range board.Plazas {
		paths := 4
		if seats > 4 && ( plaza.Kind == Palace || ( sea == "islets" && len( plaza.Paths ) == 6 ) ) { paths = 6 }
		if len( plaza.Paths ) != paths { t.Errorf( "%s has %d paths" , plaza.Kind , len( plaza.Paths ) ) }
		closed := 0
		for i , edge := range board.Edges {
			if !has( edge.Hexes , plaza.Hex ) || !board.closedSide( i ) { continue }
			closed++
			if board.roadSide( i ) || board.seaSide( i ) { t.Errorf( "closed side %d takes a piece" , i ) }
			for _ , hex := range edge.Hexes {
				if hex != plaza.Hex && board.Hexes[ hex ].Terrain != Sea { t.Errorf( "closed side %d is on %s" , i , board.Hexes[ hex ].Terrain ) }
			}
		}
		if want := 3 * ( 6 - paths ) / 2; closed != want { t.Errorf( "%s has %d closed sides, want %d" , plaza.Kind , closed , want ) }
		if sea == "open" { continue }
		for _ , path := range plaza.Paths {
			if corner := board.Edges[ path ].other( plaza.Vertex ); board.closedCorner( corner ) { t.Errorf( "a path leads to closed corner %d" , corner ) }
		}
	}
	for _ , harbor := range board.Harbors {
		if board.closedSide( harbor.Edge ) || board.closedCorner( board.Edges[ harbor.Edge ].A ) || board.closedCorner( board.Edges[ harbor.Edge ].B ) { t.Errorf( "a harbor on closed side %d" , harbor.Edge ) }
	}
	if len( board.Harbors ) != len( seaHarborKinds( seats ) ) { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
	raiders := state.Commerce.Raiders
	if len( raiders ) != 3 || raiders[ 0 ] == raiders[ 1 ] || raiders[ 1 ] == raiders[ 2 ] || raiders[ 0 ] == raiders[ 2 ] { t.Fatalf( "raiders %v" , raiders ) }
	for _ , edge := range raiders {
		if edge < 0 || !board.roadSide( edge ) { t.Errorf( "a raider on side %d" , edge ) }
	}
	// Every plaza is within a wagon's reach of every other.
	for _ , plaza := range board.Plazas {
		state.Commerce.Carts[ 0 ].Vertex = plaza.Vertex
		costs , _ := state.wagonCosts( 0 , false )
		for _ , other := range board.Plazas {
			if costs[ other.Vertex ] < 0 || costs[ other.Vertex ] > 40 { t.Errorf( "from %s to %s costs %d" , plaza.Kind , other.Kind , costs[ other.Vertex ] ) }
		}
	}
}

func regionSize( board *Board , region int ) ( count int ) {
	for _ , hex := range board.Hexes {
		if hex.Region == region { count++ }
	}
	return
}

// seaStep is a side with water on both hands, clear of barbarians.
func seaStep( t *testing.T , state *State ) ( edge int ) {
	return pickEdge( t , state , "at sea" , func( edge int ) bool {
		return state.Board.seaSide( edge ) && !state.Board.roadSide( edge ) && state.raiderAt( edge ) < 0
	} )
}

// A wagon crosses the water for 2 points, or 1 along a ship, with a gold to its
// owner when it is another's, and 2 more past a barbarian.
func TestCommerceSeaCrossing( t *testing.T ) {
	state , rng := tradeSea( "islets" , 3 , 4 , -1 )
	edge := seaStep( t , state )
	from , to := state.Board.Edges[ edge ].A , state.Board.Edges[ edge ].B
	cart := &state.Commerce.Carts[ 0 ]
	cost := func( mp int , gold int , payee int ) {
		t.Helper()
		if a , b , c := state.sideCost( 0 , edge ); a != mp || b != gold || c != payee { t.Errorf( "costs %d and %d gold to %d, want %d, %d, %d" , a , b , c , mp , gold , payee ) }
	}
	cost( OpenMP , 0 , -1 )
	state.Board.Edges[ edge ].lay( 0 , KindShip )
	cost( RoadMP , 0 , -1 )
	state.Board.Edges[ edge ].lay( 1 , KindShip )
	cost( RoadMP , TollGold , 1 )
	state.Commerce.Raiders[ 0 ] = edge
	cost( RoadMP + RaiderMP , TollGold , 1 )
	cart.Vertex = from
	mine , theirs := state.Players[ 0 ].Gold , state.Players[ 1 ].Gold
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: to } )
	if cart.Vertex != to || state.Players[ 0 ].Gold != mine - 1 || state.Players[ 1 ].Gold != theirs + 1 { t.Errorf( "wagon on %d, gold %d and %d" , cart.Vertex , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold ) }
}

// A 7 moves a barbarian, onto a ship too, which robs its owner; neither bandit
// nor pirate has a part in it.
func TestCommerceSeaSeven( t *testing.T ) {
	state , _ := tradeSea( "divide" , 3 , 4 , 0 )
	state.Phase , state.Rolled = PhaseRoll , false
	edge := seaStep( t , state )
	state.Board.Edges[ edge ].lay( 1 , KindShip )
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 0 , 1 }
	rng := rngRolling( t , 7 )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceRaidFrom { t.Fatalf( "phase %s choice %+v" , state.Phase , choice ) }
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Edge: choice.Spots[ 0 ] } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceRaidTo || !has( choice.Spots , edge ) { t.Fatalf( "choice %+v" , choice ) }
	for _ , spot := range choice.Spots {
		if state.Board.closedSide( spot ) { t.Errorf( "a raider may go to closed side %d" , spot ) }
	}
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Edge: edge } )
	if state.Players[ 0 ].Hand.Total() != 1 || state.Players[ 1 ].Hand.Total() != 0 || state.Phase != PhaseMain { t.Errorf( "hands %v and %v in %s" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Phase ) }
	if state.Board.Robber != -1 || state.Board.Pirate != -1 || len( state.pirateSpots() ) != 0 { t.Error( "there is a bandit or a pirate" ) }
	view := state.ViewFor( 0 )
	if view.Map == nil || view.Map.Bandit || view.Map.Pirate || view.Map.Route { t.Errorf( "map rules %+v" , view.Map ) }
	pirate := calmSea( state )
	if err := AdminEdit( state , Edit{ Seat: 0 , Pirate: &pirate } ); err == nil { t.Error( "an admin put a pirate on the board" ) }
}

// calmSea is any sea hex.
func calmSea( state *State ) ( hex int ) {
	return slices.IndexFunc( state.Board.Hexes , func( hex Hex ) bool { return hex.Terrain == Sea } )
}

// tradeSeaPlay plays a game out between bots; a refused move fails the test.
func tradeSeaPlay( t *testing.T , seats int , seed uint64 , options Options , watch func( state *State ) ) ( state *State ) {
	t.Helper()
	rng := rand.New( rand.NewPCG( seed , 99 ) )
	state = New( rng , seatList( seats ) , options )
	bots := slices.Repeat( []bool{ true } , seats )
	for moves := 0; state.Phase != PhaseFinished && moves <= arenaMoveLimit; moves++ {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "seed %d: nobody has a move in phase %s" , seed , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d was refused %+v in %s: %v" , seed , state.TurnNo , seat , action , state.Phase , err ) }
		watch( state )
	}
	return
}

// Bots finish every map at every size, deliver on the way, and have no move
// refused.
func TestCommerceSeaBotGames( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioCommerce ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , ships , delivered , crossings := 0 , 0 , 0 , 0
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					state := tradeSeaPlay( t , seats , seed , tradeSeaOptions( seats , sea ) , func( state *State ) {
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
						if last := state.Log[ len( state.Log ) - 1 ]; last.Kind == "wagon_move" {
							if edge := edgeBetween( state , last.Args[ "from" ].(int) , last.Args[ "to" ].(int) ); !state.Board.roadSide( edge ) { crossings++ }
						}
					} )
					if state.Phase != PhaseFinished { t.Fatalf( "seed %d: no winner" , seed ) }
					turns += state.TurnNo
					for _ , edge := range state.Board.Edges {
						if edge.ship() { ships++ }
					}
					for _ , cart := range state.Commerce.Carts { delivered += cart.Delivered }
				}
				games := float64( *seaGames )
				if delivered == 0 { t.Error( "nothing was delivered" ) }
				t.Logf( "%.0f turns, %.1f ships, %.1f deliveries, %.1f sides of open water crossed" , float64( turns ) / games , float64( ships ) / games , float64( delivered ) / games , float64( crossings ) / games )
			} )
		}
	}
}
