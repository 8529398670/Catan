package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// siegeMain is a Barbarian Attack game past setup with an empty board, seat 0
// in its main phase.
func siegeMain( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioBarbarians } } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// hexNumbered is the coastal hex with this number.
func hexNumbered( t *testing.T , state *State , number int ) ( hex int ) {
	t.Helper()
	hexes := state.coastal( number )
	if len( hexes ) == 0 { t.Fatalf( "no coastal %d" , number ) }
	hex = hexes[ 0 ]
	return
}

// barbariansCounted is every barbarian: on the board, in the supply and taken
// prisoner. It never changes.
func barbariansCounted( state *State ) ( count int ) {
	count = state.Siege.Supply
	for _ , camp := range state.Siege.Camps { count += camp }
	for _ , player := range state.Players { count += player.Prisoners }
	if state.Siege.Bribe != nil { count += state.Siege.Bribe.Carry }
	return
}

// T-10.1: the fixed numbers, the desert and the castle, the coastal terrains,
// the first two barbarians, the scenario's own deck, gold, and 12 points.
func TestSiegeBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 10; seed++ {
		rng := rand.New( rand.NewPCG( seed , 10 ) )
		state := New( rng , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioBarbarians } } )
		board := state.Board
		outer , inner := map[ string ]int{} , map[ string ]int{}
		for i , hex := range board.Hexes {
			if hex.Number != siegeSmall.numbers[ i ] { t.Errorf( "hex %d number %d" , i , hex.Number ) }
			switch {
			case has( siegeSmall.castles , i ):
				if hex.Terrain != CastleHex { t.Errorf( "castle is %s" , hex.Terrain ) }
			case has( siegeSmall.deserts , i ):
				if hex.Terrain != Desert { t.Errorf( "desert is %s" , hex.Terrain ) }
			case has( state.Siege.Coast , i ):
				outer[ hex.Terrain ]++
			default:
				inner[ hex.Terrain ]++
			}
		}
		for name , count := range siegeSmall.outer {
			if outer[ name ] != count { t.Errorf( "coast %v" , outer ) }
		}
		for name , count := range siegeSmall.inner {
			if inner[ name ] != count { t.Errorf( "middle %v" , inner ) }
		}
		order := []int{}
		for _ , hex := range state.Siege.Coast { order = append( order , board.Hexes[ hex ].Number ) }
		want := []int{ 4 , 12 , 9 , 3 , 8 , 10 , 11 , 5 , 2 , 6 }
		for i := range want {
			if order[ i ] != want[ i ] { t.Fatalf( "expel order %v" , order ) }
		}
		if state.Siege.Camps[ hexNumbered( t , state , 2 ) ] != 1 || state.Siege.Camps[ hexNumbered( t , state , 12 ) ] != 1 || state.Siege.Supply != SiegeBarbarians - 2 {
			t.Errorf( "camps %v supply %d" , state.Siege.Camps , state.Siege.Supply )
		}
		kinds := map[ string ]int{}
		for _ , card := range state.Deck { kinds[ card ]++ }
		if len( state.Deck ) != 26 || kinds[ CardMuster ] != 14 || kinds[ CardCapture ] != 4 || kinds[ CardRider ] != 4 || kinds[ CardBribe ] != 4 { t.Errorf( "deck %v" , kinds ) }
		if board.Robber != -1 || !state.GoldOn || state.Rules().WinPoints != SiegeWinPoints { t.Errorf( "robber %d gold %v win %d" , board.Robber , state.GoldOn , state.Rules().WinPoints ) }
	}
}

// The castle's opposite sides share a direction class, and the die faces
// pick them in pairs: 1 and 6, 2 and 5, 3 and 4.
func TestSiegeSlants( t *testing.T ) {
	state , _ := siegeMain( 3 )
	board := &state.Board
	castle := board.Hexes[ siegeSmall.castles[ 0 ] ]
	for corner := 0; corner < 3; corner++ {
		side := func( c int ) int {
			a , b := castle.Vertices[ c % 6 ] , castle.Vertices[ ( c + 1 ) % 6 ]
			for _ , edge := range board.Vertices[ a ].Edges {
				if board.Edges[ edge ].other( a ) == b { return edge }
			}
			return -1
		}
		if board.slant( side( corner ) ) != board.slant( side( corner + 3 ) ) { t.Errorf( "sides %d and %d differ" , corner , corner + 3 ) }
	}
	// Corners 5-0 are the upper left side: 1 or 6; 0-1 the upper right: 2 or
	// 5; 1-2 the right: 3 or 4.
	for _ , want := range []struct{ a , b , class int }{ { 5 , 0 , 1 } , { 0 , 1 , 2 } , { 1 , 2 , 3 } } {
		for _ , edge := range board.Vertices[ castle.Vertices[ want.a ] ].Edges {
			if board.Edges[ edge ].other( castle.Vertices[ want.a ] ) == castle.Vertices[ want.b ] && board.slant( edge ) != want.class { t.Errorf( "side %d-%d is %d" , want.a , want.b , board.slant( edge ) ) }
		}
	}
	for face , class := range map[ int ]int{ 1: 1 , 6: 1 , 2: 2 , 5: 2 , 3: 3 , 4: 3 } {
		if faceSlant( face ) != class { t.Errorf( "face %d gives %d" , face , faceSlant( face ) ) }
	}
}

// T-10.1: the second setup placement is a city paying a card a hex, and setup
// sets off no attack.
func TestSiegeSetup( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 3 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioBarbarians } } )
	bots := []bool{ true , true , true }
	for state.Phase == PhaseSetupSettlement || state.Phase == PhaseSetupRoad {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatal( "no setup move" ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatal( err ) }
	}
	for seat , player := range state.Players {
		if player.Cities != PiecesCities - 1 || player.Settlements != PiecesSettlements - 1 { t.Errorf( "seat %d: %d cities %d settlements left" , seat , player.Cities , player.Settlements ) }
		if points := state.Points( seat , true ); points != 3 { t.Errorf( "seat %d has %d points" , seat , points ) }
		if player.Hand.Total() > 3 { t.Errorf( "seat %d got %v" , seat , player.Hand ) }
	}
	if lastLog( state , "landing" ) != nil || state.Siege.Supply != SiegeBarbarians - 2 { t.Errorf( "setup attacked: supply %d" , state.Siege.Supply ) }
}

// T-10.3: a building in the action phase sets off up to three landings, each
// a different total and never 7, each on its coastal hex unless full.
func TestSiegeLanding( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 30; seed++ {
		state , _ := siegeMain( 3 )
		rng := rand.New( rand.NewPCG( seed , 3 ) )
		full := hexNumbered( t , state , 6 )
		state.Siege.Camps[ full ] = SiegeFull
		state.Siege.Supply -= SiegeFull
		state.Board.Vertices[ 0 ].Owner = 0
		state.Players[ 0 ].Hand = CostCity
		before := state.Siege.Supply
		if err := Apply( state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 0 } ); err != nil { t.Fatal( err ) }
		if state.Phase != PhaseMain { t.Fatalf( "phase %s" , state.Phase ) }
		sums , landed := []int{} , 0
		for _ , entry := range state.Log {
			if entry.Kind != "landing" { continue }
			sum := entry.Args[ "sum" ].( int )
			if sum == 7 || has( sums , sum ) { t.Errorf( "seed %d: rolled %d after %v" , seed , sum , sums ) }
			sums = append( sums , sum )
			if _ , on := entry.Args[ "count" ]; on {
				landed++
				if entry.Args[ "hex" ].( int ) == full { t.Errorf( "seed %d: landed on a full hex" , seed ) }
			}
		}
		if len( sums ) != SiegeLandings || before - state.Siege.Supply != landed || state.Siege.Camps[ full ] != SiegeFull { t.Errorf( "seed %d: rolls %v landed %d supply %d" , seed , sums , landed , state.Siege.Supply ) }
		if barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "seed %d: %d barbarians" , seed , barbariansCounted( state ) ) }
	}
	// With the supply empty nothing lands; with one left, one roll.
	state , rng := siegeMain( 3 )
	state.Siege.Supply = 1
	state.Board.Vertices[ 0 ].Owner = 0
	state.Players[ 0 ].Hand = CostCity
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 0 } ); err != nil { t.Fatal( err ) }
	rolls := 0
	for _ , entry := range state.Log {
		if entry.Kind == "landing" { rolls++ }
	}
	if rolls != 1 { t.Errorf( "%d rolls with one barbarian left" , rolls ) }
}

// T-10.3: a conquered hex produces nothing and takes no building on its
// corners or sides; a building touching only conquered hexes is worth
// nothing and its harbor is closed; freeing the hex brings it back.
func TestSiegeConquest( t *testing.T ) {
	state , _ := siegeMain( 3 )
	board := &state.Board
	// A coastal corner touching one hex alone, with a harbor on it if any.
	corner := -1
	for i , vertex := range board.Vertices {
		if len( vertex.Hexes ) == 1 && has( state.Siege.Coast , vertex.Hexes[ 0 ] ) && ( corner < 0 || vertex.Harbor >= 0 ) { corner = i }
	}
	hex := board.Vertices[ corner ].Hexes[ 0 ]
	board.Vertices[ corner ].Owner = 0
	board.Vertices[ corner ].City = true
	state.Siege.Camps[ hex ] = SiegeFull
	if !state.conquered( hex ) || !state.fallen( corner ) { t.Fatalf( "hex %d conquered %v, corner %d fallen %v" , hex , state.conquered( hex ) , corner , state.fallen( corner ) ) }
	if points := state.Points( 0 , true ); points != 0 { t.Errorf( "a fallen city is worth %d" , points ) }
	if harbor := board.Vertices[ corner ].Harbor; harbor >= 0 {
		rates := state.Rates( 0 )
		for r := 0; r < NumResources; r++ {
			if rates[ r ] != 4 { t.Errorf( "fallen harbor still trades: %v" , rates ) }
		}
	}
	state.produce( board.Hexes[ hex ].Number )
	if state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "a conquered hex produced %v" , state.Players[ 0 ].Hand ) }
	for _ , vertex := range board.Hexes[ hex ].Vertices {
		if state.settlementSpot( 0 , vertex , true ) { t.Errorf( "settlement allowed on corner %d" , vertex ) }
	}
	for i , edge := range board.Edges {
		if has( edge.Hexes , hex ) && state.roadSpot( 0 , i , -1 ) { t.Errorf( "road allowed on side %d" , i ) }
	}
	board.Vertices[ corner ].City = false
	if state.citySpot( 0 , corner ) { t.Error( "a fallen settlement can be raised to a city" ) }
	state.Siege.Camps[ hex ] = 2
	if state.fallen( corner ) || state.Points( 0 , true ) != 1 { t.Errorf( "freed settlement worth %d" , state.Points( 0 , true ) ) }
	// A corner shared with the desert or the castle never falls.
	for i , vertex := range board.Vertices {
		if !( board.touches( i , Desert ) || board.touches( i , CastleHex ) ) { continue }
		for _ , other := range vertex.Hexes {
			if has( state.Siege.Coast , other ) { state.Siege.Camps[ other ] = SiegeFull }
		}
		board.Vertices[ i ].Owner = 1
		if state.fallen( i ) { t.Errorf( "corner %d by the desert or castle fell" , i ) }
		board.Vertices[ i ].Owner = -1
	}
}

// T-10.2: a 7 has no bandit; the roller robs whoever they like.
func TestSiegeSeven( t *testing.T ) {
	state , rng := siegeMain( 3 )
	state.Phase , state.Rolled = PhaseRoll , false
	state.Players[ 1 ].Hand = Res{ 2 , 0 , 0 , 0 , 0 }
	state.Players[ 2 ].Hand = Res{ 0 , 1 , 0 , 0 , 0 }
	for {
		state.Phase , state.Rolled = PhaseRoll , false
		if err := Apply( state , rng , 0 , Action{ Type: ActRoll } ); err != nil { t.Fatal( err ) }
		if state.Dice[ 0 ] + state.Dice[ 1 ] == 7 { break }
		state.Phase = PhaseMain
		state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand = Res{} , Res{ 2 , 0 , 0 , 0 , 0 } , Res{ 0 , 1 , 0 , 0 , 0 }
	}
	if state.Phase != PhaseSteal || state.StealBy != StealAny || len( state.StealFrom ) != 2 { t.Fatalf( "phase %s by %s from %v" , state.Phase , state.StealBy , state.StealFrom ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSteal , Target: 2 } ); err != nil { t.Fatal( err ) }
	if state.Players[ 0 ].Hand[ Brick ] != 1 || state.Phase != PhaseMain { t.Errorf( "hand %v phase %s" , state.Players[ 0 ].Hand , state.Phase ) }
}

// buy buys seat 0 the card on top of a deck set to cards.
func buy( t *testing.T , state *State , rng *rand.Rand , cards ...string ) {
	t.Helper()
	state.Deck = append( []string{} , cards... )
	state.Players[ 0 ].Hand = state.Players[ 0 ].Hand.Plus( CostCard )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuyCard } ); err != nil { t.Fatal( err ) }
}

// T-10.4: Capture takes a barbarian off a coastal hex as a prisoner, freeing
// a conquered hex; with none on the coast it draws another card.
func TestSiegeCapture( t *testing.T ) {
	state , rng := siegeMain( 3 )
	two , twelve := hexNumbered( t , state , 2 ) , hexNumbered( t , state , 12 )
	state.Siege.Camps[ twelve ] = SiegeFull
	state.Siege.Supply -= 2
	buy( t , state , rng , CardCapture )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceCapture || len( choice.Spots ) != 2 { t.Fatalf( "choice %+v" , choice ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActChoose , Hex: siegeSmall.castles[ 0 ] } ); err == nil { t.Error( "captured from the castle" ) }
	answer( t , state , rng , 0 , Action{ Hex: twelve } )
	if state.Players[ 0 ].Prisoners != 1 || state.conquered( twelve ) || state.Phase != PhaseMain { t.Errorf( "prisoners %d camp %d phase %s" , state.Players[ 0 ].Prisoners , state.Siege.Camps[ twelve ] , state.Phase ) }
	if len( state.Siege.Used ) != 1 || len( state.Players[ 0 ].Dev ) != 0 { t.Errorf( "used %v dev %v" , state.Siege.Used , state.Players[ 0 ].Dev ) }

	// A lone barbarian is taken without asking.
	state.Siege.Camps[ twelve ] = 0
	state.Siege.Supply += 2
	buy( t , state , rng , CardCapture )
	if state.Siege.Camps[ two ] != 0 || state.Players[ 0 ].Prisoners != 2 || state.Points( 0 , true ) != 1 { t.Errorf( "camp %d prisoners %d points %d" , state.Siege.Camps[ two ] , state.Players[ 0 ].Prisoners , state.Points( 0 , true ) ) }

	// Nobody on the coast: the card is put aside for the next one.
	buy( t , state , rng , CardCapture , CardBribe )
	if len( state.Deck ) != 0 || lastLog( state , "bribe_gold" ) == nil { t.Errorf( "deck %v" , state.Deck ) }
	if barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "%d barbarians" , barbariansCounted( state ) ) }
}

// T-10.4: Knighthood puts a knight on a free castle side, Swift Knight on any
// free side; with none in stock nothing is placed. The deck is reshuffled
// when it runs out.
func TestSiegeKnightCards( t *testing.T ) {
	state , rng := siegeMain( 3 )
	buy( t , state , rng , CardMuster )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceMuster || len( choice.Spots ) != 6 { t.Fatalf( "choice %+v" , choice ) }
	for _ , edge := range choice.Spots {
		if !state.castleSide( edge ) { t.Errorf( "side %d is not the castle's" , edge ) }
	}
	answer( t , state , rng , 0 , Action{ Edge: choice.Spots[ 0 ] } )
	if len( state.Siege.Knights ) != 1 || state.lancesLeft( 0 ) != SiegeKnights - 1 { t.Fatalf( "knights %v" , state.Siege.Knights ) }
	buy( t , state , rng , CardMuster )
	if spots := state.choiceOf( 0 ).Spots; len( spots ) != 5 || has( spots , state.Siege.Knights[ 0 ].Edge ) { t.Errorf( "spots %v" , spots ) }
	answer( t , state , rng , 0 , Action{ Edge: state.choiceOf( 0 ).Spots[ 0 ] } )
	buy( t , state , rng , CardRider )
	if spots := state.choiceOf( 0 ).Spots; len( spots ) != len( state.Board.Edges ) - 2 { t.Errorf( "%d free sides" , len( spots ) ) }
	answer( t , state , rng , 0 , Action{ Edge: 0 } )
	for len( state.Siege.Knights ) < SiegeKnights {
		state.Siege.Knights = append( state.Siege.Knights , Lance{ Edge: 10 + len( state.Siege.Knights ) } )
	}
	buy( t , state , rng , CardRider )
	if state.choiceOf( 0 ) != nil || lastLog( state , "no_lance" ) == nil { t.Error( "a seventh knight was offered" ) }
	// The deck is empty; the played cards make a new one.
	state.Deck = nil
	used := len( state.Siege.Used )
	state.Players[ 0 ].Hand = CostCard
	if err := Apply( state , rng , 0 , Action{ Type: ActBuyCard } ); err != nil { t.Fatal( err ) }
	if lastLog( state , "reshuffle" ) == nil || len( state.Deck ) + len( state.Siege.Used ) != used || len( state.Siege.Used ) != 1 { t.Errorf( "deck %d used %d" , len( state.Deck ) , len( state.Siege.Used ) ) }
}

// T-10.4: Treason pays 2 gold and moves two barbarians from different
// coastal hexes to two other unconquered ones, from the supply when the
// coast has too few.
func TestSiegeBribe( t *testing.T ) {
	state , rng := siegeMain( 3 )
	two , twelve , nine := hexNumbered( t , state , 2 ) , hexNumbered( t , state , 12 ) , hexNumbered( t , state , 9 )
	state.Siege.Camps[ nine ] = 2
	state.Siege.Supply -= 2
	buy( t , state , rng , CardBribe )
	if state.Players[ 0 ].Gold != BribeGold { t.Errorf( "gold %d" , state.Players[ 0 ].Gold ) }
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBribeFrom || len( choice.Spots ) != 3 || choice.Count != 2 { t.Fatalf( "choice %+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Hex: two } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBribeFrom || has( choice.Spots , two ) { t.Fatalf( "choice %+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Hex: twelve } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBribeTo || choice.Count != 2 || has( choice.Spots , two ) || has( choice.Spots , twelve ) || !has( choice.Spots , nine ) { t.Fatalf( "choice %+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Hex: nine } )
	if !state.conquered( nine ) { t.Error( "the third barbarian did not conquer" ) }
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Count != 1 || has( choice.Spots , nine ) { t.Fatalf( "choice %+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Hex: choice.Spots[ 0 ] } )
	if state.Siege.Bribe != nil || state.Phase != PhaseMain || barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "bribe %+v phase %s" , state.Siege.Bribe , state.Phase ) }

	// One barbarian on the coast: the other comes from the supply.
	state , rng = siegeMain( 3 )
	state.Siege.Camps[ twelve ] = 0
	state.Siege.Supply++
	supply := state.Siege.Supply
	buy( t , state , rng , CardBribe )
	if state.Siege.Supply != supply - 1 || state.Siege.Camps[ two ] != 0 { t.Fatalf( "supply %d camp %d" , state.Siege.Supply , state.Siege.Camps[ two ] ) }
	for state.choiceOf( 0 ) != nil { answer( t , state , rng , 0 , Action{ Hex: state.choiceOf( 0 ).Spots[ 0 ] } ) }
	on := 0
	for _ , camp := range state.Siege.Camps { on += camp }
	if on != 2 || barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "%d on the board" , on ) }
}

// T-10.5: knights march up to 3 sides free or 5 for a grain, never onto a
// knight or a castle side, each once a turn; the first march ends the action
// phase; a knight on the castle must ride out.
func TestSiegeMarch( t *testing.T ) {
	state , rng := siegeMain( 3 )
	castle := state.freeSides( true )[ 0 ]
	state.placeLance( 0 , castle )
	state.Players[ 0 ].Hand = Res{}
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err == nil { t.Fatal( "the turn ended with a knight on the castle" ) }
	if view := state.ViewFor( 0 ); view.Legal.CanEnd || len( view.Legal.Siege.Bound ) != 1 { t.Errorf( "legal %+v" , view.Legal.Siege ) }
	steps := state.marchDistances( castle )
	far , near := -1 , -1
	for edge , n := range steps {
		if state.castleSide( edge ) { continue }
		if n == 2 && near < 0 { near = edge }
		if n == 5 && far < 0 { far = edge }
		if n == 6 { t.Fatalf( "distance %d" , n ) }
	}
	if err := Apply( state , rng , 0 , Action{ Type: ActMoveKnight , From: castle , Edge: far } ); err == nil { t.Error( "marched 5 without grain" ) }
	if moves := state.marches( 0 ); len( moves ) != 1 || len( moves[ 0 ].Far ) != 0 { t.Errorf( "moves %+v" , moves ) }
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 1 , 0 }
	if err := Apply( state , rng , 0 , Action{ Type: ActMoveKnight , From: castle , Edge: state.freeSides( true )[ 0 ] } ); err == nil { t.Error( "marched onto the castle" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActMoveKnight , From: castle , Edge: far } ); err != nil { t.Fatal( err ) }
	if state.Players[ 0 ].Hand[ Grain ] != 0 || !state.marching() { t.Errorf( "hand %v marching %v" , state.Players[ 0 ].Hand , state.marching() ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActMoveKnight , From: far , Edge: near } ); err == nil { t.Error( "a knight marched twice" ) }
	state.Players[ 0 ].Hand = CostRoad.Plus( CostCard )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuyCard } ); err == nil { t.Error( "bought after marching" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 , 0 , 0 , 0 , 0 } , Want: Res{ 0 , 1 , 0 , 0 , 0 } } ); err == nil { t.Error( "traded after marching" ) }
	if view := state.ViewFor( 0 ); !view.Legal.CanEnd || view.Legal.CanBuy || len( view.Legal.Roads ) > 0 { t.Errorf( "legal after marching %+v" , view.Legal ) }
	// A second knight may still march.
	state.placeLance( 0 , near )
	if moves := state.marches( 0 ); len( moves ) != 1 || moves[ 0 ].From != near { t.Errorf( "moves %+v" , moves ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	if state.Siege.Marching || state.Siege.Moved != nil || state.Turn != 1 { t.Errorf( "marching %v moved %v turn %d" , state.Siege.Marching , state.Siege.Moved , state.Turn ) }
}

// sidesOf is hex's six sides, in corner order.
func sidesOf( state *State , hex int ) ( sides []int ) {
	board := &state.Board
	corners := board.Hexes[ hex ].Vertices
	for c := 0; c < 6; c++ {
		a , b := corners[ c ] , corners[ ( c + 1 ) % 6 ]
		for _ , edge := range board.Vertices[ a ].Edges {
			if board.Edges[ edge ].other( a ) == b { sides = append( sides , edge ) }
		}
	}
	return
}

// T-10.5: at the end of the turn a hex with more knights than barbarians is
// freed, the prisoners shared out, and the knights on one direction of side
// lost for 3 gold each.
func TestSiegeExpel( t *testing.T ) {
	// One player: takes them all.
	state , rng := siegeMain( 3 )
	nine := hexNumbered( t , state , 9 )
	state.Siege.Camps[ nine ] = 2
	state.Siege.Supply -= 2
	sides := sidesOf( state , nine )
	for _ , edge := range sides[ :3 ] { state.placeLance( 1 , edge ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	if state.Siege.Camps[ nine ] != 0 || state.Players[ 1 ].Prisoners != 2 { t.Fatalf( "camp %d prisoners %d" , state.Siege.Camps[ nine ] , state.Players[ 1 ].Prisoners ) }
	entry := lastLog( state , "knight_losses" )
	if entry == nil { t.Fatal( "no losses rolled" ) }
	class := faceSlant( entry.Args[ "face" ].( int ) )
	want := 0
	for _ , edge := range sides[ :3 ] {
		if state.Board.slant( edge ) == class { want++ }
	}
	if entry.Args[ "lost" ].( int ) != want || len( state.Siege.Knights ) != 3 - want || state.Players[ 1 ].Gold != SiegeGold * want { t.Errorf( "lost %v of %d, %d left, gold %d" , entry.Args[ "lost" ] , want , len( state.Siege.Knights ) , state.Players[ 1 ].Gold ) }
	if barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "%d barbarians" , barbariansCounted( state ) ) }

	// A tie or fewer knights frees nothing.
	state , rng = siegeMain( 3 )
	state.Siege.Camps[ nine ] = 2
	state.Siege.Supply -= 2
	for _ , edge := range sidesOf( state , nine )[ :2 ] { state.placeLance( 1 , edge ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	if state.Siege.Camps[ nine ] != 2 || lastLog( state , "expel" ) != nil { t.Error( "two knights beat two barbarians" ) }

	// Two players, three barbarians: one each, and the third to more knights.
	state , rng = siegeMain( 3 )
	state.Siege.Camps[ nine ] = 3
	state.Siege.Supply -= 3
	sides = sidesOf( state , nine )
	state.placeLance( 1 , sides[ 0 ] )
	state.placeLance( 1 , sides[ 1 ] )
	state.placeLance( 1 , sides[ 2 ] )
	state.placeLance( 2 , sides[ 3 ] )
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	if state.Players[ 1 ].Prisoners != 2 || state.Players[ 2 ].Prisoners != 1 || lastLog( state , "roll_off" ) != nil { t.Errorf( "prisoners %d and %d" , state.Players[ 1 ].Prisoners , state.Players[ 2 ].Prisoners ) }

	// Three players, one barbarian: the roll decides, the others get gold.
	for seed := uint64( 1 ); seed <= 10; seed++ {
		state , _ = siegeMain( 3 )
		rng = rand.New( rand.NewPCG( seed , 5 ) )
		state.Siege.Camps[ nine ] = 1
		state.Siege.Supply--
		sides = sidesOf( state , nine )
		// Sides of one direction class only, so the losses are all or none
		// and the gold can be told apart.
		for seat := 0; seat < 3; seat++ { state.placeLance( seat , sides[ seat ] ) }
		if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
		taken , paid := 0 , 0
		for _ , entry := range state.Log {
			if entry.Kind == "ransom" { paid++ }
		}
		for _ , player := range state.Players { taken += player.Prisoners }
		if taken != 1 || paid != 2 || lastLog( state , "roll_off" ) == nil { t.Errorf( "seed %d: %d prisoners, %d ransoms" , seed , taken , paid ) }
	}
}

// T-4.3.1 overrides: Robber Flees does nothing; Conflict goes to the single
// player with the most knights standing.
func TestSiegeEvents( t *testing.T ) {
	state , _ := siegeMain( 3 )
	state.Events = &Events{ Card: &EventCard{ Kind: EventRetreat , Number: 4 } }
	state.drawnEvent( newRng() )
	if state.Board.Robber != -1 { t.Errorf( "the bandit went to %d" , state.Board.Robber ) }
	state.Events.Card = &EventCard{ Kind: EventFeud , Number: 3 }
	state.Players[ 2 ].Hand = Res{ 1 , 0 , 0 , 0 , 0 }
	state.placeLance( 1 , 0 )
	state.placeLance( 1 , 1 )
	state.placeLance( 2 , 2 )
	state.drawnEvent( newRng() )
	if len( state.Choices ) != 1 || state.Choices[ 0 ].Seat != 1 || state.Choices[ 0 ].Kind != ChoiceRob { t.Errorf( "choices %+v" , state.Choices ) }
}

// Bot games of Barbarian Attack finish, with barbarians landing, cards
// played, knights marching and hexes freed, and no barbarian lost.
func TestSiegeBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 12; seed++ {
		rng := rand.New( rand.NewPCG( seed , 101 ) )
		seats := 3 + int( seed % 2 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioBarbarians } , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			if barbariansCounted( state ) != SiegeBarbarians { t.Fatalf( "seed %d: %d barbarians" , seed , barbariansCounted( state ) ) }
			for _ , lance := range state.Siege.Knights {
				if state.lanceAt( lance.Edge ) < 0 { t.Fatalf( "seed %d: knights %v" , seed , state.Siege.Knights ) }
			}
			for seat := range state.Players {
				if state.lancesLeft( seat ) < 0 { t.Fatalf( "seed %d: seat %d has too many knights" , seed , seat ) }
			}
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		for _ , entry := range state.Log { counts[ entry.Kind ]++ }
		for _ , entry := range state.Log {
			if entry.Kind == "march" || entry.Kind == "expel" || entry.Kind == "siege_card" { counts[ "seen_" + entry.Kind ]++ }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
		for seat := range state.Players { counts[ "prisoners" ] += state.Players[ seat ].Prisoners }
	}
	for _ , kind := range []string{ "seen_march" , "seen_siege_card" , "prisoners" } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 12 games" , kind ) }
	}
	t.Logf( "in 12 games: %d prisoners, last-log marches %d, expels %d, cards %d" , counts[ "prisoners" ] , counts[ "seen_march" ] , counts[ "seen_expel" ] , counts[ "seen_siege_card" ] )
}
