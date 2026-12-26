package engine

// How computer players play Traders & Barbarians (commerce.go): they drive
// their wagon along the cheapest way to a plaza that takes what it carries
// (or to the nearest one when it carries nothing), spend a grain when that
// gets it there this turn, try every barbarian in reach, upgrade the wagon
// early on, and put barbarians on the roads of the player they most want to
// hold back.

// botUpgradeGoal is the next wagon level as a goal, if there is one.
func ( state *State ) botUpgradeGoal( seat int ) ( goal botGoal , ok bool ) {
	if !state.commerce() { return }
	cost , open := state.upgradeCost( seat )
	if !open { return }
	goal , ok = botGoal{ kind: ActUpgradeWagon , cost: cost } , true
	return
}

// wagonCosts is what reaching each corner costs seat's wagon from its corner,
// in movement points with a point more for each toll, and the corner each is
// reached from. A plaza ends a move, so the way goes through none. Of two ways
// that cost the same the one with fewer sides is taken, so that sides that cost
// nothing (X-11) never send the wagon back and forth. With able, a way goes only
// as far as seat's gold pays the tolls.
func ( state *State ) wagonCosts( seat int , able bool ) ( cost []int , came []int ) {
	board := &state.Board
	count := len( board.Vertices )
	cost , came = make( []int , count ) , make( []int , count )
	done , sides , tolls := make( []bool , count ) , make( []int , count ) , make( []int , count )
	for i := range cost { cost[ i ] , came[ i ] = -1 , -1 }
	start := state.Commerce.Carts[ seat ].Vertex
	if start < 0 { return }
	cost[ start ] = 0
	for {
		at := -1
		for i := range cost {
			if !done[ i ] && cost[ i ] >= 0 && ( at < 0 || cost[ i ] < cost[ at ] || ( cost[ i ] == cost[ at ] && sides[ i ] < sides[ at ] ) ) { at = i }
		}
		if at < 0 { return }
		done[ at ] = true
		if at != start && board.plazaAt( at ) >= 0 { continue }
		for _ , edge := range board.Vertices[ at ].Edges {
			if board.closedSide( edge ) { continue }
			mp , gold , _ := state.sideCost( seat , edge )
			next := board.Edges[ edge ].other( at )
			if able && tolls[ at ] + gold > state.Players[ seat ].Gold { continue }
			if total := cost[ at ] + mp + gold; !done[ next ] && ( cost[ next ] < 0 || total < cost[ next ] || ( total == cost[ next ] && sides[ at ] + 1 < sides[ next ] ) ) {
				cost[ next ] , came[ next ] , sides[ next ] , tolls[ next ] = total , at , sides[ at ] + 1 , tolls[ at ] + gold
			}
		}
	}
}

// wagonGoal is the plaza seat's wagon heads for: one that takes its load,
// or with nothing loaded the nearest with a stack left; -1 for none. Cost is
// what reaching it costs.
func ( state *State ) wagonGoal( seat int , costs []int ) ( vertex int , cost int ) {
	vertex = -1
	cart := state.Commerce.Carts[ seat ]
	for i , plaza := range state.Board.Plazas {
		if plaza.Vertex == cart.Vertex || costs[ plaza.Vertex ] < 0 { continue }
		if cart.Load != "" && !takes( plaza.Kind , cart.Load ) { continue }
		if cart.Load == "" && len( state.Commerce.Stacks[ state.Board.stackOf( i ) ] ) == 0 { continue }
		if vertex < 0 || costs[ plaza.Vertex ] < cost { vertex , cost = plaza.Vertex , costs[ plaza.Vertex ] }
	}
	return
}

// botWagon is the next step of seat's wagon toward its goal, if it has one
// it can take now: a barbarian in reach is tried first, and a grain is spent
// when it lets the wagon reach the plaza this turn.
func ( state *State ) botWagon( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if !state.cartTime( seat ) { return }
	if drives := state.drives( seat ); len( drives ) > 0 {
		action , ok = Action{ Type: ActDriveOff , Edge: drives[ 0 ] } , true
		return
	}
	if state.botDrivesBandit( seat ) {
		action , ok = Action{ Type: ActDriveOff , Edge: BanditEdge } , true
		return
	}
	// Round the tolls it cannot pay, or it would wait at the first for good.
	costs , came := state.wagonCosts( seat , true )
	goal , total := state.wagonGoal( seat , costs )
	if action , ok = state.botTollMoney( p , seat , goal , total ); ok { return }
	if goal < 0 { return }
	next := goal
	for came[ next ] != state.Commerce.Carts[ seat ].Vertex {
		next = came[ next ]
		if next < 0 { return }
	}
	for _ , step := range state.wagonSteps( seat ) {
		if step.To == next {
			action , ok = Action{ Type: ActMoveWagon , Vertex: next } , true
			return
		}
	}
	commerce := state.Commerce
	have := commerce.MP
	if !commerce.Leg { have = state.cartMP( seat ) }
	if total > have + BoostMP { return }
	if state.fishing() && state.fishBuyable( seat , FishBoost ) {
		// Fish before grain (X-7).
		action , ok = Action{ Type: ActSpendFish , Fish: FishBoost } , true
	} else if state.canBoost( seat ) {
		action , ok = Action{ Type: ActBoostWagon } , true
	}
	return
}

// botTollMoney trades spare cards for a coin before the wagon sets off, when
// the tolls it cannot pay make its way much longer than it need be.
func ( state *State ) botTollMoney( p *BotProfile , seat int , goal int , total int ) ( action Action , ok bool ) {
	if p.TollDetour == 0 || state.marching() || state.Building || state.Trade != nil { return }
	costs , _ := state.wagonCosts( seat , false )
	near , best := state.wagonGoal( seat , costs )
	if near < 0 || ( goal >= 0 && total - best < p.TollDetour ) { return }
	hand , rates , pick := state.Players[ seat ].Hand , state.Rates( seat ) , -1
	for r := 0; r < state.kinds(); r++ {
		if hand[ r ] >= rates[ r ] && ( pick < 0 || hand[ r ] - rates[ r ] > hand[ pick ] - rates[ pick ] ) { pick = r }
	}
	if pick < 0 { return }
	action , ok = Action{ Type: ActBankTrade , Give: one( pick , rates[ pick ] ) , WantGold: 1 } , true
	return
}

// botCommerceKnight is whether a Knight card is worth playing now: there is
// a rival's road to rob, or a barbarian on seat's own road to move off.
func ( state *State ) botCommerceKnight( seat int ) ( result bool ) {
	for _ , edge := range state.Commerce.Raiders {
		if state.Board.Edges[ edge ].Owner == seat { return true }
	}
	for _ , edge := range state.raiderSpots() {
		owner := state.Board.Edges[ edge ].Owner
		if owner >= 0 && owner != seat && state.Players[ owner ].Hand.Total() > 0 { return true }
	}
	return
}

// raiderWorth is what a barbarian on edge is worth to seat: much on a
// rival's road, the more that rival leads and the more cards they hold when
// it robs, and something beside a rival's wagon; a loss on seat's own roads
// and beside its own wagon.
func ( state *State ) raiderWorth( p *BotProfile , seat int , edge int , steal bool ) ( worth int ) {
	side := state.Board.Edges[ edge ]
	switch {
	case side.Owner == seat:
		worth -= 50
	case side.Owner >= 0:
		worth += 4 * state.threat( p , side.Owner )
		if steal && state.Players[ side.Owner ].Hand.Total() > 0 { worth += 10 + state.Players[ side.Owner ].Hand.Total() }
	}
	for other , cart := range state.Commerce.Carts {
		if cart.Vertex != side.A && cart.Vertex != side.B { continue }
		if other == seat {
			worth -= 20
		} else {
			worth += 3 * state.threat( p , other )
		}
	}
	return
}

// botCommerceChoice answers a barbarian choice; handled is false for other
// kinds.
func ( state *State ) botCommerceChoice( p *BotProfile , choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyCommerce( choice , action ); !handled { return }
	seat := choice.Seat
	best , score := -1 , 0
	for _ , spot := range choice.Spots {
		var worth int
		switch choice.Kind {
		case ChoiceRaidFrom:
			// Move the one that does seat the least good where it stands.
			worth = -state.raiderWorth( p , seat , spot , false )
		case ChoiceRaidTo:
			worth = state.raiderWorth( p , seat , spot , true )
		case ChoiceDrive:
			worth = state.raiderWorth( p , seat , spot , false )
		}
		if best < 0 || worth > score { best , score = spot , worth }
	}
	action.Edge = best
	return
}
