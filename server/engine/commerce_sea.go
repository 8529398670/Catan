package engine

import (
	math "math"
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
)

// Traders & Barbarians, the scenario, on a sea map (docs/spec/06-combinations.md,
// X-12). Wagons cross the water as they do land: 2 movement points a side, or
// 1 along a ship, with a gold to its owner when that is another player. The
// barbarians stand on sea sides too, and there is neither bandit nor pirate.
// Only maps with one big mass to drive round work, so there are three: the main
// island of islets is the scenario's own island, divide has the commodity
// hexes on the coast of its main island, and open is the sheet's fan, a block
// of land and water with the commodity hexes in its corners.

// CommerceSeaPoints is what the scenario adds to a sea map's points.
const CommerceSeaPoints = 3

// trading is whether the chart has the commodity hexes on it.
func ( c *chart ) trading() ( result bool ) {
	result = c.scenario == ScenarioCommerce
	return
}

// ---- laying it out -------------------------------------------------------------

// apart is how many hexes lie from one to the other.
func ( board *Board ) apart( a int , b int ) ( count int ) {
	across , down := board.Hexes[ a ].X - board.Hexes[ b ].X , ( board.Hexes[ a ].Y - board.Hexes[ b ].Y ) / 3
	across , down = max( across , -across ) , max( down , -down )
	count = down + max( 0 , ( across - down ) / 2 )
	return
}

// inland is the corners of hex, counted from 0 at the top, that another of
// cells shares.
func ( c *chart ) inland( hex int , cells []int ) ( corners []int ) {
	for i , vertex := range c.board.Hexes[ hex ].Vertices {
		for _ , other := range c.board.Vertices[ vertex ].Hexes {
			if other != hex && has( cells , other ) {
				corners = append( corners , i )
				break
			}
		}
	}
	return
}

// claim makes the commodity hexes' terrains, before the land round them is
// painted.
func ( c *chart ) claim( places []commercePlace ) {
	for _ , place := range places { c.board.Hexes[ place.hex ].Terrain = place.kind }
}

// plazas puts the plaza in each commodity hex, with paths to the corners that
// cells share with it. Call it before the harbors: the other sides are closed.
func ( c *chart ) plazas( places []commercePlace , cells []int ) {
	for _ , place := range places { c.board.addPlazaTo( place.hex , place.kind , c.inland( place.hex , cells ) ) }
}

// coastal is whether hex has as many sides on land as a corner of the
// scenario's own island, all in a row: three, and so four corners.
func ( c *chart ) coastal( hex int , land []int ) ( result bool ) {
	sides := 0
	for _ , next := range c.near[ hex ] {
		if has( land , next ) { sides++ }
	}
	result = sides == 3 && len( c.inland( hex , land ) ) == 4
	return
}

// markets picks the commodity hexes on the coast of main, whose neighbors on
// land are land: one of each kind as evenly spread as they come, or with five
// or six seats three quarries and three glassworks by turns round the coast,
// and the palace inland.
func ( c *chart ) markets( main []int , land []int ) ( places []commercePlace , ok bool ) {
	board := &c.board
	coast := []int{}
	for _ , cell := range main {
		if c.coastal( cell , land ) { coast = append( coast , cell ) }
	}
	c.rng.Shuffle( len( coast ) , func( i int , j int ) { coast[ i ] , coast[ j ] = coast[ j ] , coast[ i ] } )
	if c.seats <= ScenarioSeats {
		kinds := []string{ Quarry , Glassworks , Palace }
		c.rng.Shuffle( len( kinds ) , func( i int , j int ) { kinds[ i ] , kinds[ j ] = kinds[ j ] , kinds[ i ] } )
		best := 0
		for i , first := range coast {
			for j := i + 1; j < len( coast ); j++ {
				for _ , third := range coast[ j + 1: ] {
					ways := []int{ board.apart( first , coast[ j ] ) , board.apart( first , third ) , board.apart( coast[ j ] , third ) }
					short , long := slices.Min( ways ) , slices.Max( ways )
					if score := 2 * short - long; short >= 3 && score > best {
						best = score
						places = []commercePlace{ { hex: first , kind: kinds[ 0 ] } , { hex: coast[ j ] , kind: kinds[ 1 ] } , { hex: third , kind: kinds[ 2 ] } }
					}
				}
			}
		}
		ok = best > 0
		return
	}
	clear := func( chosen []int , cell int ) bool {
		return !slices.ContainsFunc( chosen , func( other int ) bool { return board.apart( cell , other ) < 2 } )
	}
	inside := []int{}
	for _ , cell := range main {
		if len( c.inland( cell , main ) ) == 6 && !slices.ContainsFunc( c.near[ cell ] , func( next int ) bool { return !has( land , next ) } ) { inside = append( inside , cell ) }
	}
	if len( inside ) == 0 { return }
	for attempt := 0; attempt < 40; attempt++ {
		palace := c.any( inside )
		chosen := []int{ palace }
		c.rng.Shuffle( len( coast ) , func( i int , j int ) { coast[ i ] , coast[ j ] = coast[ j ] , coast[ i ] } )
		for _ , cell := range coast {
			if len( chosen ) < 7 && clear( chosen , cell ) { chosen = append( chosen , cell ) }
		}
		if len( chosen ) < 7 { continue }
		places = c.ring( palace , chosen[ 1: ] )
		ok = true
		return
	}
	return
}

// ring is the palace with quarries and glassworks by turns round it.
func ( c *chart ) ring( palace int , around []int ) ( places []commercePlace ) {
	bearing := func( hex int ) float64 {
		at , middle := c.board.Hexes[ hex ] , c.board.Hexes[ palace ]
		return math.Atan2( float64( at.Y - middle.Y ) / 2 , float64( at.X - middle.X ) * math.Sqrt( 3 ) / 2 )
	}
	sort.Slice( around , func( i int , j int ) bool { return bearing( around[ i ] ) < bearing( around[ j ] ) } )
	places = []commercePlace{ { hex: palace , kind: Palace } }
	turn := c.rng.IntN( 2 )
	for i , hex := range around { places = append( places , commercePlace{ hex: hex , kind: []string{ Quarry , Glassworks }[ ( i + turn ) % 2 ] } ) }
	return
}

// tradeDiscs is count discs with one 12 and no 2: the sheet puts its 2 on
// the same hex as the 12 (X-12.1).
func tradeDiscs( count int ) ( list []int ) {
	list = []int{ 12 }
	order := []int{ 8 , 6 , 5 , 9 , 4 , 10 , 3 , 11 }
	for i := 0; len( list ) < count; i++ { list = append( list , order[ i % len( order ) ] ) }
	return
}

// tradeIslets is mapIslets with the scenario's own island as its main one.
func tradeIslets( rng *rand.Rand , seats int ) ( board Board ) {
	plan := commerceFor( seats )
	reach := len( plan.rows ) / 2
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , ScenarioCommerce , 9 , bySeats( seats , 10 , 11 , 14 ) )
		// The middles that leave the whole island on the chart, and of those the
		// ones furthest to one side.
		side := 1 - 2 * rng.IntN( 2 )
		middles , most := []int{} , math.MinInt
		for _ , cell := range c.inner {
			if len( c.within( cell , reach ) ) < 1 + 3 * reach * ( reach + 1 ) { continue }
			x := c.board.Hexes[ cell ].X * side
			if x > most { middles , most = []int{} , x }
			if x == most { middles = append( middles , cell ) }
		}
		main := c.within( c.any( middles ) , reach )
		islets := c.scatter( main , c.inner , bySeats( seats , 7 , 9 , 11 ) , 4 )
		if len( islets ) < 3 || len( flat( islets ) ) < bySeats( seats , 6 , 8 , 9 ) { return }
		places := slices.Clone( plan.places )
		for i := range places { places[ i ].hex = main[ places[ i ].hex ] }
		c.claim( places )
		terrains := plan.deal( rng , false )
		for i , cell := range main {
			hex := &c.board.Hexes[ cell ]
			hex.Region = 1
			if has( plan.deserts , i ) { hex.Terrain = Desert }
			if hex.Terrain == Sea { hex.Terrain , terrains = terrains[ 0 ] , terrains[ 1: ] }
			if plan.set != nil { hex.Number = plan.set[ i ] }
		}
		c.paintIslands( islets , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.plazas( places , main )
		c.board.Start = []int{ 1 }
		ok = ( plan.set != nil || c.numberWith( main , plan.discs ) ) && c.number( flat( islets ) ) && c.harbors( c.board.Start , seaHarborKinds( seats ) , nil ) && c.roomToStart( c.board.Start , 2 )
		return
	} )
	return
}

// within is every inner hex up to reach from cell, in the order of the board.
func ( c *chart ) within( cell int , reach int ) ( cells []int ) {
	for _ , other := range c.inner {
		if c.board.apart( cell , other ) <= reach { cells = append( cells , other ) }
	}
	return
}

// tradeOpen is mapOpen as the sheet's fan (X-12.2): land and water at random
// in a block with six corners, sides of four and five hexes by turns, and a
// commodity hex in every other corner. With five or six seats all sides are
// five, every corner has one, and the palace is in the middle.
func tradeOpen( rng *rand.Rand , seats int ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		base , top , size := 3 , 7 , 48
		if seats > ScenarioSeats { base , top , size = 4 , 8 , 61 }
		c = newChart( rng , seats , ScenarioCommerce , top + 3 , 11 )
		// A hex by how far it is from three sides of a triangle, which always come
		// to the same sum: the block is where each is from 0 to top. It may be
		// turned half round.
		turned := 1 - 2 * rng.IntN( 2 )
		axes := func( cell int , middle int ) ( steps [ 3 ]int ) {
			down := ( c.board.Hexes[ cell ].Y - c.board.Hexes[ middle ].Y ) / 3
			across := ( c.board.Hexes[ cell ].X - c.board.Hexes[ middle ].X - down ) / 2
			steps = [ 3 ]int{ 4 + across * turned , 4 - ( across + down ) * turned , base + down * turned }
			return
		}
		middle , region := -1 , []int{}
		for _ , candidate := range c.inner {
			cells := []int{}
			for _ , cell := range c.inner {
				steps := axes( cell , candidate )
				if slices.Min( steps[ : ] ) >= 0 && slices.Max( steps[ : ] ) <= top { cells = append( cells , cell ) }
			}
			if len( cells ) == size { middle , region = candidate , cells }
		}
		if middle < 0 { return }
		corners := []int{}
		for _ , cell := range region {
			steps := axes( cell , middle )
			if slices.Min( steps[ : ] ) == 0 && slices.Max( steps[ : ] ) == top { corners = append( corners , cell ) }
		}
		places := []commercePlace{}
		if seats > ScenarioSeats {
			places = c.ring( middle , corners )
		} else {
			// Every other corner is the ones where the axes come round in the
			// same order.
			odd := rng.IntN( 2 )
			kinds := []string{ Quarry , Glassworks , Palace }
			rng.Shuffle( len( kinds ) , func( i int , j int ) { kinds[ i ] , kinds[ j ] = kinds[ j ] , kinds[ i ] } )
			for _ , cell := range corners {
				steps := axes( cell , middle )
				if ( steps[ ( slices.Index( steps[ : ] , top ) + 1 ) % 3 ] == 0 ) == ( odd == 0 ) { places = append( places , commercePlace{ hex: cell , kind: kinds[ len( places ) ] } ) }
			}
		}
		c.claim( places )
		cells := []int{}
		for _ , place := range places { cells = append( cells , place.hex ) }
		rest := without( region , cells )
		rng.Shuffle( len( rest ) , func( i int , j int ) { rest[ i ] , rest[ j ] = rest[ j ] , rest[ i ] } )
		cells = append( cells , rest[ :len( region ) * 6 / 10 - len( cells ) ]... )
		islands := c.islands( cells )
		if len( islands ) < 3 { return }
		c.paintIslands( islands , 1 , bySeats( seats , 1 , 2 , 4 ) , bySeats( seats , 0 , 1 , 2 ) )
		c.plazas( places , region )
		all := upTo( len( islands ) )
		ok = c.number( cells ) && c.harbors( all , seaHarborKinds( seats ) , nil ) && c.roomToStart( all , 2 )
		return
	} )
	return
}

// ---- in play -------------------------------------------------------------------

// raiderStarts is the sides the barbarians stand on at the start of a game on
// a sea map: those of T-11.1 on the scenario's own island, and elsewhere one
// about halfway between each two of three commodity hexes on the coast.
func ( state *State ) raiderStarts( plan commercePlan ) ( edges []int ) {
	board := &state.Board
	if state.Options.Sea == "islets" {
		home := []int{}
		for i , hex := range board.Hexes {
			if hex.Region == 1 { home = append( home , i ) }
		}
		for _ , pair := range plan.raiders {
			for i , edge := range board.Edges {
				if has( edge.Hexes , home[ pair[ 0 ] ] ) && has( edge.Hexes , home[ pair[ 1 ] ] ) { edges = append( edges , i ) }
			}
		}
		return
	}
	coast := []Plaza{}
	for _ , plaza := range board.Plazas {
		if len( plaza.Paths ) < 6 { coast = append( coast , plaza ) }
	}
	// Of six, every other one.
	step := len( coast ) / 3
	for k := 0; k < 3; k++ {
		a , b := board.Vertices[ coast[ k * step ].Vertex ] , board.Vertices[ coast[ ( k + 1 ) % 3 * step ].Vertex ]
		best , nearest := -1 , 0
		for i , edge := range board.Edges {
			if !board.roadSide( i ) || len( edge.Hexes ) < 2 || has( edges , i ) { continue }
			from , to := board.Vertices[ edge.A ] , board.Vertices[ edge.B ]
			x , y := from.X + to.X - a.X - b.X , from.Y + to.Y - a.Y - b.Y
			if far := 3 * x * x + y * y; best < 0 || far < nearest { best , nearest = i , far }
		}
		edges = append( edges , best )
	}
	return
}

// piratePlays is whether the game has a pirate to move: the map has one, and
// no barbarians take its place (X-12, X-16).
func ( state *State ) piratePlays() ( result bool ) {
	mode := state.mode()
	result = mode != nil && !mode.no_pirate && !state.commerce() && !state.siege()
	return
}
