package engine

import (
	math "math"
	rand "math/rand/v2"
	strconv "strconv"
	strings "strings"
)

// The beginner (fixed) boards of B-3.1, 2025 edition: every hex, number and
// harbor in a set place, and the starting pieces already on the board. A hex
// is named by its terrain and number ("fields 8"); "desert" is the first
// desert in row order. A corner is named by the hexes round it, and a side by
// the two hexes either side of it.

type fixedHarbor struct {
	resource int
	// at is the hex the harbor sits beside. With by, it is the side of at
	// that touches the corner at and by share on the coast; without, the side
	// of at that faces most directly away from the middle of the island.
	at string
	by string
}

// fixedStart is one color's starting pieces: the settlement that pays
// starting resources and its road, then the other settlement and its road.
type fixedStart struct {
	color      string
	paying     []string
	payingRoad [ 2 ]string
	other      []string
	otherRoad  [ 2 ]string
}

type fixedPlan struct {
	rows    [][]string
	harbors []fixedHarbor
	starts  []fixedStart
	// leftOut is the color a game with one seat fewer than the board is
	// made for leaves out; empty is a random one (B-9.3).
	leftOut string
}

var fixedSmall = fixedPlan{
	rows: [][]string{
		{ "desert" , "fields 8" , "pasture 11" },
		{ "hills 6" , "pasture 3" , "forest 4" , "mountains 9" },
		{ "forest 10" , "fields 5" , "hills 12" , "forest 11" , "pasture 5" },
		{ "fields 2" , "hills 9" , "mountains 4" , "forest 8" },
		{ "mountains 6" , "fields 3" , "pasture 10" },
	},
	harbors: []fixedHarbor{
		{ -1 , "desert" , "" },
		{ Wool , "fields 8" , "pasture 11" },
		{ -1 , "mountains 9" , "pasture 11" },
		{ -1 , "pasture 5" , "" },
		{ Brick , "forest 8" , "pasture 10" },
		{ Wood , "fields 3" , "pasture 10" },
		{ -1 , "mountains 6" , "" },
		{ Grain , "fields 2" , "" },
		{ Ore , "hills 6" , "" },
	},
	starts: []fixedStart{
		{ "red" , []string{ "fields 8" , "pasture 11" , "forest 4" } , [ 2 ]string{ "fields 8" , "forest 4" } , []string{ "fields 2" , "hills 9" , "mountains 6" } , [ 2 ]string{ "fields 2" , "mountains 6" } },
		{ "orange" , []string{ "hills 6" , "pasture 3" , "fields 5" } , [ 2 ]string{ "hills 6" , "fields 5" } , []string{ "forest 4" , "mountains 9" , "forest 11" } , [ 2 ]string{ "forest 4" , "mountains 9" } },
		{ "white" , []string{ "fields 5" , "hills 12" , "hills 9" } , [ 2 ]string{ "fields 5" , "hills 9" } , []string{ "mountains 4" , "forest 8" , "pasture 10" } , [ 2 ]string{ "mountains 4" , "pasture 10" } },
		{ "blue" , []string{ "hills 9" , "mountains 4" , "fields 3" } , [ 2 ]string{ "hills 9" , "fields 3" } , []string{ "forest 11" , "pasture 5" , "forest 8" } , [ 2 ]string{ "forest 11" , "forest 8" } },
	},
	leftOut: "white",
}

var fixedLarge = fixedPlan{
	rows: [][]string{
		{ "hills 10" , "pasture 6" , "desert" },
		{ "hills 6" , "fields 2" , "mountains 9" , "hills 11" },
		{ "forest 3" , "mountains 11" , "forest 5" , "fields 10" , "pasture 4" },
		{ "desert" , "pasture 5" , "fields 4" , "mountains 6" , "pasture 3" , "fields 8" },
		{ "forest 12" , "mountains 10" , "pasture 2" , "hills 4" , "forest 11" },
		{ "forest 8" , "fields 3" , "forest 9" , "fields 5" },
		{ "hills 9" , "pasture 12" , "mountains 8" },
	},
	harbors: []fixedHarbor{
		{ -1 , "hills 10" , "" },
		{ Wool , "pasture 6" , "desert" },
		{ -1 , "hills 11" , "desert" },
		{ -1 , "fields 8" , "" },
		{ Brick , "forest 11" , "fields 5" },
		{ Wool , "mountains 8" , "fields 5" },
		{ Wood , "pasture 12" , "mountains 8" },
		{ -1 , "hills 9" , "" },
		{ Grain , "forest 8" , "hills 9" },
		{ -1 , "forest 12" , "" },
		{ Ore , "forest 3" , "" },
	},
	starts: []fixedStart{
		{ "green" , []string{ "mountains 11" , "forest 5" , "fields 4" } , [ 2 ]string{ "mountains 11" , "forest 5" } , []string{ "hills 10" , "pasture 6" } , [ 2 ]string{ "hills 10" , "pasture 6" } },
		{ "white" , []string{ "forest 5" , "fields 10" , "mountains 6" } , [ 2 ]string{ "forest 5" , "fields 10" } , []string{ "hills 11" , "pasture 4" } , [ 2 ]string{ "hills 11" , "pasture 4" } },
		{ "red" , []string{ "pasture 5" , "fields 4" , "mountains 10" } , [ 2 ]string{ "pasture 5" , "mountains 10" } , []string{ "hills 6" , "forest 3" } , [ 2 ]string{ "hills 6" , "forest 3" } },
		{ "orange" , []string{ "fields 4" , "mountains 6" , "pasture 2" } , [ 2 ]string{ "fields 4" , "pasture 2" } , []string{ "forest 8" , "hills 9" } , [ 2 ]string{ "forest 8" , "hills 9" } },
		{ "blue" , []string{ "mountains 6" , "pasture 3" , "hills 4" } , [ 2 ]string{ "mountains 6" , "pasture 3" } , []string{ "fields 8" , "forest 11" } , [ 2 ]string{ "fields 8" , "forest 11" } },
		{ "purple" , []string{ "pasture 2" , "hills 4" , "forest 9" } , [ 2 ]string{ "hills 4" , "forest 9" } , []string{ "fields 5" , "mountains 8" } , [ 2 ]string{ "fields 5" , "mountains 8" } },
	},
}

// fixedPlanFor is the beginner board for this many seats.
func fixedPlanFor( seats int ) ( plan fixedPlan ) {
	plan = fixedSmall
	if seats >= 5 { plan = fixedLarge }
	return
}

// NewFixedBoard lays out the beginner board for this many seats.
func NewFixedBoard( seats int ) ( board Board ) {
	plan := fixedPlanFor( seats )
	widths := []int{}
	names := []string{}
	for _ , row := range plan.rows {
		widths = append( widths , len( row ) )
		names = append( names , row... )
	}
	board = buildGrid( widths )
	board.Robber , board.Pirate = -1 , -1
	for i , name := range names {
		terrain , number := parseFixedHex( name )
		board.Hexes[ i ].Terrain , board.Hexes[ i ].Number = terrain , number
		if terrain == Desert && board.Robber < 0 { board.Robber = i }
	}
	for _ , harbor := range plan.harbors {
		board.addCoastHarbor( board.fixedHarborEdge( harbor ) , harbor.resource )
	}
	return
}

// parseFixedHex reads "fields 8" as its terrain and number.
func parseFixedHex( name string ) ( terrain string , number int ) {
	terrain , digits , _ := strings.Cut( name , " " )
	number , _ = strconv.Atoi( digits )
	return
}

// fixedHex is the hex with this name, or -1.
func ( board *Board ) fixedHex( name string ) ( index int ) {
	terrain , number := parseFixedHex( name )
	for i , hex := range board.Hexes {
		if hex.Terrain == terrain && hex.Number == number {
			index = i
			return
		}
	}
	index = -1
	return
}

// fixedCorner is the corner whose hexes are exactly these, or -1.
func ( board *Board ) fixedCorner( names []string ) ( index int ) {
	want := map[ int ]bool{}
	for _ , name := range names { want[ board.fixedHex( name ) ] = true }
	for i , vertex := range board.Vertices {
		if len( vertex.Hexes ) != len( want ) { continue }
		match := true
		for _ , hex := range vertex.Hexes {
			if !want[ hex ] { match = false }
		}
		if match {
			index = i
			return
		}
	}
	index = -1
	return
}

// fixedSide is the side between these two hexes, or -1.
func ( board *Board ) fixedSide( names [ 2 ]string ) ( index int ) {
	a , b := board.fixedHex( names[ 0 ] ) , board.fixedHex( names[ 1 ] )
	for i , edge := range board.Edges {
		if len( edge.Hexes ) == 2 && ( ( edge.Hexes[ 0 ] == a && edge.Hexes[ 1 ] == b ) || ( edge.Hexes[ 0 ] == b && edge.Hexes[ 1 ] == a ) ) {
			index = i
			return
		}
	}
	index = -1
	return
}

// fixedHarborEdge is the coast side a fixed harbor goes on (see fixedHarbor).
func ( board *Board ) fixedHarborEdge( harbor fixedHarbor ) ( index int ) {
	index = -1
	at := board.fixedHex( harbor.at )
	if at < 0 { return }
	corner := -1
	if harbor.by != "" { corner = board.fixedCorner( []string{ harbor.at , harbor.by } ) }
	hex := board.Hexes[ at ]
	outward := math.Atan2( float64( hex.Y ) / 2 , float64( hex.X ) * math.Sqrt( 3 ) / 2 )
	best := math.Inf( 1 )
	for i , edge := range board.Edges {
		if len( edge.Hexes ) != 1 || edge.Hexes[ 0 ] != at { continue }
		if corner >= 0 {
			if edge.A == corner || edge.B == corner { index = i }
			continue
		}
		a , b := board.Vertices[ edge.A ] , board.Vertices[ edge.B ]
		x := ( float64( a.X + b.X ) / 2 - float64( hex.X ) ) * math.Sqrt( 3 ) / 2
		y := ( float64( a.Y + b.Y ) / 2 - float64( hex.Y ) ) / 2
		gap := math.Abs( math.Remainder( math.Atan2( y , x ) - outward , 2 * math.Pi ) )
		if gap < best { index , best = i , gap }
	}
	return
}

// addCoastHarbor puts a harbor of this kind (-1 for 3:1) off a coast side of
// an island with no sea hexes.
func ( board *Board ) addCoastHarbor( edge_index int , resource int ) {
	edge := board.Edges[ edge_index ]
	hex := board.Hexes[ edge.Hexes[ 0 ] ]
	a , b := board.Vertices[ edge.A ] , board.Vertices[ edge.B ]
	middle_x := float64( a.X + b.X ) / 2
	middle_y := float64( a.Y + b.Y ) / 2
	board.Harbors = append( board.Harbors , Harbor{
		Resource: resource,
		Edge:     edge_index,
		X:        middle_x + ( middle_x - float64( hex.X ) ) * 0.8,
		Y:        middle_y + ( middle_y - float64( hex.Y ) ) * 0.8,
	} )
	index := len( board.Harbors ) - 1
	board.Vertices[ edge.A ].Harbor = index
	board.Vertices[ edge.B ].Harbor = index
}

// fixedStarts is the starting pieces each seat takes, in seat order, and
// those of a color nobody plays whose settlements stay on the board (B-9.3).
// A 3-seat game leaves out white; 5 seats leave out a random color; 2 seats
// play red and blue.
func fixedStarts( rng *rand.Rand , seats int ) ( taken []fixedStart , unused []fixedStart ) {
	plan := fixedPlanFor( seats )
	starts := append( []fixedStart{} , plan.starts... )
	drop := func( color string ) {
		for i , start := range starts {
			if start.color == color {
				starts = append( starts[ :i:i ] , starts[ i + 1: ]... )
				return
			}
		}
	}
	switch {
	case seats == 2:
		drop( "orange" )
		drop( "white" )
	case seats == 3:
		drop( "white" )
	case seats == 5:
		out := rng.IntN( len( starts ) )
		unused = []fixedStart{ starts[ out ] }
		starts = append( starts[ :out:out ] , starts[ out + 1: ]... )
	}
	taken = starts
	return
}

// placeFixedStarts puts every seat's starting pieces on the beginner board
// and pays each the resources round its paying settlement (B-3.2). A color
// nobody plays leaves its settlements as neutral ones.
func ( state *State ) placeFixedStarts( rng *rand.Rand ) {
	board := &state.Board
	taken , unused := fixedStarts( rng , len( state.Players ) )
	gains := map[ string ]any{}
	for seat , start := range taken {
		player := &state.Players[ seat ]
		for _ , corner := range [][]string{ start.paying , start.other } {
			board.Vertices[ board.fixedCorner( corner ) ].Owner = seat
			player.Settlements--
		}
		for _ , side := range [][ 2 ]string{ start.payingRoad , start.otherRoad } {
			board.Edges[ board.fixedSide( side ) ].lay( seat , KindRoad )
			player.Roads--
		}
		got := Res{}
		for _ , hex := range board.Vertices[ board.fixedCorner( start.paying ) ].Hexes {
			got = got.Plus( state.hexYield( board.Hexes[ hex ].Terrain , false ) )
		}
		player.Hand = player.Hand.Plus( got )
		state.Bank = state.Bank.Minus( got )
		if got.Total() > 0 { gains[ strconv.Itoa( seat ) ] = got }
	}
	for _ , start := range unused {
		for _ , corner := range [][]string{ start.paying , start.other } {
			board.Vertices[ board.fixedCorner( corner ) ].Neutral = true
		}
	}
	for seat := range state.Players { state.Players[ seat ].RoadLength = state.roadLength( seat ) }
	if len( gains ) > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": gains } ).V = 0 }
}
