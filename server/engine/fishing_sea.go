package engine

import (
	rand "math/rand/v2"
	slices "slices"
)

// Fishing on Catan on a sea map (docs/spec/06-combinations.md, X-13). The
// fishing grounds lie in sea hexes off the islands, where ships sail past them
// freely, and on some maps a lake takes the place of a land hex with land all
// round it. Fish also buy a ship, and send the pirate away. The map's own
// points and rules stay as they are.

// SeaScenarios is the scenarios that can be played on a sea map, and the maps
// each goes with. Corsair Coast has its starts laid down and too little coast
// for fishing (X-13).
var SeaScenarios = map[ string ][]string{
	ScenarioFishing: { "islets" , "archipelago" , "mist" , "divide" , "castaways" , "weavers" , "works" , "open" } ,
}

// fishes is whether these options are a sea map with fishing on it.
func ( options Options ) fishes() ( result bool ) {
	result = options.Sea != "" && options.Plays( ScenarioFishing )
	return
}

// ---- laying it out -------------------------------------------------------------

// lake puts the lake somewhere inside cells, with land on all its sides. It
// takes the place of a desert among them, or else of the hex that would have
// had this disc. Call it once all the land is painted, and before the discs
// are dealt. Without fishing it does nothing.
func ( c *chart ) lake( cells []int , disc int ) ( ok bool ) {
	if !c.fishing { return true }
	inside := []int{}
	desert := -1
	for _ , cell := range cells {
		if c.board.Hexes[ cell ].Terrain == Desert { desert = cell }
		clear := len( c.near[ cell ] ) == 6
		for _ , next := range c.near[ cell ] {
			if !c.board.Hexes[ next ].land() { clear = false }
		}
		if clear { inside = append( inside , cell ) }
	}
	if len( inside ) == 0 { return }
	hex := &c.board.Hexes[ c.any( inside ) ]
	if desert >= 0 {
		c.board.Hexes[ desert ].Terrain = hex.Terrain
		c.drained = true
	} else {
		c.missing = disc
	}
	hex.Terrain , hex.Lake = Lake , slices.Clone( LakeNumbers )
	ok = true
	return
}

// discsFor is the discs for count of cells: with a lake among them in place of
// a numbered hex, those of one hex more without the lake's.
func ( c *chart ) discsFor( cells []int , count int ) ( list []int ) {
	list = discs( count )
	if c.missing == 0 || !slices.ContainsFunc( cells , func( cell int ) bool { return c.board.Hexes[ cell ].Terrain == Lake } ) { return }
	full := discs( count + 1 )
	if at := slices.Index( full , c.missing ); at >= 0 { list = slices.Delete( full , at , at + 1 ) }
	return
}

// groundSpots is everywhere a ground could lie off these regions: a sea hex
// that no harbor faces, with two sides in a row on their shore.
func ( c *chart ) groundSpots( regions []int ) ( spots []Ground ) {
	board := &c.board
	shore := func( a int , b int ) bool {
		for _ , hex := range board.Edges[ board.edgeBetween( a , b ) ].Hexes {
			if board.Hexes[ hex ].land() && has( regions , board.Hexes[ hex ].Region ) { return true }
		}
		return false
	}
	faced := []int{}
	for _ , harbor := range board.Harbors { faced = append( faced , board.seaOf( harbor.Edge ) ) }
	for index , hex := range board.Hexes {
		if hex.Terrain != Sea || has( faced , index ) { continue }
		for corner := range hex.Vertices {
			run := []int{ hex.Vertices[ corner ] , hex.Vertices[ ( corner + 1 ) % 6 ] , hex.Vertices[ ( corner + 2 ) % 6 ] }
			if shore( run[ 0 ] , run[ 1 ] ) && shore( run[ 1 ] , run[ 2 ] ) { spots = append( spots , Ground{ X: hex.X , Y: hex.Y , Vertices: run } ) }
		}
	}
	return
}

// groundsWith lays a ground with each of these numbers off regions, none
// sharing a corner or a sea hex with another.
func ( c *chart ) groundsWith( regions []int , numbers []int ) ( ok bool ) {
	spots := c.groundSpots( regions )
	before := len( c.board.Grounds )
	for attempt := 0; attempt < 20 && !ok; attempt++ {
		c.board.Grounds = c.board.Grounds[ :before ]
		c.rng.Shuffle( len( spots ) , func( i int , j int ) { spots[ i ] , spots[ j ] = spots[ j ] , spots[ i ] } )
		for _ , spot := range spots {
			if len( c.board.Grounds ) == before + len( numbers ) { break }
			if slices.ContainsFunc( c.board.Grounds , func( other Ground ) bool {
				return ( other.X == spot.X && other.Y == spot.Y ) || slices.ContainsFunc( spot.Vertices , func( vertex int ) bool { return has( other.Vertices , vertex ) } )
			} ) { continue }
			spot.Number = numbers[ len( c.board.Grounds ) - before ]
			c.board.Grounds = append( c.board.Grounds , spot )
		}
		ok = len( c.board.Grounds ) == before + len( numbers )
	}
	return
}

// grounds lays the fishing grounds off regions, and one in every share of them
// off others instead; a share of 0 is none. Without fishing it does nothing.
func ( c *chart ) grounds( regions []int , others []int , share int ) ( ok bool ) {
	if !c.fishing { return true }
	numbers := slices.Clone( fishingFor( c.seats ).numbers )
	c.rng.Shuffle( len( numbers ) , func( i int , j int ) { numbers[ i ] , numbers[ j ] = numbers[ j ] , numbers[ i ] } )
	away := 0
	if share > 0 { away = len( numbers ) / share }
	ok = c.groundsWith( others , numbers[ :away ] ) && c.groundsWith( regions , numbers[ away: ] )
	return
}

// groundsBySize is X-13's archipelago: the two smallest islands get 4 and 8,
// and 6 and 10, and the rest a 5 or a 9 each. Their regions count from 1.
func ( c *chart ) groundsBySize( islands [][]int ) ( ok bool ) {
	if !c.fishing { return true }
	order := upTo( len( islands ) )
	slices.SortStableFunc( order , func( a int , b int ) int { return len( islands[ a - 1 ] ) - len( islands[ b - 1 ] ) } )
	for i , region := range order {
		numbers := []int{ 5 }
		switch {
		case i == 0: numbers = []int{ 4 , 8 }
		case i == 1: numbers = []int{ 6 , 10 }
		case i % 2 == 1: numbers = []int{ 9 }
		}
		if !c.groundsWith( []int{ region } , numbers ) { return }
	}
	ok = true
	return
}

// fished is whether a fishing ground lies in this sea hex.
func ( board *Board ) fished( hex int ) ( result bool ) {
	for _ , ground := range board.Grounds {
		if ground.X == board.Hexes[ hex ].X && ground.Y == board.Hexes[ hex ].Y { result = true }
	}
	return
}

// ---- in play -------------------------------------------------------------------

// payFinds draws the fish token of everybody who found the lake under the fog
// with this move.
func ( state *State ) payFinds( rng *rand.Rand ) {
	if state.Fishing == nil || len( state.Fishing.Finders ) == 0 { return }
	finders := state.Fishing.Finders
	state.Fishing.Finders = nil
	for _ , seat := range finders {
		got , boot := state.giveFish( rng , seat , 1 )
		state.logFish( seat , got , boot )
	}
}

// pirateFishable is whether seat may send the pirate away with fish: it is on
// the board, and the map lets seat move it (in Weaver Isles, once it trades).
func ( state *State ) pirateFishable( seat int ) ( result bool ) {
	mode := state.mode()
	result = state.piratePlaced() && !mode.no_pirate && ( mode.pirate_ready == nil || mode.pirate_ready( state , seat ) )
	return
}
