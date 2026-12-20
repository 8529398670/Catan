package engine

import (
	math "math"
	slices "slices"
)

// Merchant Trains on a sea map (docs/spec/06-combinations.md, X-14). The
// watering hole takes the place of a land hex, and the trains run out from it
// over land and sea alike, the pirate's sea hex included. A ship under a wagon
// counts twice toward the longest route, as a road does.

// TrainsSeaPoints is what the trains add to a sea map's own points (X-14).
const TrainsSeaPoints = 2

// holesApart is how far two watering holes lie from each other at least, as on
// the scenario's own board (T-12.5).
const holesApart = 3

// holesFor is the watering holes for this many seats: one, or two with five or
// six (T-12.5).
func holesFor( seats int ) ( count int ) {
	count = 1
	if seats > ScenarioSeats { count = 2 }
	return
}

// holes puts the watering holes among cells, as near their middle as they go,
// or with two as near the middles of the left and right halves. Each takes the
// place of a desert if there is one, or else of a fields hex, whose 2 then
// joins the 12 (number). With inland every hole has land all round it. Call it
// once all the land is painted, and before the discs are dealt. Without
// Merchant Trains it does nothing.
func ( c *chart ) holes( cells []int , inland bool ) ( ok bool ) {
	if c.scenario != ScenarioTrains { return true }
	left , right , middle_y := math.Inf( 1 ) , math.Inf( -1 ) , 0.0
	for _ , cell := range cells {
		x , y := c.place( cell )
		left , right , middle_y = min( left , x ) , max( right , x ) , middle_y + y / float64( len( cells ) )
	}
	count := holesFor( c.seats )
	dug := []int{}
	for i := 0; i < count; i++ {
		x := left + ( right - left ) * float64( 2 * i + 1 ) / float64( 2 * count )
		best , nearest := -1 , 0.0
		for _ , cell := range cells {
			if inland && !c.landlocked( cell ) { continue }
			if slices.ContainsFunc( dug , func( other int ) bool { return c.board.apart( cell , other ) < holesApart } ) { continue }
			cell_x , cell_y := c.place( cell )
			if away := math.Hypot( cell_x - x , cell_y - middle_y ); best < 0 || away < nearest { best , nearest = cell , away }
		}
		if best < 0 { return }
		dug = append( dug , best )
	}
	for _ , cell := range dug {
		given := slices.IndexFunc( cells , func( other int ) bool { return c.board.Hexes[ other ].Terrain == Desert } )
		if given >= 0 {
			c.drained = true
		} else {
			given = slices.IndexFunc( cells , func( other int ) bool { return c.board.Hexes[ other ].Terrain == Fields } )
			c.shared = true
		}
		if given < 0 { return }
		// The hex in the hole's place moves to where the desert or fields were.
		c.board.Hexes[ cells[ given ] ].Terrain = c.board.Hexes[ cell ].Terrain
		c.board.Hexes[ cell ].Terrain = WateringHole
	}
	ok = true
	return
}

// place is the middle of a hex, in hex widths.
func ( c *chart ) place( cell int ) ( x float64 , y float64 ) {
	hex := c.board.Hexes[ cell ]
	x , y = float64( hex.X ) / 2 , float64( hex.Y ) * math.Sqrt( 3 ) / 6
	return
}
