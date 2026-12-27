package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// tradeTable is a 3-seat game with bots in seats 1 and 2, on seat 1's turn:
// it has a settlement to turn into a city, one ore short, and wool to spare.
func tradeTable( t *testing.T ) ( state *State , bots []bool ) {
	t.Helper()
	state , _ = mainGame( 3 )
	state.Turn , state.Actor = 1 , 1
	settle( state , 1 , 0 , false )
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 0 , 2 }
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 2 , 2 , 2 }
	state.Players[ 2 ].Hand = Res{ 1 , 0 , 0 , 0 , 0 }
	state.Deck = nil
	bots = []bool{ false , true , true }
	return
}

// openOffer has seat 1 make its offer and seat 2 answer it.
func openOffer( t *testing.T ) ( state *State , bots []bool ) {
	t.Helper()
	state , bots = tradeTable( t )
	rng := newRng()
	for i := 0; i < 2; i++ {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatal( "no bot move" ) }
		if i == 0 && ( seat != 1 || action.Type != ActOfferTrade || action.Want != one( 4 , 1 ) || action.Give != one( 2 , 1 ) ) { t.Fatalf( "seat %d: want wool offered for ore, got %+v" , seat , action ) }
		if i == 1 && ( seat != 2 || action.Type != ActRespondTrade ) { t.Fatalf( "seat %d: want an answer, got %+v" , seat , action ) }
		apply( t , state , rng , seat , action )
	}
	return
}

func TestBotOfferWaitsForAPerson( t *testing.T ) {
	state , bots := openOffer( t )
	if _ , action , ok := BotNext( state , bots ); ok { t.Fatalf( "the bot did not wait: %+v" , action ) }
	if !OfferWaits( state , bots ) { t.Error( "the offer should be waiting" ) }
	apply( t , state , newRng() , 0 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	seat , action , ok := BotNext( state , bots )
	if !ok || seat != 1 || action.Type != ActAcceptTrade || action.Target != 0 { t.Fatalf( "want the trade closed with seat 0, got %v %+v" , ok , action ) }
	apply( t , state , newRng() , seat , action )
	if state.Players[ 1 ].Hand != ( Res{ 0 , 0 , 1 , 2 , 3 } ) { t.Errorf( "hand %v" , state.Players[ 1 ].Hand ) }
	if _ , action , _ = BotNext( state , bots ); action.Type != ActBuildCity { t.Errorf( "want the city built, got %+v" , action ) }
}

func TestBotOfferLapses( t *testing.T ) {
	state , bots := openOffer( t )
	state.Trade.Lapsed = true
	seat , action , ok := BotNext( state , bots )
	if !ok || action.Type != ActCancelTrade { t.Fatalf( "want the offer withdrawn, got %v %+v" , ok , action ) }
	apply( t , state , newRng() , seat , action )
	if _ , action , _ = BotNext( state , bots ); action.Type == ActOfferTrade { t.Errorf( "asked again in the turn it got no answer: %+v" , action ) }
}

func TestBotDoesNotRepeatADeclinedOffer( t *testing.T ) {
	state , bots := openOffer( t )
	first := *state.Trade
	apply( t , state , newRng() , 0 , Action{ Type: ActRespondTrade , Answer: "decline" } )
	for i := 0; i < 2; i++ {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatal( "no bot move" ) }
		if action.Type == ActOfferTrade && action.Give == first.Give && action.Want == first.Want { t.Fatal( "made the same offer again" ) }
		apply( t , state , newRng() , seat , action )
	}
	state.TurnNo += state.offerMemory()
	if state.offeredLately( 1 , first.Give , first.Want ) { t.Error( "an old offer should be forgotten" ) }
}

func TestBotOfferCounters( t *testing.T ) {
	state , bots := openOffer( t )
	counter := func( give Res , want Res ) ( action Action ) {
		state.Trade.Responses[ 0 ] = &TradeResponse{ Answer: "counter" , Give: give , Want: want }
		_ , action , _ = BotNext( state , bots )
		return
	}
	if action := counter( one( 2 , 2 ) , one( 4 , 1 ) ); action.Type != ActAcceptTrade { t.Errorf( "spare wool for the ore it needs: %+v" , action ) }
	if action := counter( one( 4 , 2 ) , one( 1 , 1 ) ); action.Type != ActCancelTrade { t.Errorf( "the ore it needs for brick: %+v" , action ) }
}

func TestBotsNeverTradeWithALeader( t *testing.T ) {
	state , bots := tradeTable( t )
	for spot := 4; spot < 40; spot += 4 { settle( state , ( spot / 4 % 2 ) * 2 , spot , true ) }
	for _ , other := range []int{ 0 , 2 } {
		if !state.nearWin( &DefaultBot , other ) { t.Fatalf( "seat %d has only %d points" , other , state.Points( other , false ) ) }
	}
	if _ , action , _ := BotNext( state , bots ); action.Type == ActOfferTrade { t.Errorf( "offered with only leaders to answer: %+v" , action ) }
}

// askedTable is tradeTable with the bots marked as such, and what the person
// in seat 0 and the bot in seat 2 hold.
func askedTable( t *testing.T , person Res , bot Res ) ( state *State , bots []bool ) {
	t.Helper()
	state , bots = tradeTable( t )
	state.Players[ 1 ].Bot , state.Players[ 2 ].Bot = true , true
	state.Players[ 0 ].Hand , state.Players[ 2 ].Hand = person , bot
	return
}

func TestBotMakesNoOfferNobodyCanTake( t *testing.T ) {
	state , bots := askedTable( t , Res{ 0 , 0 , 3 , 0 , 0 } , Res{ 0 , 0 , 1 , 0 , 0 } )
	if _ , action , _ := BotNext( state , bots ); action.Type == ActOfferTrade { t.Fatalf( "offered %+v with only wool at the table" , action ) }
	state.AskAnyway = []bool{ true , false , false }
	if _ , action , _ := BotNext( state , bots ); action.Type != ActOfferTrade { t.Fatalf( "want an offer to someone who asked for them all, got %+v" , action ) }
}

func TestBotOfferPassesOverAPersonWithoutTheCards( t *testing.T ) {
	for _ , ask := range []bool{ false , true } {
		state , bots := askedTable( t , Res{ 3 , 0 , 0 , 0 , 0 } , Res{ 0 , 0 , 0 , 0 , 1 } )
		state.AskAnyway = []bool{ ask , false , false }
		seat , action , _ := BotNext( state , bots )
		if action.Type != ActOfferTrade { t.Fatalf( "want an offer, got %+v" , action ) }
		apply( t , state , newRng() , seat , action )
		view := state.ViewFor( 0 )
		if view.Legal.CanRespond != ask { t.Errorf( "ask %v: can respond %v" , ask , view.Legal.CanRespond ) }
		if view.Trade == nil || view.Trade.Passed != nil { t.Errorf( "ask %v: the view's trade is %+v" , ask , view.Trade ) }
		if OfferWaits( state , bots ) != ask { t.Errorf( "ask %v: waiting %v" , ask , !ask ) }
	}
}

// A person's own offers still go to everyone.
func TestAPersonsOfferAsksEveryone( t *testing.T ) {
	state , _ := askedTable( t , Res{ 3 , 0 , 0 , 0 , 0 } , Res{ 1 , 0 , 0 , 0 , 0 } )
	state.Turn , state.Actor = 0 , 0
	apply( t , state , newRng() , 0 , Action{ Type: ActOfferTrade , Give: one( 0 , 1 ) , Want: one( 4 , 1 ) } )
	if len( state.Trade.Passed ) != 0 || !state.ViewFor( 1 ).Legal.CanRespond { t.Errorf( "trade %+v" , state.Trade ) }
}

// One offer goes to every other player at once, each answers for themselves,
// and nothing is traded until the one who made it chooses with whom.
func TestOneOfferThreeAnswers( t *testing.T ) {
	state , rng := offerToAll( t )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	apply( t , state , rng , 2 , Action{ Type: ActRespondTrade , Answer: "decline" } )
	apply( t , state , rng , 3 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: one( 0 , 2 ) , Want: one( 4 , 1 ) } )
	for seat , want := range []string{ "" , "accept" , "decline" , "counter" } {
		if got := state.Trade.Responses[ seat ]; seat > 0 && ( got == nil || got.Answer != want ) { t.Errorf( "seat %d: want %s, got %+v" , seat , want , got ) }
	}
	refused( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 2 } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 3 } )
	if state.Players[ 0 ].Hand != ( Res{ 1 , 0 , 0 , 0 , 1 } ) || state.Players[ 3 ].Hand != ( Res{ 2 , 0 , 0 , 0 , 1 } ) { t.Errorf( "the counter offer was not what changed hands: %v %v" , state.Players[ 0 ].Hand , state.Players[ 3 ].Hand ) }
	if state.Trade != nil { t.Error( "the offer is still open" ) }
}

func TestTwoAcceptAndTheOffererChooses( t *testing.T ) {
	state , rng := offerToAll( t )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	if state.Trade == nil || state.Players[ 0 ].Hand != ( Res{ 3 , 0 , 0 , 0 , 0 } ) { t.Fatal( "the first to accept got the trade at once" ) }
	apply( t , state , rng , 2 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 2 } )
	if state.Players[ 1 ].Hand != ( Res{ 0 , 0 , 0 , 0 , 2 } ) || state.Players[ 2 ].Hand != ( Res{ 1 , 0 , 0 , 0 , 1 } ) { t.Errorf( "seat 2 was chosen: %v %v" , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand ) }
}

// offerToAll is four people, seat 0 offering one wood for one ore, which the
// other three have.
func offerToAll( t *testing.T , closed ...int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	state , rng = mainGame( 4 )
	state.Players[ 0 ].Hand = Res{ 3 , 0 , 0 , 0 , 0 }
	for seat := 1; seat < 4; seat++ { state.Players[ seat ].Hand = Res{ 0 , 0 , 0 , 0 , 2 } }
	for _ , seat := range closed { SetClosed( state , seat , true ) }
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: one( 0 , 1 ) , Want: one( 4 , 1 ) } )
	return
}

func TestClosedToTradesDeclinesAPersonsOffer( t *testing.T ) {
	state , rng := offerToAll( t , 2 )
	answer := state.Trade.Responses[ 2 ]
	if answer == nil || answer.Answer != "decline" || !answer.Auto || state.Trade.Responses[ 1 ] != nil { t.Fatalf( "answers %+v" , state.Trade.Responses ) }
	if last := state.Log[ len( state.Log ) - 1 ]; last.Kind != "respond_trade" || last.Seat != 2 || last.Args[ "answer" ] != "decline" { t.Errorf( "not in the log as a decline: %+v" , last ) }
	if view := state.ViewFor( 1 ); !view.Players[ 2 ].Closed || view.Players[ 1 ].Closed { t.Error( "the others do not see who is closed to trades" ) }
	// The decline is theirs to change while the offer is open.
	apply( t , state , rng , 2 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	if answer = state.Trade.Responses[ 2 ]; answer.Answer != "accept" || answer.Auto { t.Fatalf( "answer %+v" , answer ) }
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 2 } )
}

func TestClosedToTradesDeclinesABotsOffer( t *testing.T ) {
	state , bots := tradeTable( t )
	SetClosed( state , 0 , true )
	for step := 0; step < 2; step++ {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatal( "no bot move" ) }
		apply( t , state , newRng() , seat , action )
	}
	if state.Trade == nil || state.Trade.Responses[ 0 ] == nil || !state.Trade.Responses[ 0 ].Auto { t.Fatalf( "trade %+v" , state.Trade ) }
	if OfferWaits( state , bots ) { t.Error( "the bot waits for a person who is closed to trades" ) }
	if _ , _ , ok := BotNext( state , bots ); !ok { t.Error( "the bot does not go on" ) }
}

func TestClosingWhileAnOfferIsOpen( t *testing.T ) {
	state , rng := offerToAll( t )
	version := state.Version
	if !SetClosed( state , 1 , true ) || state.Version != version + 1 { t.Fatalf( "version %d after %d" , state.Version , version ) }
	if answer := state.Trade.Responses[ 1 ]; answer == nil || answer.Answer != "decline" { t.Fatalf( "answer %+v" , answer ) }
	// Open again: the offer is there to accept.
	SetClosed( state , 1 , false )
	if view := state.ViewFor( 1 ); view.Legal == nil || !view.Legal.CanRespond { t.Fatal( "the open offer does not show" ) }
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )

	// An answer given by hand stays when they close.
	state , rng = offerToAll( t )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	SetClosed( state , 1 , true )
	if state.Trade.Responses[ 1 ].Answer != "accept" { t.Error( "closing took back an answer" ) }
}

func TestOpeningAfterTheOfferIsGone( t *testing.T ) {
	state , rng := offerToAll( t , 1 )
	apply( t , state , rng , 0 , Action{ Type: ActCancelTrade } )
	SetClosed( state , 1 , false )
	if view := state.ViewFor( 1 ); view.Trade != nil || ( view.Legal != nil && view.Legal.CanRespond ) { t.Error( "a withdrawn offer shows" ) }
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
}

func TestOwnTradesWhileClosed( t *testing.T ) {
	state , rng := offerToAll( t , 0 )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )
	state.Players[ 0 ].Hand = Res{ 4 , 0 , 0 , 0 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: one( 0 , 4 ) , Want: one( 4 , 1 ) } )
	if state.Players[ 0 ].Hand != one( 4 , 1 ) { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }
}
