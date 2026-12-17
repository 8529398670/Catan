package engine

import (
	rand "math/rand/v2"
)

// What every sea map shares (spec/02-seafarers.md, S-3 to S-7): ships, the
// pirate, gold fields and the points for settling a new island. What differs
// from map to map is in sea_modes.go.

// TakeCloth asks the pirate for cloth instead of a card.
const TakeCloth = "cloth"

// piratePlaced is whether a pirate stands on the board.
func ( state *State ) piratePlaced() ( result bool ) {
	result = state.mode() != nil && state.Board.Pirate >= 0
	return
}

// roadSide is whether a road can run along edge: on a base board anywhere,
// on a sea map beside land, and never along the fog.
func ( board *Board ) roadSide( edge int ) ( result bool ) {
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Terrain == Fog { return false }
		if board.Hexes[ hex ].land() { result = true }
	}
	return
}

// seaSide is whether a ship can sail along edge.
func ( board *Board ) seaSide( edge int ) ( result bool ) {
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Terrain == Fog { return false }
		if board.Hexes[ hex ].Terrain == Sea { result = true }
	}
	return
}

func ( board *Board ) touches( vertex int , terrain string ) ( result bool ) {
	for _ , hex := range board.Vertices[ vertex ].Hexes {
		if board.Hexes[ hex ].Terrain == terrain { result = true }
	}
	return
}

func ( board *Board ) dry( vertex int ) ( result bool ) {
	for _ , hex := range board.Vertices[ vertex ].Hexes {
		if board.Hexes[ hex ].land() { result = true }
	}
	return
}

// regions is the islands a corner touches.
func ( board *Board ) regions( vertex int ) ( list []int ) {
	for _ , hex := range board.Vertices[ vertex ].Hexes {
		if region := board.Hexes[ hex ].Region; region > 0 && !has( list , region ) { list = append( list , region ) }
	}
	return
}

func has( list []int , value int ) ( result bool ) {
	for _ , item := range list {
		if item == value { result = true }
	}
	return
}

// settleable is whether the map lets seat build on this corner at all: on
// land, during setup on a starting island clear of the fog, and wherever the
// mode says.
func ( state *State ) settleable( seat int , vertex int , setup bool ) ( result bool ) {
	mode := state.mode()
	if mode == nil { return true }
	board := &state.Board
	if !board.dry( vertex ) { return }
	if setup {
		if board.touches( vertex , Fog ) { return }
		if len( board.Start ) > 0 {
			allowed := false
			for _ , region := range board.regions( vertex ) {
				if has( board.Start , region ) { allowed = true }
			}
			if !allowed { return }
		}
	}
	result = mode.settle == nil || mode.settle( state , seat , vertex , setup )
	return
}

// ---- ships -------------------------------------------------------------------

// pirateBlocks is whether the pirate keeps ships off this edge (S-5.3).
func ( state *State ) pirateBlocks( edge int ) ( result bool ) {
	if !state.piratePlaced() || state.mode().no_pirate { return }
	result = has( state.Board.Edges[ edge ].Hexes , state.Board.Pirate )
	return
}

// shipSpot is whether seat may put a ship on edge (S-6.1).
func ( state *State ) shipSpot( seat int , edge_index int , setup_vertex int ) ( result bool ) {
	board := &state.Board
	mode := state.mode()
	if mode == nil || edge_index < 0 || edge_index >= len( board.Edges ) || board.Edges[ edge_index ].Owner >= 0 { return }
	if !board.seaSide( edge_index ) || state.pirateBlocks( edge_index ) { return }
	if !state.joins( seat , edge_index , setup_vertex , true ) { return }
	result = mode.sail == nil || mode.sail( state , seat , edge_index )
	return
}

func ( state *State ) shipSpots( seat int , setup_vertex int ) ( spots []int ) {
	spots = []int{}
	if state.mode() == nil { return }
	for i := range state.Board.Edges {
		if state.shipSpot( seat , i , setup_vertex ) { spots = append( spots , i ) }
	}
	return
}

func ( state *State ) buildShip( seat int , edge int ) ( err error ) {
	player := &state.Players[ seat ]
	if state.mode() == nil {
		err = refuse( "there is no sea on this map" )
		return
	}
	if player.Ships == 0 {
		err = refuse( "you have no ships left" )
		return
	}
	setup_vertex := -1
	switch state.Phase {
	case PhaseSetupRoad:
		setup_vertex = state.SetupVertex
	case PhaseRoadBuilding , PhaseMain:
	default:
		err = refuse( "you cannot build now" )
		return
	}
	if !state.shipSpot( seat , edge , setup_vertex ) {
		err = refuse( "you cannot build a ship there" )
		return
	}
	if state.Phase == PhaseMain {
		if err = state.pay( seat , CostShip ); err != nil { return }
	}
	player.Ships--
	state.Board.Edges[ edge ].Owner = seat
	state.Board.Edges[ edge ].Ship = true
	state.ShipsBuilt = append( state.ShipsBuilt , edge )
	state.log( seat , "build_ship" , map[ string ]any{ "edge": edge } )
	state.piecePlaced( seat , edge )
	return
}

// movable is whether seat's ship on edge may be picked up (S-6.3): not new
// this turn, clear of the pirate, and with an end that joins nothing else of
// theirs. A ship inside a chain between two buildings has no such end.
func ( state *State ) movable( seat int , edge_index int ) ( result bool ) {
	board := &state.Board
	if edge_index < 0 || edge_index >= len( board.Edges ) { return }
	edge := board.Edges[ edge_index ]
	if edge.Owner != seat || !edge.Ship || has( state.ShipsBuilt , edge_index ) || state.pirateBlocks( edge_index ) { return }
	if mode := state.mode(); mode.moored != nil && mode.moored( state , seat , edge_index ) { return }
	for _ , end := range []int{ edge.A , edge.B } {
		vertex := board.Vertices[ end ]
		open := vertex.Owner != seat
		for _ , next := range vertex.Edges {
			if next != edge_index && board.Edges[ next ].Owner == seat && board.Edges[ next ].Ship { open = false }
		}
		if open { result = true }
	}
	return
}

// lift takes a ship off the board while work runs, then puts it back.
func ( state *State ) lift( edge int , work func() ) {
	kept := state.Board.Edges[ edge ]
	state.Board.Edges[ edge ].Owner = -1
	state.Board.Edges[ edge ].Ship = false
	work()
	state.Board.Edges[ edge ] = kept
}

// ShipMove is a ship that may move and where to.
type ShipMove struct {
	From int   `json:"from"`
	To   []int `json:"to"`
}

func ( state *State ) shipMoves( seat int ) ( moves []ShipMove ) {
	moves = []ShipMove{}
	if state.mode() == nil || state.ShipMoved { return }
	for from := range state.Board.Edges {
		if !state.movable( seat , from ) { continue }
		to := []int{}
		state.lift( from , func() {
			for _ , spot := range state.shipSpots( seat , -1 ) {
				if spot != from { to = append( to , spot ) }
			}
		} )
		if len( to ) > 0 { moves = append( moves , ShipMove{ From: from , To: to } ) }
	}
	return
}

func ( state *State ) moveShip( seat int , from int , to int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.mode() == nil {
		err = refuse( "there is no sea on this map" )
		return
	}
	if state.ShipMoved {
		err = refuse( "you have already moved a ship this turn" )
		return
	}
	if !state.movable( seat , from ) {
		err = refuse( "that ship cannot move" )
		return
	}
	fits := false
	state.lift( from , func() { fits = from != to && state.shipSpot( seat , to , -1 ) } )
	if !fits {
		err = refuse( "you cannot move the ship there" )
		return
	}
	state.Board.Edges[ from ].Owner = -1
	state.Board.Edges[ from ].Ship = false
	state.Board.Edges[ to ].Owner = seat
	state.Board.Edges[ to ].Ship = true
	state.ShipMoved = true
	state.log( seat , "move_ship" , map[ string ]any{ "from": from , "edge": to } )
	state.piecePlaced( seat , to )
	return
}

// ---- the pirate and the bandit --------------------------------------------------

// banditHex is whether the bandit may ever stand on hex.
func ( state *State ) banditHex( hex int ) ( result bool ) {
	mode := state.mode()
	if mode == nil { return true }
	if mode.no_bandit || !state.Board.Hexes[ hex ].land() { return }
	result = mode.bandit == nil || mode.bandit( state , hex )
	return
}

// pirateSpots is where the actor may move the pirate: any other sea hex, but
// with a friendly bandit not one beside a spared player's ship, unless that
// leaves nowhere.
func ( state *State ) pirateSpots() ( hexes []int ) {
	hexes = []int{}
	mode := state.mode()
	if mode == nil || mode.no_pirate || ( mode.pirate_ready != nil && !mode.pirate_ready( state , state.Actor ) ) { return }
	board := &state.Board
	spared := map[ int ]bool{}
	for _ , edge := range board.Edges {
		if !edge.Ship || edge.Owner < 0 || !state.Spared( edge.Owner ) { continue }
		for _ , hex := range edge.Hexes { spared[ hex ] = true }
	}
	all := []int{}
	for i , hex := range board.Hexes {
		if hex.Terrain != Sea || i == board.Pirate { continue }
		all = append( all , i )
		if !spared[ i ] { hexes = append( hexes , i ) }
	}
	if len( hexes ) == 0 { hexes = all }
	return
}

// pirateVictims is who the actor may rob with the pirate on hex: a rival with
// a ship beside it and something to take.
func ( state *State ) pirateVictims( hex int ) ( seats []int ) {
	seats = []int{}
	if hex < 0 { return }
	for _ , edge := range state.Board.Edges {
		if !edge.Ship || edge.Owner < 0 || edge.Owner == state.Actor || has( seats , edge.Owner ) || !has( edge.Hexes , hex ) || state.Spared( edge.Owner ) { continue }
		rival := state.Players[ edge.Owner ]
		if rival.Hand.Total() > 0 || rival.Cloth > 0 { seats = append( seats , edge.Owner ) }
	}
	return
}

func ( state *State ) movePirate( rng *rand.Rand , seat int , hex int ) ( err error ) {
	if state.Phase != PhaseRobber {
		err = refuse( "you cannot move the pirate now" )
		return
	}
	if !has( state.pirateSpots() , hex ) {
		err = refuse( "you cannot move the pirate there" )
		return
	}
	state.Board.Pirate = hex
	state.log( seat , "move_pirate" , map[ string ]any{ "hex": hex } )
	state.startSteal( rng , seat , StealPirate )
	return
}

// ---- gold ------------------------------------------------------------------------

func ( state *State ) goldOwed() ( result bool ) {
	for _ , player := range state.Players {
		if player.Gold > 0 { result = true }
	}
	return
}

// holdForGold pauses the game while anybody is owed a pick (S-4.1). Nobody is
// owed more than the bank can still pay, the actor counted first.
func ( state *State ) holdForGold( rng *rand.Rand ) {
	if state.Phase == PhaseFinished || state.Phase == PhaseGold || !state.goldOwed() { return }
	left := state.Bank.Total()
	for i := range state.Players {
		player := &state.Players[ ( state.Actor + i ) % len( state.Players ) ]
		player.Gold = min( player.Gold , left )
		left -= player.Gold
	}
	if !state.goldOwed() {
		// An empty bank pays nobody; a roll that was waiting goes on.
		if state.Phase == PhaseResolve {
			state.resolveRoll( rng )
			state.holdForGold( rng )
		}
		return
	}
	state.AfterGold = state.Phase
	state.Phase = PhaseGold
}

func ( state *State ) takeGold( rng *rand.Rand , seat int , want Res ) ( err error ) {
	player := &state.Players[ seat ]
	if state.Phase != PhaseGold || player.Gold == 0 {
		err = refuse( "you have no gold to spend" )
		return
	}
	if !want.valid() || want.Total() != player.Gold {
		err = refuse( "choose exactly the number of cards asked" )
		return
	}
	if !state.Bank.Has( want ) {
		err = refuse( "the bank does not have those resources" )
		return
	}
	player.Hand = player.Hand.Plus( want )
	state.Bank = state.Bank.Minus( want )
	player.Gold = 0
	state.log( seat , "take_gold" , map[ string ]any{ "got": want } )
	if state.goldOwed() { return }
	state.Phase = state.AfterGold
	state.AfterGold = ""
	if state.Phase == PhaseResolve { state.resolveRoll( rng ) }
	return
}

// ---- new islands ------------------------------------------------------------------

// settleRegion notes the islands seat now lives on and pays for a new one
// (S-3.3). Starting islands never pay.
func ( state *State ) settleRegion( seat int , vertex int , setup bool ) {
	mode := state.mode()
	if mode == nil { return }
	player := &state.Players[ seat ]
	for _ , region := range state.Board.regions( vertex ) {
		if has( player.Settled , region ) { continue }
		player.Settled = append( player.Settled , region )
		if setup || mode.bonus == 0 || has( state.Board.Start , region ) { continue }
		state.Board.Vertices[ vertex ].Bonus += mode.bonus
		state.log( seat , "island_bonus" , map[ string ]any{ "points": mode.bonus , "vertex": vertex } )
	}
}

// newIsland is what building on vertex would pay seat for its island.
func ( state *State ) newIsland( seat int , vertex int ) ( points int ) {
	mode := state.mode()
	if mode == nil || mode.bonus == 0 { return }
	for _ , region := range state.Board.regions( vertex ) {
		if !has( state.Players[ seat ].Settled , region ) && !has( state.Board.Start , region ) { points += mode.bonus }
	}
	return
}
