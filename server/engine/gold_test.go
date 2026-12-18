package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	testing "testing"
)

// coinGame is mainGame with gold on (T-6).
func coinGame( n int ) ( state *State , rng *rand.Rand ) {
	state , rng = mainGame( n )
	state.GoldOn = true
	return
}

func TestGoldOffRefusesEverything( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 4 , 1 }
	state.Players[ 0 ].Gold = 4
	state.Players[ 1 ].Hand = Res{ 0 , 2 }
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "ore" } )
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , WantGold: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , GiveGold: 1 , Want: Res{ 0 , 1 } } )
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 0 , 1 } , Want: Res{ 1 } } )
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , GiveGold: 1 , Want: Res{ 0 , 0 , 0 } , Give: Res{} } )
	view := state.ViewFor( 0 )
	if view.GoldOn || view.Legal.CanBuyResource { t.Errorf( "gold shows in a game without it: %v %v" , view.GoldOn , view.Legal.CanBuyResource ) }
}

func TestBuyResource( t *testing.T ) {
	state , rng := coinGame( 3 )
	state.Players[ 0 ].Gold = 7
	if !state.ViewFor( 0 ).Legal.CanBuyResource || state.ViewFor( 1 ).Legal.CanBuyResource { t.Fatal( "CanBuyResource wrong" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "gold" } )
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "paper" } ) // a commodity, not a resource
	refused( t , state , rng , 1 , Action{ Type: ActBuyResource , Resource: "ore" } )   // not their turn
	bank := state.Bank
	apply( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "ore" } )
	if state.Players[ 0 ].Gold != 5 || state.Players[ 0 ].Hand != ( Res{ 0 , 0 , 0 , 0 , 1 } ) || state.Bank != bank.Minus( Res{ 0 , 0 , 0 , 0 , 1 } ) {
		t.Fatalf( "gold %d hand %v bank %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand , state.Bank )
	}
	state.Bank[ Wood ] = 0
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "wood" } ) // the bank is out
	apply( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "grain" } )
	// Twice a turn at most, gold left or not.
	if state.ViewFor( 0 ).Legal.CanBuyResource { t.Error( "CanBuyResource after two buys" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "ore" } )
	if state.ViewFor( 0 ).GoldBought != 2 { t.Errorf( "gold bought %d" , state.ViewFor( 0 ).GoldBought ) }

	// The count starts again on the next turn.
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.GoldBought != 0 { t.Fatalf( "gold bought %d on the next turn" , state.GoldBought ) }
	state.Players[ 1 ].Gold = 1
	state.Phase , state.Rolled = PhaseMain , true
	refused( t , state , rng , 1 , Action{ Type: ActBuyResource , Resource: "ore" } ) // one coin is not enough
	if state.ViewFor( 1 ).Legal.CanBuyResource { t.Error( "CanBuyResource with one coin" ) }
}

// Gold taken this turn may be spent the same turn (T-6).
func TestBuyWithGoldTakenThisTurn( t *testing.T ) {
	state , rng := coinGame( 3 )
	state.Players[ 0 ].Hand = Res{ 8 }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 8 } , WantGold: 2 } )
	apply( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "brick" } )
	if state.Players[ 0 ].Gold != 0 || state.Players[ 0 ].Hand != ( Res{ 0 , 1 } ) { t.Errorf( "gold %d hand %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }
}

func TestBankTradeForGold( t *testing.T ) {
	state , rng := coinGame( 3 )
	state.Players[ 0 ].Hand = Res{ 8 , 6 , 0 , 4 , 0 }
	state.Players[ 0 ].Gold = 3
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 3 } , WantGold: 1 } )        // 4:1 without a harbor
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , WantGold: 2 } )        // credit 1, asks 2
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , GiveGold: 2 , Want: Res{ 1 } } )        // the bank takes no gold
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , WantGold: -1 , Want: Res{ 0 , 0 , 0 , 0 , 2 } } )
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , WantGold: 1 } )
	if state.Players[ 0 ].Gold != 4 || state.Players[ 0 ].Hand != ( Res{ 4 , 6 , 0 , 4 } ) { t.Fatalf( "gold %d hand %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }
	// A card and a coin together.
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 , 4 } , Want: Res{ 0 , 0 , 1 } , WantGold: 1 } )
	if state.Players[ 0 ].Gold != 5 || state.Players[ 0 ].Hand != ( Res{ 0 , 2 , 1 , 4 } ) { t.Fatalf( "gold %d hand %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }

	// 3:1 with a general harbor.
	state.Players[ 0 ].Hand = Res{ 3 , 0 , 0 , 4 }
	state.Board.Vertices[ harborVertex( state , -1 ) ].Owner = 0
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 3 } , WantGold: 1 } )
	if state.Players[ 0 ].Gold != 6 { t.Fatalf( "gold %d after 3:1" , state.Players[ 0 ].Gold ) }

	// 2:1 only with that harbor's resource.
	state.Board.Vertices[ harborVertex( state , Grain ) ].Owner = 0
	state.Players[ 0 ].Hand = Res{ 2 , 0 , 0 , 2 }
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 2 } , WantGold: 1 } )
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 0 , 0 , 2 } , WantGold: 1 } )
	if state.Players[ 0 ].Gold != 7 { t.Fatalf( "gold %d after 2:1" , state.Players[ 0 ].Gold ) }
	for _ , entry := range state.Log {
		if entry.Kind == "bank_trade" && entry.Args[ "want_gold" ] == nil { t.Errorf( "bank trade logged without its gold: %v" , entry.Args ) }
	}
}

func TestPlayerTradeWithGold( t *testing.T ) {
	state , rng := coinGame( 3 )
	state.Players[ 0 ].Hand = Res{ 2 }
	state.Players[ 0 ].Gold = 3
	state.Players[ 1 ].Hand = Res{ 0 , 2 }
	state.Players[ 1 ].Gold = 1
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , GiveGold: 4 , Want: Res{ 0 , 1 } } )               // holds 3
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , GiveGold: 1 , WantGold: 1 , Want: Res{ 0 , 1 } } ) // gold both ways
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , GiveGold: -1 , Give: Res{ 2 } , Want: Res{ 0 , 1 } } )
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , GiveGold: 2 , Want: Res{ 0 , 1 } } )
	if state.Trade.GiveGold != 2 { t.Fatalf( "trade %+v" , state.Trade ) }
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )
	if state.Players[ 0 ].Gold != 1 || state.Players[ 1 ].Gold != 3 || state.Players[ 0 ].Hand != ( Res{ 2 , 1 } ) || state.Players[ 1 ].Hand != ( Res{ 0 , 1 } ) {
		t.Fatalf( "gold %d %d hands %v %v" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand )
	}

	// A counter that asks for the other side's gold.
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } )
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: Res{ 1 } , WantGold: 4 } ) // holds 3
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: Res{ 2 } , WantGold: 3 } )
	if response := state.Trade.Responses[ 1 ]; response.WantGold != 3 || response.Give != ( Res{ 2 } ) { t.Fatalf( "counter %+v" , response ) }
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )
	if state.Players[ 0 ].Gold != 4 || state.Players[ 1 ].Gold != 0 || state.Players[ 0 ].Hand != ( Res{ 0 , 1 } ) || state.Players[ 1 ].Hand != ( Res{ 2 , 1 } ) {
		t.Fatalf( "gold %d %d hands %v %v" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand )
	}
	if view := state.ViewFor( 2 ); view.Players[ 0 ].Gold != 4 { t.Errorf( "others see gold %d" , view.Players[ 0 ].Gold ) }
}

// Gold is not a card: a 7 does not count it, the robber cannot take it and
// a monopoly leaves it (T-6).
func TestGoldIsNotACard( t *testing.T ) {
	state , _ := coinGame( 3 )
	state.Phase , state.Rolled = PhaseRoll , false
	state.Players[ 0 ].Hand = Res{ 1 }
	state.Players[ 1 ].Gold = 20
	state.Players[ 2 ].Hand = Res{ 2 , 2 , 1 , 1 , 1 } // 7 cards
	state.Players[ 2 ].Gold = 9
	hex := calmHex( state )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 0 ] , false )
	rng := rngRolling( t , 7 )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Players[ 1 ].Discard != 0 || state.Players[ 2 ].Discard != 0 { t.Fatalf( "discards %d %d" , state.Players[ 1 ].Discard , state.Players[ 2 ].Discard ) }
	if state.Phase != PhaseRobber { t.Fatalf( "phase %s" , state.Phase ) }
	// Seat 1 has gold and no cards: nothing to steal.
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Phase != PhaseMain || state.Players[ 1 ].Gold != 20 { t.Fatalf( "phase %s gold %d" , state.Phase , state.Players[ 1 ].Gold ) }

	addDev( state , 0 , 0 , Monopoly )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
	if state.Players[ 2 ].Gold != 9 || state.Players[ 0 ].Gold != 0 || state.Players[ 0 ].Hand[ Wood ] != 3 {
		t.Errorf( "gold %d %d wood %d" , state.Players[ 2 ].Gold , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand[ Wood ] )
	}
}

func TestBotBuysWithGold( t *testing.T ) {
	profile := DefaultBot
	state , _ := coinGame( 3 )
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 1 }
	state.Players[ 0 ].Gold = 2
	settle( state , 0 , state.Board.Hexes[ calmHex( state ) ].Vertices[ 0 ] , false )
	action := state.botMain( &profile , 0 )
	if action.Type != ActBuyResource || Resource( action.Resource ) < 0 { t.Errorf( "bot chose %+v" , action ) }

	// Bots decline offers that move gold.
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 3 }
	state.Trade = &Trade{ From: 0 , Give: Res{ 1 } , GiveGold: 2 , Want: Res{ 0 , 0 , 0 , 1 } , Responses: make( []*TradeResponse , 3 ) }
	if answer := state.botRespond( &profile , 1 ); answer.Answer != "decline" { t.Errorf( "bot answered %s" , answer.Answer ) }
}

// Bot games with gold on and coins to spend stay sound: no card or coin
// appears or vanishes except by the rules.
func TestGoldBotGames( t *testing.T ) {
	bought := 0
	for seed := uint64( 1 ); seed <= 8; seed++ {
		rng := rand.New( rand.NewPCG( seed , 61 ) )
		state := New( rng , seatList( 4 ) , Options{ Events: true , Paired: true } )
		state.GoldOn = true
		for i := range state.Players { state.Players[ i ].Gold = 6 }
		bots := []bool{ true , true , true , true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			gold := 0
			for _ , player := range state.Players { gold += player.Gold }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			after := 0
			for _ , player := range state.Players {
				if player.Gold < 0 { t.Fatalf( "seed %d: negative gold" , seed ) }
				after += player.Gold
			}
			if action.Type == ActBuyResource { bought++; gold -= GoldPrice }
			if action.Type == ActBankTrade { gold += action.WantGold }
			if after != gold { t.Fatalf( "seed %d after %+v: gold %d, want %d" , seed , action , after , gold ) }
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
			if state.GoldBought > GoldBuys { t.Fatalf( "seed %d: %d bought in a turn" , seed , state.GoldBought ) }
		}
	}
	if bought == 0 { t.Error( fmt.Sprint( "no bot ever bought with gold" ) ) }
}
