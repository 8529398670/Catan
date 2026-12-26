package engine

// Where pieces may go, and the two awards.

// clearSpot is an empty corner with no building on a neighboring one. A knight
// fills its own corner but counts as no building to the next (C-4.1).
func ( board *Board ) clearSpot( vertex int ) ( result bool ) {
	if vertex < 0 || vertex >= len( board.Vertices ) || board.Vertices[ vertex ].Owner >= 0 || board.Vertices[ vertex ].Neutral || board.Vertices[ vertex ].Knight != nil { return }
	for _ , edge := range board.Vertices[ vertex ].Edges {
		next := board.Vertices[ board.Edges[ edge ].other( vertex ) ]
		if next.Owner >= 0 || next.Neutral { return }
	}
	result = true
	return
}

// blocks is whether vertex stops seat's routes: a rival has built there or
// keeps a knight on it.
func ( state *State ) blocks( vertex int , seat int ) ( result bool ) {
	owner := state.Board.Vertices[ vertex ].Owner
	result = ( owner >= 0 && owner != seat ) || state.Board.Vertices[ vertex ].Neutral || state.rivalKnight( vertex , seat )
	return
}

// settlementSpot is whether seat may put a settlement on vertex: empty, no
// building on a neighboring corner, and (after setup) touching their ship or a
// road of theirs that is not damaged (T-4.3.1).
func ( state *State ) settlementSpot( seat int , vertex int , setup bool ) ( result bool ) {
	board := &state.Board
	if !board.clearSpot( vertex ) || board.closedCorner( vertex ) { return }
	// Explorers & Pirates: on land that is face up (E-7.1).
	if state.explorers() && ( !board.dry( vertex ) || board.touches( vertex , Fog ) || state.lockedCorner( seat , vertex ) ) { return }
	connected := setup
	for _ , edge := range board.Vertices[ vertex ].Edges {
		if side := board.Edges[ edge ]; side.Owner == seat && !side.Damaged { connected = true }
	}
	result = connected && !state.overrun( vertex ) && state.settleable( seat , vertex , setup )
	return
}

// roadSpot is whether seat may put a road on edge: empty, and joined to
// their building, or to their road through a corner no rival holds. During
// setup it must touch the settlement just placed.
func ( state *State ) roadSpot( seat int , edge_index int , setup_vertex int ) ( result bool ) {
	board := &state.Board
	if edge_index < 0 || edge_index >= len( board.Edges ) || board.Edges[ edge_index ].Owner >= 0 || board.Edges[ edge_index ].Neutral { return }
	if !board.roadSide( edge_index ) || state.overrunEdge( edge_index ) { return }
	// Explorers & Pirates: nothing beside a lair until it is captured, or a
	// spice farm without a crew of one's own (E-7.1).
	if state.explorers() && state.lockedSide( seat , edge_index ) { return }
	// A damaged road stops its owner building roads until it is mended (T-4.3.1).
	if state.Events != nil && state.cracked( seat ) { return }
	result = state.joins( seat , edge_index , setup_vertex , false )
	return
}

// joins is whether a road (or, with ship, a ship) on edge would be connected:
// to the settlement just placed during setup, or else to seat's own building
// or a sound piece of the same kind through a corner no rival holds. A road and
// a ship meet only at a building.
func ( state *State ) joins( seat int , edge_index int , setup_vertex int , ship bool ) ( result bool ) {
	board := &state.Board
	edge := board.Edges[ edge_index ]
	if setup_vertex >= 0 {
		result = edge.A == setup_vertex || edge.B == setup_vertex
		return
	}
	for _ , end := range []int{ edge.A , edge.B } {
		vertex := board.Vertices[ end ]
		if vertex.Owner == seat {
			result = true
			return
		}
		if state.blocks( end , seat ) { continue }
		for _ , next := range vertex.Edges {
			if next != edge_index && board.Edges[ next ].Owner == seat && board.Edges[ next ].ship() == ship && !board.Edges[ next ].Damaged {
				result = true
				return
			}
		}
	}
	return
}

// citySpot is a settlement of seat's own, never a harbor settlement (X-24); a
// ruined city comes before the rest.
func ( state *State ) citySpot( seat int , vertex int ) ( result bool ) {
	board := &state.Board
	result = vertex >= 0 && vertex < len( board.Vertices ) && board.Vertices[ vertex ].Owner == seat && !board.Vertices[ vertex ].City && !board.Vertices[ vertex ].Port && !state.overrun( vertex )
	if !result { return }
	if ruin := state.ruined( seat ); ruin >= 0 { result = vertex == ruin }
	return
}

func ( state *State ) settlementSpots( seat int , setup bool ) ( spots []int ) {
	spots = []int{}
	for i := range state.Board.Vertices {
		if state.settlementSpot( seat , i , setup ) { spots = append( spots , i ) }
	}
	return
}

func ( state *State ) roadSpots( seat int , setup_vertex int ) ( spots []int ) {
	spots = []int{}
	for i := range state.Board.Edges {
		if state.roadSpot( seat , i , setup_vertex ) { spots = append( spots , i ) }
	}
	return
}

func ( state *State ) citySpots( seat int ) ( spots []int ) {
	spots = []int{}
	for i := range state.Board.Vertices {
		if state.citySpot( seat , i ) { spots = append( spots , i ) }
	}
	return
}

// roadLength is seat's longest unbroken road: a trail that uses each road
// once and does not pass through a corner a rival has built on. Ships count
// like roads, but the trail changes between the two only at seat's own
// building, which barbarians must not have conquered (X-16). A road under a Merchant Trains wagon counts twice.
func ( state *State ) roadLength( seat int ) ( best int ) {
	board := &state.Board
	used := make( []bool , len( board.Edges ) )
	on := state.wagons()
	var walk func( vertex int , start bool , ship bool ) int
	walk = func( vertex int , start bool , ship bool ) ( longest int ) {
		owner := board.Vertices[ vertex ].Owner
		if !start && state.blocks( vertex , seat ) { return }
		for _ , edge_index := range board.Vertices[ vertex ].Edges {
			edge := board.Edges[ edge_index ]
			if edge.Owner != seat || used[ edge_index ] { continue }
			if !start && edge.ship() != ship && ( owner != seat || state.fallen( vertex ) ) { continue }
			used[ edge_index ] = true
			if length := routeWorth( on , edge_index ) + walk( edge.other( vertex ) , false , edge.ship() ); length > longest { longest = length }
			used[ edge_index ] = false
		}
		return
	}
	for vertex := range board.Vertices {
		if length := walk( vertex , true , false ); length > best { best = length }
	}
	return
}

// updateLongestRoad measures every road and moves the award: the holder
// keeps it on a tie; a holder who is passed or broken loses it to a single
// longest road of 5 or more, or to nobody when that is tied.
func ( state *State ) updateLongestRoad() {
	if mode := state.mode(); mode != nil && mode.no_route { return }
	// Traders & Barbarians and Explorers & Pirates have no longest route
	// (T-11, E-3).
	if state.commerce() || state.explorers() { return }
	most := 0
	if state.Duel != nil {
		state.updateDuelRoad()
		return
	}
	for seat := range state.Players {
		length := state.roadLength( seat )
		state.Players[ seat ].RoadLength = length
		if length > most { most = length }
	}
	holder := state.LongestRoad
	if holder >= 0 && state.Players[ holder ].RoadLength == most && most >= LongestMin { return }
	leaders := []int{}
	for seat , player := range state.Players {
		if player.RoadLength == most { leaders = append( leaders , seat ) }
	}
	next := -1
	if most >= LongestMin && len( leaders ) == 1 { next = leaders[ 0 ] }
	if next != holder {
		state.LongestRoad = next
		state.log( next , "longest_road" , map[ string ]any{ "length": most , "from": holder } )
	}
}

// updateLargestArmy gives the award to whoever has played 3 or more knights
// and more than the holder.
func ( state *State ) updateLargestArmy( seat int ) {
	knights := state.Players[ seat ].Knights
	if knights < ArmyMin || state.LargestArmy == seat { return }
	if state.LargestArmy >= 0 && state.Players[ state.LargestArmy ].Knights >= knights { return }
	from := state.LargestArmy
	state.LargestArmy = seat
	state.log( seat , "largest_army" , map[ string ]any{ "knights": knights , "from": from } )
}

// victims is who the actor may rob on hex.
func ( state *State ) victims( hex int ) ( seats []int ) {
	seats = []int{}
	if hex >= 0 { seats = state.victimsAt( state.Board.Hexes[ hex ].Vertices[ : ] ) }
	return
}

// victimsAt is who the actor may rob on these corners: a rival with a building
// there and a card in hand.
func ( state *State ) victimsAt( corners []int ) ( seats []int ) {
	seats = []int{}
	seen := map[ int ]bool{}
	for _ , vertex_index := range corners {
		owner := state.Board.Vertices[ vertex_index ].Owner
		if owner < 0 || owner == state.Actor || seen[ owner ] || state.Spared( owner ) || state.fallen( vertex_index ) { continue }
		seen[ owner ] = true
		if state.Players[ owner ].Hand.Total() > 0 { seats = append( seats , owner ) }
	}
	return
}

// robberSpots is where the actor may move the bandit: any other hex, but
// with a friendly robber not one touching a spared player, unless that
// leaves nowhere.
func ( state *State ) robberSpots() ( hexes []int ) {
	hexes = []int{}
	// A knight that drove the pirate off moves that and not the bandit (C-15).
	if state.chased( StealPirate ) { return }
	all := []int{}
	for i , hex := range state.Board.Hexes {
		if i == state.Board.Robber || !state.banditHex( i ) { continue }
		all = append( all , i )
		spared := false
		for _ , vertex_index := range hex.Vertices {
			owner := state.Board.Vertices[ vertex_index ].Owner
			if owner >= 0 && state.Spared( owner ) { spared = true }
		}
		if !spared { hexes = append( hexes , i ) }
	}
	if len( hexes ) == 0 { hexes = all }
	return
}

func ( state *State ) robberSpot( hex int ) ( result bool ) {
	for _ , spot := range state.robberSpots() {
		if spot == hex { result = true }
	}
	return
}

// playable is the development card kinds seat may play right now.
func ( state *State ) playable( seat int ) ( kinds []string ) {
	kinds = []string{}
	if seat != state.Actor || state.DevPlayed || state.Building { return }
	if state.Phase != PhaseMain && !( state.Phase == PhaseRoll && !state.Paired ) { return }
	seen := map[ string ]bool{}
	for _ , card := range state.Players[ seat ].Dev {
		if card.Kind == VictoryPoint || card.Turn >= state.TurnNo || seen[ card.Kind ] { continue }
		if mode := state.mode(); card.Kind == Knight && mode != nil && mode.knight != nil && mode.knight( state , seat , false ) != nil { continue }
		seen[ card.Kind ] = true
		kinds = append( kinds , card.Kind )
	}
	return
}
