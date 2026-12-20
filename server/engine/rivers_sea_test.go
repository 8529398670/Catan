package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Tests of Rivers of Catan on a sea map (docs/spec/06-combinations.md, X-15).

func riversSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.WinPoints = 0
	options.Scenarios = []string{ ScenarioRivers }
	return
}

// riversSea is seat 0 in its main phase on an empty board.
func riversSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , riversSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// The sheet's table: the five maps it calls playable, to their own points, with
// no third expansion.
func TestRiversSeaOptions( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			options := Options{ Board: BoardStandard , Sea: sea , Scenarios: []string{ ScenarioRivers } }
			reason , got := Clash( options , seats ) , options.Normalize( seats )
			if got.Sea != sea || got.WinPoints != seaModes[ sea ].win { t.Errorf( "%s: %+v" , sea , got ) }
			plays := slices.Contains( []string{ "islets" , "mist" , "divide" , "castaways" , "open" } , sea )
			if plays != ( reason == "" ) || plays != got.Plays( ScenarioRivers ) { t.Errorf( "%s, %d seats: %q, %+v" , sea , seats , reason , got ) }
		}
	}
	for _ , options := range []Options{
		{ Sea: "islets" , Cities: true , Scenarios: []string{ ScenarioRivers } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioRivers , ScenarioFishing } } ,
	} {
		if Clash( options , 4 ) == "" { t.Errorf( "%+v is allowed" , options ) }
	}
}

func TestRiversSeaMaps( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioRivers ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					state , _ := riversSea( sea , seats , seed )
					checkRiversSea( t , sea , seats , state )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

// riverOf is the hexes of the river that rises on a spring, in order, and the
// hex it ends against.
func riverOf( board *Board , spring int ) ( cells []int , end int ) {
	cells , end = []int{ spring } , -1
	for {
		at , next := cells[ len( cells ) - 1 ] , -1
		for _ , site := range board.Bridges {
			if !has( board.Edges[ site ].Hexes , at ) { continue }
			for _ , hex := range board.Edges[ site ].Hexes {
				if hex != at && !has( cells , hex ) { next = hex }
			}
		}
		if next < 0 { return }
		if !board.Hexes[ next ].River {
			end = next
			return
		}
		cells = append( cells , next )
	}
}

func checkRiversSea( t *testing.T , sea string , seats int , state *State ) {
	board := &state.Board
	near := board.neighbors()
	// The rivers: each whole, to its end, and clear of the others.
	lengths , wet , mouths := []int{} , 0 , []int{}
	for i , hex := range board.Hexes {
		if hex.River { wet++ }
		if !hex.River || hex.Terrain != Mountains { continue }
		cells , end := riverOf( board , i )
		lengths = append( lengths , len( cells ) )
		terrains := []string{}
		for _ , cell := range cells {
			terrains = append( terrains , board.Hexes[ cell ].Terrain )
			for _ , next := range near[ cell ] {
				if board.Hexes[ next ].River && !has( cells , next ) { t.Errorf( "rivers touch at %d and %d" , cell , next ) }
			}
		}
		if !slices.Equal( terrains , riverLong ) && !slices.Equal( terrains , riverShort ) && !slices.Equal( terrains , riverExtra ) { t.Errorf( "a river of %v" , terrains ) }
		if end < 0 { t.Fatalf( "a river with no end" ) }
		belt := sea == "divide" && len( cells ) == 4
		if belt != board.Hexes[ end ].land() || ( !belt && board.Hexes[ end ].Terrain != Sea ) { t.Errorf( "a river of %d ends against %s" , len( cells ) , board.Hexes[ end ].Terrain ) }
		if sea == "open" && len( near[ end ] ) == 6 { t.Error( "a river does not reach the rim" ) }
		mouths = append( mouths , end )
	}
	slices.Sort( lengths )
	want , sites := []int{ 3 , 4 } , 7
	if seats > 4 { want , sites = []int{ 3 , 3 , 4 } , 10 }
	if !slices.Equal( lengths , want ) || wet != sites || len( board.Bridges ) != sites { t.Fatalf( "rivers of %v, %d hexes, %d sites" , lengths , wet , len( board.Bridges ) ) }
	if sea == "open" && seats <= 4 {
		if apart := board.Hexes[ mouths[ 0 ] ].X - board.Hexes[ mouths[ 1 ] ].X; max( apart , -apart ) < 4 { t.Errorf( "the rivers end %d apart" , apart ) }
	}
	for _ , site := range board.Bridges {
		if board.seaSide( site ) || board.roadSide( site ) { t.Errorf( "a road or ship may go on site %d" , site ) }
	}
	// The numbers.
	twos , twelves , seconds := 0 , 0 , map[ int ]string{}
	for i , hex := range board.Hexes {
		main := hex.Region == 1 || ( sea == "mist" && hex.Region == 2 )
		if hex.Terrain == Swamp && hex.Number != 0 { t.Error( "a swamp has a number" ) }
		if hex.land() && hex.Terrain != Swamp && hex.Terrain != Desert && hex.Number == 0 && ( main || sea != "castaways" ) { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
		if main && hex.Number == 2 { twos++ }
		if main && hex.Number == 12 { twelves++ }
		if hex.Second != 0 { seconds[ hex.Second ] = hex.Terrain }
		if hex.Second != 0 && ( sea == "mist" || sea == "castaways" ) {
			// None of its kind pays less often.
			for _ , other := range board.Hexes {
				same := other.Terrain == hex.Terrain || ( sea == "castaways" && ( other.Terrain == Mountains || other.Terrain == Fields ) )
				if same && other.Second == 0 && other.Number != 0 && ( sea != "castaways" || other.Region == 1 ) && pips( other.Number ) < pips( hex.Number ) { t.Errorf( "the %d lies by a %d, with a %d there" , hex.Second , hex.Number , other.Number ) }
			}
		}
		if red( hex.Number ) {
			if hex.Terrain == GoldField { t.Errorf( "a %d on gold" , hex.Number ) }
			for _ , next := range near[ i ] {
				if red( board.Hexes[ next ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , next ) }
			}
		}
	}
	switch sea {
	case "mist" , "castaways":
		if twos + twelves != 0 || len( seconds ) != 2 || seconds[ 2 ] == "" || seconds[ 12 ] == "" { t.Errorf( "%d twos, %d twelves, %v" , twos , twelves , seconds ) }
		kinds := []string{ seconds[ 2 ] , seconds[ 12 ] }
		if sea == "mist" && ( !slices.Contains( kinds , Mountains ) || !slices.Contains( kinds , Fields ) ) { t.Errorf( "the 2 and 12 are on %v" , kinds ) }
	case "islets":
		if seats <= 4 && ( twos != 0 || len( seconds ) != 1 || seconds[ 2 ] == "" ) { t.Errorf( "%d twos, %v" , twos , seconds ) }
	default:
		if len( seconds ) != 0 { t.Errorf( "second numbers %v" , seconds ) }
	}
	// The bandit, the harbors and room at the swamps.
	home := ""
	if board.Robber >= 0 { home = board.Hexes[ board.Robber ].Terrain }
	if want := map[ string ]string{ "islets": Swamp , "mist": Swamp , "castaways": Swamp , "divide": Desert , "open": "" }[ sea ]; home != want { t.Errorf( "the bandit starts on %q" , home ) }
	if sea != "castaways" && len( board.Harbors ) != len( seaHarborKinds( seats ) ) { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
	for _ , harbor := range board.Harbors {
		if board.bridgeSite( harbor.Edge ) || ( sea == "open" && board.onRiver( board.Edges[ harbor.Edge ].Hexes ) ) { t.Error( "a harbor on the river" ) }
	}
	if sea == "castaways" {
		swamp , room := landOf2( state , Swamp ) , false
		for _ , vertex := range board.Hexes[ swamp ].Vertices { room = room || state.settlementSpot( 0 , vertex , true ) }
		if !room || !state.banditHex( swamp ) { t.Error( "nothing may go to the swamp" ) }
	}
}

// riverShore is a ship's side on a river hex, and one off it that a ship there
// could move to, both joined to a settlement of seat 0's.
func riverShore( t *testing.T , state *State ) ( wet int , dry int ) {
	t.Helper()
	board := &state.Board
	for v := range board.Vertices {
		wet , dry = -1 , -1
		for _ , edge := range board.Vertices[ v ].Edges {
			if !board.seaSide( edge ) || has( board.Edges[ edge ].Hexes , board.Pirate ) { continue }
			if board.onRiver( board.Edges[ edge ].Hexes ) { wet = edge } else { dry = edge }
		}
		if wet >= 0 && dry >= 0 {
			settle( state , 0 , v , false )
			return
		}
	}
	t.Fatal( "no such corner" )
	return
}

// A ship at the river earns 1, gives it back when it leaves, and cannot leave
// without it. One that sails to the river earns it.
func TestRiversSeaShipGold( t *testing.T ) {
	state , rng := riversSea( "islets" , 4 , 3 )
	wet , dry := riverShore( t , state )
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: wet } )
	if got := state.Players[ 0 ].Gold; got != 1 { t.Fatalf( "a ship at the river paid %d" , got ) }
	state.ShipsBuilt = nil
	offered := func( to int ) bool {
		return slices.ContainsFunc( state.shipMoves( 0 ) , func( move ShipMove ) bool { return move.From == wet && has( move.To , to ) } )
	}
	if !offered( dry ) { t.Error( "the ship may not leave" ) }
	state.Players[ 0 ].Gold = 0
	if offered( dry ) { t.Error( "the ship may leave for nothing" ) }
	refusedFor( t , state , rng , Action{ Type: ActMoveShip , From: wet , Edge: dry } , "taking a ship away from the river costs a gold you do not have" )
	state.Players[ 0 ].Gold = 4
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: wet , Edge: dry } )
	if got := state.Players[ 0 ].Gold; got != 3 { t.Errorf( "leaving the river left %d of 4 gold" , got ) }
	if last := state.Log[ len( state.Log ) - 1 ]; last.Kind != "move_ship" || last.Args[ "gold" ] != 1 { t.Errorf( "the log says %+v" , last ) }
	state.ShipMoved = false
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: dry , Edge: wet } )
	if got := state.Players[ 0 ].Gold; got != 4 { t.Errorf( "sailing to the river made it %d gold" , got ) }
}

// The side where a river meets the sea takes a bridge and no ship.
func TestRiversSeaMouth( t *testing.T ) {
	state , rng := riversSea( "islets" , 4 , 3 )
	mouth := -1
	for _ , site := range state.Board.Bridges {
		if state.Board.seaOf( site ) >= 0 { mouth = site }
	}
	settle( state , 0 , state.Board.Edges[ mouth ].A , false )
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	state.Board.Pirate = -1
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: mouth } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: mouth } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: mouth } )
	if got := state.Players[ 0 ].Gold; got != BridgeGold { t.Errorf( "the bridge paid %d" , got ) }
}

// A bridge that reaches the fog turns it over, as a road does.
func TestRiversSeaBridgeFindsLand( t *testing.T ) {
	for seed := uint64( 1 ); seed < 200; seed++ {
		state , rng := riversSea( "mist" , 4 , seed )
		board := &state.Board
		for _ , site := range board.Bridges {
			for _ , ends := range [][ 2 ]int{ { board.Edges[ site ].A , board.Edges[ site ].B } , { board.Edges[ site ].B , board.Edges[ site ].A } } {
				if board.touches( ends[ 0 ] , Fog ) || !board.touches( ends[ 1 ] , Fog ) { continue }
				settle( state , 0 , ends[ 0 ] , false )
				state.Players[ 0 ].Hand = Res{ 3 , 3 , 3 , 3 , 3 }
				hidden := len( state.FogHexes )
				apply( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
				if len( state.FogHexes ) >= hidden || board.touches( ends[ 1 ] , Fog ) { t.Error( "the fog did not lift" ) }
				return
			}
		}
	}
	t.Fatal( "no river runs to the fog" )
}

// Bots finish every map at every size, build bridges on the way, and have no
// move refused.
func TestRiversSeaBotGames( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioRivers ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , ships , bridges := 0 , 0 , 0
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					state := tradeSeaPlay( t , seats , seed , riversSeaOptions( seats , sea ) , func( state *State ) {
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
						for seat , player := range state.Players {
							if player.Gold < 0 { t.Fatalf( "seed %d: seat %d has %d gold" , seed , seat , player.Gold ) }
						}
					} )
					if state.Phase != PhaseFinished { t.Fatalf( "seed %d: no winner" , seed ) }
					turns += state.TurnNo
					for _ , edge := range state.Board.Edges {
						if edge.ship() { ships++ }
						if edge.Kind == KindBridge { bridges++ }
					}
				}
				games := float64( *seaGames )
				if bridges == 0 { t.Error( "nobody built a bridge" ) }
				t.Logf( "%.0f turns, %.1f ships, %.1f bridges" , float64( turns ) / games , float64( ships ) / games , float64( bridges ) / games )
			} )
		}
	}
}
