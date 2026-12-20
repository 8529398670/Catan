package engine

import (
	math "math"
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
)

// The sea maps. Every game gets a new one: a chart is a block of sea with one
// hex of open water all round it, and each map's function raises its islands
// out of it by growing random shapes inside simple limits. A shape that does
// not work out is thrown away and tried again.

// chart is a board being laid out.
type chart struct {
	board Board
	// The scenario played on the map, "" for none. With Fishing on Catan
	// (fishing_sea.go): missing is the disc of the hex the lake replaced, 0 for
	// none. With Merchant Trains (trains_sea.go): shared is one hex having both
	// the 2 and the 12, as with Rivers of Catan on mapIslets. Drained is that a
	// lake or watering hole took a desert's place. With Rivers of Catan
	// (rivers_sea.go): spread is the groups of terrains that get the 2 and the 12
	// beside another number.
	scenario string
	missing int
	shared  bool
	drained bool
	spread  [][]string
	rng   *rand.Rand
	seats int
	near  [][]int
	// inner is every hex but the outer ring; row and column count from 0.
	inner  []int
	row    []int
	column []int
	at     map[ [ 2 ]int ]int
}

// newChart is open sea, rows deep, alternating width and width + 1 hexes.
func newChart( rng *rand.Rand , seats int , scenario string , rows int , width int ) ( c *chart ) {
	widths := []int{}
	for row := 0; row < rows; row++ { widths = append( widths , width + row % 2 ) }
	c = &chart{ board: buildGrid( widths ) , rng: rng , seats: seats , scenario: scenario , at: map[ [ 2 ]int ]int{} }
	c.board.Robber , c.board.Pirate , c.board.Haven = -1 , -1 , -1
	c.board.Harbors = []Harbor{}
	c.near = c.board.neighbors()
	index := 0
	for row , count := range widths {
		for column := 0; column < count; column++ {
			c.board.Hexes[ index ].Terrain = Sea
			c.row = append( c.row , row )
			c.column = append( c.column , column )
			c.at[ [ 2 ]int{ row , c.board.Hexes[ index ].X } ] = index
			if row > 0 && row < rows - 1 && column > 0 && column < count - 1 { c.inner = append( c.inner , index ) }
			index++
		}
	}
	return
}

// bySeats picks a size for this many seats: up to three, four, or more.
func bySeats( seats int , three int , four int , six int ) ( value int ) {
	value = three
	if seats == 4 { value = four }
	if seats >= 5 { value = six }
	return
}

// retry lays boards out until one works. The limit is never reached in
// practice (TestSeaMaps); the last try is used if it is.
func retry( lay func() ( c *chart , ok bool ) ) ( board Board ) {
	for attempt := 0; attempt < 3000; attempt++ {
		c , ok := lay()
		board = c.board
		if ok { return }
	}
	return
}

func without( list []int , drop []int ) ( rest []int ) {
	for _ , item := range list {
		if !has( drop , item ) { rest = append( rest , item ) }
	}
	return
}

func ( c *chart ) any( list []int ) ( value int ) {
	value = list[ c.rng.IntN( len( list ) ) ]
	return
}

// shore is the hexes next to cells and not among them.
func ( c *chart ) shore( cells []int ) ( list []int ) {
	for _ , cell := range cells {
		for _ , next := range c.near[ cell ] {
			if !has( cells , next ) && !has( list , next ) { list = append( list , next ) }
		}
	}
	return
}

// grow is a shape of up to size hexes from start, kept to allowed. Hexes
// already mostly surrounded are likelier to join, which keeps it rounded.
func ( c *chart ) grow( start int , size int , allowed []int ) ( cells []int ) {
	cells = []int{ start }
	for len( cells ) < size {
		total := 0
		options := []int{}
		weights := []int{}
		for _ , next := range c.shore( cells ) {
			if !has( allowed , next ) { continue }
			touching := 0
			for _ , other := range c.near[ next ] {
				if has( cells , other ) { touching++ }
			}
			options = append( options , next )
			weights = append( weights , touching * touching )
			total += touching * touching
		}
		if total == 0 { return }
		pick := c.rng.IntN( total )
		for i , weight := range weights {
			if pick < weight {
				cells = append( cells , options[ i ] )
				break
			}
			pick -= weight
		}
	}
	return
}

// landlocked is whether a hex has land on all its sides.
func ( c *chart ) landlocked( cell int ) ( result bool ) {
	result = len( c.near[ cell ] ) == 6 && !slices.ContainsFunc( c.near[ cell ] , func( next int ) bool { return !c.board.Hexes[ next ].land() } )
	return
}

// fromSide is the count inner hexes nearest one side: -1 left, 1 right.
func ( c *chart ) fromSide( side int , count int ) ( list []int ) {
	list = append( list , c.inner... )
	sort.SliceStable( list , func( i int , j int ) bool { return c.board.Hexes[ list[ i ] ].X * side > c.board.Hexes[ list[ j ] ].X * side } )
	list = list[ :min( count , len( list ) ) ]
	return
}

// scatter puts small islands of up to largest hexes in the open water left
// in free, none touching another or the land already in taken.
func ( c *chart ) scatter( taken []int , free []int , target int , largest int ) ( islands [][]int ) {
	free = without( without( free , taken ) , c.shore( taken ) )
	for count := 0; count < target && len( free ) > 0; {
		size := min( 1 + c.rng.IntN( largest ) , target - count )
		island := c.grow( c.any( free ) , size , free )
		islands = append( islands , island )
		count += len( island )
		free = without( without( free , island ) , c.shore( island ) )
	}
	return
}

// islands is cells by the island each is on.
func ( c *chart ) islands( cells []int ) ( list [][]int ) {
	for left := append( []int{} , cells... ); len( left ) > 0; {
		island := c.grow( left[ 0 ] , len( left ) , left )
		list = append( list , island )
		left = without( left , island )
	}
	return
}

func flat( groups [][]int ) ( cells []int ) {
	for _ , group := range groups { cells = append( cells , group... ) }
	return
}

// ---- what goes on the land -------------------------------------------------

// terrainMix is count terrains, the five resources as even as they come, with
// this much gold and desert among them, shuffled.
func terrainMix( rng *rand.Rand , count int , gold int , desert int ) ( mix []string ) {
	kinds := []string{ Forest , Pasture , Fields , Hills , Mountains }
	rng.Shuffle( len( kinds ) , func( i int , j int ) { kinds[ i ] , kinds[ j ] = kinds[ j ] , kinds[ i ] } )
	for i := 0; i < count; i++ {
		switch {
		case i < gold: mix = append( mix , GoldField )
		case i < gold + desert: mix = append( mix , Desert )
		default: mix = append( mix , kinds[ i % len( kinds ) ] )
		}
	}
	rng.Shuffle( len( mix ) , func( i int , j int ) { mix[ i ] , mix[ j ] = mix[ j ] , mix[ i ] } )
	return
}

// paint turns cells into land, as one region. Commodity hexes keep their
// terrain.
func ( c *chart ) paint( cells []int , region int , gold int , desert int ) {
	plain := []int{}
	for _ , cell := range cells {
		c.board.Hexes[ cell ].Region = region
		if !commodityHex( c.board.Hexes[ cell ].Terrain ) { plain = append( plain , cell ) }
	}
	cells = plain
	for i , terrain := range terrainMix( c.rng , len( cells ) , gold , desert ) {
		c.board.Hexes[ cells[ i ] ].Terrain = terrain
	}
}

// paintIslands paints several islands from one mix, numbering their regions
// from first.
func ( c *chart ) paintIslands( islands [][]int , first int , gold int , desert int ) {
	cells := flat( islands )
	c.paint( cells , 0 , gold , desert )
	for i , island := range islands {
		for _ , cell := range island { c.board.Hexes[ cell ].Region = first + i }
	}
}

// discs is count number discs in the base game's proportions.
func discs( count int ) ( list []int ) {
	base := standardLayout.numbers
	held := map[ int ]int{}
	for _ , number := range base { held[ number ]++ }
	given := map[ int ]int{}
	// A 12 always, as it is where the bandit starts on a map with no desert.
	order := []int{ 12 , 8 , 6 , 5 , 9 , 4 , 10 , 3 , 11 , 2 }
	for len( list ) < count {
		best , most := order[ 0 ] , -1 << 30
		for _ , number := range order {
			short := held[ number ] * ( len( list ) + 1 ) - given[ number ] * len( base )
			if len( list ) == 0 && number != 12 { continue }
			if short > most { best , most = number , short }
		}
		given[ best ]++
		list = append( list , best )
	}
	return
}

func red( number int ) ( result bool ) {
	result = number == 6 || number == 8
	return
}

// number deals discs onto cells (deserts, a lake, watering holes, swamps and
// commodity hexes get none): no 6 or 8 beside another or on gold, and as few equal
// neighbors as a good many shuffles find.
func ( c *chart ) number( cells []int ) ( ok bool ) {
	land := []int{}
	for _ , cell := range cells {
		if terrain := c.board.Hexes[ cell ].Terrain; terrain != Desert && terrain != Lake && terrain != WateringHole && terrain != Swamp && !commodityHex( terrain ) { land = append( land , cell ) }
	}
	if len( c.spread ) > 0 && c.board.onRiver( cells ) {
		ok = c.numberRivers( land , c.spread )
		return
	}
	// The 2 of a hex that became a watering hole joins a 12 (X-14), and so does
	// the one the rivers leave no room for (T-8.1).
	if c.shared && slices.ContainsFunc( cells , func( cell int ) bool { return c.board.Hexes[ cell ].Terrain == WateringHole || c.board.Hexes[ cell ].River } ) {
		ok = c.numberShared( land , len( land ) )
		return
	}
	ok = c.numberWith( land , c.discsFor( cells , len( land ) ) )
	return
}

// numberMain numbers the main island of mapDivide: with commodity hexes on it
// one hex has both the 2 and the 12 (X-12.1).
func ( c *chart ) numberMain( cells []int , markets int ) ( ok bool ) {
	if !c.trading() { return c.numberHome( cells , beltDiscs ) }
	ok = c.numberShared( cells , len( cells ) - markets )
	return
}

// numberShared deals count discs with no 2 among them, which goes on the hex
// with the 12.
func ( c *chart ) numberShared( cells []int , count int ) ( ok bool ) {
	ok = c.numberWith( cells , tradeDiscs( count ) )
	for _ , cell := range cells {
		if c.board.Hexes[ cell ].Number == 12 { c.board.Hexes[ cell ].Second = 2 }
	}
	return
}

// numberWith deals these discs, one to each of land that has a number to get.
func ( c *chart ) numberWith( cells []int , numbers []int ) ( ok bool ) {
	land := slices.DeleteFunc( slices.Clone( cells ) , func( cell int ) bool { return commodityHex( c.board.Hexes[ cell ].Terrain ) } )
	hot , mild := []int{} , []int{}
	for _ , number := range numbers {
		if red( number ) { hot = append( hot , number ) } else { mild = append( mild , number ) }
	}
	for attempt := 0; attempt < 60 && !ok; attempt++ {
		c.rng.Shuffle( len( land ) , func( i int , j int ) { land[ i ] , land[ j ] = land[ j ] , land[ i ] } )
		for _ , cell := range land { c.board.Hexes[ cell ].Number = 0 }
		placed := 0
		for _ , cell := range land {
			if placed == len( hot ) { break }
			free := c.board.Hexes[ cell ].Terrain != GoldField
			for _ , next := range c.near[ cell ] {
				if red( c.board.Hexes[ next ].Number ) { free = false }
			}
			if free {
				c.board.Hexes[ cell ].Number = hot[ placed ]
				placed++
			}
		}
		ok = placed == len( hot )
	}
	if !ok { return }
	rest := []int{}
	for _ , cell := range land {
		if c.board.Hexes[ cell ].Number == 0 { rest = append( rest , cell ) }
	}
	best := append( []int{} , mild... )
	fewest := -1
	for attempt := 0; attempt < 200 && fewest != 0; attempt++ {
		c.rng.Shuffle( len( mild ) , func( i int , j int ) { mild[ i ] , mild[ j ] = mild[ j ] , mild[ i ] } )
		for i , cell := range rest { c.board.Hexes[ cell ].Number = mild[ i ] }
		equal := 0
		for _ , cell := range rest {
			for _ , next := range c.near[ cell ] {
				if c.board.Hexes[ next ].Number == c.board.Hexes[ cell ].Number { equal++ }
			}
		}
		if fewest < 0 || equal < fewest {
			fewest = equal
			copy( best , mild )
		}
	}
	for i , cell := range rest { c.board.Hexes[ cell ].Number = best[ i ] }
	return
}

// seaHarborKinds is the harbors a map for this many seats has.
func seaHarborKinds( seats int ) ( kinds []int ) {
	if seats >= 5 { kinds = largeLayout.harbors } else { kinds = standardLayout.harbors }
	return
}

// coast is the edges between land in these regions and the sea, in order
// round each shore.
func ( c *chart ) coast( regions []int ) ( edges []int ) {
	board := &c.board
	shore := func( edge int ) bool {
		land , sea := false , false
		for _ , hex := range board.Edges[ edge ].Hexes {
			if board.Hexes[ hex ].Terrain == Sea { sea = true }
			if board.Hexes[ hex ].land() && has( regions , board.Hexes[ hex ].Region ) { land = true }
		}
		return land && sea
	}
	seen := map[ int ]bool{}
	for first := range board.Edges {
		if seen[ first ] || !shore( first ) { continue }
		for edge , at := first , board.Edges[ first ].B; edge >= 0; {
			seen[ edge ] = true
			edges = append( edges , edge )
			next := -1
			for _ , other := range board.Vertices[ at ].Edges {
				if !seen[ other ] && shore( other ) { next = other }
			}
			if next >= 0 { at = board.Edges[ next ].other( at ) }
			edge = next
		}
	}
	return
}

// harbors spaces these harbors round the shores of regions: never two on
// neighboring corners' edges or facing the same sea hex, and none on an edge
// in skip.
func ( c *chart ) harbors( regions []int , kinds []int , skip func( edge int ) bool ) ( ok bool ) {
	edges := c.coast( regions )
	order := append( []int{} , kinds... )
	c.rng.Shuffle( len( order ) , func( i int , j int ) { order[ i ] , order[ j ] = order[ j ] , order[ i ] } )
	start := c.rng.Float64()
	faced := []int{}
	for k , resource := range order {
		for step := range edges {
			edge := edges[ ( int( ( float64( k ) + start ) * float64( len( edges ) ) / float64( len( order ) ) ) + step ) % len( edges ) ]
			sea := c.board.seaOf( edge )
			if has( faced , sea ) || !c.board.harborFits( edge ) || ( skip != nil && skip( edge ) ) { continue }
			faced = append( faced , sea )
			c.board.addHarbor( edge , resource )
			break
		}
	}
	ok = len( c.board.Harbors ) == len( order )
	return
}

// seaOf is the sea hex beside an edge, or -1.
func ( board *Board ) seaOf( edge int ) ( result int ) {
	result = -1
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Terrain == Sea { result = hex }
	}
	return
}

// harborFits is whether edge is coast with no harbor sharing a corner, and no
// fishing ground in its water.
func ( board *Board ) harborFits( edge int ) ( result bool ) {
	e := board.Edges[ edge ]
	sea := board.seaOf( edge )
	result = sea >= 0 && !board.fished( sea ) && board.roadSide( edge ) && board.Vertices[ e.A ].Harbor < 0 && board.Vertices[ e.B ].Harbor < 0
	return
}

// addHarbor puts a harbor in the sea beside edge, close to the shore so the
// middle of its sea hex stays free for the pirate.
func ( board *Board ) addHarbor( edge_index int , resource int ) {
	edge := board.Edges[ edge_index ]
	sea := board.Hexes[ board.seaOf( edge_index ) ]
	a , b := board.Vertices[ edge.A ] , board.Vertices[ edge.B ]
	middle_x , middle_y := float64( a.X + b.X ) / 2 , float64( a.Y + b.Y ) / 2
	index := len( board.Harbors )
	board.Harbors = append( board.Harbors , Harbor{
		Resource: resource , Edge: edge_index ,
		X: middle_x + ( float64( sea.X ) - middle_x ) * 0.6 , Y: middle_y + ( float64( sea.Y ) - middle_y ) * 0.6 ,
	} )
	board.Vertices[ edge.A ].Harbor = index
	board.Vertices[ edge.B ].Harbor = index
}

// blockers stands the bandit on a desert of regions, or failing that on a swamp
// or on their 12, and the pirate on open water away from the harbors and fishing grounds.
// A bandit whose desert became a lake or a watering hole starts off the board
// (T-7.1, T-9.1), and with Merchant Trains it never starts on a 12. With Traders
// & Barbarians there is neither (X-12), nor with Barbarian Attack (X-16).
func ( c *chart ) blockers( regions []int ) {
	if c.trading() || c.besieged() { return }
	deserts , swamps , twelves := []int{} , []int{} , []int{}
	for i , hex := range c.board.Hexes {
		if hex.Terrain == Desert { deserts = append( deserts , i ) }
		if hex.Terrain == Swamp { swamps = append( swamps , i ) }
		if hex.Number == 12 && has( regions , hex.Region ) { twelves = append( twelves , i ) }
	}
	if len( deserts ) > 0 {
		c.board.Robber = c.any( deserts )
	} else if len( swamps ) > 0 {
		c.board.Robber = c.any( swamps )
	} else if len( twelves ) > 0 && !c.drained && c.scenario != ScenarioTrains {
		c.board.Robber = c.any( twelves )
	}
	faced := []int{}
	for _ , harbor := range c.board.Harbors { faced = append( faced , c.board.seaOf( harbor.Edge ) ) }
	for i := range c.board.Hexes {
		if c.board.fished( i ) { faced = append( faced , i ) }
	}
	open := []int{}
	for i , hex := range c.board.Hexes {
		if hex.Terrain != Sea || has( faced , i ) { continue }
		clear := true
		for _ , next := range c.near[ i ] {
			if c.board.Hexes[ next ].Terrain != Sea { clear = false }
		}
		if clear { open = append( open , i ) }
	}
	if len( open ) == 0 { open = without( c.seas() , faced ) }
	c.board.Pirate = c.any( open )
}

func ( c *chart ) seas() ( list []int ) {
	for i , hex := range c.board.Hexes {
		if hex.Terrain == Sea { list = append( list , i ) }
	}
	return
}

// roomToStart is whether enough corners of the starting islands are far
// enough apart for everybody's first settlements, with a few to spare.
func ( c *chart ) roomToStart( regions []int , settlements int ) ( result bool ) {
	board := &c.board
	closed := map[ int ]bool{}
	count := 0
	for v := range board.Vertices {
		if closed[ v ] || board.touches( v , Fog ) || board.closedCorner( v ) { continue }
		fine := false
		for _ , region := range board.regions( v ) {
			if has( regions , region ) { fine = true }
		}
		if !fine { continue }
		count++
		for _ , edge := range board.Vertices[ v ].Edges { closed[ board.Edges[ edge ].other( v ) ] = true }
	}
	result = count >= c.seats * settlements + c.seats + 2
	return
}

func upTo( count int ) ( list []int ) {
	for i := 1; i <= count; i++ { list = append( list , i ) }
	return
}

// ---- the maps ---------------------------------------------------------------

func seaWidth( seats int ) ( width int ) {
	width = bySeats( seats , 7 , 8 , 10 )
	return
}

// mapIslets is one main island to one side and small ones across the water.
func mapIslets( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	if scenario == ScenarioCommerce { return tradeIslets( rng , seats ) }
	if scenario == ScenarioBarbarians { return siegeIslets( rng , seats ) }
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		size := bySeats( seats , 14 , 19 , 28 )
		side := 1 - 2 * rng.IntN( 2 )
		region := c.fromSide( side , size * 5 / 4 )
		main := c.grow( c.any( region ) , size , region )
		islets := c.scatter( main , c.inner , bySeats( seats , 7 , 9 , 11 ) , 4 )
		if len( main ) < size || len( islets ) < 3 || len( flat( islets ) ) < bySeats( seats , 6 , 8 , 9 ) { return }
		desert := 0
		if seats >= 4 { desert = 1 }
		c.paint( main , 1 , 0 , desert )
		c.paintIslands( islets , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.board.Start = []int{ 1 }
		c.shared = scenario == ScenarioRivers && seats <= ScenarioSeats
		ok = c.rivers( c.riverReaches( main , main ) , main , isletsRiverDrop ) && c.lake( main , 2 ) && c.holes( main , true ) && c.number( main ) && c.number( flat( islets ) ) && c.grounds( c.board.Start , nil , 0 ) && c.harbors( c.board.Start , seaHarborKinds( seats ) , nil ) && c.roomToStart( c.board.Start , 2 )
		c.blockers( c.board.Start )
		return
	} )
	return
}

// mapArchipelago is several islands of a size, settled from anywhere.
func mapArchipelago( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		count , target := bySeats( seats , 4 , 4 , 6 ) , bySeats( seats , 18 , 22 , 31 )
		islands := make( [][]int , 0 , count )
		free := append( []int{} , c.inner... )
		for i := 0; i < count && len( free ) > 0; i++ {
			island := c.grow( c.any( free ) , target / count + rng.IntN( 3 ) , free )
			islands = append( islands , island )
			free = without( without( free , island ) , c.shore( island ) )
		}
		for _ , island := range islands {
			if len( island ) < 3 { return }
		}
		cells := flat( islands )
		if len( islands ) < count || len( cells ) < target { return }
		c.paintIslands( islands , 1 , 0 , 0 )
		ok = c.holes( cells , false ) && c.number( cells ) && c.groundsBySize( islands ) && c.harbors( upTo( count ) , seaHarborKinds( seats ) , nil ) && c.roomToStart( upTo( count ) , 2 )
		c.blockers( upTo( count ) )
		// The pirate waits for the first 7 or knight (X-14.1).
		if scenario == ScenarioTrains { c.board.Pirate = -1 }
		return
	} )
	return
}

// mapOpen is land thrown into the sea anyhow.
func mapOpen( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	if scenario == ScenarioCommerce { return tradeOpen( rng , seats ) }
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		target := len( c.inner ) * 11 / 20
		// The rivers come first, and the rest of the land falls round them. Their
		// swamps take the place of sea (X-15.4).
		courses , wet := [][]riverHex{} , []int{}
		var skip func( edge int ) bool
		if scenario == ScenarioRivers {
			if courses , ok = c.plot( c.rimReaches() ); !ok { return }
			for _ , course := range courses { wet = append( wet , c.cellsOf( course )... ) }
			target += 2
			skip = func( edge int ) bool { return c.board.onRiver( c.board.Edges[ edge ].Hexes ) }
			ok = false
		}
		cells := without( c.inner , wet )
		rng.Shuffle( len( cells ) , func( i int , j int ) { cells[ i ] , cells[ j ] = cells[ j ] , cells[ i ] } )
		cells = append( wet , cells... )[ :target ]
		islands := c.islands( cells )
		if len( islands ) < 3 { return }
		c.paintIslands( islands , 1 , bySeats( seats , 1 , 2 , 4 ) , bySeats( seats , 0 , 1 , 2 ) )
		if len( courses ) > 0 { c.flow( courses , cells , beltRiverDrop ) }
		ok = c.holes( cells , false ) && c.number( cells ) && c.harbors( upTo( len( islands ) ) , seaHarborKinds( seats ) , skip ) && c.grounds( upTo( len( islands ) ) , nil , 0 ) && c.roomToStart( upTo( len( islands ) ) , 2 )
		// The bandit and the pirate wait off the board until somebody sends
		// for them.
		return
	} )
	return
}

// mapDivide is an island cut by a wall of desert, with a strip of good land
// behind it, and small islands off the other shore.
func mapDivide( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		// With Traders & Barbarians the commodity hexes take some of the main
		// island, so it is bigger (X-12.1).
		width , more := seaWidth( seats ) , 0
		if scenario == ScenarioCommerce { width , more = width + bySeats( seats , 1 , 1 , 2 ) , bySeats( seats , 2 , 2 , 7 ) }
		c = newChart( rng , seats , scenario , 9 , width )
		length := bySeats( seats , 3 , 3 , 4 )
		side := 1 - 2 * rng.IntN( 2 )
		top := 1 + rng.IntN( 7 - length + 1 )
		strip , waste := []int{} , []int{}
		for row := top; row < top + length; row++ {
			line := []int{}
			for _ , cell := range c.inner {
				if c.row[ cell ] == row { line = append( line , cell ) }
			}
			if side > 0 { strip , waste = append( strip , line[ len( line ) - 1 ] ) , append( waste , line[ len( line ) - 2 ] ) }
			if side < 0 { strip , waste = append( strip , line[ 0 ] ) , append( waste , line[ 1 ] ) }
		}
		kept := append( append( []int{} , strip... ) , c.shore( strip )... )
		size := bySeats( seats , 14 , 18 , 26 ) + more
		region := without( c.fromSide( side , size * 5 / 4 + len( kept ) ) , kept )
		starts := []int{}
		for _ , cell := range c.shore( waste ) {
			if has( region , cell ) { starts = append( starts , cell ) }
		}
		if len( starts ) == 0 { return }
		main := c.grow( c.any( starts ) , size , region )
		taken := append( append( append( []int{} , main... ) , waste... ) , strip... )
		islets := c.scatter( taken , c.inner , bySeats( seats , 5 , 7 , 9 ) , 3 )
		if len( main ) < size || len( islets ) < 2 || len( flat( islets ) ) < bySeats( seats , 4 , 5 , 7 ) { return }
		places , found := []commercePlace{} , true
		if c.trading() { places , found = c.markets( main , taken ) }
		if !found { return }
		c.claim( places )
		c.paint( main , 1 , 0 , 0 )
		c.paint( waste , 0 , 0 , len( waste ) )
		c.paintIslands( append( [][]int{ strip } , islets... ) , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.plazas( places , taken )
		c.board.Start = []int{ 1 }
		ok = c.rivers( c.beltReaches( main , waste , strip ) , main , beltRiverDrop ) && c.beltCastles( main , waste ) && c.lake( main , 2 ) && c.holes( main , true ) && c.numberMain( main , len( places ) ) && c.number( append( flat( islets ) , strip... ) ) && c.grounds( c.board.Start , upTo( len( islets ) + 2 )[ 1: ] , 3 ) && c.harbors( c.board.Start , seaHarborKinds( seats ) , nil ) && c.roomToStart( c.board.Start , 2 )
		c.blockers( c.board.Start )
		return
	} )
	return
}

// mapMist is an island at each end and a bank of fog between them.
func mapMist( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		angle := ( rng.Float64() - 0.5 ) * math.Pi / 2.5
		along := func( cell int ) float64 {
			hex := c.board.Hexes[ cell ]
			return float64( hex.X ) * math.Sqrt( 3 ) * math.Cos( angle ) + float64( hex.Y ) * math.Sin( angle )
		}
		order := append( []int{} , c.inner... )
		sort.SliceStable( order , func( i int , j int ) bool { return along( order[ i ] ) < along( order[ j ] ) } )
		bank := bySeats( seats , 12 , 14 , 19 )
		first := ( len( order ) - bank ) / 2
		size := bySeats( seats , 8 , 10 , 14 )
		west := c.grow( order[ rng.IntN( 4 ) ] , size , order[ :first ] )
		east := c.grow( order[ len( order ) - 1 - rng.IntN( 4 ) ] , size , order[ first + bank: ] )
		if len( west ) < size || len( east ) < size { return }
		for _ , cell := range order[ first : first + bank ] { c.board.Hexes[ cell ].Terrain = Fog }
		c.paintIslands( [][]int{ west , east } , 1 , 0 , 0 )
		both , banks := append( append( []int{} , west... ) , east... ) , [][]int{ west , east }
		// One river on each island (X-15.1).
		rng.Shuffle( 2 , func( i int , j int ) { banks[ i ] , banks[ j ] = banks[ j ] , banks[ i ] } )
		c.spread = [][]string{ { Mountains } , { Fields } }
		ok = c.rivers( c.riverReaches( banks[ 0 ] , banks[ 1 ] ) , both , mistRiverDrop ) && c.mistCastles( banks ) && c.numberHome( both , jointDiscs ) && c.grounds( []int{ 1 } , []int{ 2 } , 2 ) && c.harbors( []int{ 1 , 2 } , seaHarborKinds( seats ) , nil ) && c.roomToStart( []int{ 1 , 2 } , 2 )
		c.blockers( []int{ 1 , 2 } )
		return
	} )
	return
}
