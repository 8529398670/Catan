package engine

import (
	math "math"
	slices "slices"
)

// Rivers of Catan on a sea map (docs/spec/06-combinations.md, X-15). The rivers
// take whatever way the land leaves them, and fall into the sea. A ship on a
// side of a river hex pays the gold a road does, and gives it back when it
// sails away. No ship goes on the side where a river meets the sea, which is a
// bridge site like the others (Board.seaSide).

// ---- laying them out -----------------------------------------------------------

// The strips, each from its source down (T-8.1), and the third one that five
// and six players add (T-12.4).
var (
	riverLong  = []string{ Mountains , Hills , Pasture , Swamp }
	riverShort = []string{ Mountains , Hills , Swamp }
	riverExtra = []string{ Mountains , Pasture , Pasture }
)

// riverReach is a strip to be placed: its hexes, the land it may take, and
// where it may end: on cell, running out into next.
type riverReach struct {
	strip []string
	land  []int
	mouth func( cell int , next int ) bool
}

// courses is every way one strip can run. It bends by one side at most from
// hex to hex, so that it never touches itself.
func ( c *chart ) courses( reach riverReach ) ( list [][]riverHex ) {
	sides := map[ int ][ 6 ]int{}
	for _ , cell := range reach.land {
		around := [ 6 ]int{}
		for side := range around { around[ side ] = c.board.across( cell , side ) }
		sides[ cell ] = around
	}
	var follow func( cell int , came int , course []riverHex )
	follow = func( cell int , came int , course []riverHex ) {
		last := len( course ) == len( reach.strip ) - 1
		for out , next := range sides[ cell ] {
			turn := ( out - came + 6 ) % 6
			if next < 0 || ( came >= 0 && turn != 0 && turn != 1 && turn != 5 ) { continue }
			hex := c.board.Hexes[ cell ]
			longer := append( slices.Clone( course ) , riverHex{ hex.X , hex.Y , reach.strip[ len( course ) ] , out } )
			if last {
				if reach.mouth( cell , next ) { list = append( list , longer ) }
				continue
			}
			if _ , dry := sides[ next ]; dry { follow( next , out , longer ) }
		}
	}
	for _ , cell := range reach.land { follow( cell , -1 , nil ) }
	return
}

// cellsOf is the hexes of a strip.
func ( c *chart ) cellsOf( course []riverHex ) ( cells []int ) {
	for _ , place := range course {
		cells = append( cells , slices.IndexFunc( c.board.Hexes , func( hex Hex ) bool { return hex.X == place.x && hex.Y == place.y } ) )
	}
	return
}

// plot finds a way for every strip, none touching another.
func ( c *chart ) plot( reaches []riverReach ) ( courses [][]riverHex , ok bool ) {
	options := make( [][][]riverHex , len( reaches ) )
	for i , reach := range reaches {
		options[ i ] = c.courses( reach )
		if len( options[ i ] ) == 0 { return }
	}
	// A few tries for each strip are plenty; a map with no room is dealt anew.
	const tries = 12
	var place func( at int , taken []int ) bool
	place = func( at int , taken []int ) bool {
		if at == len( reaches ) { return true }
		beside := append( slices.Clone( taken ) , c.shore( taken )... )
		tried := 0
		for _ , pick := range c.rng.Perm( len( options[ at ] ) ) {
			course := options[ at ][ pick ]
			cells := c.cellsOf( course )
			if slices.ContainsFunc( cells , func( cell int ) bool { return has( beside , cell ) } ) { continue }
			courses = append( courses[ :at ] , course )
			if place( at + 1 , append( slices.Clone( taken ) , cells... ) ) { return true }
			if tried++; tried == tries { return false }
		}
		return false
	}
	ok = place( 0 , nil )
	return
}

// toSea is a river running out into open water.
func ( c *chart ) toSea( cell int , next int ) ( result bool ) {
	result = c.board.Hexes[ next ].Terrain == Sea
	return
}

// riverReaches is the strips for this many seats: the long one on one piece of
// land, the short one on another or the same, and for five or six the extra
// one beside the short.
func ( c *chart ) riverReaches( long []int , short []int ) ( reaches []riverReach ) {
	reaches = []riverReach{ { riverLong , long , c.toSea } , { riverShort , short , c.toSea } }
	if c.seats > ScenarioSeats { reaches = append( reaches , riverReach{ riverExtra , short , c.toSea } ) }
	return
}

// rivers runs the strips across land that is already painted. drop is what
// makes way for them among the hexes of cells; the others are dealt again.
// Without Rivers of Catan it does nothing.
func ( c *chart ) rivers( reaches []riverReach , cells []int , drop []string ) ( ok bool ) {
	if c.scenario != ScenarioRivers { return true }
	courses , ok := c.plot( reaches )
	if ok { c.flow( courses , cells , drop ) }
	return
}

// flow lays these courses, and deals the rest of cells what was on them less
// drop, and less the extra strip's own hexes for five and six. Where there are
// too few of a kind, or drop is short, the commonest resource goes instead.
func ( c *chart ) flow( courses [][]riverHex , cells []int , drop []string ) {
	if c.seats > ScenarioSeats { drop = append( slices.Clone( drop ) , riverExtra... ) }
	wet := []int{}
	for _ , course := range courses { wet = append( wet , c.cellsOf( course )... ) }
	open , left := without( cells , wet ) , []string{}
	for _ , cell := range cells { left = append( left , c.board.Hexes[ cell ].Terrain ) }
	for i := 0; len( left ) > len( open ); i++ {
		at := -1
		if i < len( drop ) { at = slices.Index( left , drop[ i ] ) }
		if at < 0 { at = slices.Index( left , commonest( left ) ) }
		left = slices.Delete( left , at , at + 1 )
	}
	c.rng.Shuffle( len( left ) , func( i int , j int ) { left[ i ] , left[ j ] = left[ j ] , left[ i ] } )
	for i , cell := range open { c.board.Hexes[ cell ].Terrain = left[ i ] }
	c.board.layRivers( courses )
}

// commonest is the resource terrain there is most of.
func commonest( terrains []string ) ( name string ) {
	most := 0
	for _ , kind := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		count := 0
		for _ , terrain := range terrains {
			if terrain == kind { count++ }
		}
		if count > most { name , most = kind , count }
	}
	return
}

// What makes way for the two rivers on each map. On mapDivide the swamps take
// two of the deserts besides, and on mapOpen two hexes of sea.
var (
	isletsRiverDrop    = []string{ Desert , Mountains , Mountains , Hills , Hills , Pasture , Pasture }
	mistRiverDrop      = []string{ Mountains , Mountains , Mountains , Hills , Hills , Pasture , Fields }
	castawaysRiverDrop = []string{ Mountains , Mountains , Hills , Hills , Pasture , Pasture , Fields }
	beltRiverDrop      = []string{ Mountains , Mountains , Hills , Hills , Pasture }
)

// beltReaches is X-15.2: the rivers come down from the main island to the ends
// of the desert. The short one turns there into the sea, and the long one ends
// against the land beyond.
func ( c *chart ) beltReaches( main []int , waste []int , strip []int ) ( reaches []riverReach ) {
	if c.scenario != ScenarioRivers { return }
	ends := []int{ waste[ 0 ] , waste[ len( waste ) - 1 ] }
	c.rng.Shuffle( 2 , func( i int , j int ) { ends[ i ] , ends[ j ] = ends[ j ] , ends[ i ] } )
	reaches = c.riverReaches( append( slices.Clone( main ) , ends[ 0 ] ) , append( slices.Clone( main ) , ends[ 1 ] ) )
	reaches[ 0 ].mouth = func( cell int , next int ) bool { return cell == ends[ 0 ] && has( strip , next ) }
	reaches[ 1 ].mouth = func( cell int , next int ) bool { return cell == ends[ 1 ] && c.toSea( cell , next ) }
	if len( reaches ) > 2 { reaches[ 2 ].land = main }
	return
}

// rimReaches is X-15.4: both rivers run out at the rim of the map, one near
// each end of it.
func ( c *chart ) rimReaches() ( reaches []riverReach ) {
	reaches = c.riverReaches( c.inner , c.inner )
	left , right := math.Inf( 1 ) , math.Inf( -1 )
	for _ , cell := range c.inner {
		x , _ := c.place( cell )
		left , right = min( left , x ) , max( right , x )
	}
	toward := func( side float64 ) func( cell int , next int ) bool {
		return func( cell int , next int ) bool {
			x , _ := c.place( cell )
			return !has( c.inner , next ) && ( x - ( left + right ) / 2 ) * side > ( right - left ) / 4
		}
	}
	side := float64( 1 - 2 * c.rng.IntN( 2 ) )
	reaches[ 0 ].mouth , reaches[ 1 ].mouth = toward( side ) , toward( -side )
	if len( reaches ) > 2 { reaches[ 2 ].mouth = func( cell int , next int ) bool { return !has( c.inner , next ) } }
	return
}

// numberRivers deals discs to land with the 2 and the 12 kept back. They then
// go beside another number, on the hexes of these groups of terrains that pay
// least often: one on each group (X-15.1, X-15.3).
func ( c *chart ) numberRivers( land []int , groups [][]string ) ( ok bool ) {
	// All but the 12, which comes first.
	if ok = c.numberWith( land , tradeDiscs( len( land ) + 1 )[ 1: ] ); !ok { return }
	extra := []int{ 2 , 12 }
	c.rng.Shuffle( 2 , func( i int , j int ) { extra[ i ] , extra[ j ] = extra[ j ] , extra[ i ] } )
	for i , group := range groups {
		rarest := []int{}
		for _ , cell := range land {
			hex := c.board.Hexes[ cell ]
			if !slices.Contains( group , hex.Terrain ) || hex.Second != 0 { continue }
			if len( rarest ) > 0 {
				least := pips( c.board.Hexes[ rarest[ 0 ] ].Number )
				if pips( hex.Number ) > least { continue }
				if pips( hex.Number ) < least { rarest = nil }
			}
			rarest = append( rarest , cell )
		}
		if len( rarest ) == 0 { return false }
		c.board.Hexes[ c.any( rarest ) ].Second = extra[ i ]
	}
	return
}

// ---- in play -------------------------------------------------------------------

// shipToll is the gold a ship gives back for leaving the river, 0 when where
// it goes is on a river too.
func ( state *State ) shipToll( from int , to int ) ( gold int ) {
	gold = max( 0 , state.riverToll( from ) - state.riverToll( to ) )
	return
}
