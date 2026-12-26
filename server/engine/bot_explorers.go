package engine

// How computer players play Explorers & Pirates (explorers.go, pirates.go):
// they turn a coastal settlement into a harbor settlement, keep two ships
// (three once there are lairs to take), put a settler aboard whenever a
// landing spot is known, sail settlers to the best spot they can reach and
// found a settlement there, and send empty ships to turn over the nearest
// face-down hexes. In Pirate Lairs they also build crews while a lair waits
// to be taken, ferry them to it, chase an opposing pirate away from beside
// an unmoved ship, and put their own pirate where it robs the strongest
// rival. In Fish for Catan they cast for fish before their ships move,
// send an empty ship to the nearest haul, and take hauls to the council. In
// Spices for Catan farms take the place of lairs: a crew goes to each one
// they have none on, the sacks go to the council, and a card they hold three
// of is sold where a farm allows it. Explorers & Pirates has lairs and farms
// both, and they do all of this.

// botExplorersGoals is the scenario's builds, best first: a settler when
// there is somewhere to land it, a crew while a lair waits, another ship,
// then a harbor settlement.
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
	want := 2
	if state.fishMission() { want = 3 }
	if open := state.botCrewHexes( seat ); len( open ) > 0 {
		want = 3
		if state.botCrewsAfloat( seat ) < 2 {
			ports , ships := state.crewSpots( seat )
			if len( ships ) > 0 {
				goals = append( goals , botGoal{ kind: ActBuildCrew , cost: CostCrew , vertex: -1 , ship: ships[ 0 ] } )
			} else if len( ports ) > 0 {
				goals = append( goals , botGoal{ kind: ActBuildCrew , cost: CostCrew , vertex: ports[ 0 ] } )
			}
		}
	}
	if fleet < want && player.Ships > 0 {
		if spots := state.shipSpotsExplorers( seat ); len( spots ) > 0 {
			goals = append( goals , botGoal{ kind: ActBuildShip , cost: CostShip , edge: spots[ 0 ] } )
		}
	}
	if spots := state.portSpots( seat ); len( spots ) > 0 {
		goals = append( goals , botGoal{ kind: ActBuildPort , cost: CostPort , vertex: spots[ 0 ] } )
	}
	return
}

// botShoalFree is whether a cast for fish could put a haul down: a shoal
// found without a haul or the pirate on it, and a haul in the supply.
func ( state *State ) botShoalFree() ( result bool ) {
	explorers := state.Explorers
	if explorers.HaulSupply == 0 { return }
	for i , hex := range state.Board.Hexes {
		if hex.Shoal > 0 && !state.hasHaul( i ) && explorers.Pirate != i { result = true }
	}
	return
}

// botCrewHexes is the lairs and spice farms a crew of seat's can still go on.
func ( state *State ) botCrewHexes( seat int ) ( hexes []int ) {
	hexes = []int{}
	if !state.pirates() { return }
	for _ , lair := range state.Explorers.Lairs {
		if !lair.Captured && !lair.Taken && len( lair.Crews ) < LairCrews { hexes = append( hexes , lair.Hex ) }
	}
	for _ , farm := range state.Explorers.Farms {
		if farm.Sacks > 0 && !has( farm.Crews , seat ) { hexes = append( hexes , farm.Hex ) }
	}
	return
}

// botCrewsAfloat is seat's crews in its ships and harbor settlements.
func ( state *State ) botCrewsAfloat( seat int ) ( crews int ) {
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat { crews += cargoCount( ship.Cargo , CargoCrew ) }
	}
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Port { crews += cargoCount( vertex.Cargo , CargoCrew ) }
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
		if !board.dry( v ) || board.touches( v , Fog ) || state.lockedCorner( seat , v ) || !board.clearSpot( v ) { continue }
		value := state.spotValue( p , seat , v , scarce , have )
		for _ , e := range board.Vertices[ v ].Edges {
			if !board.voyageSide( e ) || len( board.hiddenAt( e ) ) > 0 { continue }
			if old , seen := worth[ e ]; !seen || value > old { worth[ e ] = value }
		}
	}
	return
}

// botFleet is the next move of seat's ships, if one helps: chase a pirate
// away, land a settler, put a crew on a lair, load what waits, take a crew
// back for another lair, or sail toward a landing, a lair, a harbor with
// something waiting, or the nearest face-down hex.
func ( state *State ) botFleet( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if !state.explorers() || state.Phase != PhaseMain || state.Trade != nil { return }
	board := &state.Board
	scarce , have := state.scarcity( p ) , state.production( seat )
	open := state.botCrewHexes( seat )
	// A card held three times over is worth more as a gold (E-6.3).
	if state.canSell( seat ) {
		hand , most := state.Players[ seat ].Hand , 0
		for r := 1; r < NumResources; r++ {
			if hand[ r ] > hand[ most ] { most = r }
		}
		if hand[ most ] >= 3 {
			action , ok = Action{ Type: ActSellCard , Resource: ResourceNames[ most ] } , true
			return
		}
	}
	// A cast for fish comes before any ship moves, as it ends the movement
	// of the one under way.
	if state.canNet() && state.Explorers.Sailing == 0 && state.botShoalFree() {
		action , ok = Action{ Type: ActCastNet } , true
		return
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat { continue }
		if state.canDeliver( ship ) {
			action , ok = Action{ Type: ActDeliverFish , Ship: ship.ID } , true
			return
		}
		if state.canDeliverSpice( ship ) {
			action , ok = Action{ Type: ActDeliverSpice , Ship: ship.ID } , true
			return
		}
		if catches := state.catches( ship ); len( catches ) > 0 {
			action , ok = Action{ Type: ActCatchFish , Ship: ship.ID , Hex: catches[ 0 ] } , true
			return
		}
		if state.canChase( ship ) {
			action , ok = Action{ Type: ActChasePirate , Ship: ship.ID } , true
			return
		}
		if lands := state.landings( ship ); len( lands ) > 0 {
			best , where := -1 , -1
			for _ , v := range lands {
				if value := state.spotValue( p , seat , v , scarce , have ); value > best { best , where = value , v }
			}
			action , ok = Action{ Type: ActLandSettler , Ship: ship.ID , Vertex: where } , true
			return
		}
		if raids := state.raids( ship ); len( raids ) > 0 {
			action , ok = Action{ Type: ActLandCrew , Ship: ship.ID , Hex: raids[ 0 ] } , true
			return
		}
		loads , _ := state.stows( ship )
		for _ , load := range loads {
			// A settler or a haul goes aboard an empty ship; crews while a
			// lair waits.
			if ( ( load.Cargo == CargoSettler || load.Cargo == CargoFish ) && !ship.carries() ) || ( load.Cargo == CargoCrew && len( open ) > 0 && !ship.settler() && cargoCount( ship.Cargo , CargoFish ) == 0 ) {
				action , ok = Action{ Type: ActLoad , Ship: ship.ID , Vertex: load.Vertex , Cargo: load.Cargo } , true
				return
			}
		}
		if boards := state.boards( ship ); len( boards ) > 0 && len( open ) > 0 && !ship.settler() {
			action , ok = Action{ Type: ActBoardCrew , Ship: ship.ID , Hex: boards[ 0 ] } , true
			return
		}
	}
	landing := state.botLandingSides( p , seat )
	// The sides a waiting piece can be loaded from.
	waiting := map[ int ]bool{}
	for v , vertex := range board.Vertices {
		if !board.portAt( v , seat ) || len( vertex.Cargo ) == 0 { continue }
		if cargoCount( vertex.Cargo , CargoSettler ) + cargoCount( vertex.Cargo , CargoFish ) == 0 && len( open ) == 0 { continue }
		for _ , e := range vertex.Edges {
			if board.voyageSide( e ) { waiting[ e ] = true }
		}
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat || ship.Done { continue }
		cost , came := state.voyage( ship , true )
		target , score := -1 , 0
		crews , fish , sacks := cargoCount( ship.Cargo , CargoCrew ) , cargoCount( ship.Cargo , CargoFish ) , cargoCount( ship.Cargo , CargoSack )
		for edge , mp := range cost {
			if mp <= 0 || state.shipsOn( edge ) >= VesselRoom { continue }
			value := 0
			lair , haul := false , false // lair: a hex that wants a crew
			for _ , hex := range open {
				if board.touchesHex( edge , hex ) { lair = true }
			}
			for _ , hex := range state.Explorers.Hauls {
				if board.touchesHex( edge , hex ) { haul = true }
			}
			switch {
			case ship.settler():
				worth , near := landing[ edge ]
				if !near { continue }
				value = worth * 10 - mp * 15
			case fish > 0:
				if !state.atDock( edge ) { continue }
				value = 600 - mp * 20
			case sacks > 0 && state.atDock( edge ):
				value = 480 + sacks * 60 - mp * 20
			case haul && !ship.carries():
				value = 450 - mp * 20
			case crews > 0 && lair:
				value = 500 - mp * 20
			case waiting[ edge ] && room( ship.Cargo ) > 0 && sacks == 0:
				value = 400 - mp * 20
			case len( board.hiddenAt( edge ) ) > 0 && ( crews == 0 || state.spiceMission() ):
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
		reach , toll := map[ int ]bool{} , map[ int ]bool{}
		for _ , one := range state.reaches( ship ) { reach[ one.Edge ] , toll[ one.Edge ] = true , one.Tribute }
		for at := target; at >= 0 && at != ship.Edge; at = came[ at ] {
			if reach[ at ] {
				// Fish pay the pirate off for every ship at once (X-25).
				if toll[ at ] && state.fishing() && state.fishBuyable( seat , FishPass ) {
					action , ok = Action{ Type: ActSpendFish , Fish: FishPass } , true
					return
				}
				action , ok = Action{ Type: ActSail , Ship: ship.ID , Edge: at } , true
				return
			}
		}
	}
	return
}

// botExplorersChoice puts seat's pirate ship where it robs the strongest
// rival and stands beside the most rival ships, away from its own.
func ( state *State ) botExplorersChoice( p *BotProfile , choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyExplorers( choice , action ); !handled { return }
	best := -1 << 30
	for _ , hex := range choice.Spots {
		value := 0
		for _ , ship := range state.Explorers.Ships {
			if !has( state.Board.Edges[ ship.Edge ].Hexes , hex ) && !state.Board.touchesHex( ship.Edge , hex ) { continue }
			if ship.Seat == choice.Seat {
				value -= 20
				continue
			}
			value += 10
			if has( state.Board.Edges[ ship.Edge ].Hexes , hex ) { value += state.threat( p , ship.Seat ) }
		}
		if value > best { best , action.Hex = value , hex }
	}
	return
}

// ---- Pirate Lairs' setup ----------------------------------------------------------

// botPirateSetup places the setup turn's piece: the best harbor corner or
// settlement for seat, a neutral one where it costs the rival most, the
// road toward the best open corner, and the ship nearest the face-down
// hexes.
func ( state *State ) botPirateSetup( p *BotProfile , seat int ) ( action Action ) {
	round , neutral := state.setupRound()
	if round == 3 {
		roads , ships := state.setupRoute( seat )
		if len( roads ) > 0 {
			action = state.botSetupRoad( p , seat )
			if action.Type != ActBuildRoad || !has( roads , action.Edge ) { action = Action{ Type: ActBuildRoad , Edge: roads[ 0 ] } }
			return
		}
		best , edge := -1 , first( ships )
		for _ , spot := range ships {
			cost , _ := state.voyage( Vessel{ Seat: seat , Edge: spot } , true )
			near := -1
			for e , mp := range cost {
				if mp >= 0 && len( state.Board.hiddenAt( e ) ) > 0 && ( near < 0 || mp < near ) { near = mp }
			}
			if value := 1000 - near; near >= 0 && value > best { best , edge = value , spot }
		}
		action = Action{ Type: ActBuildShip , Edge: edge }
		return
	}
	who := seat
	if neutral { who = ( seat + 1 ) % len( state.Players ) }
	scarce , have := state.scarcity( p ) , state.production( who )
	best , vertex := -1 << 30 , -1
	for _ , spot := range state.setupSpots( seat ) {
		if value := state.spotValue( p , who , spot , scarce , have ); value > best { best , vertex = value , spot }
	}
	action = Action{ Type: ActBuildSettlement , Vertex: vertex }
	return
}

// anyPirateSetup is a setup move that is always allowed.
func ( state *State ) anyPirateSetup( seat int ) ( action Action ) {
	roads , ships := state.setupRoute( seat )
	switch {
	case state.Phase == PhaseSetupSettlement:
		action = Action{ Type: ActBuildSettlement , Vertex: first( state.setupSpots( seat ) ) }
	case len( roads ) > 0:
		action = Action{ Type: ActBuildRoad , Edge: roads[ 0 ] }
	default:
		action = Action{ Type: ActBuildShip , Edge: first( ships ) }
	}
	return
}
