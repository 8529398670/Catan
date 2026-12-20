package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Tests of Merchant Trains on a sea map (docs/spec/06-combinations.md, X-14).

func trainsSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.WinPoints = 0
	options.Scenarios = []string{ ScenarioTrains }
	return
}

// trainsSea is seat 0 in its main phase on an empty board.
func trainsSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , trainsSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// The sheet's table: the five maps it calls playable, to 2 points more than
// their own, with no third expansion.
func TestTrainsSeaOptions( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			options := Options{ Board: BoardStandard , Sea: sea , Scenarios: []string{ ScenarioTrains } }
			reason , got := Clash( options , seats ) , options.Normalize( seats )
			if !slices.Contains( []string{ "islets" , "archipelago" , "divide" , "castaways" , "open" } , sea ) {
				if reason == "" || got.Sea != sea || len( got.Scenarios ) != 0 || got.WinPoints != seaModes[ sea ].win { t.Errorf( "%s: %q, %+v" , sea , reason , got ) }
				continue
			}
			if reason != "" || got.Sea != sea || !got.Plays( ScenarioTrains ) { t.Errorf( "%s, %d seats: %q, %+v" , sea , seats , reason , got ) }
			if want := seaModes[ sea ].win + 2; got.WinPoints != want { t.Errorf( "%s plays to %d, want %d" , sea , got.WinPoints , want ) }
		}
	}
	for _ , options := range []Options{
		{ Sea: "islets" , Cities: true , Scenarios: []string{ ScenarioTrains } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioTrains , ScenarioFishing } } ,
	} {
		if Clash( options , 4 ) == "" { t.Errorf( "%+v is allowed" , options ) }
	}
}

// Where the watering holes lie on every map, their starts, the numbers, and
// where the bandit and the pirate begin.
func TestTrainsSeaMaps( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioTrains ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					state , _ := trainsSea( sea , seats , seed )
					checkTrainsSea( t , sea , seats , state )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

func checkTrainsSea( t *testing.T , sea string , seats int , state *State ) {
	board := &state.Board
	near := board.neighbors()
	holes , doubles , twos := []int{} , 0 , 0
	for i , hex := range board.Hexes {
		if hex.Terrain == WateringHole {
			holes = append( holes , i )
			if hex.Number != 0 || hex.Region == 0 { t.Errorf( "the hole is %+v" , hex ) }
			for _ , next := range near[ i ] {
				if slices.Contains( []string{ "islets" , "divide" , "castaways" } , sea ) && !board.Hexes[ next ].land() { t.Errorf( "the hole touches %s" , board.Hexes[ next ].Terrain ) }
			}
		} else if hex.land() && hex.Terrain != Desert && hex.Number == 0 && sea != "castaways" { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
		if hex.Second != 0 {
			doubles++
			if hex.Number != 12 || hex.Second != 2 { t.Errorf( "two numbers on %+v" , hex ) }
		}
		if hex.Region == 1 && hex.Number == 2 { twos++ }
		if red( hex.Number ) {
			if hex.Terrain == GoldField { t.Errorf( "a %d on gold" , hex.Number ) }
			for _ , next := range near[ i ] {
				if red( board.Hexes[ next ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , next ) }
			}
		}
	}
	count , supply := 1 , TrainsWagons
	if seats > 4 { count , supply = 2 , TrainsWagonsLarge }
	if len( holes ) != count { t.Fatalf( "%d holes, want %d" , len( holes ) , count ) }
	if count == 2 && ( has( near[ holes[ 0 ] ] , holes[ 1 ] ) ) { t.Error( "the holes touch" ) }
	if state.Trains.Supply != supply || len( state.Trains.Starts ) != 3 * count { t.Fatalf( "supply %d, starts %v" , state.Trains.Supply , state.Trains.Starts ) }
	for i , edge := range state.Trains.Starts {
		if holeSide( state , edge ) || has( state.Trains.Starts[ :i ] , edge ) { t.Errorf( "start %d" , edge ) }
	}
	// A 2 that made way for a hole shares a hex; a desert's hole leaves it.
	want := 1
	if ( sea == "islets" && seats == 4 ) || ( sea == "open" && seats >= 4 ) { want = 0 }
	if doubles != want { t.Errorf( "%d hexes with two numbers, want %d" , doubles , want ) }
	if want == 1 && twos != 0 && sea != "open" { t.Errorf( "the 2 is still there" ) }
	switch sea {
	case "islets" , "open" , "archipelago":
		if board.Robber != -1 { t.Errorf( "bandit on %d" , board.Robber ) }
	case "divide":
		if board.Robber < 0 || board.Hexes[ board.Robber ].Terrain != Desert { t.Errorf( "bandit on %d" , board.Robber ) }
	case "castaways":
		if !has( holes , board.Robber ) { t.Errorf( "bandit on %d" , board.Robber ) }
	}
	if off := sea == "open" || sea == "archipelago"; off != ( board.Pirate < 0 ) { t.Errorf( "pirate on %d" , board.Pirate ) }
	for _ , hole := range holes {
		if state.banditHex( hole ) != ( sea == "castaways" ) { t.Errorf( "the bandit and the hole" ) }
		spots := 0
		for _ , vertex := range board.Hexes[ hole ].Vertices {
			if state.settlementSpot( 0 , vertex , true ) { spots++ }
		}
		if sea != "open" && spots == 0 { t.Error( "nobody can settle at the hole" ) }
	}
	if sea != "castaways" && len( board.Harbors ) != len( seaHarborKinds( seats ) ) { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
}

// Trains go to sea, past the pirate too; a ship under a wagon counts twice and
// one without it once, and a building between two wagons is worth a point.
func TestTrainsSeaWagons( t *testing.T ) {
	state , _ := trainsSea( "archipelago" , 3 , 4 )
	path := seaPath( t , state , 3 )
	settle( state , 0 , path[ 0 ] , false )
	edges := []int{}
	for i := 1; i < len( path ); i++ {
		edges = append( edges , edgeBetween( state , path[ i - 1 ] , path[ i ] ) )
		state.Board.Edges[ edges[ i - 1 ] ].lay( 0 , KindShip )
	}
	ships := len( edges )
	if got := state.roadLength( 0 ); got != ships { t.Fatalf( "%d ships are a route of %d" , ships , got ) }
	// A train coming along the first ship, its front at sea, with the pirate
	// beside its next step.
	state.Trains.Trains = []Train{ { Start: state.Trains.Starts[ 0 ] , Edges: []int{ edges[ 0 ] } , Front: path[ 1 ] } }
	state.Board.Pirate = state.Board.seaOf( edges[ 1 ] )
	if got := state.roadLength( 0 ); got != ships + 1 { t.Errorf( "with a wagon the route is %d" , got ) }
	if !has( state.wagonSpots() , edges[ 1 ] ) { t.Fatalf( "the pirate stops the train: %v" , state.wagonSpots() ) }
	state.layWagon( edges[ 1 ] )
	if got := state.Players[ 0 ].RoadLength; got != ships + 2 { t.Errorf( "with two wagons the route is %d" , got ) }
	points := state.trainPoints( 0 )
	settle( state , 0 , path[ 1 ] , false )
	if got := state.trainPoints( 0 ); got != points + 1 { t.Errorf( "a building between wagons is worth %d" , got - points ) }
}

// In Castaway Shores the bandit may leave the hole and come back to it.
func TestTrainsSeaBandit( t *testing.T ) {
	state , _ := trainsSea( "castaways" , 4 , 4 )
	hole := landOf2( state , WateringHole )
	if has( state.robberSpots() , hole ) { t.Error( "the bandit is on the hole already" ) }
	state.Board.Robber = state.robberSpots()[ 0 ]
	if !has( state.robberSpots() , hole ) { t.Error( "the bandit cannot go back" ) }
}

// Bots finish every map at every size, lay wagons at sea on the way, and have
// no move refused.
func TestTrainsSeaBotGames( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioTrains ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , wagons , afloat , bonus := 0 , 0 , 0 , 0
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					state := tradeSeaPlay( t , seats , seed , trainsSeaOptions( seats , sea ) , func( state *State ) {
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
					} )
					if state.Phase != PhaseFinished { t.Fatalf( "seed %d: no winner" , seed ) }
					turns += state.TurnNo
					for _ , train := range state.Trains.Trains {
						wagons += len( train.Edges )
						for _ , edge := range train.Edges {
							if !state.Board.roadSide( edge ) { afloat++ }
						}
					}
					for seat := range state.Players { bonus += state.trainPoints( seat ) }
				}
				games := float64( *seaGames )
				if wagons == 0 { t.Error( "no wagon was laid" ) }
				t.Logf( "%.0f turns, %.1f wagons, %.1f at sea, %.1f points from them" , float64( turns ) / games , float64( wagons ) / games , float64( afloat ) / games , float64( bonus ) / games )
			} )
		}
	}
}
