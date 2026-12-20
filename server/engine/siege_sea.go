package engine

import (
	math "math"
	rand "math/rand/v2"
	slices "slices"
)

// Barbarian Attack on a sea map (docs/spec/06-combinations.md, X-16). The home
// island, or on mapMist both of them, has a castle: barbarians land on its
// numbered coast only, wherever the building went up, and knights never leave
// it. A ship may go along a conquered hex, but a line of ships that does not
// reach an unconquered building of its owner's neither grows nor moves. There
// is neither bandit nor pirate.

// siegeShore is how the barbarians land on one map.
type siegeShore struct {
	// camps is whether each coastal 2 and 12 starts with a barbarian.
	camps bool
	// full is whether the attack goes on until three have landed on three
	// different hexes, instead of rolling three times (X-16.2).
	full bool
	// every is the numbers that land one on each hex that has them. Any other
	// goes to the hex with the fewest.
	every []int
	// points is what the scenario adds to the map's own.
	points int
}

// siegeShores is the maps the scenario goes with. On islets, where the home
// island is the scenario's own, barbarians land as they do there (T-10.3).
var siegeShores = map[ string ]siegeShore{
	"islets":    { camps: true } ,
	"mist":      { full: true } ,
	"divide":    { camps: true } ,
	"castaways": { camps: true , every: siegeCamps } ,
	"corsairs":  { full: true , points: 2 } ,
	"works":     { full: true , points: 2 } ,
}

// besieged is whether the chart is for Barbarian Attack.
func ( c *chart ) besieged() ( result bool ) {
	result = c.scenario == ScenarioBarbarians
	return
}

// ---- laying it out -------------------------------------------------------------

// siegeIslets is mapIslets with the scenario's own island as its main one
// (X-16.1).
func siegeIslets( rng *rand.Rand , seats int ) ( board Board ) {
	plan := siegeFor( seats )
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , ScenarioBarbarians , 9 , bySeats( seats , 10 , 11 , 14 ) )
		island := NewSiegeBoard( rng , seats )
		main := c.stamp( island.Hexes , 1 - 2 * rng.IntN( 2 ) )
		if main == nil { return }
		islets := c.scatter( main , c.inner , bySeats( seats , 7 , 9 , 11 ) , 4 )
		if len( islets ) < 3 || len( flat( islets ) ) < bySeats( seats , 6 , 8 , 9 ) { return }
		for i , cell := range main {
			hex := &c.board.Hexes[ cell ]
			hex.Terrain , hex.Number , hex.Region = island.Hexes[ i ].Terrain , island.Hexes[ i ].Number , 1
		}
		c.paintIslands( islets , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.board.Start = []int{ 1 }
		ok = c.number( flat( islets ) ) && c.harbors( c.board.Start , plan.size.harbors , nil ) && c.roomToStart( c.board.Start , 2 )
		return
	} )
	return
}

// stamp is where the hexes of another board fall on the chart, all of them on
// inner hexes and as far to one side as they go; nil when they do not fit.
func ( c *chart ) stamp( hexes []Hex , side int ) ( cells []int ) {
	most := math.MinInt
	for _ , corner := range c.inner {
		across , down := c.board.Hexes[ corner ].X - hexes[ 0 ].X , c.board.Hexes[ corner ].Y - hexes[ 0 ].Y
		found := []int{}
		for _ , hex := range hexes {
			at := slices.IndexFunc( c.board.Hexes , func( other Hex ) bool { return other.X == hex.X + across && other.Y == hex.Y + down } )
			if !has( c.inner , at ) { break }
			found = append( found , at )
		}
		if x := c.board.Hexes[ corner ].X * side; len( found ) == len( hexes ) && x > most { cells , most = found , x }
	}
	return
}

// castles puts the castles among cells, as near their middle as they go, or
// with five and six seats two as near the middles of the left and right halves
// (T-12.6). Each takes the place of a hex of drop. Without Barbarian Attack it
// does nothing, like the rest of these.
func ( c *chart ) castles( cells []int , drop string ) ( ok bool ) {
	if !c.besieged() { return true }
	spots := []float64{ 0.5 }
	if c.seats > ScenarioSeats { spots = []float64{ 0.25 , 0.75 } }
	ok = c.plant( cells , CastleHex , drop , spots )
	return
}

// plant puts terrain on the hexes of cells nearest these spots, each a share of
// the way from their left to their right. What was there moves to where a hex
// of drop was, or the commonest resource when there is none.
func ( c *chart ) plant( cells []int , terrain string , drop string , spots []float64 ) ( ok bool ) {
	left , right , middle := math.Inf( 1 ) , math.Inf( -1 ) , 0.0
	for _ , cell := range cells {
		x , y := c.place( cell )
		left , right , middle = min( left , x ) , max( right , x ) , middle + y / float64( len( cells ) )
	}
	for _ , spot := range spots {
		best , nearest := -1 , 0.0
		for _ , cell := range cells {
			if _ , resource := terrainResource[ c.board.Hexes[ cell ].Terrain ]; !resource { continue }
			x , y := c.place( cell )
			if away := math.Hypot( x - left - ( right - left ) * spot , y - middle ); best < 0 || away < nearest { best , nearest = cell , away }
		}
		if best < 0 { return }
		terrains := []string{}
		for _ , cell := range cells { terrains = append( terrains , c.board.Hexes[ cell ].Terrain ) }
		given := slices.Index( terrains , drop )
		if given < 0 { given = slices.Index( terrains , commonest( terrains ) ) }
		c.board.Hexes[ cells[ given ] ].Terrain = c.board.Hexes[ best ].Terrain
		c.board.Hexes[ best ].Terrain = terrain
	}
	ok = true
	return
}

// mistCastles gives each starting island a castle, in place of a hills hex
// (X-16.2).
func ( c *chart ) mistCastles( banks [][]int ) ( ok bool ) {
	if !c.besieged() { return true }
	// Both are home, where the knights and the landings stay.
	c.board.Start , ok = []int{ 1 , 2 } , true
	for _ , bank := range banks { ok = c.plant( bank , CastleHex , Hills , []float64{ 0.5 } ) && ok }
	return
}

// islandDesert is X-16.4: a desert beside the middle of the home island, in
// place of a mountains hex.
func ( c *chart ) islandDesert( cells []int ) ( ok bool ) {
	if !c.besieged() { return true }
	spot := 0.7
	if c.seats > ScenarioSeats { spot = 0.5 }
	ok = c.plant( cells , Desert , Mountains , []float64{ spot } )
	return
}

// beltCastles is X-16.3: the castle takes the place of the desert at one end of
// the belt, and with five and six seats two do, one at each end.
func ( c *chart ) beltCastles( main []int , waste []int ) ( ok bool ) {
	if !c.besieged() { return true }
	ends := []int{ waste[ 0 ] , waste[ len( waste ) - 1 ] }
	c.rng.Shuffle( 2 , func( i int , j int ) { ends[ i ] , ends[ j ] = ends[ j ] , ends[ i ] } )
	if c.seats <= ScenarioSeats { ends = ends[ :1 ] }
	for _ , cell := range ends {
		if !slices.ContainsFunc( c.near[ cell ] , func( next int ) bool { return has( main , next ) } ) { return }
		c.board.Hexes[ cell ].Terrain = CastleHex
	}
	ok = true
	return
}

// What the numbers on a besieged coast are dealt from: the first ones once, then
// the second over and over. Where shared is set the 2 and the 12 are one hex's.
type siegeDiscs struct {
	shared bool
	first  []int
	again  []int
}

var (
	// beltDiscs is X-16.3, every number once on the coast.
	beltDiscs = siegeDiscs{ first: []int{ 2 , 12 , 3 , 11 , 4 , 10 , 5 , 9 , 6 , 8 } , again: []int{ 4 , 10 , 5 , 9 , 3 , 11 , 6 , 8 } }
	// shoreDiscs is X-16.4, the 2 and the 12 twice.
	shoreDiscs = siegeDiscs{ first: []int{ 2 , 12 , 2 , 12 , 3 , 11 , 4 , 10 , 5 , 9 , 6 , 8 } , again: []int{ 4 , 10 , 5 , 9 , 3 , 11 , 6 , 8 } }
	// jointDiscs is X-16.2, X-16.5 and X-16.6: the 12 joins the 2.
	jointDiscs = siegeDiscs{ shared: true , first: []int{ 2 , 3 , 11 , 4 , 10 , 5 , 9 , 6 , 8 } , again: []int{ 4 , 10 , 5 , 9 , 3 , 11 , 6 , 8 } }
)

// siegeInner is the numbers of the hexes off the coast, over and over.
var siegeInner = []int{ 5 , 9 , 4 , 10 , 6 , 8 , 3 , 11 }

// numberHome numbers the home island: as number does, or with Barbarian Attack
// from these discs, the coast apart from the rest. No 6 or 8 is beside another
// or on gold, and as few equal neighbors are left as many shuffles find.
func ( c *chart ) numberHome( cells []int , discs siegeDiscs ) ( ok bool ) {
	if !c.besieged() { return c.number( cells ) }
	coast , inner := []int{} , []int{}
	for _ , cell := range cells {
		if !c.board.Hexes[ cell ].numbered() { continue }
		if c.board.ashore( cell ) { coast = append( coast , cell ) } else { inner = append( inner , cell ) }
	}
	deal := func( count int , first []int , again []int ) ( list []int ) {
		list = append( list , first[ :min( count , len( first ) ) ]... )
		for i := 0; len( list ) < count; i++ { list = append( list , again[ i % len( again ) ] ) }
		return
	}
	land := append( slices.Clone( coast ) , inner... )
	outside , inside := deal( len( coast ) , discs.first , discs.again ) , deal( len( inner ) , nil , siegeInner )
	best , fewest := []int{} , -1
	for attempt := 0; attempt < 400 && fewest != 0; attempt++ {
		for _ , list := range [][]int{ outside , inside } { c.rng.Shuffle( len( list ) , func( i int , j int ) { list[ i ] , list[ j ] = list[ j ] , list[ i ] } ) }
		numbers := append( slices.Clone( outside ) , inside... )
		for i , cell := range land { c.board.Hexes[ cell ].Number = numbers[ i ] }
		equal , fits := 0 , true
		for _ , cell := range land {
			hex := c.board.Hexes[ cell ]
			if red( hex.Number ) && hex.Terrain == GoldField { fits = false }
			for _ , next := range c.near[ cell ] {
				other := c.board.Hexes[ next ].Number
				if red( hex.Number ) && red( other ) { fits = false }
				if hex.Number == other { equal++ }
			}
		}
		if fits && ( fewest < 0 || equal < fewest ) { best , fewest = numbers , equal }
	}
	if fewest < 0 { return }
	for i , cell := range land {
		c.board.Hexes[ cell ].Number = best[ i ]
		if discs.shared && best[ i ] == 2 { c.board.Hexes[ cell ].Second = 12 }
	}
	ok = true
	return
}

// numbered is whether this land gets a number disc.
func ( hex Hex ) numbered() ( result bool ) {
	_ , resource := terrainResource[ hex.Terrain ]
	result = resource || hex.Terrain == GoldField
	return
}

// ashore is whether hex has the sea, or the fog, on a side.
func ( board *Board ) ashore( hex int ) ( result bool ) {
	for side := 0; side < 6; side++ {
		next := board.across( hex , side )
		if next < 0 || !board.Hexes[ next ].land() { result = true }
	}
	return
}

// homeCoast is the coastal hexes of the home islands with a number, clockwise
// round each from its castle, in the order they are checked at the end of a
// turn.
func ( board *Board ) homeCoast() ( coast []int ) {
	coast = []int{}
	for _ , region := range board.Start {
		cells , castle := []int{} , -1
		x , y := 0.0 , 0.0
		for i , hex := range board.Hexes {
			if hex.Terrain == CastleHex && ( castle < 0 || hex.Region == region ) { castle = i }
			if hex.Region != region { continue }
			x , y = x + float64( hex.X ) , y + float64( hex.Y )
			cells = append( cells , i )
		}
		count := float64( len( cells ) )
		bearing := func( hex int ) float64 {
			at := board.Hexes[ hex ]
			return math.Atan2( ( float64( at.Y ) - y / count ) / 3 * math.Sqrt( 3 ) , float64( at.X ) - x / count )
		}
		along := func( hex int ) float64 { return math.Mod( bearing( hex ) - bearing( castle ) + 2 * math.Pi , 2 * math.Pi ) }
		list := slices.DeleteFunc( cells , func( hex int ) bool { return board.Hexes[ hex ].Number == 0 || !board.ashore( hex ) } )
		slices.SortStableFunc( list , func( a int , b int ) int {
			if along( a ) < along( b ) { return -1 }
			if along( a ) > along( b ) { return 1 }
			return 0
		} )
		coast = append( coast , list... )
	}
	return
}

// ---- the barbarians ------------------------------------------------------------

// Assault is a barbarian attack on a sea map while it runs: the totals rolled,
// the hexes landed on, and the dice a tie is being settled for.
type Assault struct {
	Dice   [ 2 ]int `json:"dice"`
	Rolled []int    `json:"rolled"`
	Hit    []int    `json:"hit"`
}

// ChoiceLanding is the hex, of those with the number and the fewest barbarians,
// that one lands on (X-16.2).
const ChoiceLanding = "landing"

// shore is how barbarians land on this game's map, and whether they do so in
// the way of the sea maps.
func ( state *State ) shore() ( shore siegeShore , found bool ) {
	if state.mode() == nil || !state.siege() || state.Options.Sea == "islets" { return }
	shore , found = siegeShores[ state.Options.Sea ]
	return
}

// landingSpots is the hexes a barbarian rolled with sum may go to.
func ( state *State ) landingSpots( shore siegeShore , sum int ) ( hexes []int ) {
	least := SiegeFull
	attack := state.Siege.Assault
	for _ , hex := range state.coastal( sum ) {
		camp := state.Siege.Camps[ hex ]
		if camp >= SiegeFull || ( shore.full && has( attack.Hit , hex ) ) { continue }
		if !has( shore.every , sum ) {
			if camp > least { continue }
			if camp < least { hexes , least = nil , camp }
		}
		hexes = append( hexes , hex )
	}
	return
}

// storm is StepLanding on a sea map: it rolls until the attack is over or the
// roller has a hex to choose. A total no coastal hex has is rolled again, as
// is one that could land nothing where the attack is to be a full one.
func ( state *State ) storm( rng *rand.Rand , shore siegeShore ) {
	siege := state.Siege
	if siege.Assault == nil { siege.Assault = &Assault{ Rolled: []int{} , Hit: []int{} } }
	attack := siege.Assault
	over := func() bool {
		if shore.full { return siege.Supply == 0 || len( attack.Hit ) >= SiegeLandings }
		return siege.Supply == 0 || len( attack.Rolled ) >= SiegeLandings
	}
	for !over() {
		sums := []int{}
		for sum := 2; sum <= 12; sum++ {
			if len( state.coastal( sum ) ) == 0 { continue }
			if shore.full && len( state.landingSpots( shore , sum ) ) == 0 { continue }
			if !shore.full && has( attack.Rolled , sum ) { continue }
			sums = append( sums , sum )
		}
		if len( sums ) == 0 { break }
		sum := 0
		for !has( sums , sum ) {
			attack.Dice = [ 2 ]int{ rng.IntN( 6 ) + 1 , rng.IntN( 6 ) + 1 }
			sum = attack.Dice[ 0 ] + attack.Dice[ 1 ]
		}
		attack.Rolled = append( attack.Rolled , sum )
		spots := state.landingSpots( shore , sum )
		if len( spots ) == 0 {
			state.disembark( attack.Dice , state.coastal( sum )[ 0 ] )
			continue
		}
		if len( spots ) > 1 && !has( shore.every , sum ) {
			state.queue( StepLanding )
			state.ask( Choice{ Kind: ChoiceLanding , Seat: state.Actor , Count: sum , Spots: spots } )
			return
		}
		for _ , hex := range spots { state.disembark( attack.Dice , hex ) }
	}
	siege.Assault = nil
}

// ---- on land -------------------------------------------------------------------

// homeSide is whether knights may stand on edge: on a sea map only on the home
// islands and their castles (X-16.1).
func ( state *State ) homeSide( edge int ) ( result bool ) {
	if state.mode() == nil { return true }
	for _ , index := range state.Board.Edges[ edge ].Hexes {
		if hex := state.Board.Hexes[ index ]; hex.Terrain == CastleHex || has( state.Board.Start , hex.Region ) { result = true }
	}
	return
}

// shelters is whether hex keeps a building beside it from being conquered: land
// that is not itself. In Great Works the deserts count as conquered (X-16.6).
func ( state *State ) shelters( hex int ) ( result bool ) {
	ground := state.Board.Hexes[ hex ]
	if !ground.land() || state.conquered( hex ) { return }
	result = ground.Terrain != Desert || state.mode() != worksMode
	return
}

// campMoved follows every change to the barbarians on the board: at sea a
// conquered building breaks the longest route, and a freed one joins it again.
func ( state *State ) campMoved() {
	if state.mode() != nil { state.updateLongestRoad() }
}

// ---- ships ---------------------------------------------------------------------

// anchored is whether a ship on edge, there or about to be, is joined by seat's
// ships to an unconquered building of seat's. Without barbarians all are.
func ( state *State ) anchored( seat int , edge int ) ( result bool ) {
	if !state.siege() { return true }
	board := &state.Board
	seen := map[ int ]bool{}
	waiting := []int{ board.Edges[ edge ].A , board.Edges[ edge ].B }
	for len( waiting ) > 0 {
		at := waiting[ 0 ]
		waiting = waiting[ 1: ]
		if seen[ at ] || state.blocks( at , seat ) { continue }
		seen[ at ] = true
		if board.Vertices[ at ].Owner == seat {
			if !state.fallen( at ) { return true }
			continue
		}
		for _ , next := range board.Vertices[ at ].Edges {
			if side := board.Edges[ next ]; next != edge && side.Owner == seat && side.ship() { waiting = append( waiting , side.other( at ) ) }
		}
	}
	return
}

// cutFromHome is whether seat's home in Corsair Coast is conquered, when it
// builds and arms no ships (X-16.5).
func ( state *State ) cutFromHome( seat int ) ( result bool ) {
	result = state.mode() == corsairsMode && state.siege() && state.fallen( state.Players[ seat ].LineFrom )
	return
}

// ---- cards found ashore ----------------------------------------------------------

// StepFound plays the card a ship found in Castaway Shores: it is one of the
// scenario's own, played the moment it is drawn (X-16.4).
const StepFound = "found"

// playFound is StepFound.
func ( state *State ) playFound( rng *rand.Rand ) {
	if len( state.GiftCards ) == 0 { return }
	card := state.GiftCards[ 0 ]
	state.GiftCards = state.GiftCards[ 1: ]
	state.Siege.Used = append( state.Siege.Used , card )
	state.log( state.Actor , "siege_found" , map[ string ]any{ "card": card } )
	// A Capture with nobody to take is put aside for another card (T-10.4).
	for tries := state.cardsLeft(); card == CardCapture && len( state.captives() ) == 0; tries-- {
		if tries == 0 { return }
		card = state.drawSiege( rng )
		state.log( state.Actor , "siege_redrawn" , map[ string ]any{ "card": card } )
	}
	state.playSiege( state.Actor , card )
}
