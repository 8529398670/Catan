package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// ultimateMain is a game of all five scenarios past setup, with no building on
// the board and seat 0 in its main phase.
func ultimateMain( seats int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( seats ) , Options{ Scenarios: ultimateScenarios , Board: BoardStandard } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	for i := range state.Commerce.Carts { state.Commerce.Carts[ i ].Vertex = state.Board.Hexes[ landOf2( state , WateringHole ) ].Vertices[ 0 ] }
	return
}

// landOf2 is the last hex of this terrain, -1 for none.
func landOf2( state *State , terrain string ) ( index int ) {
	index = -1
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == terrain { index = i }
	}
	return
}

// refusedFor checks the action is turned down for this reason.
func refusedFor( t *testing.T , state *State , rng *rand.Rand , action Action , reason string ) {
	t.Helper()
	if err := Apply( state , rng , state.Actor , action ); err == nil || err.Error() != reason { t.Errorf( "%s: %v, want %q" , action.Type , err , reason ) }
}

// X-11: the five go together for up to six, to 15 points with the harbor
// masters award in, and with nothing else that changes the board.
func TestUltimateOptions( t *testing.T ) {
	turned := []string{ ScenarioCommerce , ScenarioRivers , ScenarioTrains , ScenarioFishing , ScenarioBarbarians }
	for seats := 2; seats <= 6; seats++ {
		options := Options{ Scenarios: turned , Board: BoardStandard }
		if reason := Clash( options , seats ); reason != "" { t.Errorf( "%d seats: %s" , seats , reason ) }
		if points := UsualPoints( options ); points != 15 { t.Errorf( "usually to %d" , points ) }
		got := options.Normalize( seats )
		if !got.ultimate() || !got.Ports || got.WinPoints != 15 { t.Errorf( "%d seats: %+v" , seats , got ) }
	}
	for name , options := range map[ string ]Options{
		"cities": { Scenarios: turned , Cities: true } ,
		"a sea map": { Scenarios: turned , Sea: "islets" } ,
		"the beginner board": { Scenarios: turned , Fixed: true } ,
		"four of them": { Scenarios: turned[ :4 ] } ,
	} {
		options.Board = BoardStandard
		if Clash( options , 4 ) == "" { t.Errorf( "%s: allowed" , name ) }
	}
	if Clash( Options{ Scenarios: turned , Board: BoardStandard , Duel: true } , 2 ) == "" { t.Error( "a duel: allowed" ) }
}

// X-11: every one of the sheet's boards, what it is made of, its numbers,
// rivers, harbors and fishing grounds.
func TestUltimateBoards( t *testing.T ) {
	for size , plan := range map[ string ]ultimatePlan{ "small": ultimateSmall , "large": ultimateLarge } {
		small := size == "small"
		want := map[ string ]int{ Hills: 3 , Forest: 4 , Pasture: 4 , Fields: 4 , Mountains: 3 , Swamp: 2 , Lake: 1 , WateringHole: 1 , Desert: 1 , CastleHex: 1 , Quarry: 1 , Palace: 1 , Glassworks: 1 }
		sites , grounds , harbors , starts := 5 , 6 , 9 , 1
		if !small {
			want = map[ string ]int{ Hills: 5 , Forest: 6 , Pasture: 6 , Fields: 6 , Mountains: 5 , Swamp: 2 , Lake: 2 , WateringHole: 1 , CastleHex: 1 , Quarry: 1 , Palace: 1 , Glassworks: 1 }
			sites , grounds , harbors = 7 , 8 , 11
		}
		if len( plan.boards ) != 18 { t.Fatalf( "%d %s boards" , len( plan.boards ) , size ) }
		for which := range plan.boards {
			for seed := uint64( 1 ); seed <= 10; seed++ {
				name := fmt.Sprintf( "%s board %d seed %d" , size , which , seed )
				board := plan.layout( rand.New( rand.NewPCG( seed , 11 ) ) , which )
				counted( t , &board , want )
				numbers := []int{}
				for i , hex := range board.Hexes {
					_ , produces := terrainResource[ hex.source() ]
					if produces != ( hex.Number > 0 ) { t.Errorf( "%s: %s has number %d" , name , hex.Terrain , hex.Number ) }
					if produces { numbers = append( numbers , hex.Number ) }
					if ( hex.Terrain == Desert ) != ( board.Robber == i ) { t.Errorf( "%s: bandit on %d" , name , board.Robber ) }
				}
				expect := append( []int{} , plan.numbers... )
				slices.Sort( numbers )
				slices.Sort( expect )
				if !sameInts( numbers , expect ) { t.Errorf( "%s: numbers %v" , name , numbers ) }
				// A site inside each strip, and one for each that meets the sea.
				inner := 0
				for _ , edge := range board.Bridges {
					if edge < 0 { t.Fatalf( "%s: sites %v" , name , board.Bridges ) }
					if !board.onRiver( board.Edges[ edge ].Hexes ) { t.Errorf( "%s: a bridge off the river" , name ) }
					if len( board.Edges[ edge ].Hexes ) == 2 { inner++ }
					if board.closedSide( edge ) { t.Errorf( "%s: a bridge on a closed side" , name ) }
				}
				if inner != sites || len( board.Bridges ) > sites + len( plan.strips ) { t.Errorf( "%s: %d of %d sites inland" , name , inner , len( board.Bridges ) ) }
				sorted := slices.Compact( slices.Sorted( slices.Values( board.Bridges ) ) )
				if len( sorted ) != len( board.Bridges ) { t.Errorf( "%s: a site twice" , name ) }
				if len( board.Harbors ) != harbors || len( board.Grounds ) != grounds { t.Errorf( "%s: %d harbors, %d grounds" , name , len( board.Harbors ) , len( board.Grounds ) ) }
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
				fished := map[ int ]bool{}
				for _ , ground := range board.Grounds {
					if len( ground.Vertices ) < 2 || len( ground.Vertices ) > 3 { t.Errorf( "%s: ground %+v" , name , ground ) }
					for _ , vertex := range ground.Vertices {
						if board.closedCorner( vertex ) || fished[ vertex ] { t.Errorf( "%s: a ground on corner %d" , name , vertex ) }
						fished[ vertex ] = true
					}
				}
				for _ , hex := range board.siegeCoast() {
					if len( board.neighbors()[ hex ] ) == 6 || board.Hexes[ hex ].Number == 0 { t.Errorf( "%s: hex %d is no coast" , name , hex ) }
				}
				state := &State{ Board: board , Players: make( []Player , 3 ) }
				state.startTrains()
				if len( state.Trains.Starts ) < starts { t.Errorf( "%s: trains start at %v" , name , state.Trains.Starts ) }
			}
		}
	}
}

// X-11: 5 gold each, no barbarian yet, the attack's deck, a city in the last
// setup round, and no gold for what is built on the river but for bridges.
func TestUltimateStart( t *testing.T ) {
	for seats , supply := range map[ int ][ 2 ]int{ 4: { SiegeBarbarians , TrainsWagons } , 6: { SiegeBarbariansLarge , TrainsWagonsLarge } } {
		state , _ := ultimateMain( seats )
		if state.Siege.Supply != supply[ 0 ] || len( state.Commerce.Raiders ) != 0 || state.Trains.Supply != supply[ 1 ] || len( state.Deck ) != 26 { t.Errorf( "%d seats: siege %+v commerce %+v" , seats , state.Siege , state.Commerce ) }
		for _ , player := range state.Players {
			if player.Gold != 5 || player.Bridges != PiecesBridges { t.Errorf( "player %+v" , player ) }
		}
	}
	state , rng := ultimateMain( 4 )
	for _ , site := range state.Board.Bridges {
		edge := state.Board.Edges[ site ]
		if !state.settlementSpot( 0 , edge.A , true ) { continue }
		state.riverSettlement( 0 , edge.A )
		settle( state , 0 , edge.A , false )
		state.Players[ 0 ].Hand = CostBridge.Plus( CostRoad )
		state.Bank = state.Bank.Minus( state.Players[ 0 ].Hand )
		apply( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
		if state.Players[ 0 ].Gold != 8 { t.Errorf( "%d gold after a bridge" , state.Players[ 0 ].Gold ) }
		for _ , spot := range state.roadSpots( 0 , -1 ) {
			if !state.Board.onRiver( state.Board.Edges[ spot ].Hexes ) { continue }
			apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: spot } )
			if state.Players[ 0 ].Gold != 8 { t.Errorf( "%d gold after a road" , state.Players[ 0 ].Gold ) }
			break
		}
		// The only one with more, and everyone else tied for the least.
		if rich , poor := state.wealth( 0 ); !rich || poor { t.Error( "seat 0 is not the wealthiest" ) }
		if rich , poor := state.wealth( 1 ); rich || !poor { t.Error( "seat 1 is not poor" ) }
		return
	}
	t.Fatal( "no site to build at" )
}

// X-11: what a side costs the wagon.
func TestUltimateCosts( t *testing.T ) {
	state , _ := ultimateMain( 4 )
	site := state.Board.Bridges[ 0 ]
	cost := func( edge int , mp int , gold int ) {
		t.Helper()
		if got , paid , _ := state.sideCost( 0 , edge ); got != mp || paid != gold { t.Errorf( "costs %d and %d gold, want %d and %d" , got , paid , mp , gold ) }
	}
	state.Board.Robber = -1
	cost( site , 4 , 0 )
	state.Board.Edges[ site ].lay( 1 , KindBridge )
	cost( site , 1 , 1 )
	state.Board.Edges[ site ].lay( 0 , KindBridge )
	cost( site , 1 , 0 )
	start := state.Trains.Starts[ 0 ]
	if state.Board.bridgeSite( start ) { t.Skip( "the first train starts on the river" ) }
	cost( start , 2 , 0 )
	state.layWagon( start )
	cost( start , 1 , 0 )
	road( state , 0 , start )
	cost( start , 0 , 0 )
	state.Board.Robber = state.Board.Edges[ start ].Hexes[ 0 ]
	cost( start , 2 , 0 )
	state.Siege.Camps[ state.Board.Robber ]++
	state.Commerce.Raiders , state.Commerce.Homes = []int{ start } , []int{ state.Board.Robber }
	cost( start , 4 , 0 )
}

// X-11: a 7 moves the bandit, who may go to the lake or a fishing ground and
// stops the fish there; 2 fish send it off the board, and buy nothing of what
// the pairs sell.
func TestUltimateBandit( t *testing.T ) {
	state , rng := ultimateMain( 4 )
	ground := state.Board.Grounds[ 0 ]
	settle( state , 1 , ground.Vertices[ 0 ] , false )
	settle( state , 0 , ground.Vertices[ len( ground.Vertices ) - 1 ] , false )
	state.Players[ 1 ].Hand[ Ore ]++
	state.Bank[ Ore ]--
	state.Phase , state.Dice = PhaseSteps , [ 2 ]int{ 3 , 4 }
	state.Steps = []string{ StepResolve , PhaseMain }
	state.proceed( rng )
	legal := state.ViewFor( 0 ).Legal
	if state.Phase != PhaseRobber || len( legal.Berths ) != len( state.Board.Grounds ) || !has( legal.Robber , landOf2( state , Lake ) ) || has( legal.Robber , landOf2( state , WateringHole ) ) { t.Fatalf( "%s: %+v" , state.Phase , legal ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Ground: len( state.Board.Grounds ) + 1 } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Ground: 1 } )
	if state.Board.Robber != -1 || state.Board.Berth != 1 || state.Players[ 0 ].Hand[ Ore ] != 1 || state.Phase != PhaseMain { t.Errorf( "bandit %d %d, %s" , state.Board.Robber , state.Board.Berth , state.Phase ) }
	state.Players[ 0 ].Fish , state.Players[ 1 ].Fish = []int{} , []int{}
	state.Board.Grounds[ 1 ].Number = 0
	for i := range state.Board.Grounds[ 1: ] { state.Board.Grounds[ i + 1 ].Number = 0 }
	state.produceFish( rng , ground.Number )
	if len( state.Players[ 0 ].Fish ) + len( state.Players[ 1 ].Fish ) != 0 { t.Error( "fish past the bandit" ) }
	state.Players[ 0 ].Fish = []int{ 1 , 1 }
	if kinds := state.fishKinds(); !sameStrings( kinds , []string{ FishRobber , FishSteal , FishResource , FishRoad , FishCard } ) { t.Errorf( "fish buy %v" , kinds ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	if state.onBoard() { t.Error( "the bandit is still there" ) }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
}

// X-11: a wagon beside the bandit drives it to a hex that makes nothing, and a
// barbarian to another side of its own hex. One grain sends every knight far.
func TestUltimateDrives( t *testing.T ) {
	state , rng := ultimateMain( 4 )
	hex := state.Siege.Coast[ 0 ]
	state.Board.Robber = hex
	cart := &state.Commerce.Carts[ 0 ]
	cart.Vertex , cart.Level = state.Board.Hexes[ hex ].Vertices[ 0 ] , 1
	if state.ViewFor( 0 ).Legal.Commerce.DriveBandit { t.Error( "a wagon at level 1 drives the bandit off" ) }
	cart.Level = CartTop
	for tries := 0; state.Phase != PhaseChoice; tries++ {
		if tries > 50 { t.Fatal( "never drove it off" ) }
		state.Commerce.Tried = nil
		if !state.ViewFor( 0 ).Legal.Commerce.DriveBandit { t.Fatal( "cannot drive the bandit off" ) }
		apply( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: BanditEdge } )
	}
	refused( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: BanditEdge } )
	for _ , spot := range state.choiceOf( 0 ).Spots {
		if terrain := state.Board.Hexes[ spot ].Terrain; terrain == Lake || terrain == WateringHole || state.Board.Hexes[ spot ].Number > 0 { t.Errorf( "may go to %s" , terrain ) }
	}
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Hex: landOf2( state , CastleHex ) } )
	if state.Board.Robber != landOf2( state , CastleHex ) || state.Phase != PhaseMain { t.Errorf( "bandit on %d" , state.Board.Robber ) }
	state.encamp( hex )
	state.Siege.Supply--
	state.Commerce.Posts = nil
	side := -1
	for _ , edge := range state.Board.Vertices[ cart.Vertex ].Edges {
		if has( state.postSpots( hex ) , edge ) { side = edge }
	}
	state.Commerce.Raiders[ 0 ] = side
	for tries := 0; state.Phase != PhaseChoice; tries++ {
		if tries > 50 { t.Fatal( "never drove it off" ) }
		state.Commerce.Tried = nil
		apply( t , state , rng , 0 , Action{ Type: ActDriveOff , Edge: side } )
	}
	choice := *state.choiceOf( 0 )
	for _ , spot := range choice.Spots {
		if spot == side || !has( state.Board.Edges[ spot ].Hexes , hex ) { t.Errorf( "barbarian of hex %d to side %d" , hex , spot ) }
	}
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: choice.Spots[ 0 ] } )
	if state.Commerce.Raiders[ 0 ] != choice.Spots[ 0 ] || state.Siege.Camps[ hex ] != 1 { t.Errorf( "barbarians %v" , state.Commerce.Raiders ) }
	if err := postedSound( state ); err != nil { t.Error( err ) }
}

// X-11: the turn ends with the caravan vote, then the knights, then the wagon.
func TestUltimateTurnEnd( t *testing.T ) {
	state , rng := ultimateMain( 4 )
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 1 , 2 , 0 }
	state.Bank = state.Bank.Minus( state.Players[ 0 ].Hand )
	sides := state.freeSides( true )
	state.placeLance( 0 , sides[ 0 ] )
	state.placeLance( 0 , sides[ 1 ] )
	due := "the caravan vote comes first: end your action phase"
	state.earnWagon()
	legal := state.ViewFor( 0 ).Legal
	if !legal.CanEnd || len( legal.Siege.Marches ) + len( legal.Siege.Bound ) + len( legal.Commerce.Steps ) != 0 { t.Errorf( "before the vote: %+v %+v" , legal.Siege , legal.Commerce ) }
	near , _ := state.marchSpots( sides[ 0 ] )
	to := state.Board.Edges[ state.Board.Vertices[ state.Commerce.Carts[ 0 ].Vertex ].Edges[ 0 ] ].other( state.Commerce.Carts[ 0 ].Vertex )
	refusedFor( t , state , rng , Action{ Type: ActMoveKnight , From: sides[ 0 ] , Edge: near[ 0 ] } , due )
	refusedFor( t , state , rng , Action{ Type: ActMoveWagon , Vertex: to } , due )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBid || choice.Count != 1 { t.Fatalf( "choice %+v" , choice ) }
	if cards := state.ViewFor( 0 ).Trains.Cards; !sameStrings( cards , []string{ "wool" } ) { t.Errorf( "votes are %v" , cards ) }
	refusedFor( t , state , rng , Action{ Type: ActChoose , Edge: choice.Spots[ 0 ] , Give: one( Grain , 1 ) } , "only wool counts as votes" )
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: choice.Spots[ 0 ] , Give: one( Wool , 1 ) } )
	// Nobody else has wool: seat 0 has more than half and picks the place.
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Edge: choice.Spots[ 0 ] } )
	if state.Phase != PhaseMain || state.Actor != 0 || state.Trains.Supply != TrainsWagons - 1 { t.Fatalf( "%s, seat %d" , state.Phase , state.Actor ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	refusedFor( t , state , rng , Action{ Type: ActMoveWagon , Vertex: to } , "a knight on the castle must ride out before your wagon moves" )
	refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	for i := 0; i < 2; i++ {
		_ , far := state.marchSpots( sides[ i ] )
		apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: sides[ i ] , Edge: far[ 0 ] } )
		if grain := state.Players[ 0 ].Hand[ Grain ]; grain != 1 { t.Errorf( "%d grain left after knight %d" , grain , i + 1 ) }
	}
	refused( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	steps := state.ViewFor( 0 ).Legal.Commerce.Steps
	if len( steps ) == 0 { t.Fatal( "the wagon cannot move" ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: steps[ 0 ].To } )
	state.placeLance( 0 , near[ 1 ] )
	if moves := state.marches( 0 ); len( moves ) != 0 { t.Errorf( "knights may still go: %+v" , moves ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Actor != 1 || state.Phase != PhaseRoll || state.Siege.Spurred || state.Siege.Marching { t.Errorf( "seat %d in %s, %+v" , state.Actor , state.Phase , state.Siege ) }
}

// X-11: whole games by the bots for every number of seats, everything counted
// after every move.
func TestUltimateBotGames( t *testing.T ) {
	for seats := 2; seats <= 6; seats++ {
		t.Run( fmt.Sprint( seats ) , func( t *testing.T ) {
			t.Parallel()
			counts := map[ string ]int{}
			for seed := uint64( 1 ); seed <= 12; seed++ {
				rng := rand.New( rand.NewPCG( seed , 1111 ) )
				state := New( rng , seatList( seats ) , Options{ Scenarios: ultimateScenarios , Board: BoardStandard , Paired: true , Events: seed % 4 == 0 , FriendlyRobber: seed % 5 == 0 } )
				fish , barbarians := len( fishTokensHeld( state ) ) , state.Siege.Supply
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
					if err := postedSound( state ); err != nil { t.Fatalf( "seed %d turn %d after %+v: %v" , seed , state.TurnNo , action , err ) }
					if len( fishTokensHeld( state ) ) != fish { t.Fatalf( "seed %d: lost a fish" , seed ) }
					if held := barbariansCounted( state ); held != barbarians { t.Fatalf( "seed %d: %d barbarians" , seed , held ) }
					if state.Board.Berth > 0 && state.Board.Robber >= 0 { t.Fatalf( "seed %d: the bandit is in two places" , seed ) }
				}
				if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
				counts[ "turns" ] += state.TurnNo
			}
			t.Logf( "12 games: %v" , counts )
		} )
	}
}
