package engine

import (
	rand "math/rand/v2"
)

// What every sea map shares (docs/spec/02-seafarers.md, S-3 to S-7): ships, the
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
// on a sea map beside land, and never along the fog or on a bridge site.
func ( board *Board ) roadSide( edge int ) ( result bool ) {
	if board.bridgeSite( edge ) || board.closedSide( edge ) { return false }
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Terrain == Fog { return false }
		if board.Hexes[ hex ].land() { result = true }
	}
	return
}

// seaSide is whether a ship can sail along edge: not where a river meets the
// sea, which is for a bridge (X-15).
func ( board *Board ) seaSide( edge int ) ( result bool ) {
	if board.bridgeSite( edge ) || board.closedSide( edge ) { return }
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
	if !state.piratePlaced() || !state.piratePlays() { return }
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
	if setup_vertex < 0 && !state.anchored( seat , edge_index ) { return }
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
	if state.Phase == PhaseRoadBuilding && !state.freeKind( RebuildShip ) {
		err = refuse( "only a road may take the place of the one you removed" )
		return
	}
	if !state.shipSpot( seat , edge , setup_vertex ) {
		err = refuse( "you cannot build a ship there" )
		return
	}
	if state.Phase == PhaseMain {
		if err = state.mainPhase(); err != nil { return }
		if err = state.pay( seat , CostShip ); err != nil { return }
	}
	state.log( seat , "build_ship" , map[ string ]any{ "edge": edge } )
	state.placeShip( seat , edge )
	return
}

// placeShip puts a new ship of seat's on edge, however it was paid for.
func ( state *State ) placeShip( seat int , edge int ) {
	state.Players[ seat ].Ships--
	state.Board.Edges[ edge ].lay( seat , KindShip )
	state.ShipsBuilt = append( state.ShipsBuilt , edge )
	state.riverRoad( seat , edge )
	state.piecePlaced( seat , edge )
}

// movable is whether seat's ship on edge may be picked up (S-6.3): not new
// this turn, clear of the pirate, and open.
func ( state *State ) movable( seat int , edge_index int ) ( result bool ) {
	board := &state.Board
	if edge_index < 0 || edge_index >= len( board.Edges ) { return }
	edge := board.Edges[ edge_index ]
	if edge.Owner != seat || !edge.ship() || has( state.ShipsBuilt , edge_index ) || state.pirateBlocks( edge_index ) { return }
	if mode := state.mode(); mode.moored != nil && mode.moored( state , seat , edge_index ) { return }
	if state.strands( seat , edge_index ) || !state.anchored( seat , edge_index ) { return }
	// A rival's knight holds the ships beside it where they are (C-15).
	if state.rivalKnight( edge.A , seat ) || state.rivalKnight( edge.B , seat ) { return }
	result = state.openPiece( edge_index )
	return
}

// openPiece is whether the road or ship on an edge is open (S-6.3): it has an
// end at which its owner has no building, knight or other piece of its kind. A
// route that comes back on itself has no such end, so while it joins one
// building or knight at most, it is open in the pieces of the loop: those beside
// that building when the loop runs through it, and otherwise all of them. Rivals'
// buildings change nothing.
func ( state *State ) openPiece( edge_index int ) ( result bool ) {
	board := &state.Board
	edge := board.Edges[ edge_index ]
	stop := func( vertex int ) bool { return board.Vertices[ vertex ].Owner == edge.Owner || state.knightAt( edge.Owner , vertex ) != nil }
	onward := func( vertex int ) ( ends []int ) {
		for _ , next := range board.Vertices[ vertex ].Edges {
			if side := board.Edges[ next ]; next != edge_index && side.Owner == edge.Owner && side.ship() == edge.ship() { ends = append( ends , side.other( vertex ) ) }
		}
		return
	}
	for _ , end := range []int{ edge.A , edge.B } {
		if !stop( end ) && len( onward( end ) ) == 0 { return true }
	}
	from , back := edge.A , edge.B
	if stop( from ) { from , back = back , from }
	if stop( from ) { return }
	// Everything the route reaches from here without this piece. It goes no
	// further than a building or a knight.
	seen , waiting := map[ int ]bool{ from: true } , []int{ from }
	for len( waiting ) > 0 {
		at := waiting[ 0 ]
		waiting = waiting[ 1: ]
		for _ , end := range onward( at ) {
			if seen[ end ] { continue }
			seen[ end ] = true
			if !stop( end ) { waiting = append( waiting , end ) }
		}
	}
	stops := 0
	for end := range seen {
		if stop( end ) { stops++ }
	}
	result = seen[ back ] && stops <= 1
	return
}

// lift takes a ship off the board while work runs, then puts it back.
func ( state *State ) lift( edge int , work func() ) {
	kept := state.Board.Edges[ edge ]
	state.Board.Edges[ edge ].lift()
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
				if spot != from && state.Players[ seat ].Gold >= state.shipToll( from , spot ) { to = append( to , spot ) }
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
	toll := state.shipToll( from , to )
	if state.Players[ seat ].Gold < toll {
		err = refuse( "taking a ship away from the river costs a gold you do not have" )
		return
	}
	state.Board.Edges[ from ].lift()
	state.Board.Edges[ to ].lay( seat , KindShip )
	state.ShipMoved = true
	args := map[ string ]any{ "from": from , "edge": to }
	if toll > 0 {
		state.Players[ seat ].Gold -= toll
		args[ "gold" ] = toll
	}
	state.log( seat , "move_ship" , args )
	// One that reaches the river from elsewhere earns what one built there does.
	state.earn( seat , state.shipToll( to , from ) )
	state.piecePlaced( seat , to )
	return
}

// ---- the pirate and the bandit --------------------------------------------------

// banditHex is whether the bandit may ever stand on hex.
func ( state *State ) banditHex( hex int ) ( result bool ) {
	mode := state.mode()
	// Never on Merchant Trains' watering hole (T-9.1), but where the map says so
	// (X-14).
	if state.Board.Hexes[ hex ].Terrain == WateringHole && ( mode == nil || mode.bandit == nil ) { return }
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
	// With Cities & Knights it waits for the first attack, and stays put while
	// a knight drives the bandit off (C-15).
	if state.Cities != nil && ( state.Cities.Attacks == 0 || state.chased( StealBandit ) ) { return }
	if !state.piratePlays() || ( mode.pirate_ready != nil && !mode.pirate_ready( state , state.Actor ) ) { return }
	board := &state.Board
	spared := map[ int ]bool{}
	for _ , edge := range board.Edges {
		if !edge.ship() || edge.Owner < 0 || !state.Spared( edge.Owner ) { continue }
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
		if !edge.ship() || edge.Owner < 0 || edge.Owner == state.Actor || has( seats , edge.Owner ) || !has( edge.Hexes , hex ) || state.Spared( edge.Owner ) { continue }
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
	if state.Cities != nil { state.Cities.Chasing = "" }
	state.log( seat , "move_pirate" , map[ string ]any{ "hex": hex } )
	state.startSteal( rng , seat , StealPirate )
	return
}

// ---- gold ------------------------------------------------------------------------

// takeGold pays a ChoiceGold: exactly count resources, whichever seat likes
// (S-4.1).
func ( state *State ) takeGold( seat int , count int , want Res ) ( err error ) {
	if !want.valid() || want.Total() != count || want.resources() != count {
		err = refuse( "choose exactly the number of cards asked" )
		return
	}
	if !state.Bank.Has( want ) {
		err = refuse( "the bank does not have those resources" )
		return
	}
	player := &state.Players[ seat ]
	player.Hand = player.Hand.Plus( want )
	state.Bank = state.Bank.Minus( want )
	state.log( seat , "take_gold" , map[ string ]any{ "got": want } )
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
