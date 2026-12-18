package engine

// How computer players play Explorers & Pirates' Land Ho! (explorers.go):
// they turn a coastal settlement into a harbor settlement, keep two ships,
// put a settler aboard whenever a landing spot is known, sail settlers to
// the best spot they can reach and found a settlement there, and send empty
// ships to turn over the nearest face-down hexes.

// botExplorersGoals is the scenario's builds, best first: a settler when
// there is somewhere to land it, a second ship, then a harbor settlement.
func ( state *State ) botExplorersGoals( p *BotProfile , seat int ) ( goals []botGoal ) {
	if !state.explorers() { return }
	player := state.Players[ seat ]
	fleet := 0
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat { fleet++ }
	}
	if player.Settlers > 0 && player.Settlements > 0 && state.botLandingKnown( p , seat ) {
		ports , ships := state.settlerSpots( seat )
		if len( ships ) > 0 {
			goals = append( goals , botGoal{ kind: ActBuildSettler , cost: CostSettler , vertex: -1 , ship: ships[ 0 ] } )
		} else if len( ports ) > 0 {
			goals = append( goals , botGoal{ kind: ActBuildSettler , cost: CostSettler , vertex: ports[ 0 ] } )
		}
	}
	if fleet < 2 && player.Ships > 0 {
		if spots := state.shipSpotsExplorers( seat ); len( spots ) > 0 {
			goals = append( goals , botGoal{ kind: ActBuildShip , cost: CostShip , edge: spots[ 0 ] } )
		}
	}
	if spots := state.portSpots( seat ); len( spots ) > 0 {
		goals = append( goals , botGoal{ kind: ActBuildPort , cost: CostPort , vertex: spots[ 0 ] } )
	}
	return
}

// botLandingKnown is whether any face-up corner could take a settler.
func ( state *State ) botLandingKnown( p *BotProfile , seat int ) ( result bool ) {
	result = len( state.botLandingSides( p , seat ) ) > 0
	return
}

// botLandingSides is each sea side beside a corner a settler could found a
// settlement on, with what that corner is worth to seat.
func ( state *State ) botLandingSides( p *BotProfile , seat int ) ( worth map[ int ]int ) {
	worth = map[ int ]int{}
	board := &state.Board
	scarce , have := state.scarcity( p ) , state.production( seat )
	for v := range board.Vertices {
		if !board.dry( v ) || board.touches( v , Fog ) || !board.clearSpot( v ) { continue }
		value := state.spotValue( p , seat , v , scarce , have )
		for _ , e := range board.Vertices[ v ].Edges {
			if !board.voyageSide( e ) || len( board.hiddenAt( e ) ) > 0 { continue }
			if old , seen := worth[ e ]; !seen || value > old { worth[ e ] = value }
		}
	}
	return
}

// botFleet is the next move of seat's ships, if one helps: land a settler,
// load one, or sail toward a landing, a harbor with a settler waiting, or
// the nearest face-down hex.
func ( state *State ) botFleet( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if !state.explorers() || state.Phase != PhaseMain || state.Trade != nil { return }
	board := &state.Board
	scarce , have := state.scarcity( p ) , state.production( seat )
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat { continue }
		if lands := state.landings( ship ); len( lands ) > 0 {
			best , where := -1 , -1
			for _ , v := range lands {
				if value := state.spotValue( p , seat , v , scarce , have ); value > best { best , where = value , v }
			}
			action , ok = Action{ Type: ActLandSettler , Ship: ship.ID , Vertex: where } , true
			return
		}
		if !ship.carries() {
			for _ , v := range state.transfers( ship ) {
				action , ok = Action{ Type: ActTransfer , Ship: ship.ID , Vertex: v } , true
				return
			}
		}
	}
	landing := state.botLandingSides( p , seat )
	// The sides a waiting settler can be loaded from.
	waiting := map[ int ]bool{}
	for v , vertex := range board.Vertices {
		if !board.portAt( v , seat ) || len( vertex.Cargo ) == 0 { continue }
		for _ , e := range vertex.Edges {
			if board.voyageSide( e ) { waiting[ e ] = true }
		}
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat || ship.Done { continue }
		cost , came := state.voyage( ship , true )
		target , score := -1 , 0
		for edge , mp := range cost {
			if mp <= 0 || state.shipsOn( edge ) >= VesselRoom { continue }
			value := 0
			switch {
			case ship.carries():
				worth , near := landing[ edge ]
				if !near { continue }
				value = worth * 10 - mp * 15
			case waiting[ edge ]:
				value = 400 - mp * 20
			case len( board.hiddenAt( edge ) ) > 0:
				value = 300 - mp * 20
			default:
				continue
			}
			if target < 0 || value > score { target , score = edge , value }
		}
		if target < 0 { continue }
		// A wool buys the last steps when they are just out of reach.
		if !ship.Boost && cost[ target ] > ship.left() && cost[ target ] <= ship.left() + VesselBoost && state.Players[ seat ].Hand.Has( CostBoost ) {
			action , ok = Action{ Type: ActBoostShip , Ship: ship.ID } , true
			return
		}
		open := map[ int ]bool{}
		for _ , reach := range state.reaches( ship ) { open[ reach.Edge ] = true }
		for at := target; at >= 0 && at != ship.Edge; at = came[ at ] {
			if open[ at ] {
				action , ok = Action{ Type: ActSail , Ship: ship.ID , Edge: at } , true
				return
			}
		}
	}
	return
}
