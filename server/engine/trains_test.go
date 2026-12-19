package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// trainsMain is a Merchant Trains game past setup with an empty board, seat 0
// in its main phase.
func trainsMain( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioTrains } } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// T-9.1: the watering hole in the middle, 18 numbered hexes round it, no
// bandit on the island, three start edges leading away from the hole, and 12
// points to win.
func TestTrainsBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		rng := rand.New( rand.NewPCG( seed , 9 ) )
		state := New( rng , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioTrains } } )
		board := state.Board
		terrains := map[ string ]int{}
		for i , hex := range board.Hexes {
			terrains[ hex.Terrain ]++
			if hex.Terrain == WateringHole {
				if hex.X != 0 || hex.Y != 0 || hex.Number != 0 { t.Errorf( "hole at %d,%d number %d" , hex.X , hex.Y , hex.Number ) }
				if state.banditHex( i ) { t.Errorf( "the bandit may go on the hole" ) }
			} else if hex.Number == 0 {
				t.Errorf( "hex %d (%s) has no number" , i , hex.Terrain )
			}
		}
		if terrains[ WateringHole ] != 1 || terrains[ Desert ] != 0 { t.Errorf( "terrains %v" , terrains ) }
		if board.Robber != -1 { t.Errorf( "robber on %d" , board.Robber ) }
		if len( state.Trains.Starts ) != 3 || state.Trains.Supply != TrainsWagons { t.Fatalf( "starts %v supply %d" , state.Trains.Starts , state.Trains.Supply ) }
		for _ , edge := range state.Trains.Starts {
			if holeSide( state , edge ) { t.Errorf( "start %d is a side of the hole" , edge ) }
		}
		if state.Rules().WinPoints != TrainsWinPoints { t.Errorf( "win %d" , state.Rules().WinPoints ) }
	}
}

// T-9.2: a settlement or city in the action phase earns a wagon; setup does not.
func TestTrainsEarn( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 3 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioTrains } } )
	vertex := state.settlementSpots( state.Actor , true )[ 0 ]
	if err := Apply( state , rng , state.Actor , Action{ Type: ActBuildSettlement , Vertex: vertex } ); err != nil { t.Fatal( err ) }
	if state.Trains.Earned { t.Errorf( "a setup settlement earned a wagon" ) }

	state , rng = trainsMain( 3 )
	state.Board.Vertices[ 0 ].Owner = 0
	state.Players[ 0 ].Hand = CostCity
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 0 } ); err != nil { t.Fatal( err ) }
	if !state.Trains.Earned { t.Errorf( "a city earned no wagon" ) }
}

// endWithVote ends seat 0's turn after a building, which opens the voting
// round.
func endWithVote( t *testing.T , state *State , rng *rand.Rand ) {
	t.Helper()
	state.Trains.Earned = true
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	if state.Phase != PhaseChoice || state.Turn != 0 { t.Fatalf( "phase %s turn %d" , state.Phase , state.Turn ) }
}

// answer makes seat's choice, failing the test on a refusal.
func answer( t *testing.T , state *State , rng *rand.Rand , seat int , action Action ) {
	t.Helper()
	action.Type = ActChoose
	if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seat %d: %v" , seat , err ) }
}

// T-9.3: bids go round from the player on turn; a seat with no wool or grain
// is skipped; the cards go to the bank; a majority picks the place.
func TestTrainsVoteMajority( t *testing.T ) {
	state , rng := trainsMain( 3 )
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 1 , 0 , 0 }
	state.Players[ 1 ].Hand = Res{}
	state.Players[ 2 ].Hand = Res{ 0 , 0 , 2 , 1 , 0 }
	endWithVote( t , state , rng )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBid || len( choice.Spots ) != 3 { t.Fatalf( "choice %+v" , choice ) }
	if state.choiceOf( 2 ) != nil { t.Fatalf( "seat 2 asked before seat 0 bid" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActChoose , Give: Res{ 1 , 0 , 0 , 0 , 0 } , Edge: choice.Spots[ 0 ] } ); err == nil { t.Errorf( "wood counted as a vote" ) }
	answer( t , state , rng , 0 , Action{ Give: Res{ 0 , 0 , 1 , 0 , 0 } , Edge: choice.Spots[ 0 ] } )
	// Seat 1 has nothing to bid, so seat 2 is next.
	choice = state.choiceOf( 2 )
	if choice == nil || choice.Kind != ChoiceBid { t.Fatalf( "seat 2 choice %+v" , choice ) }
	bank := state.Bank
	answer( t , state , rng , 2 , Action{ Give: Res{ 0 , 0 , 1 , 1 , 0 } , Edge: choice.Spots[ 1 ] } )
	if state.Bank[ Wool ] != bank[ Wool ] + 1 || state.Bank[ Grain ] != bank[ Grain ] + 1 { t.Errorf( "bid cards not in the bank" ) }
	// Seat 2 has 2 of 3 votes: it picks, anywhere.
	choice = state.choiceOf( 2 )
	if choice == nil || choice.Kind != ChoiceWagon { t.Fatalf( "pick %+v" , choice ) }
	where := choice.Spots[ 2 ]
	answer( t , state , rng , 2 , Action{ Edge: where } )
	if len( state.Trains.Trains ) != 1 || state.Trains.Trains[ 0 ].Edges[ 0 ] != where || state.Trains.Supply != TrainsWagons - 1 { t.Errorf( "trains %+v" , state.Trains ) }
	if state.Trains.Bids != nil { t.Errorf( "bids left %v" , state.Trains.Bids ) }
	if state.Turn != 1 || state.Phase != PhaseRoll { t.Errorf( "turn %d phase %s" , state.Turn , state.Phase ) }
}

// T-9.3 step 3: no majority, but one place has the most votes; and with
// nothing bid at all, the player on turn picks.
func TestTrainsVotePlaces( t *testing.T ) {
	state , rng := trainsMain( 4 )
	for seat := range state.Players { state.Players[ seat ].Hand = Res{ 0 , 0 , 2 , 0 , 0 } }
	endWithVote( t , state , rng )
	spots := state.choiceOf( 0 ).Spots
	answer( t , state , rng , 0 , Action{ Give: Res{ 0 , 0 , 1 , 0 , 0 } , Edge: spots[ 0 ] } )
	answer( t , state , rng , 1 , Action{ Give: Res{ 0 , 0 , 1 , 0 , 0 } , Edge: spots[ 0 ] } )
	answer( t , state , rng , 2 , Action{ Give: Res{ 0 , 0 , 2 , 0 , 0 } , Edge: spots[ 1 ] } )
	answer( t , state , rng , 3 , Action{} )
	// 4 votes: nobody has more than half; spots[ 0 ] and [ 1 ] tie on 2; seat
	// 2 bid most alone and picks.
	choice := state.choiceOf( 2 )
	if choice == nil || choice.Kind != ChoiceWagon { t.Fatalf( "choices %+v" , state.Choices ) }
	answer( t , state , rng , 2 , Action{ Edge: spots[ 2 ] } )

	state , rng = trainsMain( 4 )
	for seat := range state.Players { state.Players[ seat ].Hand = Res{ 0 , 0 , 0 , 1 , 0 } }
	endWithVote( t , state , rng )
	spots = state.choiceOf( 0 ).Spots
	answer( t , state , rng , 0 , Action{ Give: Res{ 0 , 0 , 0 , 1 , 0 } , Edge: spots[ 0 ] } )
	answer( t , state , rng , 1 , Action{ Give: Res{ 0 , 0 , 0 , 1 , 0 } , Edge: spots[ 1 ] } )
	answer( t , state , rng , 2 , Action{ Give: Res{ 0 , 0 , 0 , 1 , 0 } , Edge: spots[ 1 ] } )
	answer( t , state , rng , 3 , Action{} )
	// 3 votes, spots[ 1 ] has 2: more than half belongs to no seat, so the
	// place wins outright.
	if len( state.Choices ) != 0 || len( state.Trains.Trains ) != 1 || state.Trains.Trains[ 0 ].Start != spots[ 1 ] { t.Fatalf( "trains %+v choices %+v" , state.Trains.Trains , state.Choices ) }

	state , rng = trainsMain( 3 )
	for seat := range state.Players { state.Players[ seat ].Hand = Res{} }
	state.Trains.Earned = true
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceWagon { t.Fatalf( "with no bids: %+v" , state.Choices ) }
}

// layAt lays wagons at the given edges, as a vote would.
func layAt( state *State , edges ...int ) {
	for _ , edge := range edges {
		state.Trains.Bids = []Bid{}
		state.layWagon( edge )
	}
}

// T-9.4: a train starts on a start edge pointing away and grows from its
// front only, never branching; each start is used once.
func TestTrainsGrow( t *testing.T ) {
	state , _ := trainsMain( 3 )
	start := state.Trains.Starts[ 0 ]
	layAt( state , start )
	train := state.Trains.Trains[ 0 ]
	if touchesHole( state , train.Front ) { t.Fatalf( "front %d is a hole corner" , train.Front ) }
	spots := state.wagonSpots()
	ends := state.trainEnds( state.wagons() , train )
	if len( ends ) != 2 || has( spots , start ) || len( spots ) != 4 { t.Fatalf( "ends %v spots %v" , ends , spots ) }
	layAt( state , ends[ 0 ] )
	train = state.Trains.Trains[ 0 ]
	if len( train.Edges ) != 2 || has( state.wagonSpots() , ends[ 1 ] ) { t.Errorf( "train %+v spots %v: it branched" , train , state.wagonSpots() ) }
	if state.Trains.Supply != TrainsWagons - 2 { t.Errorf( "supply %d" , state.Trains.Supply ) }
	state.Trains.Supply = 0
	if len( state.wagonSpots() ) != 0 { t.Errorf( "an empty supply still has spots" ) }
}

// T-9.5: a road under a wagon counts twice; a building where two wagons meet
// is worth a point more.
func TestTrainsEffects( t *testing.T ) {
	state , _ := trainsMain( 3 )
	start := state.Trains.Starts[ 0 ]
	layAt( state , start )
	front := state.Trains.Trains[ 0 ].Front
	next := state.trainEnds( state.wagons() , state.Trains.Trains[ 0 ] )[ 0 ]
	state.Board.Edges[ start ].lay( 0 , KindRoad )
	state.Board.Edges[ next ].lay( 0 , KindRoad )
	if length := state.roadLength( 0 ); length != 3 { t.Errorf( "two roads, one under a wagon: length %d" , length ) }
	state.Board.Vertices[ front ].Owner = 0
	before := state.Points( 0 , false )
	layAt( state , next )
	if state.roadLength( 0 ) != 4 { t.Errorf( "two roads under wagons: length %d" , state.roadLength( 0 ) ) }
	// The route is now 4 long, but too short for the award: only the corner counts.
	if state.Points( 0 , false ) != before + WagonBonus { t.Errorf( "points %d, were %d" , state.Points( 0 , false ) , before ) }
}

// Bots and the autoplay answer every choice of a voting round.
func TestTrainsBots( t *testing.T ) {
	state , rng := trainsMain( 3 )
	for seat := range state.Players { state.Players[ seat ].Hand = Res{ 0 , 0 , 2 , 2 , 0 } }
	state.Board.Vertices[ state.Board.Edges[ state.Trains.Starts[ 1 ] ].A ].Owner = 1
	endWithVote( t , state , rng )
	p := &DefaultBot
	for guard := 0; guard < 20 && state.Phase == PhaseChoice; guard++ {
		choice := state.Choices[ 0 ]
		action := state.botChoice( p , choice )
		if err := Apply( state , rng , choice.Seat , action ); err != nil { t.Fatalf( "%s: %v" , choice.Kind , err ) }
	}
	if len( state.Trains.Trains ) != 1 || state.Turn != 1 { t.Errorf( "trains %+v turn %d" , state.Trains.Trains , state.Turn ) }
}

// Bot games of Merchant Trains finish, wagons are laid, no wagon is lost and
// the trains never branch.
func TestTrainsBotGames( t *testing.T ) {
	laid , bids := 0 , 0
	for seed := uint64( 1 ); seed <= 10; seed++ {
		rng := rand.New( rand.NewPCG( seed , 91 ) )
		seats := 3 + int( seed % 2 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioTrains } , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			if action.Type == ActChoose && action.Give.Total() > 0 { bids++ }
			wagons := 0
			for _ , train := range state.Trains.Trains { wagons += len( train.Edges ) }
			if wagons + state.Trains.Supply != TrainsWagons { t.Fatalf( "seed %d: %d wagons laid, %d left" , seed , wagons , state.Trains.Supply ) }
			on := state.wagons()
			for vertex := range state.Board.Vertices {
				if state.wagonCorner( on , vertex ) > 2 && !touchesHole( state , vertex ) {
					// Three wagons at a corner are only two trains meeting.
					fronts := 0
					for _ , train := range state.Trains.Trains {
						if train.Front == vertex { fronts++ }
					}
					if fronts == 0 { t.Fatalf( "seed %d: a train branched at %d" , seed , vertex ) }
				}
			}
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		for _ , train := range state.Trains.Trains { laid += len( train.Edges ) }
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
	}
	if laid == 0 || bids == 0 { t.Errorf( "%d wagons laid, %d bids" , laid , bids ) }
	t.Logf( "%d wagons and %d bids in 10 games" , laid , bids )
}

// touchesHole is whether vertex is a corner of a watering hole.
func touchesHole( state *State , vertex int ) ( result bool ) {
	result = state.Board.touches( vertex , WateringHole )
	return
}

// holeSide is whether edge is a side of a watering hole.
func holeSide( state *State , edge int ) ( result bool ) {
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == WateringHole { result = true }
	}
	return
}
