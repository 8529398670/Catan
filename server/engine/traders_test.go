package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	testing "testing"
)

// ---------------------------------------------------------------- helpers

// eventsGame is mainGame with the event deck and harbor masters on, seat 0
// about to draw.
func eventsGame( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Events: true , Ports: true } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseRoll , false
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// draw puts card on top of the deck and draws it.
func draw( t *testing.T , state *State , rng *rand.Rand , card EventCard ) {
	t.Helper()
	state.Events.Deck = append( []EventCard{ card } , state.Events.Deck... )
	state.Phase , state.Rolled = PhaseRoll , false
	apply( t , state , rng , state.Actor , Action{ Type: ActRoll } )
}

// numbered is a land hex with this number and no bandit.
func numbered( t *testing.T , state *State , number int ) ( hex int ) {
	t.Helper()
	for i , tile := range state.Board.Hexes {
		if tile.Number == number && i != state.Board.Robber { return i }
	}
	t.Fatalf( "no hex numbered %d" , number )
	return
}

// ---------------------------------------------------------------- the deck

// T-4.3: 36 cards whose numbers spread like two dice, the new year card with
// five under it.
func TestEventDeckBuild( t *testing.T ) {
	deck := eventDeck( newRng() )
	if len( deck ) != 37 { t.Fatalf( "%d cards" , len( deck ) ) }
	if deck[ 31 ].Kind != EventNewYear { t.Errorf( "card 32 is %s, want the new year" , deck[ 31 ].Kind ) }
	counts := map[ int ]int{}
	for _ , card := range eventCards { counts[ card.Number ]++ }
	want := map[ int ]int{ 2: 1 , 3: 2 , 4: 3 , 5: 4 , 6: 5 , 7: 6 , 8: 5 , 9: 4 , 10: 3 , 11: 2 , 12: 1 }
	for number , n := range want {
		if counts[ number ] != n { t.Errorf( "%d cards of %d, want %d" , counts[ number ] , number , n ) }
	}
}

func TestEventCardProduces( t *testing.T ) {
	state , rng := eventsGame( 3 )
	hex := numbered( t , state , 8 )
	vertex := state.Board.Hexes[ hex ].Vertices[ 0 ]
	settle( state , 1 , vertex , false )
	before := state.Players[ 1 ].Hand.Total()
	draw( t , state , rng , EventCard{ Kind: EventFair , Number: 8 } )
	if sum := state.Dice[ 0 ] + state.Dice[ 1 ]; sum != 8 { t.Errorf( "dice show %d, want 8" , sum ) }
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
	if got := state.Players[ 1 ].Hand.Total() - before; got != 1 { t.Errorf( "settlement got %d cards" , got ) }
	if view := state.ViewFor( 0 ); view.Events == nil || view.Events.Card.Kind != EventFair { t.Errorf( "view shows %+v" , view.Events ) }
}

func TestNewYearRebuildsDeck( t *testing.T ) {
	state , rng := eventsGame( 3 )
	state.Events.Deck = []EventCard{ { Kind: EventNewYear } }
	state.Phase , state.Rolled = PhaseRoll , false
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Events.Card.Kind == EventNewYear { t.Fatal( "the new year card was used as a roll" ) }
	if len( state.Events.Deck ) != 36 { t.Errorf( "%d cards left after one draw from a new deck" , len( state.Events.Deck ) ) }
	found := false
	for _ , entry := range state.Log {
		if entry.Kind == "new_year" { found = true }
	}
	if !found { t.Error( "no new year in the log" ) }
}

// A fever leaves each city one card.
func TestEventFever( t *testing.T ) {
	state , rng := eventsGame( 3 )
	hex := numbered( t , state , 6 )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 0 ] , true )
	draw( t , state , rng , EventCard{ Kind: EventFever , Number: 6 } )
	if got := state.Players[ 1 ].Hand.Total(); got != 1 { t.Errorf( "city got %d cards in a fever" , got ) }
}

// T-4.3.1: everyone damages a road; a damaged road stops road building and
// settling beside it until mended.
func TestEventQuake( t *testing.T ) {
	state , rng := eventsGame( 3 )
	path := findPath( state , 3 , nil , func( path []int ) bool { return true } )
	settle( state , 0 , path[ 0 ] , false )
	roadAlong( state , 0 , path )
	lone := findPath( state , 1 , map[ int ]bool{ path[ 0 ]: true , path[ 1 ]: true , path[ 2 ]: true , path[ 3 ]: true } , func( p []int ) bool {
		return state.Board.clearSpot( p[ 0 ] ) && state.Board.clearSpot( p[ 1 ] )
	} )
	settle( state , 1 , lone[ 0 ] , false )
	roadAlong( state , 1 , lone )
	draw( t , state , rng , EventCard{ Kind: EventQuake , Number: 6 } )
	if state.Phase != PhaseChoice { t.Fatalf( "phase %s, want a choice for seat 0" , state.Phase ) }
	if len( state.damaged( 1 ) ) != 1 { t.Errorf( "seat 1's only road was not damaged at once" ) }
	if state.choiceOf( 1 ) != nil || state.choiceOf( 2 ) != nil { t.Error( "a seat with one road or none was asked" ) }
	far := edgeBetween( state , path[ 2 ] , path[ 3 ] )
	choose( t , state , rng , 0 , ChoiceQuake , Action{ Edge: far } )
	if state.Phase != PhaseMain { t.Fatalf( "phase %s after the choice" , state.Phase ) }
	deal( state , 0 , Res{ 3 , 3 , 1 , 1 , 0 } )
	if spots := state.roadSpots( 0 , -1 ); len( spots ) != 0 { t.Errorf( "a seat with a damaged road may build roads at %v" , spots ) }
	if state.settlementSpot( 0 , path[ 3 ] , false ) { t.Error( "a settlement may go beside a damaged road" ) }
	refused( t , state , rng , 0 , Action{ Type: ActRepairRoad , Edge: edgeBetween( state , path[ 0 ] , path[ 1 ] ) } )
	if legal := state.ViewFor( 0 ).Legal; !legal.CanRepair || len( legal.Repairs ) != 1 { t.Errorf( "legal repairs %v %v" , legal.Repairs , legal.CanRepair ) }
	apply( t , state , rng , 0 , Action{ Type: ActRepairRoad , Edge: far } )
	if state.Board.Edges[ far ].Damaged { t.Error( "still damaged after the repair" ) }
	if len( state.roadSpots( 0 , -1 ) ) == 0 { t.Error( "no road spots after the repair" ) }
	if state.Players[ 0 ].Hand != ( Res{ 2 , 2 , 1 , 1 , 0 } ) { t.Errorf( "hand %v after paying a wood and a brick" , state.Players[ 0 ].Hand ) }
}

// Good neighbors: every seat with a card passes one to its left, all at
// once, so a card just received cannot be passed on.
func TestEventNeighbors( t *testing.T ) {
	state , rng := eventsGame( 3 )
	deal( state , 0 , Res{ Wood: 1 } )
	deal( state , 1 , Res{ Ore: 1 } )
	draw( t , state , rng , EventCard{ Kind: EventNeighbors , Number: 6 } )
	if state.choiceOf( 2 ) != nil { t.Error( "a seat with no cards was asked" ) }
	choose( t , state , rng , 0 , ChoicePass , Action{ Give: Res{ Wood: 1 } } )
	if state.Players[ 1 ].Hand[ Wood ] != 0 { t.Error( "the card arrived before everyone chose" ) }
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Give: Res{ Wood: 1 } } )
	choose( t , state , rng , 1 , ChoicePass , Action{ Give: Res{ Ore: 1 } } )
	if state.Players[ 1 ].Hand != ( Res{ Wood: 1 } ) || state.Players[ 2 ].Hand != ( Res{ Ore: 1 } ) || state.Players[ 0 ].Hand.Total() != 0 {
		t.Errorf( "hands %v %v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand )
	}
}

// The leaders give a card to a seat of their choice behind them.
func TestEventHelp( t *testing.T ) {
	state , rng := eventsGame( 3 )
	settle( state , 2 , posts( t , state , 1 )[ 0 ] , true )
	deal( state , 2 , Res{ Grain: 2 } )
	draw( t , state , rng , EventCard{ Kind: EventHelp , Number: 10 } )
	choice := state.choiceOf( 2 )
	if choice == nil || choice.Kind != ChoiceHelp || len( choice.Spots ) != 2 { t.Fatalf( "seat 2 has choice %+v" , choice ) }
	refused( t , state , rng , 2 , Action{ Type: ActChoose , Target: 2 , Give: Res{ Grain: 1 } } )
	choose( t , state , rng , 2 , ChoiceHelp , Action{ Target: 1 , Give: Res{ Grain: 1 } } )
	if state.Players[ 1 ].Hand[ Grain ] != 1 || state.Players[ 2 ].Hand[ Grain ] != 1 { t.Errorf( "hands %v %v" , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand ) }
}

// Plenty, the joust and calm seas give cards from the bank.
func TestEventBounties( t *testing.T ) {
	state , rng := eventsGame( 3 )
	draw( t , state , rng , EventCard{ Kind: EventPlenty , Number: 2 } )
	for seat := range 3 { choose( t , state , rng , seat , ChoiceBounty , Action{ Want: Res{ Ore: 1 } } ) }
	for seat := range 3 {
		if state.Players[ seat ].Hand[ Ore ] != 1 { t.Errorf( "seat %d has %v" , seat , state.Players[ seat ].Hand ) }
	}
	state.Players[ 1 ].Knights , state.Players[ 2 ].Knights = 2 , 2
	draw( t , state , rng , EventCard{ Kind: EventJoust , Number: 5 } )
	if state.choiceOf( 0 ) != nil || state.choiceOf( 1 ) == nil || state.choiceOf( 2 ) == nil { t.Errorf( "joust choices %+v" , state.Choices ) }
	choose( t , state , rng , 1 , ChoiceBounty , Action{ Want: Res{ Wool: 1 } } )
	choose( t , state , rng , 2 , ChoiceBounty , Action{ Want: Res{ Wool: 1 } } )
	draw( t , state , rng , EventCard{ Kind: EventCalm , Number: 9 } )
	if len( state.Choices ) != 0 { t.Errorf( "calm seas with no harbor buildings asks %+v" , state.Choices ) }
}

// The longest road robs anybody, and so does the largest army.
func TestEventRobbers( t *testing.T ) {
	state , rng := eventsGame( 3 )
	deal( state , 2 , Res{ Brick: 1 } )
	state.LongestRoad = 0
	draw( t , state , rng , EventCard{ Kind: EventTradeWind , Number: 5 } )
	choice := state.choiceOf( 0 )
	if choice == nil || len( choice.Spots ) != 1 || choice.Spots[ 0 ] != 2 { t.Fatalf( "choice %+v" , choice ) }
	choose( t , state , rng , 0 , ChoiceRob , Action{ Target: 2 } )
	if state.Players[ 0 ].Hand[ Brick ] != 1 { t.Errorf( "seat 0 has %v" , state.Players[ 0 ].Hand ) }
	state.Players[ 1 ].Knights = 2
	draw( t , state , rng , EventCard{ Kind: EventFeud , Number: 3 } )
	if choice := state.choiceOf( 1 ); choice == nil || choice.Kind != ChoiceRob { t.Errorf( "the knight leader has %+v" , choice ) }
}

func TestEventRetreat( t *testing.T ) {
	state , rng := eventsGame( 3 )
	desert := state.Board.Robber
	state.Board.Robber = numbered( t , state , 9 )
	draw( t , state , rng , EventCard{ Kind: EventRetreat , Number: 4 } )
	if state.Board.Robber != desert { t.Errorf( "bandit on %d, want the desert %d" , state.Board.Robber , desert ) }
}

// ---------------------------------------------------------------- harbor masters

// T-4.2: 3 harbor points take the award; only more takes it away.
func TestPortsAward( t *testing.T ) {
	state , rng := eventsGame( 3 )
	state.Phase , state.Rolled = PhaseMain , true
	harbors := map[ int ][]int{}
	for i , vertex := range state.Board.Vertices {
		if vertex.Harbor >= 0 { harbors[ vertex.Harbor ] = append( harbors[ vertex.Harbor ] , i ) }
	}
	spot := func( n int ) int { return harbors[ n ][ 0 ] }
	settle( state , 1 , spot( 0 ) , true )
	settle( state , 1 , spot( 1 ) , false )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.PortsHolder != 1 { t.Fatalf( "holder %d with 3 harbor points for seat 1" , state.PortsHolder ) }
	if state.Points( 1 , false ) != 3 + PortsWorth { t.Errorf( "seat 1 has %d points" , state.Points( 1 , false ) ) }
	settle( state , 2 , spot( 2 ) , true )
	settle( state , 2 , spot( 3 ) , false )
	state.updatePorts()
	if state.PortsHolder != 1 { t.Errorf( "a tie took the award to %d" , state.PortsHolder ) }
	settle( state , 2 , spot( 4 ) , false )
	state.updatePorts()
	if state.PortsHolder != 2 { t.Errorf( "holder %d, want seat 2 with more" , state.PortsHolder ) }
	if view := state.ViewFor( 0 ); view.PortsHolder != 2 || view.Players[ 2 ].PortPoints != 4 { t.Errorf( "view holder %d, points %d" , view.PortsHolder , view.Players[ 2 ].PortPoints ) }
}

// The deck is for the base game alone.
func TestEventsOnlyOnBaseBoards( t *testing.T ) {
	if ( Options{ Board: BoardStandard , Events: true , Cities: true } ).Normalize( 4 ).Events { t.Error( "events kept with cities" ) }
	if ( Options{ Board: BoardStandard , Events: true , Sea: "islets" } ).Normalize( 4 ).Events { t.Error( "events kept at sea" ) }
	if !( Options{ Board: BoardStandard , Events: true , Ports: true } ).Normalize( 4 ).Events { t.Error( "events dropped on a base board" ) }
}

// ---------------------------------------------------------------- whole games

// tradersSound is what must hold after every move: every card is somewhere,
// and gifts in flight are counted.
func tradersSound( state *State ) ( err error ) {
	bank := 19
	if ( len( state.Board.Hexes ) > 19 && !state.ultimate() ) || len( state.Players ) >= 5 { bank = 24 }
	total := state.Bank
	for _ , player := range state.Players {
		if !player.Hand.valid() { return fmt.Errorf( "a hand of %v" , player.Hand ) }
		total = total.Plus( player.Hand )
	}
	if state.Events != nil {
		for _ , gift := range state.Events.Gifts { total = total.Plus( gift.Cards ) }
	}
	for r := 0; r < NumResources; r++ {
		if total[ r ] != bank { return fmt.Errorf( "%v cards in all" , total ) }
	}
	if state.Phase == PhaseChoice && len( state.Choices ) == 0 { return fmt.Errorf( "waiting for a choice nobody has" ) }
	if state.Phase == PhaseSteps { return fmt.Errorf( "left between steps" ) }
	return
}

func TestTradersVariantBotGames( t *testing.T ) {
	for _ , seats := range []int{ 2 , 3 , 4 , 5 , 6 } {
		t.Run( fmt.Sprint( seats ) , func( t *testing.T ) {
			t.Parallel()
			kinds := map[ string ]int{}
			for seed := uint64( 1 ); seed <= 12; seed++ {
				rng := rand.New( rand.NewPCG( seed , 77 ) )
				state := New( rng , seatList( seats ) , Options{ Events: true , Ports: true , Paired: true } )
				bots := make( []bool , seats )
				for i := range bots { bots[ i ] = true }
				for moves := 0; state.Phase != PhaseFinished; moves++ {
					if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
					seat , action , ok := BotNext( state , bots )
					if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
					if err := Apply( state , rng , seat , action ); err != nil {
						t.Fatalf( "seed %d turn %d: seat %d refused %+v in %s: %v" , seed , state.TurnNo , seat , action , state.Phase , err )
					}
					if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d turn %d after %+v: %v" , seed , state.TurnNo , action , err ) }
					for _ , entry := range state.Log {
						if entry.V == state.Version { kinds[ entry.Kind ]++ }
					}
				}
			}
			for _ , kind := range []string{ "ports" , "road_damaged" , "repair_road" , "gift" , "take_gold" , "steal" , "new_year" } {
				if kinds[ kind ] == 0 { t.Errorf( "no %s in any game: %v" , kind , kinds ) }
			}
		} )
	}
}
