package engine

import (
	json "encoding/json"
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	strings "strings"
	testing "testing"
)

// Tests of Fishing on Catan on a sea map (docs/spec/06-combinations.md, X-13).

func fishSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.Scenarios = []string{ ScenarioFishing }
	return
}

// fishSea is seaMain with fishing on.
func fishSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , fishSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// The sheet's table: every map but Corsair Coast, to the map's own points, and
// no third expansion.
func TestFishingSeaOptions( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			options := Options{ Board: BoardStandard , Sea: sea , Scenarios: []string{ ScenarioFishing } }
			reason , got := Clash( options , seats ) , options.Normalize( seats )
			if sea == "corsairs" {
				if reason == "" || got.Sea != sea || len( got.Scenarios ) != 0 { t.Errorf( "%s: %q, %+v" , sea , reason , got ) }
				continue
			}
			if reason != "" || got.Sea != sea || !got.Plays( ScenarioFishing ) { t.Errorf( "%s, %d seats: %q, %+v" , sea , seats , reason , got ) }
			if want := seaModes[ sea ].win; got.WinPoints != want { t.Errorf( "%s plays to %d, want %d" , sea , got.WinPoints , want ) }
		}
	}
	for _ , options := range []Options{
		{ Sea: "islets" , Cities: true , Scenarios: []string{ ScenarioFishing } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioBarbarians } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioFishing , ScenarioBarbarians } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioLandHo } } ,
	} {
		options.Board = BoardStandard
		if Clash( options , 4 ) == "" { t.Errorf( "%+v is allowed" , options ) }
		if got := options.Normalize( 4 ); got.Sea != "islets" || got.Cities != options.Cities || len( got.Scenarios ) != 0 { t.Errorf( "%+v normalized to %+v" , options , got ) }
	}
}

// Where the lake and the grounds lie on every map.
func TestFishingSeaMaps( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioFishing ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					board := seaModes[ sea ].board( rand.New( rand.NewPCG( seed , 77 ) ) , seats , ScenarioFishing )
					checkFishingSea( t , sea , seats , &board )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

func checkFishingSea( t *testing.T , sea string , seats int , board *Board ) {
	near := board.neighbors()
	lakes , twos , deserts := 0 , 0 , 0
	for i , hex := range board.Hexes {
		if hex.Region == 1 && hex.Number == 2 { twos++ }
		if hex.Region == 1 && hex.Terrain == Desert { deserts++ }
		if red( hex.Number ) {
			for _ , next := range near[ i ] {
				if red( board.Hexes[ next ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , next ) }
			}
		}
		if hex.Terrain != Lake {
			if hex.land() && hex.Terrain != Desert && hex.Number == 0 && sea != "castaways" && sea != "weavers" { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
			continue
		}
		lakes++
		if hex.Number != 0 || hex.Region != 1 || !sameInts( hex.Lake , LakeNumbers ) { t.Errorf( "the lake is %+v" , hex ) }
		if len( near[ i ] ) != 6 { t.Errorf( "the lake has %d neighbors" , len( near[ i ] ) ) }
		for _ , next := range near[ i ] {
			if !board.Hexes[ next ].land() { t.Errorf( "the lake touches %s" , board.Hexes[ next ].Terrain ) }
		}
		for k , vertex := range hex.Vertices {
			if board.seaSide( board.edgeBetween( vertex , hex.Vertices[ ( k + 1 ) % 6 ] ) ) { t.Error( "a ship can sail on the lake" ) }
		}
	}
	want := 0
	if slices.Contains( []string{ "islets" , "divide" , "castaways" } , sea ) { want = 1 }
	if lakes != want { t.Errorf( "%d lakes, want %d" , lakes , want ) }
	if sea == "islets" && ( deserts != 0 || ( seats >= 4 && board.Robber != -1 ) ) { t.Errorf( "%d deserts beside the lake, bandit on %d" , deserts , board.Robber ) }
	if sea == "divide" && seats <= 4 && twos != 0 { t.Error( "the lake did not replace the 2" ) }

	plan := fishingFor( seats )
	numbers , regions , used := []int{} , map[ int ][]int{} , map[ int ]bool{}
	for _ , ground := range board.Grounds {
		numbers = append( numbers , ground.Number )
		at := slices.IndexFunc( board.Hexes , func( hex Hex ) bool { return hex.X == ground.X && hex.Y == ground.Y } )
		if at < 0 || board.Hexes[ at ].Terrain != Sea { t.Fatalf( "a ground lies on hex %d" , at ) }
		if board.Pirate == at { t.Error( "the pirate starts on a ground" ) }
		if len( ground.Vertices ) != 3 { t.Fatalf( "a ground touches %v" , ground.Vertices ) }
		for k , vertex := range ground.Vertices {
			if used[ vertex ] { t.Errorf( "corner %d is on two grounds" , vertex ) }
			used[ vertex ] = true
			if k == 0 { continue }
			edge := board.edgeBetween( ground.Vertices[ k - 1 ] , vertex )
			if edge < 0 || board.seaOf( edge ) != at || !board.roadSide( edge ) { t.Errorf( "side %d of a ground is not shore" , edge ) }
		}
		for _ , harbor := range board.Harbors {
			if board.seaOf( harbor.Edge ) == at { t.Error( "a harbor and a ground share a sea hex" ) }
		}
		// The middle corner belongs to the island the ground is off.
		for _ , region := range board.regions( ground.Vertices[ 1 ] ) { regions[ region ] = append( regions[ region ] , ground.Number ) }
	}
	slices.Sort( numbers )
	if !slices.Equal( numbers , plan.numbers ) { t.Errorf( "ground numbers %v, want %v" , numbers , plan.numbers ) }
	count := len( plan.numbers )
	switch sea {
	case "islets" , "castaways":
		if len( regions[ 1 ] ) != count { t.Errorf( "grounds by island %v" , regions ) }
	case "mist" , "weavers":
		if len( regions[ 1 ] ) != count / 2 || len( regions[ 2 ] ) != count / 2 { t.Errorf( "grounds by island %v" , regions ) }
	case "divide" , "works":
		if len( regions[ 1 ] ) != count - 2 { t.Errorf( "grounds by island %v" , regions ) }
	case "archipelago":
		sizes := map[ int ]int{}
		for _ , hex := range board.Hexes { sizes[ hex.Region ]++ }
		for region , list := range regions {
			slices.Sort( list )
			pair := slices.Equal( list , []int{ 4 , 8 } ) || slices.Equal( list , []int{ 6 , 10 } )
			if !pair && len( list ) != 1 { t.Errorf( "grounds by island %v" , regions ) }
			for other , others := range regions {
				if pair && len( others ) == 1 && sizes[ other ] < sizes[ region ] { t.Errorf( "a bigger island has two grounds: %v of %v" , regions , sizes ) }
			}
		}
	}
	if sea != "castaways" && len( board.Harbors ) != len( seaHarborKinds( seats ) ) { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
}

// Into the Mist hides the lake in place of a desert; whoever finds it draws a
// token, and nobody is told before.
func TestLakeInTheMist( t *testing.T ) {
	for seats := 2; seats <= 6; seats++ {
		state , rng := fishSea( "mist" , seats , 4 )
		lakes , numbered := 0 , 0
		for _ , terrain := range state.FogHexes {
			switch terrain {
			case Lake: lakes++
			case Desert: t.Errorf( "%d seats: a desert beside the lake" , seats )
			case Sea:
			default: numbered++
			}
		}
		if lakes != 1 || numbered != len( state.FogNumbers ) { t.Errorf( "%d seats: %d lakes, %d hexes for %d discs" , seats , lakes , numbered , len( state.FogNumbers ) ) }
		body , _ := json.Marshal( state.ViewFor( 0 ) )
		if strings.Contains( string( body ) , `"lake"` ) { t.Errorf( "%d seats: the view tells of the lake" , seats ) }

		// The next hex to turn over is the lake.
		at := slices.Index( state.FogHexes , Lake )
		state.FogHexes[ 0 ] , state.FogHexes[ at ] = state.FogHexes[ at ] , state.FogHexes[ 0 ]
		state.Fishing.Pile = append( []int{ 3 } , state.Fishing.Pile... )
		hidden := func( vertex int ) bool { return state.Board.touches( vertex , Fog ) }
		spot := pickEdge( t , state , "leading to the fog" , func( edge int ) bool {
			e := state.Board.Edges[ edge ]
			return state.Board.seaSide( edge ) && hidden( e.A ) != hidden( e.B )
		} )
		from := state.Board.Edges[ spot ].A
		if hidden( from ) { from = state.Board.Edges[ spot ].B }
		settle( state , 0 , from , false )
		give( state , 0 , CostShip )
		discs := len( state.FogNumbers )
		apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: spot } )
		lake := lakeIndex( state )
		if lake < 0 || !sameInts( state.Board.Hexes[ lake ].Lake , LakeNumbers ) || state.Board.Hexes[ lake ].Number != 0 { t.Fatalf( "%d seats: no lake turned over" , seats ) }
		if len( state.FogNumbers ) < discs - 1 { t.Errorf( "the lake took a disc" ) }
		if !sameInts( state.Players[ 0 ].Fish , []int{ 3 } ) || len( state.Fishing.Finders ) != 0 { t.Errorf( "%d seats: the finder holds %v, finders %v" , seats , state.Players[ 0 ].Fish , state.Fishing.Finders ) }
	}
}

// 5 fish are a ship, which counts as built this turn and does what any ship
// does where it goes.
func TestFishBuyShip( t *testing.T ) {
	state , rng := fishSea( "castaways" , 3 , 4 )
	// Out of the way of the ships.
	state.Board.Pirate = -1
	path := seaPath( t , state , 2 )
	first , second := edgeBetween( state , path[ 0 ] , path[ 1 ] ) , edgeBetween( state , path[ 1 ] , path[ 2 ] )
	settle( state , 0 , path[ 0 ] , false )
	state.Board.Gifts = []Gift{ { Kind: GiftPoint , Edge: first , Resource: -1 } }
	buy := func( edge int ) Action { return Action{ Type: ActSpendFish , Fish: FishShip , Edge: edge } }
	state.Players[ 0 ].Fish = []int{ 1 , 3 }
	refused( t , state , rng , 0 , buy( first ) )
	state.Players[ 0 ].Fish = []int{ 2 , 2 , 3 , 3 }
	refused( t , state , rng , 0 , buy( second ) )
	if legal := state.ViewFor( 0 ).Legal; !slices.Contains( legal.FishBuys , FishShip ) || !has( legal.FishShips , first ) || legal.FishPrices[ FishShip ] != 5 { t.Errorf( "legal %v, ships %v, prices %v" , legal.FishBuys , legal.FishShips , legal.FishPrices ) }
	// Before the roll too.
	state.Phase , state.Rolled = PhaseRoll , false
	apply( t , state , rng , 0 , buy( first ) )
	player := state.Players[ 0 ]
	if !state.Board.Edges[ first ].ship() || state.Board.Edges[ first ].Owner != 0 || player.Ships != PiecesShips - 1 || state.Phase != PhaseRoll { t.Errorf( "edge %+v, %d ships left, phase %s" , state.Board.Edges[ first ] , player.Ships , state.Phase ) }
	if !sameInts( player.Fish , []int{ 2 , 3 } ) { t.Errorf( "left with %v" , player.Fish ) }
	if player.Finds != 1 { t.Error( "the ship did not pick up the find" ) }
	if state.movable( 0 , first ) { t.Error( "a ship bought this turn may move" ) }
	apply( t , state , rng , 0 , buy( second ) )
	state.Players[ 0 ].Ships , state.Players[ 0 ].Fish = 0 , []int{ 3 , 3 }
	refused( t , state , rng , 0 , buy( state.shipSpots( 0 , -1 )[ 0 ] ) )

	// No ships on the home island.
	home , home_rng := fishingMain( 3 )
	home.Players[ 0 ].Fish = []int{ 3 , 3 }
	refused( t , home , home_rng , 0 , buy( 0 ) )
	if prices := home.ViewFor( 0 ).Legal.FishPrices; len( prices ) != 5 { t.Errorf( "the base island sells %v" , prices ) }
}

// A road bought with fish turns over the fog like any other.
func TestFishRoadFindsLand( t *testing.T ) {
	state , rng := fishSea( "mist" , 4 , 4 )
	hidden := func( vertex int ) bool { return state.Board.touches( vertex , Fog ) }
	spot := -1
	for seed := uint64( 4 ); spot < 0 && seed < 60; seed++ {
		state , rng = fishSea( "mist" , 4 , seed )
		for edge , e := range state.Board.Edges {
			if state.Board.roadSide( edge ) && hidden( e.A ) != hidden( e.B ) { spot = edge }
		}
	}
	if spot < 0 { t.Fatal( "no road leads to the fog" ) }
	from := state.Board.Edges[ spot ].A
	if hidden( from ) { from = state.Board.Edges[ spot ].B }
	settle( state , 0 , from , false )
	state.Players[ 0 ].Fish = []int{ 2 , 3 }
	before := len( state.FogHexes )
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: spot } )
	if len( state.FogHexes ) >= before { t.Error( "nothing was turned over" ) }
}

// 2 fish send the pirate off the board, robbing nobody, and the next 7 can
// bring it back.
func TestFishPirate( t *testing.T ) {
	state , rng := fishSea( "islets" , 4 , 4 )
	buy := Action{ Type: ActSpendFish , Fish: FishPirate }
	if !state.piratePlaced() { t.Fatal( "no pirate" ) }
	give( state , 1 , Res{ 2 } )
	state.Players[ 0 ].Fish = []int{ 1 , 1 , 2 }
	apply( t , state , rng , 0 , buy )
	if state.Board.Pirate != -1 || state.Phase != PhaseMain || state.Players[ 1 ].Hand.Total() != 2 || !sameInts( state.Players[ 0 ].Fish , []int{ 1 , 1 } ) { t.Errorf( "pirate on %d, phase %s, fish %v" , state.Board.Pirate , state.Phase , state.Players[ 0 ].Fish ) }
	refused( t , state , rng , 0 , buy )
	state.Phase = PhaseRobber
	state.Steps = []string{ PhaseMain }
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: state.pirateSpots()[ 0 ] } )
	if !state.piratePlaced() { t.Error( "the pirate did not come back" ) }

	// Weaver Isles: only for a player who trades with a village.
	state , rng = fishSea( "weavers" , 4 , 4 )
	state.Players[ 0 ].Fish = []int{ 2 }
	refused( t , state , rng , 0 , buy )
	state.Players[ 0 ].Villages = []int{ 0 }
	apply( t , state , rng , 0 , buy )

	// Great Works has no pirate to send.
	state , rng = fishSea( "works" , 4 , 4 )
	state.Players[ 0 ].Fish = []int{ 2 }
	refused( t , state , rng , 0 , buy )
	if _ , found := state.ViewFor( 0 ).Legal.FishPrices[ FishPirate ]; found { t.Error( "Great Works sells the pirate's leave" ) }
}

// Castaway Shores: the bandit leaves with 2 fish although it may stand only on
// numbered hexes, and comes back to the main island, the lake included. The
// lake's corners can be settled, and a harbor keeps off a ground's shore.
func TestFishingCastaways( t *testing.T ) {
	state , rng := fishSea( "castaways" , 4 , 4 )
	lake := lakeIndex( state )
	state.Board.Robber = pickHex( t , state , "with a number" , func( hex int ) bool { return state.Board.Hexes[ hex ].Number > 0 } )
	state.Players[ 0 ].Fish = []int{ 2 }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	if state.Board.Robber != -1 { t.Errorf( "bandit on %d" , state.Board.Robber ) }
	spots := state.robberSpots()
	if !has( spots , lake ) { t.Error( "the bandit may not go to the lake" ) }
	for _ , hex := range spots {
		if state.Board.Hexes[ hex ].Region != 1 { t.Errorf( "the bandit may go to region %d" , state.Board.Hexes[ hex ].Region ) }
	}
	if !state.settleable( 0 , state.Board.Hexes[ lake ].Vertices[ 0 ] , true ) { t.Error( "nobody may settle by the lake" ) }
	ground := state.Board.Grounds[ 0 ]
	settle( state , 0 , ground.Vertices[ 1 ] , false )
	for i := 0; i < 2; i++ {
		if state.harborSpot( 0 , state.Board.edgeBetween( ground.Vertices[ i ] , ground.Vertices[ i + 1 ] ) ) { t.Error( "a harbor fits on a fishing ground" ) }
	}
}

// Great Works: the boot's holder needs a point more and the highest work, or
// to finish one, which wins whatever the points.
func TestBootInGreatWorks( t *testing.T ) {
	state , _ := fishSea( "works" , 4 , 4 )
	target := state.Rules().WinPoints
	state.Fishing.Boot = 0
	count := 0
	for v := range state.Board.Vertices {
		if count < target / 2 && state.Board.dry( v ) { settle( state , 0 , v , true ); count++ }
	}
	state.Players[ 0 ].Work , state.Players[ 0 ].WorkLevel = "stage" , 1
	if got := state.Points( 0 , true ); got != target { t.Fatalf( "%d points, want %d" , got , target ) }
	if state.wins( 0 ) { t.Error( "the boot's holder won without the extra point" ) }
	state.Players[ 0 ].Dev = []DevCard{ { Kind: VictoryPoint } }
	if !state.wins( 0 ) { t.Error( "a point more and the highest work did not win" ) }
	state.Players[ 1 ].WorkLevel = 1
	if state.wins( 0 ) { t.Error( "won with a rival's work as high" ) }
	state.Players[ 0 ].Dev , state.Players[ 0 ].WorkLevel = nil , WorkLevels
	if !state.wins( 0 ) { t.Error( "the finished work did not win" ) }
}

// Whole games between bots on every map: sound at every move, no token lost,
// and somebody wins.
func TestBotsFinishFishingAtSea( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioFishing ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , bought := 0 , map[ string ]int{}
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					rng := rand.New( rand.NewPCG( seed , 99 ) )
					state := New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , fishSeaOptions( seats , sea ) )
					tokens := len( fishTokensHeld( state ) )
					bots := slices.Repeat( []bool{ true } , seats )
					for moves := 0; state.Phase != PhaseFinished; moves++ {
						if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
						seat , action , ok := BotNext( state , bots )
						if !ok { t.Fatalf( "seed %d: nobody has a move in phase %s" , seed , state.Phase ) }
						if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d was refused %+v in %s: %v" , seed , state.TurnNo , seat , action , state.Phase , err ) }
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
						if held := len( fishTokensHeld( state ) ); held != tokens { t.Fatalf( "seed %d turn %d: %d tokens, want %d" , seed , state.TurnNo , held , tokens ) }
						if action.Type == ActSpendFish { bought[ action.Fish ]++ }
					}
					turns += state.TurnNo
				}
				t.Logf( "%.0f turns, bought %v" , float64( turns ) / float64( *seaGames ) , bought )
			} )
		}
	}
}
