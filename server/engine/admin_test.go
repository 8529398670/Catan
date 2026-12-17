package engine

import (
	testing "testing"
)

// cardTotals is every card of each resource the game holds, in hands and the
// bank: it never changes.
func cardTotals( state *State ) ( total Res ) {
	total = state.Bank
	for _ , player := range state.Players { total = total.Plus( player.Hand ) }
	return
}

// devTotal is every development card, in hands and the deck.
func devTotal( state *State ) ( total int ) {
	total = len( state.Deck )
	for _ , player := range state.Players { total += len( player.Dev ) }
	return
}

func TestAdminEditHandMovesCardsWithTheBank( t *testing.T ) {
	state , _ := mainGame( 3 )
	before := cardTotals( state )
	version := state.Version
	hand := Res{ 2 , 0 , 1 , 0 , 3 }
	if err := AdminEdit( state , Edit{ Seat: 1 , Hand: &hand , By: "Root" } ); err != nil { t.Fatal( err ) }
	if state.Players[ 1 ].Hand != hand { t.Errorf( "hand %v" , state.Players[ 1 ].Hand ) }
	if state.Bank != ( Res{ 17 , 19 , 18 , 19 , 16 } ) { t.Errorf( "bank %v" , state.Bank ) }
	if cardTotals( state ) != before { t.Errorf( "cards were made or lost: %v -> %v" , before , cardTotals( state ) ) }
	if state.Version != version + 1 { t.Errorf( "version %d -> %d" , version , state.Version ) }
	entry := state.Log[ len( state.Log ) - 1 ]
	if entry.Kind != "admin_edit" || entry.Seat != 1 || entry.V != state.Version || entry.Args[ "cards" ] != 6 || entry.Args[ "by" ] != "Root" {
		t.Errorf( "log entry %+v" , entry )
	}
	if _ , leaked := entry.Args[ "hand" ]; leaked { t.Error( "the log names the cards" ) }

	// Taking cards back returns them to the bank.
	none := Res{}
	if err := AdminEdit( state , Edit{ Seat: 1 , Hand: &none } ); err != nil { t.Fatal( err ) }
	if state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Errorf( "bank after emptying %v" , state.Bank )  }
}

func TestAdminEditHandRefusals( t *testing.T ) {
	state , _ := mainGame( 3 )
	version := state.Version
	for name , hand := range map[ string ]Res{
		"bank short": { 20 , 0 , 0 , 0 , 0 },
		"negative":   { -1 , 0 , 0 , 0 , 0 },
	} {
		hand := hand
		if err := AdminEdit( state , Edit{ Seat: 0 , Hand: &hand } ); err == nil || !IsRule( err ) { t.Errorf( "%s: %v" , name , err ) }
	}
	hand := Res{}
	if err := AdminEdit( state , Edit{ Seat: 7 , Hand: &hand } ); err == nil { t.Error( "a seat that is not there" ) }
	if err := AdminEdit( state , Edit{ Seat: 0 } ); err == nil { t.Error( "an edit that changes nothing" ) }
	// A seat owing a discard cannot be left with fewer cards than it owes.
	state.Players[ 2 ].Hand = Res{ 4 , 4 , 0 , 0 , 0 }
	state.Bank = state.Bank.Minus( state.Players[ 2 ].Hand )
	state.Players[ 2 ].Discard = 4
	small := Res{ 1 , 0 , 0 , 0 , 0 }
	if err := AdminEdit( state , Edit{ Seat: 2 , Hand: &small } ); err == nil { t.Error( "a hand smaller than the discard owed" ) }
	if state.Version != version || len( state.Log ) != 1 { t.Errorf( "a refusal changed the game: version %d, log %d" , state.Version , len( state.Log ) ) }
	if state.Players[ 0 ].Hand != ( Res{} ) || state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 }.Minus( Res{ 4 , 4 , 0 , 0 , 0 } ) ) { t.Error( "a refusal moved cards" ) }
}

func TestAdminEditDevCards( t *testing.T ) {
	state , _ := mainGame( 3 )
	total := devTotal( state )
	deck := len( state.Deck )
	cards := []string{ Knight , Knight , Monopoly }
	if err := AdminEdit( state , Edit{ Seat: 0 , Dev: &cards } ); err != nil { t.Fatal( err ) }
	player := state.Players[ 0 ]
	if len( player.Dev ) != 3 || len( state.Deck ) != deck - 3 || devTotal( state ) != total { t.Fatalf( "hand %v, deck %d" , player.Dev , len( state.Deck ) ) }
	for _ , card := range player.Dev {
		if card.Turn >= state.TurnNo { t.Errorf( "%s bought on turn %d cannot be played on turn %d" , card.Kind , card.Turn , state.TurnNo ) }
	}
	if len( state.playable( 0 ) ) != 2 { t.Errorf( "playable %v" , state.playable( 0 ) ) }
	if entry := state.Log[ len( state.Log ) - 1 ]; entry.Args[ "dev" ] != 3 { t.Errorf( "log %+v" , entry ) }

	// Fewer cards go back to the deck, and the others stay.
	cards = []string{ Monopoly }
	if err := AdminEdit( state , Edit{ Seat: 0 , Dev: &cards } ); err != nil { t.Fatal( err ) }
	if len( state.Players[ 0 ].Dev ) != 1 || state.Players[ 0 ].Dev[ 0 ].Kind != Monopoly || len( state.Deck ) != deck - 1 || devTotal( state ) != total {
		t.Errorf( "after taking back: %v, deck %d" , state.Players[ 0 ].Dev , len( state.Deck ) )
	}
	cards = []string{}
	if err := AdminEdit( state , Edit{ Seat: 0 , Dev: &cards } ); err != nil { t.Fatal( err ) }
	if len( state.Players[ 0 ].Dev ) != 0 || len( state.Deck ) != deck { t.Error( "emptying the hand" ) }
}

func TestAdminEditDevRefusals( t *testing.T ) {
	state , _ := mainGame( 3 )
	version := state.Version
	// The standard deck has 2 monopoly cards.
	cards := []string{ Monopoly , Monopoly , Monopoly }
	if err := AdminEdit( state , Edit{ Seat: 0 , Dev: &cards } ); err == nil || !IsRule( err ) { t.Errorf( "more than the deck has: %v" , err ) }
	cards = []string{ "dragon" }
	if err := AdminEdit( state , Edit{ Seat: 0 , Dev: &cards } ); err == nil { t.Error( "an unknown card" ) }
	if state.Version != version || len( state.Deck ) != 25 || len( state.Players[ 0 ].Dev ) != 0 { t.Error( "a refusal changed the game" ) }
}

func TestAdminEditRobber( t *testing.T ) {
	state , _ := mainGame( 3 )
	from := state.Board.Robber
	to := ( from + 1 ) % len( state.Board.Hexes )
	if err := AdminEdit( state , Edit{ Seat: 0 , Robber: &to } ); err != nil { t.Fatal( err ) }
	if state.Board.Robber != to { t.Errorf( "bandit on %d" , state.Board.Robber ) }
	if entry := state.Log[ len( state.Log ) - 1 ]; entry.Args[ "hex" ] != to { t.Errorf( "log %+v" , entry ) }
	for _ , hex := range []int{ to , -1 , len( state.Board.Hexes ) } {
		hex := hex
		if err := AdminEdit( state , Edit{ Seat: 0 , Robber: &hex } ); err == nil { t.Errorf( "hex %d was allowed" , hex ) }
	}
}

func TestAdminEditRefusedWhenFinished( t *testing.T ) {
	state , _ := mainGame( 3 )
	EndGame( state )
	hand := Res{ 1 , 0 , 0 , 0 , 0 }
	if err := AdminEdit( state , Edit{ Seat: 0 , Hand: &hand } ); err == nil { t.Error( "editing a finished game" ) }
}

func TestSetSeatBot( t *testing.T ) {
	state , _ := mainGame( 3 )
	version := state.Version
	if err := SetSeatBot( state , 1 , true , 99 , "Root" ); err != nil { t.Fatal( err ) }
	if !state.Players[ 1 ].Bot || state.Players[ 1 ].UserID != 99 || state.Version != version + 1 { t.Errorf( "%+v version %d" , state.Players[ 1 ] , state.Version ) }
	if entry := state.Log[ len( state.Log ) - 1 ]; entry.Kind != "seat_bot" || entry.Seat != 1 || entry.V != state.Version { t.Errorf( "log %+v" , entry ) }
	if err := SetSeatBot( state , 1 , true , 98 , "Root" ); err == nil { t.Error( "a bot handed to a bot" ) }
	if err := SetSeatBot( state , 1 , false , 2 , "Root" ); err != nil { t.Fatal( err ) }
	if state.Players[ 1 ].Bot || state.Players[ 1 ].UserID != 2 || state.Log[ len( state.Log ) - 1 ].Kind != "seat_human" { t.Errorf( "%+v" , state.Players[ 1 ] ) }
	if err := SetSeatBot( state , 1 , false , 2 , "Root" ); err == nil { t.Error( "a person handed to a person" ) }
	if err := SetSeatBot( state , 5 , true , 99 , "Root" ); err == nil { t.Error( "a seat that is not there" ) }
}

func TestForceEndTurnFromTheMainPhase( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Trade = &Trade{ ID: 1 , From: 0 , Give: Res{ 1 , 0 , 0 , 0 , 0 } , Want: Res{ 0 , 1 , 0 , 0 , 0 } , Responses: make( []*TradeResponse , 3 ) }
	if err := ForceEndTurn( state , rng , "Root" ); err != nil { t.Fatal( err ) }
	if state.Actor != 1 || state.Phase != PhaseRoll || state.Trade != nil || state.TurnNo != 4 { t.Errorf( "actor %d phase %s turn %d" , state.Actor , state.Phase , state.TurnNo ) }
	var forced bool
	for _ , entry := range state.Log {
		if entry.Kind == "admin_end_turn" && entry.Seat == 0 && entry.Args[ "by" ] == "Root" { forced = true }
	}
	if !forced { t.Errorf( "log %+v" , state.Log ) }
}

// A turn stuck on a 7 is settled whole: every discard, the bandit, the theft.
func TestForceEndTurnThroughASeven( t *testing.T ) {
	state , rng := mainGame( 3 )
	for seat := 1; seat <= 2; seat++ {
		state.Players[ seat ].Hand = Res{ 4 , 4 , 0 , 0 , 0 }
		state.Bank = state.Bank.Minus( state.Players[ seat ].Hand )
	}
	// The state a 7 leaves behind: two seats owing a discard.
	state.Phase = PhaseDiscard
	state.Rolled = true
	state.Steps = []string{ PhaseMain }
	state.Players[ 1 ].Discard = 4
	state.Players[ 2 ].Discard = 4
	before := cardTotals( state )
	if err := ForceEndTurn( state , rng , "Root" ); err != nil { t.Fatal( err ) }
	if state.Players[ 1 ].Discard != 0 || state.Players[ 2 ].Discard != 0 || state.Players[ 1 ].Hand.Total() != 4 || state.Players[ 2 ].Hand.Total() != 4 { t.Errorf( "discards not made: %v %v" , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand ) }
	if state.Actor != 1 || state.Phase != PhaseRoll { t.Errorf( "actor %d phase %s" , state.Actor , state.Phase ) }
	if cardTotals( state ) != before { t.Error( "cards were made or lost" ) }
}

func TestForceEndTurnFromTheRollAndSetup( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Phase = PhaseRoll
	state.Rolled = false
	if err := ForceEndTurn( state , rng , "Root" ); err != nil { t.Fatal( err ) }
	if state.Actor != 1 || state.Phase != PhaseRoll { t.Errorf( "from the roll: actor %d phase %s" , state.Actor , state.Phase ) }

	// Setup: the seat owing a placement places a settlement and a road, and the
	// next seat is up.
	setup , rng := newGame( 3 )
	first := setup.Actor
	if err := ForceEndTurn( setup , rng , "Root" ); err != nil { t.Fatal( err ) }
	if setup.Actor == first || setup.Phase != PhaseSetupSettlement || setup.Players[ first ].Settlements != PiecesSettlements - 1 || setup.Players[ first ].Roads != PiecesRoads - 1 {
		t.Errorf( "setup: actor %d phase %s settlements %d" , setup.Actor , setup.Phase , setup.Players[ first ].Settlements )
	}
	// Half way through a placement, the road is what is owed.
	mid , rng := newGame( 3 )
	apply( t , mid , rng , mid.Actor , Action{ Type: ActBuildSettlement , Vertex: first_spot( mid ) } )
	owed := mid.Actor
	if err := ForceEndTurn( mid , rng , "Root" ); err != nil { t.Fatal( err ) }
	if mid.Players[ owed ].Roads != PiecesRoads - 1 || mid.Actor == owed { t.Errorf( "mid-setup: actor %d roads %d" , mid.Actor , mid.Players[ owed ].Roads ) }
}

func first_spot( state *State ) ( vertex int ) {
	vertex = first( state.settlementSpots( state.Actor , true ) )
	return
}

func TestForceEndTurnRefusedWhenFinished( t *testing.T ) {
	state , rng := mainGame( 3 )
	EndGame( state )
	if err := ForceEndTurn( state , rng , "Root" ); err == nil { t.Error( "ending a turn in a finished game" ) }
}
