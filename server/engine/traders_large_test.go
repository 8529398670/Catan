package engine

import (
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// tradersScenarios is the Traders & Barbarians scenarios, all with an island
// for five and six seats.
var tradersScenarios = []string{ ScenarioFishing , ScenarioRivers , ScenarioTrains , ScenarioBarbarians , ScenarioCommerce }

// largeMain is a five or six seat game of a scenario past setup with an empty
// board, seat 0 in its main phase.
func largeMain( n int , scenario string ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Scenarios: []string{ scenario } , Board: BoardLarge , Paired: true } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// tally counts a board's terrains and number discs.
func tally( board *Board ) ( terrains map[ string ]int , numbers map[ int ]int ) {
	terrains , numbers = map[ string ]int{} , map[ int ]int{}
	for _ , hex := range board.Hexes {
		terrains[ hex.Terrain ]++
		numbers[ hex.Number ]++
	}
	return
}

// counted fails the test unless the board has these terrains and no others.
func counted( t *testing.T , board *Board , want map[ string ]int ) {
	t.Helper()
	terrains , _ := tally( board )
	for name , count := range terrains {
		if want[ name ] != count { t.Errorf( "terrains %v, want %v" , terrains , want ) ; return }
	}
	if len( terrains ) != len( want ) { t.Errorf( "terrains %v, want %v" , terrains , want ) }
}

// T-12.1: the bigger island past four seats, paired turns, no special
// building phase, 24 of each card; a table for six that starts with four
// gets the smaller island.
func TestLargeTradersOptions( t *testing.T ) {
	for _ , id := range tradersScenarios {
		board := BoardLarge
		if id == ScenarioCommerce { board = BoardHuge }
		got := ( Options{ Scenarios: []string{ id } , Board: BoardStandard , Building: true } ).Normalize( 6 )
		if !got.Plays( id ) || got.Board != board || got.Building || !got.Paired || got.WinPoints != max( WinningPoints , ScenarioWinPoints( id ) ) { t.Errorf( "%s: %+v" , id , got ) }
		four := New( newRng() , seatList( 4 ) , got )
		if four.Options.Board != BoardStandard || len( four.Board.Hexes ) != 19 { t.Errorf( "%s: 4 seats on %d hexes" , id , len( four.Board.Hexes ) ) }
		six := New( newRng() , seatList( 6 ) , got )
		if len( six.Board.Harbors ) != 11 || six.Bank != ( Res{ 24 , 24 , 24 , 24 , 24 } ) { t.Errorf( "%s: %d harbors, bank %v" , id , len( six.Board.Harbors ) , six.Bank ) }
	}
}

// T-12.3: two lakes inland, the second paying on 4 and 10; eight grounds of
// three corners each with no harbor on them; 43 tokens and the boot.
func TestLargeFishingBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		state := New( rand.New( rand.NewPCG( seed , 12 ) ) , seatList( 5 + int( seed % 2 ) ) , Options{ Scenarios: []string{ ScenarioFishing } } )
		board := &state.Board
		counted( t , board , map[ string ]int{ Forest: 6 , Pasture: 6 , Fields: 6 , Hills: 5 , Mountains: 5 , Lake: 2 } )
		near := board.neighbors()
		lakes := [][]int{}
		for i , hex := range board.Hexes {
			if hex.Terrain != Lake { continue }
			if len( near[ i ] ) != 6 { t.Errorf( "seed %d: lake %d on the coast" , seed , i ) }
			lakes = append( lakes , hex.lakeNumbers() )
		}
		if len( lakes ) != 2 || len( lakes[ 0 ] ) + len( lakes[ 1 ] ) != 6 { t.Errorf( "lakes %v" , lakes ) }
		numbers , used := []int{} , map[ int ]bool{}
		for _ , ground := range board.Grounds {
			numbers = append( numbers , ground.Number )
			if len( ground.Vertices ) != 3 { t.Fatalf( "ground %+v" , ground ) }
			for i , vertex := range ground.Vertices {
				if used[ vertex ] { t.Errorf( "corner %d on two grounds" , vertex ) }
				used[ vertex ] = true
				if i == 0 { continue }
				edge := board.edgeBetween( ground.Vertices[ i - 1 ] , vertex )
				if edge < 0 || len( board.Edges[ edge ].Hexes ) != 1 { t.Fatalf( "ground %+v is not on the coast" , ground ) }
				for _ , harbor := range board.Harbors {
					if harbor.Edge == edge { t.Errorf( "seed %d: a harbor on a ground's side" , seed ) }
				}
			}
		}
		slices.Sort( numbers )
		if !sameInts( numbers , []int{ 4 , 5 , 5 , 6 , 8 , 9 , 9 , 10 } ) { t.Errorf( "ground numbers %v" , numbers ) }
		if held := fishTokensHeld( state ); len( held ) != 44 { t.Errorf( "%d tokens" , len( held ) ) }
	}
}

// T-12.3: each lake pays on its own numbers.
func TestSecondLakePays( t *testing.T ) {
	for sum , want := range map[ int ]bool{ 2: false , 3: false , 4: true , 10: true , 11: false } {
		state , rng := largeMain( 5 , ScenarioFishing )
		state.Board.Grounds = nil
		for _ , hex := range state.Board.Hexes {
			if hex.Terrain == Lake && sameInts( hex.lakeNumbers() , SecondLakeNumbers ) { settle( state , 2 , hex.Vertices[ 0 ] , false ) }
		}
		state.produceFish( rng , sum )
		if got := len( state.Players[ 2 ].Fish ) > 0 || state.Fishing.Boot == 2; got != want { t.Errorf( "a %d paid: %v" , sum , got ) }
	}
}

// T-12.4: three rivers, each a run of hexes from its source to the sea with a
// bridge site where the water leaves each hex, and the bandit on a swamp.
func TestLargeRiversBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		board := NewRiversBoard( rand.New( rand.NewPCG( seed , 13 ) ) , 6 )
		counted( t , &board , map[ string ]int{ Hills: 5 , Forest: 6 , Pasture: 6 , Fields: 6 , Mountains: 5 , Swamp: 2 } )
		_ , numbers := tally( &board )
		if numbers[ 0 ] != 2 || numbers[ 2 ] != 2 || numbers[ 12 ] != 2 { t.Errorf( "numbers %v" , numbers ) }
		seen := map[ int ]bool{}
		mouths := 0
		for _ , edge := range board.Bridges {
			if edge < 0 || seen[ edge ] { t.Fatalf( "bridge sites %v" , board.Bridges ) }
			seen[ edge ] = true
			sides := board.Edges[ edge ].Hexes
			if len( sides ) == 1 { mouths++ }
			for _ , hex := range sides {
				if !board.Hexes[ hex ].River { t.Errorf( "bridge site %d leaves the river" , edge ) }
			}
		}
		if len( seen ) != 10 || mouths != 3 { t.Errorf( "%d bridge sites, %d on the coast" , len( seen ) , mouths ) }
		if board.Hexes[ board.Robber ].Terrain != Swamp { t.Errorf( "bandit on %s" , board.Hexes[ board.Robber ].Terrain ) }
	}
}

// T-12.5: two watering holes, each with three starts, and 33 wagons.
func TestLargeTrainsBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		state := New( rand.New( rand.NewPCG( seed , 14 ) ) , seatList( 6 ) , Options{ Scenarios: []string{ ScenarioTrains } } )
		counted( t , &state.Board , map[ string ]int{ Forest: 6 , Pasture: 6 , Fields: 6 , Hills: 5 , Mountains: 5 , WateringHole: 2 } )
		if state.Trains.Supply != 33 || len( state.Trains.Starts ) != 6 || state.Board.Robber != -1 { t.Errorf( "trains %+v, bandit %d" , state.Trains , state.Board.Robber ) }
		for i , edge := range state.Trains.Starts {
			if holeSide( state , edge ) || has( state.Trains.Starts[ :i ] , edge ) { t.Errorf( "starts %v" , state.Trains.Starts ) }
		}
	}
}

// T-12.6: the numbers in their places, two castles and two deserts, the coast
// and the middle dealt apart, 48 barbarians with two ashore, the same deck.
func TestLargeSiegeBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 10; seed++ {
		state := New( rand.New( rand.NewPCG( seed , 15 ) ) , seatList( 5 ) , Options{ Scenarios: []string{ ScenarioBarbarians } } )
		board := &state.Board
		counted( t , board , map[ string ]int{ Hills: 5 , Forest: 5 , Pasture: 5 , Fields: 6 , Mountains: 5 , Desert: 2 , CastleHex: 2 } )
		outer , order := map[ string ]int{} , []int{}
		for i , hex := range state.Siege.Coast {
			outer[ board.Hexes[ hex ].Terrain ]++
			order = append( order , board.Hexes[ hex ].Number )
			next := state.Siege.Coast[ ( i + 1 ) % len( state.Siege.Coast ) ]
			if !has( board.neighbors()[ hex ] , next ) && i != 5 && i != 11 { t.Errorf( "coast hexes %d and %d are apart" , hex , next ) }
		}
		for i , number := range []int{ 5 , 4 , 12 , 9 , 3 , 8 , 9 , 10 , 11 , 5 , 2 , 6 } {
			if order[ i ] != number { t.Fatalf( "coast order %v" , order ) }
		}
		if outer[ Hills ] != 3 || outer[ Forest ] != 3 || outer[ Pasture ] != 2 || outer[ Fields ] != 2 || outer[ Mountains ] != 2 { t.Errorf( "coast %v" , outer ) }
		if barbariansCounted( state ) != 48 || state.Siege.Supply != 46 || len( state.Deck ) != 26 { t.Errorf( "supply %d, %d cards" , state.Siege.Supply , len( state.Deck ) ) }
		sides := 0
		for i := range board.Edges {
			if state.castleSide( i ) { sides++ }
		}
		if sides != 12 { t.Errorf( "%d castle sides" , sides ) }
	}
}

// T-12.6: a 5 or a 9 lands a barbarian on both its coastal hexes, with one
// barbarian left only on the first.
func TestLargeSiegeLanding( t *testing.T ) {
	doubles := 0
	for seed := uint64( 1 ); seed <= 40; seed++ {
		state , _ := largeMain( 6 , ScenarioBarbarians )
		before := append( []int{} , state.Siege.Camps... )
		if seed > 20 { state.Siege.Supply = 1 }
		supply := state.Siege.Supply
		state.landing( rand.New( rand.NewPCG( seed , 4 ) ) )
		landed := map[ int ]int{}
		for _ , entry := range state.Log {
			if entry.Kind != "landing" { continue }
			if _ , on := entry.Args[ "count" ]; on { landed[ entry.Args[ "sum" ].(int) ]++ }
		}
		total := 0
		for sum , count := range landed {
			total += count
			if supply > 1 && count != len( state.coastal( sum ) ) { t.Errorf( "seed %d: %d landed on the %d" , seed , count , sum ) }
			if count == 2 { doubles++ }
		}
		grown := 0
		for hex , camp := range state.Siege.Camps { grown += camp - before[ hex ] }
		if grown != total || supply - state.Siege.Supply != total || state.Siege.Supply < 0 { t.Errorf( "seed %d: landed %d, camps grew %d, supply %d to %d" , seed , total , grown , supply , state.Siege.Supply ) }
	}
	if doubles == 0 { t.Error( "no number landed on two hexes" ) }
}

// T-12.7: 37 hexes with seven commodity hexes, five of them open, the numbers
// in their places, eleven harbors off the closed sides, 37 cards, and one
// stack of 18 a kind.
func TestLargeCommerceBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 10; seed++ {
		state := New( rand.New( rand.NewPCG( seed , 16 ) ) , seatList( 6 ) , Options{ Scenarios: []string{ ScenarioCommerce } } )
		board := &state.Board
		counted( t , board , map[ string ]int{ Forest: 6 , Pasture: 6 , Fields: 6 , Hills: 5 , Mountains: 5 , Desert: 2 , Quarry: 3 , Glassworks: 3 , Palace: 1 } )
		_ , numbers := tally( board )
		for number , count := range map[ int ]int{ 0: 9 , 2: 2 , 3: 3 , 4: 3 , 5: 3 , 6: 3 , 8: 3 , 9: 3 , 10: 3 , 11: 3 , 12: 2 } {
			if numbers[ number ] != count { t.Errorf( "%d hexes of %d, want %d" , numbers[ number ] , number , count ) }
		}
		for _ , hex := range board.Hexes {
			_ , land := terrainResource[ hex.Terrain ]
			if land != ( hex.Number > 0 ) { t.Errorf( "%s has number %d" , hex.Terrain , hex.Number ) }
		}
		open , closed := 0 , 0
		for _ , plaza := range board.Plazas {
			switch len( plaza.Paths ) {
			case 6: open++
			case 4: closed++
			}
		}
		sides := 0
		for i := range board.Edges {
			if board.closedSide( i ) { sides++ }
		}
		if open != 5 || closed != 2 || sides != 6 { t.Errorf( "%d open, %d closed, %d closed sides" , open , closed , sides ) }
		for _ , harbor := range board.Harbors {
			if board.closedSide( harbor.Edge ) { t.Error( "harbor on a closed side" ) }
		}
		// An open hex on the coast has its corners and sides for building.
		glass := board.Hexes[ 3 ]
		for corner , vertex := range glass.Vertices {
			if board.closedCorner( vertex ) { t.Errorf( "corner %d of the open glassworks is closed" , corner ) }
			if side := board.edgeBetween( vertex , glass.Vertices[ ( corner + 1 ) % 6 ] ); !board.roadSide( side ) { t.Errorf( "side %d of the open glassworks takes no road" , corner ) }
		}
		if len( state.Commerce.Raiders ) != 3 || has( state.Commerce.Raiders , -1 ) { t.Errorf( "raiders %v" , state.Commerce.Raiders ) }
		if len( state.Commerce.Stacks ) != 3 { t.Fatalf( "%d stacks" , len( state.Commerce.Stacks ) ) }
		for _ , stack := range state.Commerce.Stacks {
			if len( stack ) != 18 { t.Errorf( "a stack of %d" , len( stack ) ) }
		}
		kinds := map[ string ]int{}
		for _ , card := range state.Deck { kinds[ card ]++ }
		if len( state.Deck ) != 37 || kinds[ Knight ] != 22 || kinds[ RoadBuilding ] != 6 || kinds[ CardJourney ] != 6 { t.Errorf( "deck %v" , kinds ) }
		if state.rerolls( [ 2 ]int{ 1 , 1 } ) || state.rerolls( [ 2 ]int{ 6 , 6 } ) { t.Error( "a 2 or 12 is rolled again" ) }
	}
}

// T-12.7: the hexes of a kind hand out one stack.
func TestLargeCommerceStacks( t *testing.T ) {
	state , _ := largeMain( 5 , ScenarioCommerce )
	for i := range state.Commerce.Carts { state.Commerce.Carts[ i ].Vertex = 0 }
	before := state.ViewFor( 0 ).Commerce.Piles
	for i , plaza := range state.Board.Plazas {
		if plaza.Kind != Quarry { continue }
		state.Commerce.Carts[ 0 ] = Cart{ Vertex: plaza.Vertex , Level: 1 }
		state.arrive( 0 , i )
		break
	}
	for i , pile := range state.ViewFor( 0 ).Commerce.Piles {
		want := before[ i ]
		if state.Board.Plazas[ i ].Kind == Quarry { want-- }
		if pile != want { t.Errorf( "%s has %d, want %d" , state.Board.Plazas[ i ].Kind , pile , want ) }
	}
}

// T-12.2: the paired player, three to the left, uses the scenario in their
// part of the turn: spends fish, pays for the vote first, marches a knight and
// moves the wagon.
func TestLargeTradersPairedTurn( t *testing.T ) {
	state , rng := largeMain( 5 , ScenarioFishing )
	state.Board.Robber = 2
	state.Players[ 3 ].Fish = []int{ 2 }
	state.Fishing.Boot = 3
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if !state.Paired || state.Actor != 3 { t.Fatalf( "paired %v actor %d" , state.Paired , state.Actor ) }
	apply( t , state , rng , 3 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	apply( t , state , rng , 3 , Action{ Type: ActPassBoot , Target: 1 } )
	if state.Board.Robber != -1 || state.Fishing.Boot != 1 { t.Errorf( "bandit %d boot %d" , state.Board.Robber , state.Fishing.Boot ) }

	// Both parts of the turn can earn a wagon, each with its own vote.
	state , rng = largeMain( 6 , ScenarioTrains )
	for seat := range state.Players { state.Players[ seat ].Hand = Res{ 0 , 0 , 2 , 0 , 0 } }
	endWithVote( t , state , rng )
	spot := state.choiceOf( 0 ).Spots[ 0 ]
	answer( t , state , rng , 0 , Action{ Give: Res{ 0 , 0 , 1 , 0 , 0 } , Edge: spot } )
	for seat := 1; seat < 6; seat++ { answer( t , state , rng , seat , Action{} ) }
	if state.Phase == PhaseChoice { answer( t , state , rng , 0 , Action{ Edge: spot } ) }
	if !state.Paired || state.Actor != 3 || len( state.Trains.Trains ) != 1 { t.Fatalf( "paired %v actor %d trains %+v" , state.Paired , state.Actor , state.Trains.Trains ) }
	state.Trains.Earned = true
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	for _ , seat := range []int{ 3 , 4 , 5 , 0 , 1 , 2 } {
		choice := state.choiceOf( seat )
		if choice == nil || choice.Kind != ChoiceBid { t.Fatalf( "seat %d is not next to bid: %+v" , seat , state.Choices ) }
		answer( t , state , rng , seat , Action{} )
	}
	if choice := state.choiceOf( 3 ); choice == nil || choice.Kind != ChoiceWagon { t.Fatalf( "with no bids: %+v" , state.Choices ) }
	answer( t , state , rng , 3 , Action{ Edge: state.choiceOf( 3 ).Spots[ 0 ] } )
	if state.Paired || state.Turn != 1 || state.Phase != PhaseRoll || state.Trains.Supply != 31 { t.Errorf( "turn %d %s, %d wagons left" , state.Turn , state.Phase , state.Trains.Supply ) }

	// A march in each part, and a hex is freed as each part ends.
	state , rng = largeMain( 6 , ScenarioBarbarians )
	two := hexNumbered( t , state , 2 )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	sides := sidesOf( state , two )
	state.placeLance( 3 , sides[ 0 ] )
	state.placeLance( 3 , state.freeSides( true )[ 0 ] )
	moves := state.marches( 3 )
	if len( moves ) == 0 { t.Fatal( "the paired player cannot march" ) }
	if err := Apply( state , rng , 3 , Action{ Type: ActEndTurn } ); err == nil && len( state.bound( 3 ) ) > 0 { t.Error( "ended with a knight on the castle" ) }
	state.Siege.Knights[ 1 ].Edge = sides[ 1 ]
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	if state.Siege.Camps[ two ] != 0 || state.Players[ 3 ].Prisoners != 1 || state.Turn != 1 { t.Errorf( "camp %d, %d prisoners, turn %d" , state.Siege.Camps[ two ] , state.Players[ 3 ].Prisoners , state.Turn ) }

	// A wagon move in each part.
	state , rng = largeMain( 6 , ScenarioCommerce )
	for i := range state.Commerce.Carts { state.Commerce.Carts[ i ].Vertex = state.Board.Hexes[ 1 ].Vertices[ 3 ] }
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: state.commerceLegal( 0 ).Steps[ 0 ].To } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	legal := state.ViewFor( 3 ).Legal.Commerce
	if legal == nil || len( legal.Steps ) == 0 || state.Commerce.Moving { t.Fatalf( "the paired player's wagon: %+v" , legal ) }
	apply( t , state , rng , 3 , Action{ Type: ActMoveWagon , Vertex: legal.Steps[ 0 ].To } )
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	if state.Turn != 1 || state.Phase != PhaseRoll { t.Errorf( "turn %d %s" , state.Turn , state.Phase ) }
}

// Whole games by the bots on every bigger island, the pieces counted after
// every move.
func TestLargeTradersBotGames( t *testing.T ) {
	for _ , id := range tradersScenarios {
		t.Run( id , func( t *testing.T ) {
			t.Parallel()
			counts := map[ string ]int{}
			for seed := uint64( 1 ); seed <= 8; seed++ {
				rng := rand.New( rand.NewPCG( seed , 912 ) )
				seats := 5 + int( seed % 2 )
				state := New( rng , seatList( seats ) , Options{ Scenarios: []string{ id } , Paired: seed != 8 , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
				bots := make( []bool , seats )
				for i := range bots { bots[ i ] = true }
				for moves := 0; state.Phase != PhaseFinished; moves++ {
					if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
					seat , action , ok := BotNext( state , bots )
					if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
					if state.Paired { counts[ "paired " + action.Type ]++ }
					if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err ) }
					counts[ action.Type ]++
					if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
					switch id {
					case ScenarioFishing:
						if held := fishTokensHeld( state ); len( held ) != 44 { t.Fatalf( "seed %d: %d tokens" , seed , len( held ) ) }
					case ScenarioTrains:
						wagons := state.Trains.Supply
						for _ , train := range state.Trains.Trains { wagons += len( train.Edges ) }
						if wagons != TrainsWagonsLarge { t.Fatalf( "seed %d: %d wagons" , seed , wagons ) }
					case ScenarioBarbarians:
						if count := barbariansCounted( state ); count != SiegeBarbariansLarge { t.Fatalf( "seed %d: %d barbarians" , seed , count ) }
					case ScenarioCommerce:
						goods := 0
						for _ , stack := range state.Commerce.Stacks { goods += len( stack ) }
						for _ , cart := range state.Commerce.Carts {
							goods += cart.Delivered
							if cart.Load != "" { goods++ }
						}
						if goods != 54 { t.Fatalf( "seed %d: %d commodities" , seed , goods ) }
					}
				}
				if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
				counts[ "turns" ] += state.TurnNo
			}
			want := map[ string ][]string{
				ScenarioFishing:    { ActSpendFish , "paired " + ActSpendFish },
				ScenarioRivers:     { ActBuildBridge },
				ScenarioBarbarians: { ActMoveKnight , "paired " + ActMoveKnight },
				ScenarioCommerce:   { ActMoveWagon , "paired " + ActMoveWagon },
			}
			for _ , kind := range want[ id ] {
				if counts[ kind ] == 0 { t.Errorf( "no %s in 8 games" , kind ) }
			}
			t.Logf( "8 games: %v" , counts )
		} )
	}
}
