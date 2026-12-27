package engine

import (
	sort "sort"
)

// Bots trading with the other players: answering an offer, making one, and
// closing it. A bot judges an offer by its own needs and by what everyone can
// see (points and hand sizes), never by what another seat holds. It is told one
// thing more: whether anyone it asks could give what it wants, so that it never
// makes an offer nobody can take (canGive).
//
// A bot's offer stays open until every person it waits for has answered. The
// engine has no clock: whoever runs the game puts a time limit in
// Trade.Until and sets Trade.Lapsed once it has passed (models.BotStep), so a
// person who is away cannot hold the table up.

// Offered is an offer a seat made lately, so that a bot does not ask the
// table for the same thing again and again.
type Offered struct {
	Turn int `json:"turn"`
	Give Res `json:"give"`
	Want Res `json:"want"`
	// Lapsed is that a person let it run out, so the seat asks no more this turn.
	Lapsed bool `json:"lapsed,omitempty"`
}

// offerMemory is how many turns an offer is remembered: two rounds, so a bot
// skips its next turn before asking for the same again.
func ( state *State ) offerMemory() ( turns int ) {
	turns = 2 * len( state.Players )
	return
}

// remember notes seat's offer and forgets those from too long ago.
func ( state *State ) remember( seat int , give Res , want Res ) {
	kept := []Offered{}
	for _ , past := range state.Players[ seat ].Offered {
		if state.TurnNo - past.Turn < state.offerMemory() { kept = append( kept , past ) }
	}
	state.Players[ seat ].Offered = append( kept , Offered{ Turn: state.TurnNo , Give: give , Want: want } )
}

// nearWin is whether seat is too close to winning to be helped.
func ( state *State ) nearWin( p *BotProfile , seat int ) ( result bool ) {
	result = state.Points( seat , false ) >= state.Rules().WinPoints - p.LeaderMargin
	return
}

// tradesWith is whether a bot in seat would trade with other: not itself, not
// about to win, and holding cards.
func ( state *State ) tradesWith( p *BotProfile , seat int , other int ) ( result bool ) {
	result = other != seat && !state.nearWin( p , other ) && state.Players[ other ].Hand.Total() > 0
	return
}

// canGive is whether seat could take an offer that wants these cards, or is a
// person who chose to be asked either way (AskAnyway).
func ( state *State ) canGive( seat int , want Res ) ( result bool ) {
	player := state.Players[ seat ]
	person := !player.Bot && !player.Auto
	asked := person && seat < len( state.AskAnyway ) && state.AskAnyway[ seat ]
	result = asked || player.Hand.Has( want )
	return
}

// passOver answers no for each person a computer player's new offer should not
// ask, as they lack the cards.
func ( state *State ) passOver() {
	trade , bots := state.Trade , state.Bots()
	if !bots[ trade.From ] { return }
	for seat := range state.Players {
		if seat == trade.From || bots[ seat ] || state.canGive( seat , trade.Want ) { continue }
		trade.Passed = append( trade.Passed , seat )
		trade.Responses[ seat ] = &TradeResponse{ Answer: "decline" , Give: trade.Give , Want: trade.Want }
	}
}

// offerWaits is whether a bot's open offer still waits for a person: one the
// bot would trade with has not answered, none has accepted, and its time is
// not up.
func ( state *State ) offerWaits( profiles []*BotProfile ) ( waits bool ) {
	trade := state.Trade
	if trade == nil || trade.Lapsed || state.Phase != PhaseMain || trade.From != state.Actor { return }
	p := profiles[ trade.From ]
	for seat , response := range trade.Responses {
		if ( seat < len( profiles ) && profiles[ seat ] != nil ) || !state.tradesWith( p , trade.From , seat ) { continue }
		if response == nil {
			waits = true
		} else if response.Answer == "accept" {
			waits = false
			return
		}
	}
	return
}

// OfferWaits is whether the only thing holding the game up is a person yet to
// answer a bot's offer.
func OfferWaits( state *State , bots []bool ) ( waits bool ) {
	if state.Trade == nil || state.Trade.From >= len( bots ) || !bots[ state.Trade.From ] { return }
	profiles := make( []*BotProfile , len( bots ) )
	for i , bot := range bots {
		if bot { profiles[ i ] = &DefaultBot }
	}
	waits = state.offerWaits( profiles )
	return
}

// botGains is whether getting some cards for others is worth it to seat's plans.
func ( state *State ) botGains( p *BotProfile , seat int , get Res , give Res ) ( result bool ) {
	if state.weighs( p ) {
		hand , scale := state.Players[ seat ].Hand , state.scale( p , seat )
		result = scale.of( hand.Plus( get ).Minus( give ) ) > scale.of( hand ) * ( 1 + float64( p.PlanGain ) / 100 )
		return
	}
	need := state.botNeed( p , seat )
	gain , loss := 0 , 0
	for r := range need {
		gain += get[ r ] * need[ r ]
		loss += give[ r ] * need[ r ]
	}
	result = gain > loss
	return
}

// botRespond answers another player's offer: yes when the cards we get are
// worth more to us than the ones we give, and the offering player is not
// about to win.
func ( state *State ) botRespond( p *BotProfile , seat int ) ( action Action ) {
	action = Action{ Type: ActRespondTrade , Answer: "decline" }
	trade := state.Trade
	if !p.AcceptOffers || state.nearWin( p , trade.From ) { return }
	hand := state.Players[ seat ].Hand
	// We give what they want and get what they give. Bots leave gold out of
	// trades with players.
	if !hand.Has( trade.Want ) || trade.GiveGold > 0 || trade.WantGold > 0 { return }
	if state.botGains( p , seat , trade.Give , trade.Want ) && trade.Give.Total() >= trade.Want.Total() - 1 {
		action.Answer = "accept"
	}
	return
}

// botOffer is an offer to the other players toward the first of goals a few
// cards short: one card it can spare for one it lacks, then two of a kind for
// one where the bank asks for more.
func ( state *State ) botOffer( p *BotProfile , seat int , goals []botGoal ) ( action Action , ok bool ) {
	if p.OffersPerTurn == 0 || state.Paired || state.Building { return }
	made := 0
	for _ , past := range state.Players[ seat ].Offered {
		if past.Turn != state.TurnNo { continue }
		made++
		if past.Lapsed { return }
	}
	if made >= p.OffersPerTurn { return }
	possible := func( want Res ) ( result bool ) {
		for other := range state.Players {
			if state.tradesWith( p , seat , other ) && state.canGive( other , want ) { result = true }
		}
		return
	}
	hand , rates , need := state.Players[ seat ].Hand , state.Rates( seat ) , state.botNeed( p , seat )
	for _ , goal := range goals {
		short := goal.cost.Minus( hand )
		missing , wanted , spare := 0 , []int{} , []int{}
		for r := 0; r < state.kinds(); r++ {
			if short[ r ] > 0 {
				missing += short[ r ]
				wanted = append( wanted , r )
			} else if short[ r ] < 0 {
				spare = append( spare , r )
			}
		}
		if missing == 0 || missing > p.OfferShort { continue }
		sort.SliceStable( wanted , func( i int , j int ) bool { return short[ wanted[ i ] ] > short[ wanted[ j ] ] } )
		sort.SliceStable( spare , func( i int , j int ) bool { return need[ spare[ i ] ] < need[ spare[ j ] ] } )
		for count := 1; count <= 2; count++ {
			for _ , want := range wanted {
				if !possible( one( want , 1 ) ) { continue }
				for _ , give := range spare {
					if -short[ give ] < count || ( count > 1 && rates[ give ] <= count ) { continue }
					offer := Action{ Type: ActOfferTrade , Give: one( give , count ) , Want: one( want , 1 ) }
					if state.offeredLately( seat , offer.Give , offer.Want ) { continue }
					action , ok = offer , true
					return
				}
			}
		}
	}
	return
}

func ( state *State ) offeredLately( seat int , give Res , want Res ) ( result bool ) {
	for _ , past := range state.Players[ seat ].Offered {
		if state.TurnNo - past.Turn < state.offerMemory() && past.Give == give && past.Want == want { result = true }
	}
	return
}

// botClose ends seat's own offer once the answers are in: it trades with
// whoever agreed and has the fewest points, a person before a bot, or takes
// the offer back. A counter counts when it is worth it too.
func ( state *State ) botClose( p *BotProfile , seat int ) ( action Action ) {
	action = Action{ Type: ActCancelTrade }
	best := 0
	for other , response := range state.Trade.Responses {
		if response == nil || response.Answer == "decline" || !state.tradesWith( p , seat , other ) { continue }
		if response.Answer == "counter" {
			// Bots leave gold out of trades with players.
			if response.GiveGold > 0 || response.WantGold > 0 || !state.Players[ seat ].Hand.Has( response.Give ) { continue }
			if !state.botGains( p , seat , response.Want , response.Give ) { continue }
		}
		if !state.hasTerms( seat , response.Give , response.GiveGold ) || !state.hasTerms( other , response.Want , response.WantGold ) { continue }
		score := 1000 - 10 * state.Points( other , false )
		if !state.Players[ other ].Bot { score++ }
		if score > best { best , action = score , Action{ Type: ActAcceptTrade , Target: other } }
	}
	return
}

// SetClosed sets whether seat's person is closed to trades. An offer still
// waiting for their answer is declined then, as one more version; the setting
// alone makes none. changed is false when it was so already.
func SetClosed( state *State , seat int , closed bool ) ( changed bool ) {
	if seat < 0 || seat >= len( state.Players ) || state.Players[ seat ].Closed == closed { return }
	state.Players[ seat ].Closed = closed
	changed = true
	if state.declineClosed() { state.Version++ }
	return
}

// declineClosed answers no to the open offer for each person who is not open to
// trades and has not answered. They may change the answer like any other, for
// as long as the offer is open: nothing waits for them to.
func ( state *State ) declineClosed() ( declined bool ) {
	for seat , player := range state.Players {
		if !player.Closed || player.Bot || !state.owesAnswer( seat ) { continue }
		trade := state.Trade
		trade.Responses[ seat ] = &TradeResponse{ Answer: "decline" , Give: trade.Give , Want: trade.Want , GiveGold: trade.GiveGold , WantGold: trade.WantGold , Auto: true }
		state.log( seat , "respond_trade" , map[ string ]any{ "answer": "decline" } )
		declined = true
	}
	return
}
