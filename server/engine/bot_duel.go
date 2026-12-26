package engine

// How computer players play Catan for Two (duel.go): they put neutral roads
// and settlements where they cost the rival most and themselves least, force a
// trade when it turns cards they cannot use into the rival's, send the bandit
// off their own hexes, and hand in knights that are not winning the army.

// duelReach is how close seat is to building on vertex: 3 next to one of its
// roads, 1 a side further on, 0 beyond.
func ( state *State ) duelReach( seat int , vertex int ) ( reach int ) {
	board := &state.Board
	for _ , e := range board.Vertices[ vertex ].Edges {
		if board.Edges[ e ].Owner == seat { return 3 }
		next := board.Edges[ e ].other( vertex )
		if board.Edges[ e ].Neutral || state.blocks( next , seat ) { continue }
		for _ , further := range board.Vertices[ next ].Edges {
			if board.Edges[ further ].Owner == seat { reach = 1 }
		}
	}
	return
}

// cornerStake is how much more the rival loses than seat when vertex can no
// longer be built on.
func ( state *State ) cornerStake( seat int , vertex int ) ( stake int ) {
	if !state.Board.clearSpot( vertex ) || state.Board.closedCorner( vertex ) { return }
	worth := 1 + state.vertexYield( vertex ).Total()
	stake = worth * ( state.duelReach( state.rival( seat ) , vertex ) - state.duelReach( seat , vertex ) )
	return
}

// neutralWorth is what a neutral's piece on spot does for seat.
func ( state *State ) neutralWorth( p *BotProfile , seat int , kind string , side int , spot int , aim int ) ( worth int ) {
	board := &state.Board
	rival := state.rival( seat )
	switch kind {
	case ChoiceNeutralPromotion:
		// A strong knight is harder to drive off: where the rival minds it most.
		worth = 4 * ( state.duelReach( rival , spot ) - state.duelReach( seat , spot ) )
		return
	case ChoiceNeutralPost:
		worth = 2 * state.cornerStake( seat , spot )
		for _ , edge := range board.Vertices[ spot ].Edges {
			if board.Edges[ edge ].Owner == rival { worth += 6 }
			if board.Edges[ edge ].Owner == seat { worth -= 12 }
		}
		return
	}
	if kind == ChoiceNeutralSettlement {
		worth = 2 * state.cornerStake( seat , spot )
		for _ , edge := range board.Vertices[ spot ].Edges { worth += 2 * state.cornerStake( seat , board.Edges[ edge ].other( spot ) ) }
		return
	}
	if spot == aim { worth -= 60 }
	if state.roadSpot( rival , spot , -1 ) || state.bridgeSpot( rival , spot ) { worth += 12 }
	if state.roadSpot( seat , spot , -1 ) || state.bridgeSpot( seat , spot ) { worth -= 12 }
	// A settlement the neutral could build from here would close these corners.
	for _ , end := range []int{ board.Edges[ spot ].A , board.Edges[ spot ].B } { worth += state.cornerStake( seat , end ) / 2 }
	// A neutral about to take the route helps against a rival who has it, and
	// hurts when it is seat's.
	edge := &board.Edges[ spot ]
	edge.Neutral , edge.Side = true , side + 1
	length := state.neutralBoard().roadLength( state.neutralOwner( side ) )
	edge.Neutral , edge.Side = false , 0
	if length >= LongestMin {
		if state.LongestRoad == rival && length > state.Players[ rival ].RoadLength { worth += 80 }
		if state.LongestRoad == seat && length > state.Players[ seat ].RoadLength { worth -= 200 }
		if state.LongestRoad == seat && length == state.Players[ seat ].RoadLength { worth -= 20 }
	}
	return
}

// botDuelChoice answers the variant's choices; handled is false for others.
func ( state *State ) botDuelChoice( p *BotProfile , choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyDuel( choice , action ); !handled { return }
	seat := choice.Seat
	found , best := false , 0
	switch choice.Kind {
	case ChoiceNeutralRoad , ChoiceNeutralBridge , ChoiceNeutralSettlement , ChoiceNeutralPost , ChoiceNeutralPromotion:
		aim := state.botRoute( p , seat , -1 ).edge
		for side , spots := range choice.Sides {
			for _ , spot := range spots {
				if worth := state.neutralWorth( p , seat , choice.Kind , side , spot , aim ); !found || worth > best {
					found , best = true , worth
					action.Target , action.Edge , action.Vertex = side , spot , spot
				}
			}
		}
	case ChoiceNeutralKnight:
		for _ , spot := range choice.Spots {
			if worth := state.lanceValue( seat , spot , -1 ); !found || worth > best { found , best , action.Edge = true , worth , spot }
		}
	case ChoiceNeutralRetreat:
		for _ , spot := range choice.Spots {
			if worth := state.neutralWorth( p , seat , ChoiceNeutralPost , 0 , spot , -1 ); !found || worth > best { found , best , action.Vertex = true , worth , spot }
		}
	case ChoiceNeutralDesertion:
		for _ , spot := range choice.Spots {
			if worth := -state.neutralWorth( p , seat , ChoiceNeutralPromotion , 0 , spot , -1 ); !found || worth > best { found , best , action.Vertex = true , worth , spot }
		}
	case ChoiceHandOver:
		hand := &state.Players[ seat ].Hand
		held := *hand
		if choice.Plain {
			for card := NumResources; card < NumCards; card++ { hand[ card ] = 0 }
		}
		action.Give = state.botSpare( p , seat , choice.Count )
		*hand = held
	}
	return
}

// botTokens is a token action worth taking now: before the roll only the
// bandit's, and in the action phase (main) the rest, once nothing can be built.
func ( state *State ) botTokens( p *BotProfile , seat int , main bool ) ( action Action , ok bool ) {
	if !state.tokenTime( seat ) { return }
	if state.canSpend( seat ) {
		if robber := state.Board.Robber; robber >= 0 && len( state.robberHomes() ) > 0 && state.blockValue( p , seat , robber ) < 0 {
			action , ok = Action{ Type: ActSendRobber , Hex: state.robberHomes()[ 0 ] } , true
			return
		}
		mine , theirs := state.Players[ seat ].Hand.Total() , state.Players[ state.rival( seat ) ].Hand.Total()
		if state.Cities != nil { theirs = state.Players[ state.rival( seat ) ].Hand.resources() }
		if main && mine >= 1 && theirs >= DuelSwap {
			action , ok = Action{ Type: ActForcedTrade } , true
			return
		}
	}
	if !main || state.Duel.Cashed || state.Players[ seat ].Knights == 0 || state.Players[ seat ].TradeTokens >= DuelKnight || state.Duel.Supply == 0 { return }
	// Hand a knight in only when the army is out of reach, or safe without it.
	knights , rivals := state.Players[ seat ].Knights , state.Players[ state.rival( seat ) ].Knights
	if ( state.LargestArmy == seat && knights > ArmyMin && knights - 1 > rivals ) || ( state.LargestArmy != seat && rivals >= ArmyMin && rivals - knights >= 2 ) {
		action , ok = Action{ Type: ActCashKnight } , true
	}
	return
}
