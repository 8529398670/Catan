package engine

// How computer players play Barbarian Attack (siege.go): they take and move
// barbarians away from their own buildings and toward their rivals', and put
// and march knights where they can free a hex, or at least stand guard next
// to their own buildings.

// siegeStake is what seat has at risk round hex: a point for each settlement
// on its corners and two for each city.
func ( state *State ) siegeStake( seat int , hex int ) ( stake int ) {
	for _ , vertex := range state.Board.Hexes[ hex ].Vertices {
		corner := state.Board.Vertices[ vertex ]
		if corner.Owner != seat { continue }
		stake++
		if corner.City { stake++ }
	}
	return
}

// rivalStake is siegeStake for every seat but seat.
func ( state *State ) rivalStake( seat int , hex int ) ( stake int ) {
	for other := range state.Players {
		if other != seat { stake += state.siegeStake( other , hex ) }
	}
	return
}

// lanceValue is what a knight of seat's on edge is worth to it, the knight
// now on moving (-1 for a new one) left out of the count: for each coastal
// hex the side belongs to, a share of the guard round seat's buildings there,
// and much more when it would free the hex.
func ( state *State ) lanceValue( seat int , edge int , moving int ) ( value int ) {
	siege := state.Siege
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if !has( siege.Coast , hex ) { continue }
		camp , stake := siege.Camps[ hex ] , state.siegeStake( seat , hex )
		if camp == 0 {
			value += stake
			continue
		}
		guards := 0
		for _ , lance := range state.guards( hex ) {
			if lance.Edge != moving { guards++ }
		}
		value += 2 + 3 * stake + camp
		if guards + 1 > camp { value += 8 + 3 * camp }
	}
	return
}

// botSiegeChoice answers a card's choice; handled is false for other kinds.
func ( state *State ) botSiegeChoice( choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anySiege( choice , action ); !handled { return }
	seat := choice.Seat
	best , score := -1 , 0
	pick := func( spot int , worth int ) {
		if best < 0 || worth > score { best , score = spot , worth }
	}
	for _ , spot := range choice.Spots {
		switch choice.Kind {
		case ChoiceCapture , ChoiceBribeFrom:
			camp := state.Siege.Camps[ spot ]
			worth := 3 * state.siegeStake( seat , spot ) + camp
			if camp >= SiegeFull { worth += 5 * state.siegeStake( seat , spot ) }
			pick( spot , worth )
		case ChoiceBribeTo:
			pick( spot , 3 * state.rivalStake( seat , spot ) - 6 * state.siegeStake( seat , spot ) + state.Siege.Camps[ spot ] )
		case ChoiceMuster , ChoiceRider:
			pick( spot , state.lanceValue( seat , spot , -1 ) )
		}
	}
	switch choice.Kind {
	case ChoiceMuster , ChoiceRider:
		action.Edge = best
	default:
		action.Hex = best
	}
	return
}

// botMarch is the knight move worth most to seat, if any is worth making: a
// knight on the castle always rides out, and a march that costs grain must be
// worth it.
func ( state *State ) botMarch( seat int ) ( action Action , ok bool ) {
	gain := 1
	for _ , move := range state.marches( seat ) {
		stay := state.lanceValue( seat , move.From , move.From )
		if state.castleSide( move.From ) { stay = -1000 }
		consider := func( spots []int , cost int ) {
			for _ , to := range spots {
				if worth := state.lanceValue( seat , to , move.From ) - cost - stay; worth > gain {
					gain , ok = worth , true
					action = Action{ Type: ActMoveKnight , From: move.From , Edge: to }
				}
			}
		}
		consider( move.Near , 0 )
		consider( move.Far , 4 )
	}
	return
}
