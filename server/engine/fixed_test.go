package engine

import (
	testing "testing"
)

// Every name on both beginner boards finds its hex, corner and side, each
// road touches the settlement it belongs to, and no two harbors share a
// corner.
func TestFixedBoards( t *testing.T ) {
	for _ , seats := range []int{ 4 , 6 } {
		plan := fixedPlanFor( seats )
		board := NewFixedBoard( seats )
		land := 0
		for _ , row := range plan.rows { land += len( row ) }
		if len( board.Hexes ) != land { t.Fatalf( "%d seats: %d hexes, want %d" , seats , len( board.Hexes ) , land ) }
		if board.Robber < 0 || board.Hexes[ board.Robber ].Terrain != Desert { t.Errorf( "%d seats: robber not on a desert" , seats ) }
		if len( board.Harbors ) != len( plan.harbors ) { t.Errorf( "%d seats: %d harbors, want %d" , seats , len( board.Harbors ) , len( plan.harbors ) ) }
		corners := map[ int ]bool{}
		for i , harbor := range board.Harbors {
			edge := board.Edges[ harbor.Edge ]
			for _ , corner := range []int{ edge.A , edge.B } {
				if corners[ corner ] { t.Errorf( "%d seats: harbor %d shares a corner with another" , seats , i ) }
				corners[ corner ] = true
			}
		}
		taken := map[ int ]bool{}
		for _ , start := range plan.starts {
			for _ , piece := range []struct {
				corner []string
				road   [ 2 ]string
			}{ { start.paying , start.payingRoad } , { start.other , start.otherRoad } } {
				corner := board.fixedCorner( piece.corner )
				side := board.fixedSide( piece.road )
				if corner < 0 || side < 0 {
					t.Fatalf( "%d seats %s: %v or %v not found" , seats , start.color , piece.corner , piece.road )
				}
				if edge := board.Edges[ side ]; edge.A != corner && edge.B != corner {
					t.Errorf( "%d seats %s: road %v does not touch %v" , seats , start.color , piece.road , piece.corner )
				}
				for _ , edge := range board.Vertices[ corner ].Edges {
					if taken[ board.Edges[ edge ].other( corner ) ] { t.Errorf( "%d seats %s: %v breaks the distance rule" , seats , start.color , piece.corner ) }
				}
				taken[ corner ] = true
			}
		}
	}
}

// A beginner game starts on the first player's roll with every seat's
// pieces placed and paid for its paying settlement; five seats leave one
// color's settlements standing as neutral ones.
func TestFixedGame( t *testing.T ) {
	for seats := 2; seats <= 6; seats++ {
		rng := newRng()
		state := New( rng , seatList( seats ) , Options{ Board: BoardHuge , Fixed: true } )
		if state.Phase != PhaseRoll || state.Turn != state.First || state.TurnNo != 1 {
			t.Fatalf( "%d seats: phase %s turn %d, want the first player's roll" , seats , state.Phase , state.TurnNo )
		}
		if want := map[ bool ]string{ false: BoardStandard , true: BoardLarge }[ seats >= 5 ]; state.Rules().Board != want {
			t.Errorf( "%d seats: board %s, want %s" , seats , state.Rules().Board , want )
		}
		neutral := 0
		for _ , vertex := range state.Board.Vertices {
			if vertex.Neutral { neutral++ }
		}
		if want := map[ bool ]int{ false: 0 , true: 2 }[ seats == 5 ]; neutral != want { t.Errorf( "%d seats: %d neutral settlements, want %d" , seats , neutral , want ) }
		cards := 0
		for seat , player := range state.Players {
			if player.Settlements != PiecesSettlements - 2 || player.Roads != PiecesRoads - 2 {
				t.Errorf( "%d seats: seat %d has %d settlements and %d roads left" , seats , seat , player.Settlements , player.Roads )
			}
			if player.Hand.Total() < 2 || player.Hand.Total() > 3 { t.Errorf( "%d seats: seat %d starts with %d cards" , seats , seat , player.Hand.Total() ) }
			cards += player.Hand.Total()
		}
		bank := 0
		for _ , n := range state.Bank { bank += n }
		total := 19 * NumResources
		if seats >= 5 { total = 24 * NumResources }
		if bank + cards != total { t.Errorf( "%d seats: bank %d and hands %d do not add up to %d" , seats , bank , cards , total ) }
		// Next to a neutral settlement nobody may settle.
		for i , vertex := range state.Board.Vertices {
			if !vertex.Neutral { continue }
			for _ , edge := range vertex.Edges {
				if state.Board.clearSpot( state.Board.Edges[ edge ].other( i ) ) { t.Errorf( "%d seats: corner beside a neutral settlement is open" , seats ) }
			}
		}
	}
}

// The beginner board is for the base game alone.
func TestFixedOnlyBase( t *testing.T ) {
	if options := ( Options{ Board: BoardStandard , Fixed: true , Cities: true } ).Normalize( 4 ); options.Fixed {
		t.Errorf( "fixed kept with Cities & Knights" )
	}
	if options := ( Options{ Board: BoardStandard , Fixed: true , Sea: "islets" } ).Normalize( 4 ); options.Fixed {
		t.Errorf( "fixed kept with a sea map" )
	}
}

// After each turn of a five-player game with the special building phase,
// every other seat in turn order gets a phase in which it may build and buy
// but not trade or play cards, and nobody wins in it.
func TestSpecialBuildingPhase( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 5 ) , Options{ Board: BoardLarge , Building: true , Paired: true } )
	if state.Rules().Paired { t.Fatalf( "paired turns kept with the special building phase" ) }
	playSetup( t , state , rng )
	for state.Phase != PhaseMain {
		seat , action , _ := BotNext( state , []bool{ true , true , true , true , true } )
		apply( t , state , rng , seat , action )
	}
	turn := state.Turn
	apply( t , state , rng , turn , Action{ Type: ActEndTurn } )
	for k := 1; k < 5; k++ {
		builder := ( turn + k ) % 5
		if !state.Building || state.Actor != builder || state.Turn != turn || state.Phase != PhaseMain {
			t.Fatalf( "phase %d: building %v actor %d turn %d phase %s, want %d building" , k , state.Building , state.Actor , state.Turn , state.Phase , builder )
		}
		state.Players[ builder ].Hand = Res{ 4 , 4 , 4 , 4 , 4 }
		state.Players[ builder ].Dev = []DevCard{ { Kind: Monopoly , Turn: 0 } }
		view := state.ViewFor( builder )
		if view.Legal.CanBankTrade || view.Legal.CanOffer || len( view.Legal.Playable ) > 0 { t.Errorf( "phase %d: trading or cards allowed" , k ) }
		if !view.Legal.CanBuy { t.Errorf( "phase %d: cannot buy a card" , k ) }
		refused( t , state , rng , builder , Action{ Type: ActBankTrade , Give: Res{ 4 , 0 , 0 , 0 , 0 } , Want: Res{ 0 , 1 , 0 , 0 , 0 } } )
		refused( t , state , rng , builder , Action{ Type: ActOfferTrade , Give: Res{ 1 , 0 , 0 , 0 , 0 } , Want: Res{ 0 , 1 , 0 , 0 , 0 } } )
		refused( t , state , rng , builder , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
		apply( t , state , rng , builder , Action{ Type: ActBuyCard } )
		// Ten points in a building phase do not win.
		state.Players[ builder ].Dev = append( state.Players[ builder ].Dev , make( []DevCard , 10 )... )
		for i := range state.Players[ builder ].Dev { state.Players[ builder ].Dev[ i ] = DevCard{ Kind: VictoryPoint } }
		apply( t , state , rng , builder , Action{ Type: ActEndTurn } )
		if state.Phase == PhaseFinished { t.Fatalf( "phase %d: seat %d won outside their turn" , k , builder ) }
		state.Players[ builder ].Dev = []DevCard{}
	}
	if state.Building || state.Turn != ( turn + 1 ) % 5 || state.Phase != PhaseRoll {
		t.Fatalf( "after the phases: building %v turn %d phase %s, want the next seat's roll" , state.Building , state.Turn , state.Phase )
	}
}
