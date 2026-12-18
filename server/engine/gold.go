package engine

// Gold (docs/spec/04, T-6), the coins of Rivers of Catan, Barbarian Attack and
// the Traders & Barbarians scenario. A player's gold is a count beside the
// hand, not a card: it is not counted for a discard, cannot be stolen and is
// not taken by a monopoly. The supply has no limit.
//
// Gold is off unless a scenario turns it on (State.GoldOn). With it on, a
// player may buy a resource for GoldPrice coins up to GoldBuys times a turn,
// put gold on either side of a trade with another player, and take a coin
// from the bank at the rate a card of the kind given would cost.

const (
	// GoldPrice is what one resource costs in gold, and GoldBuys how many a
	// player may buy in a turn.
	GoldPrice = 2
	GoldBuys  = 2
)

// goldTerms refuses gold in a trade when the game has none, or a negative
// amount.
func ( state *State ) goldTerms( give int , want int ) ( err error ) {
	if give < 0 || want < 0 {
		err = refuse( "gold cannot be negative" )
		return
	}
	if !state.GoldOn && give + want > 0 { err = refuse( "this game has no gold" ) }
	return
}

// hasTerms is whether seat has these cards and this much gold.
func ( state *State ) hasTerms( seat int , cards Res , gold int ) ( result bool ) {
	player := &state.Players[ seat ]
	result = player.Hand.Has( cards ) && player.Gold >= gold
	return
}

// canBuy is whether seat may buy a resource with gold now, if the bank has
// one.
func ( state *State ) canBuy( seat int ) ( result bool ) {
	result = state.GoldOn && seat == state.Actor && state.Phase == PhaseMain && !state.Building && !state.marching() &&
		state.GoldBought < GoldBuys && state.Players[ seat ].Gold >= GoldPrice
	return
}

// buyResource is seat paying GoldPrice gold for one resource from the bank.
func ( state *State ) buyResource( seat int , name string ) ( err error ) {
	if !state.GoldOn {
		err = refuse( "this game has no gold" )
		return
	}
	if err = state.mainPhase(); err != nil { return }
	resource := Resource( name )
	if resource < 0 {
		err = refuse( "choose a resource" )
		return
	}
	if state.GoldBought >= GoldBuys {
		err = refuse( "you have bought all the resources you may this turn" )
		return
	}
	player := &state.Players[ seat ]
	if player.Gold < GoldPrice {
		err = refuse( "you do not have the gold for that" )
		return
	}
	if state.Bank[ resource ] == 0 {
		err = refuse( "the bank does not have that" )
		return
	}
	player.Gold -= GoldPrice
	player.Hand[ resource ]++
	state.Bank[ resource ]--
	state.GoldBought++
	state.log( seat , "buy_resource" , map[ string ]any{ "resource": name } )
	return
}
