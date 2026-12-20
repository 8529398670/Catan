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
// and much more when it would free the hex. With Cities & Knights what counts
// is the strength of the knights awake (X-18).
func ( state *State ) lanceValue( seat int , edge int , moving int ) ( value int ) {
	siege , own := state.Siege , 1
	if state.lances() {
		own = 0
		if piece := state.knightOn( moving ); piece != nil && piece.Active { own = piece.Level }
	}
	field := state.field()
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if !has( field , hex ) { continue }
		camp , stake := siege.Camps[ hex ] , state.siegeStake( seat , hex )
		if camp == 0 {
			value += stake
			continue
		}
		guards := 0
		fighters , _ := state.fighters( hex )
		for _ , lance := range fighters {
			if lance.Edge != moving { guards += lance.strength() }
		}
		value += 2 + 3 * stake + camp
		if own > 0 && guards + own > camp { value += 8 + 3 * camp }
	}
	return
}

// worstCamp is the most barbarians on a coastal hex beside a building of
// seat's.
func ( state *State ) worstCamp( seat int ) ( camp int ) {
	for _ , hex := range state.field() {
		if state.siegeStake( seat , hex ) > 0 { camp = max( camp , state.Siege.Camps[ hex ] ) }
	}
	return
}

// botCapture is the hex of spots seat would take a barbarian off.
func ( state *State ) botCapture( seat int , spots []int ) ( hex int ) {
	best := -1
	for _ , spot := range spots {
		camp := state.Siege.Camps[ spot ]
		worth := 3 * state.siegeStake( seat , spot ) + camp
		if camp >= SiegeFull { worth += 5 * state.siegeStake( seat , spot ) }
		if worth > best { best , hex = worth , spot }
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
		case ChoiceBribeTo , ChoiceLanding:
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
	// A long ride puts a Cities & Knights knight to sleep before it fights.
	toll := 4
	if state.lances() { toll = -1 }
	// The grain already paid serves every knight (X-11).
	if state.Siege != nil && state.Siege.Spurred { toll = 0 }
	ride , gain := state.botRide( seat , state.marches( seat ) , toll )
	if gain > 1 { action , ok = ride , true }
	return
}

// botRide is the best of these knight moves for seat and how much it gains,
// toll what a far one costs, less than 0 to leave those out.
func ( state *State ) botRide( seat int , moves []LanceMove , toll int ) ( action Action , gain int ) {
	gain = 1
	for _ , move := range moves {
		stay := state.lanceValue( seat , move.From , move.From )
		if state.castleSide( move.From ) { stay = -1000 }
		consider := func( spots []int , cost int ) {
			for _ , to := range spots {
				if worth := state.lanceValue( seat , to , move.From ) - cost - stay; worth > gain {
					gain = worth
					action = Action{ Type: ActMoveKnight , From: move.From , Edge: to }
				}
			}
		}
		consider( move.Near , 0 )
		if toll >= 0 { consider( move.Far , toll ) }
	}
	return
}
