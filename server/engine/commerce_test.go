package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// commerceMain is a Traders & Barbarians game past setup with an empty
// board, seat 0 in its main phase and every wagon on cart.
func commerceMain( n int , cart int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioCommerce } } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	for i := range state.Commerce.Carts { state.Commerce.Carts[ i ].Vertex = cart }
	return
}

// plazaOf is the plaza of the commodity hex of this kind.
func plazaOf( t *testing.T , state *State , kind string ) ( plaza Plaza ) {
	t.Helper()
	for _ , candidate := range state.Board.Plazas {
		if candidate.Kind == kind { return candidate }
	}
	t.Fatalf( "no %s" , kind )
	return
}

// T-11.1, T-11.2: three commodity hexes in their corners, each with a plaza
// and four paths to its land corners; closed coast sides and corners; the
// other terrains with no 2, 12 or desert; harbors off the closed sides; the
// barbarians on their sides; the scenario deck, stacks, gold and 13 points.
func TestCommerceBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 10; seed++ {
		rng := rand.New( rand.NewPCG( seed , 11 ) )
		state := New( rng , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioCommerce } } )
		board := &state.Board
		terrains := map[ string ]int{}
		numbers := map[ int ]int{}
		for _ , hex := range board.Hexes {
			terrains[ hex.Terrain ]++
			numbers[ hex.Number ]++
		}
		for name , count := range commerceSmall.land {
			if terrains[ name ] != count { t.Errorf( "terrains %v" , terrains ) }
		}
		if terrains[ Quarry ] != 1 || terrains[ Glassworks ] != 1 || terrains[ Palace ] != 1 || terrains[ Desert ] != 0 { t.Errorf( "terrains %v" , terrains ) }
		if numbers[ 2 ] + numbers[ 12 ] + numbers[ 7 ] != 0 || numbers[ 0 ] != 3 { t.Errorf( "numbers %v" , numbers ) }
		if board.Hexes[ 2 ].Terrain != Quarry || board.Hexes[ 7 ].Terrain != Palace || board.Hexes[ 18 ].Terrain != Glassworks { t.Errorf( "commodity hexes misplaced" ) }
		if len( board.Plazas ) != 3 { t.Fatalf( "%d plazas" , len( board.Plazas ) ) }
		closedSides , closedCorners := 0 , 0
		for i := range board.Edges {
			if board.closedSide( i ) {
				closedSides++
				if board.roadSide( i ) { t.Errorf( "closed side %d takes roads" , i ) }
			}
		}
		for i := range board.Vertices {
			if board.closedCorner( i ) { closedCorners++ }
		}
		// Three sides and two coast corners a hex, and its plaza.
		if closedSides != 9 || closedCorners != 9 { t.Errorf( "%d closed sides %d closed corners" , closedSides , closedCorners ) }
		for _ , plaza := range board.Plazas {
			if len( plaza.Paths ) != 4 { t.Errorf( "%s has %d paths" , plaza.Kind , len( plaza.Paths ) ) }
			for _ , path := range plaza.Paths {
				if !board.roadSide( path ) { t.Errorf( "path %d takes no road" , path ) }
				corner := board.Edges[ path ].other( plaza.Vertex )
				if len( board.Vertices[ corner ].Hexes ) < 2 { t.Errorf( "path to a coast corner" ) }
			}
			if len( state.Commerce.Stacks[ board.stackOf( board.plazaAt( plaza.Vertex ) ) ] ) != 2 * StackGoods { t.Errorf( "stack of %s" , plaza.Kind ) }
		}
		for _ , harbor := range board.Harbors {
			if board.closedSide( harbor.Edge ) { t.Errorf( "harbor on a closed side" ) }
		}
		if len( board.Harbors ) != 9 { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
		if len( state.Commerce.Raiders ) != 3 { t.Errorf( "raiders %v" , state.Commerce.Raiders ) }
		kinds := map[ string ]int{}
		for _ , card := range state.Deck { kinds[ card ]++ }
		if len( state.Deck ) != 25 || kinds[ Knight ] != 16 || kinds[ RoadBuilding ] != 3 || kinds[ CardJourney ] != 3 || kinds[ VictoryPoint ] != 3 { t.Errorf( "deck %v" , kinds ) }
		if board.Robber != -1 || !state.GoldOn || state.Rules().WinPoints != CommerceWinPoints || state.Players[ 0 ].Gold != CommerceGold { t.Errorf( "robber %d gold %v win %d" , board.Robber , state.GoldOn , state.Rules().WinPoints ) }
		view := state.ViewFor( 0 )
		if view.Commerce == nil || view.Commerce.Stacks != nil || len( view.Commerce.Piles ) != 3 || view.Commerce.Piles[ 0 ] != 12 { t.Errorf( "view %+v" , view.Commerce ) }
	}
}

// T-11.3: the second placement is a city with the wagon on it, and nobody
// can settle a plaza or a closed corner.
func TestCommerceSetup( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 3 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioCommerce } } )
	for _ , spot := range state.settlementSpots( 0 , true ) {
		if state.Board.closedCorner( spot ) { t.Fatalf( "corner %d is open" , spot ) }
	}
	bots := []bool{ true , true , true }
	for state.Phase == PhaseSetupSettlement || state.Phase == PhaseSetupRoad {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatal( "no setup move" ) }
		apply( t , state , rng , seat , action )
	}
	for seat := range state.Players {
		cart := state.Commerce.Carts[ seat ]
		if cart.Vertex < 0 || !state.Board.Vertices[ cart.Vertex ].City || state.Board.Vertices[ cart.Vertex ].Owner != seat { t.Errorf( "seat %d wagon at %d" , seat , cart.Vertex ) }
		if points := state.Points( seat , true ); points != 3 { t.Errorf( "seat %d has %d points" , seat , points ) }
	}
}

// T-11.4: a 2 or a 12 is rolled again.
func TestCommerceReroll( t *testing.T ) {
	for seed := uint64( 0 ); seed < 300; seed++ {
		state , _ := commerceMain( 3 , 0 )
		state.Phase , state.Rolled = PhaseRoll , false
		rng := rand.New( rand.NewPCG( seed , 2 ) )
		apply( t , state , rng , 0 , Action{ Type: ActRoll } )
		if sum := state.Dice[ 0 ] + state.Dice[ 1 ]; sum == 2 || sum == 12 { t.Fatalf( "seed %d rolled %d" , seed , sum ) }
	}
}

// T-11.4: a 7 moves a barbarian; landing on a rival's road robs its owner,
// and on a side of the roller's own nobody.
func TestCommerceSeven( t *testing.T ) {
	state , _ := commerceMain( 3 , 0 )
	state.Phase , state.Rolled = PhaseRoll , false
	rng := rngRolling( t , 7 )
	edge := state.raiderSpots()[ 0 ]
	road( state , 1 , edge )
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 0 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	choice := state.choiceOf( 0 )
	if state.Phase != PhaseChoice || choice == nil || choice.Kind != ChoiceRaidFrom || len( choice.Spots ) != 3 { t.Fatalf( "phase %s choice %+v" , state.Phase , choice ) }
	moved := choice.Spots[ 1 ]
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Edge: edge } )
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: moved } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceRaidTo || has( choice.Spots , moved ) || !has( choice.Spots , edge ) { t.Fatalf( "choice %+v" , choice ) }
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: edge } )
	if state.Phase != PhaseMain || state.Commerce.Raiders[ 1 ] != edge || state.Players[ 0 ].Hand[ Ore ] != 1 || state.Players[ 1 ].Hand.Total() != 0 {
		t.Errorf( "phase %s raiders %v hands %v %v" , state.Phase , state.Commerce.Raiders , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand )
	}
}

// T-11.8: a Knight card moves a barbarian in place of the bandit, and counts
// toward the largest army; Swift Journey gives the wagon another move.
func TestCommerceCards( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	addDev( state , 0 , 1 , Knight , CardJourney )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	if choice := state.choiceOf( 0 ); choice == nil || choice.Kind != ChoiceRaidFrom { t.Fatalf( "choice %+v" , choice ) }
	if state.Players[ 0 ].Knights != 1 { t.Errorf( "knights %d" , state.Players[ 0 ].Knights ) }
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: state.Commerce.Raiders[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: state.choiceOf( 0 ).Spots[ 0 ] } )
	if state.Phase != PhaseMain { t.Fatalf( "phase %s" , state.Phase ) }
	state.DevPlayed = false
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: CardJourney } )
	if state.Commerce.Legs != 2 { t.Errorf( "legs %d" , state.Commerce.Legs ) }
	state.Options.Scenarios = nil
	state.Commerce = nil
	addDev( state , 0 , 1 , CardJourney )
	state.DevPlayed = false
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: CardJourney } )
}

// wagonWalk is a corner beside the plaza of kind, a free side away from it
// and the corner past that side.
func wagonWalk( t *testing.T , state *State , kind string ) ( plaza Plaza , near int , out int , far int ) {
	t.Helper()
	plaza = plazaOf( t , state , kind )
	board := &state.Board
	for _ , path := range plaza.Paths {
		near = board.Edges[ path ].other( plaza.Vertex )
		for _ , edge := range board.Vertices[ near ].Edges {
			next := board.Edges[ edge ].other( near )
			if edge == path || board.closedSide( edge ) || board.plazaAt( next ) >= 0 || state.raiderAt( edge ) >= 0 { continue }
			out , far = edge , next
			return
		}
	}
	t.Fatal( "no walk" )
	return
}

// T-11.6: a side costs 2 open, 1 on the player's own road, 1 and a gold to
// the owner on a rival's, 2 more with a barbarian; the first step ends the
// action phase; entering a plaza ends the move.
func TestCommerceWagonCosts( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	plaza , near , out , far := wagonWalk( t , state , Quarry )
	path := edgeBetween( state , near , plaza.Vertex )
	state.Commerce.Carts[ 0 ].Vertex = far
	road( state , 1 , out )
	state.Commerce.Raiders[ 0 ] = path
	state.Players[ 0 ].Hand = CartCosts[ 0 ]
	steps := state.commerceLegal( 0 ).Steps
	found := false
	for _ , step := range steps {
		if step.To == near {
			found = true
			if step.MP != RoadMP || step.Gold != TollGold || step.Fresh { t.Errorf( "step %+v" , step ) }
		}
	}
	if !found { t.Fatalf( "no step to %d in %+v" , near , steps ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: near } )
	if state.Players[ 0 ].Gold != CommerceGold - 1 || state.Players[ 1 ].Gold != CommerceGold + 1 { t.Errorf( "gold %d %d" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold ) }
	if state.Commerce.MP != cartMoves[ 0 ] - RoadMP || !state.marching() { t.Errorf( "mp %d moving %v" , state.Commerce.MP , state.marching() ) }
	refused( t , state , rng , 0 , Action{ Type: ActUpgradeWagon } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: state.raiderSpots()[ 0 ] } )
	// Open side with a barbarian: 4, and 3 are left.
	refused( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: plaza.Vertex } )
	state.Commerce.MP = OpenMP + RaiderMP
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: plaza.Vertex } )
	cart := state.Commerce.Carts[ 0 ]
	if state.Commerce.Leg || state.Commerce.MP != 0 || cart.Load == "" || state.Commerce.Legs != 0 { t.Errorf( "after the plaza %+v %+v" , state.Commerce , cart ) }
	if len( state.commerceLegal( 0 ).Steps ) != 0 { t.Errorf( "steps after the plaza" ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Commerce.Moving || state.Commerce.Legs != 1 { t.Errorf( "next turn %+v" , state.Commerce ) }
}

// T-11.6: a computer player's wagon with no gold goes round a rival's road
// instead of waiting at it, and buys a coin with spare cards when every side
// has a toll.
func TestCommerceBotTolls( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	_ , _ , _ , far := wagonWalk( t , state , Quarry )
	state.Commerce.Carts[ 0 ].Vertex = far
	state.Players[ 0 ].Gold = 0
	free := []int{}
	for _ , edge := range state.Board.Vertices[ far ].Edges {
		if !state.Board.closedSide( edge ) { free = append( free , edge ) }
	}
	if len( free ) < 2 { t.Fatalf( "%d sides at %d" , len( free ) , far ) }
	state.Commerce.Raiders = nil
	for _ , edge := range free[ 1: ] { road( state , 1 , edge ) }
	action , ok := state.botWagon( &DefaultBot , 0 )
	if !ok || action.Type != ActMoveWagon || action.Vertex != state.Board.Edges[ free[ 0 ] ].other( far ) { t.Fatalf( "with one free side %+v %v" , action , ok ) }
	road( state , 1 , free[ 0 ] )
	if action , ok = state.botWagon( &DefaultBot , 0 ); ok { t.Fatalf( "with no way on %+v" , action ) }
	state.Players[ 0 ].Hand = one( Wood , 4 )
	action , ok = state.botWagon( &DefaultBot , 0 )
	if !ok || action.Type != ActBankTrade || action.WantGold != 1 { t.Fatalf( "with spare wood %+v %v" , action , ok ) }
	apply( t , state , rng , 0 , action )
	if action , ok = state.botWagon( &DefaultBot , 0 ); !ok || action.Type != ActMoveWagon { t.Fatalf( "with a coin %+v %v" , action , ok ) }
	apply( t , state , rng , 0 , action )
}

// T-11.7: a wagon in a plaza that takes its load delivers it for a point and
// gold by level, then picks up the hex's next commodity; a load the hex does
// not take stays.
func TestCommerceDelivery( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	plaza , near , _ , _ := wagonWalk( t , state , Glassworks )
	index := state.Board.stackOf( state.Board.plazaAt( plaza.Vertex ) )
	cart := &state.Commerce.Carts[ 0 ]
	cart.Vertex , cart.Load , cart.Level = near , GoodSand , 3
	state.Commerce.Raiders = []int{ -1 , -1 , -1 }
	top := state.Commerce.Stacks[ index ][ 0 ]
	points := state.Points( 0 , true )
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: plaza.Vertex } )
	if cart.Delivered != 1 || state.Players[ 0 ].Gold != CommerceGold + 3 || cart.Load != top || state.Points( 0 , true ) != points + 1 || len( state.Commerce.Stacks[ index ] ) != 11 {
		t.Errorf( "cart %+v gold %d points %d" , cart , state.Players[ 0 ].Gold , state.Points( 0 , true ) )
	}
	// The palace does not take sand: it stays on the wagon.
	state , rng = commerceMain( 3 , 0 )
	plaza , near , _ , _ = wagonWalk( t , state , Palace )
	cart = &state.Commerce.Carts[ 0 ]
	cart.Vertex , cart.Load = near , GoodSand
	state.Commerce.Raiders = []int{ -1 , -1 , -1 }
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: plaza.Vertex } )
	if cart.Delivered != 0 || cart.Load != GoodSand { t.Errorf( "cart %+v" , cart ) }
}

// T-11.5, T-11.6: upgrades cost what the board shows and the top one is a
// point; a grain adds 2 points once a turn; Swift Journey starts a new move
// when the first cannot pay.
func TestCommerceUpgradeAndBoost( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	points := state.Points( 0 , true )
	for level := 2; level <= CartTop; level++ {
		state.Players[ 0 ].Hand = CartCosts[ level - 2 ]
		apply( t , state , rng , 0 , Action{ Type: ActUpgradeWagon } )
		if state.Commerce.Carts[ 0 ].Level != level || state.Players[ 0 ].Hand.Total() != 0 { t.Fatalf( "level %d hand %v" , state.Commerce.Carts[ 0 ].Level , state.Players[ 0 ].Hand ) }
	}
	if state.Points( 0 , true ) != points + 1 { t.Errorf( "top level worth %d" , state.Points( 0 , true ) - points ) }
	state.Players[ 0 ].Hand = Res{ 2 , 0 , 1 , 0 , 1 }
	refused( t , state , rng , 0 , Action{ Type: ActUpgradeWagon } )

	state , rng = commerceMain( 3 , 0 )
	_ , near , out , far := wagonWalk( t , state , Quarry )
	state.Commerce.Carts[ 0 ].Vertex = near
	state.Commerce.Raiders = []int{ -1 , -1 , -1 }
	_ = out
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 2 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	if state.Commerce.MP != cartMoves[ 0 ] + BoostMP || state.Players[ 0 ].Hand[ Grain ] != 1 || !state.marching() { t.Errorf( "boosted %+v" , state.Commerce ) }
	refused( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	// Walk back and forth until the move runs dry, with a journey to come.
	state.Commerce.Legs = 1
	at := far
	for state.Commerce.MP >= OpenMP {
		apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: at } )
		if at == far { at = near } else { at = far }
	}
	for _ , step := range state.commerceLegal( 0 ).Steps {
		if !step.Fresh { t.Errorf( "step %+v is not a further move" , step ) }
	}
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: at } )
	if state.Commerce.Legs != 0 || state.Commerce.MP != cartMoves[ 0 ] - OpenMP { t.Errorf( "second move %+v" , state.Commerce ) }
}

// T-11.6: a wagon past level 1 may try each barbarian beside it once a
// turn; a roll in range moves it anywhere free, robbing nobody.
func TestCommerceDriveOff( t *testing.T ) {
	tried , driven := 0 , 0
	for seed := uint64( 1 ); seed <= 40; seed++ {
		state , _ := commerceMain( 3 , 0 )
		rng := rand.New( rand.NewPCG( seed , 7 ) )
		edge := state.Commerce.Raiders[ 0 ]
		state.Commerce.Carts[ 0 ].Vertex = state.Board.Edges[ edge ].A
		if len( state.drives( 0 ) ) != 0 { t.Fatal( "level 1 drives" ) }
		state.Commerce.Carts[ 0 ].Level = 5
		apply( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: edge } )
		tried++
		entry := lastLog( state , "drive_off" )
		face := entry.Args[ "face" ].( int )
		if ( face >= 3 ) != ( state.Phase == PhaseChoice ) { t.Fatalf( "face %d phase %s" , face , state.Phase ) }
		refused( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: edge } )
		if state.Phase != PhaseChoice { continue }
		driven++
		choice := state.choiceOf( 0 )
		if choice.Kind != ChoiceDrive { t.Fatalf( "choice %+v" , choice ) }
		road( state , 1 , choice.Spots[ 0 ] )
		state.Players[ 1 ].Hand = Res{ 1 , 0 , 0 , 0 , 0 }
		apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: choice.Spots[ 0 ] } )
		if state.Commerce.Raiders[ 0 ] != choice.Spots[ 0 ] || state.Players[ 1 ].Hand.Total() != 1 || state.Phase != PhaseMain { t.Errorf( "raiders %v phase %s" , state.Commerce.Raiders , state.Phase ) }
	}
	if driven == 0 || driven == tried { t.Errorf( "driven %d of %d" , driven , tried ) }
}

// The event deck in this scenario: a damaged road costs a wagon what no road
// does, and Robber Flees does nothing.
func TestCommerceEvents( t *testing.T ) {
	state , _ := commerceMain( 3 , 0 )
	edge := state.raiderSpots()[ 0 ]
	road( state , 0 , edge )
	state.Board.Edges[ edge ].Damaged = true
	if mp , _ , _ := state.sideCost( 0 , edge ); mp != OpenMP { t.Errorf( "damaged road costs %d" , mp ) }
	state.Events = &Events{ Card: &EventCard{ Kind: EventRetreat , Number: 4 } }
	state.drawnEvent( newRng() )
	if state.Board.Robber != -1 { t.Errorf( "the bandit went to %d" , state.Board.Robber ) }
}

// Bot games of Traders & Barbarians finish, with wagons moving, commodities
// delivered and barbarians moved.
func TestCommerceBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 12; seed++ {
		rng := rand.New( rand.NewPCG( seed , 111 ) )
		seats := 3 + int( seed % 2 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioCommerce } , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		goods := 0
		for _ , stack := range state.Commerce.Stacks { goods += len( stack ) }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			counts[ action.Type ]++
			if last := state.Log[ len( state.Log ) - 1 ]; last.Kind == "raider" || last.Kind == "pick_up" { counts[ last.Kind ]++ }
			left := 0
			for _ , stack := range state.Commerce.Stacks { left += len( stack ) }
			for _ , cart := range state.Commerce.Carts {
				left += cart.Delivered
				if cart.Load != "" { left++ }
			}
			if left != goods { t.Fatalf( "seed %d: %d commodities of %d" , seed , left , goods ) }
			seen := map[ int ]bool{}
			for _ , edge := range state.Commerce.Raiders {
				if seen[ edge ] || !state.Board.roadSide( edge ) { t.Fatalf( "seed %d: raiders %v" , seed , state.Commerce.Raiders ) }
				seen[ edge ] = true
			}
			if state.LongestRoad >= 0 { t.Fatalf( "seed %d: a longest route" , seed ) }
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		for _ , cart := range state.Commerce.Carts { counts[ "delivered" ] += cart.Delivered }
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
	}
	for _ , kind := range []string{ ActMoveWagon , "delivered" , ActUpgradeWagon , ActDriveOff , ActBoostWagon , ActPlayCard , "raider" } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 12 games" , kind ) }
	}
	t.Logf( "in 12 games: %d moves, %d delivered, %d upgrades, %d raids ending a move, %d drive-offs, %d boosts, %d cards played" , counts[ ActMoveWagon ] , counts[ "delivered" ] , counts[ ActUpgradeWagon ] , counts[ "raider" ] , counts[ ActDriveOff ] , counts[ ActBoostWagon ] , counts[ ActPlayCard ] )
}
