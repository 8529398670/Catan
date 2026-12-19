// Package engine is the rules of the game: the board, the turn, building,
// trading and the bandit. It knows nothing of the web or the database. A game
// is a State; Apply changes it by one Action from one seat; View is what one
// seat (or a spectator) may see of it.
package engine

import (
	math "math"
	rand "math/rand/v2"
	sort "sort"
)

// Resource indexes. A Res counts cards of each, in this order.
const (
	Wood  = 0
	Brick = 1
	Wool  = 2
	Grain = 3
	Ore   = 4

	NumResources = 5

	// Commodities share the hand with resources but count as none: rules that
	// speak of resources stop at NumResources.
	Paper = 5
	Cloth = 6
	Coin  = 7

	NumCards = 8
)

// CardNames are the ids the page and the API use, in Res order; ResourceNames
// are those of the resources alone.
var CardNames = []string{ "wood" , "brick" , "wool" , "grain" , "ore" , "paper" , "cloth" , "coin" }
var ResourceNames = CardNames[ :NumResources:NumResources ]

// Terrain ids. Each terrain but the desert produces one resource.
const (
	Forest    = "forest"
	Hills     = "hills"
	Pasture   = "pasture"
	Fields    = "fields"
	Mountains = "mountains"
	Desert    = "desert"

	// On sea maps only (sea_maps.go). A gold field pays a resource of the
	// player's choice; fog is a hex nobody has reached yet.
	Sea       = "sea"
	GoldField = "gold_field"
	Fog       = "fog"

	// Explorers & Pirates' Fish for Catan (fish.go): a face-down hex that is
	// a fish shoal. Turned over it becomes Sea with its die face as Shoal.
	FishShoal = "fish_shoal"
	// SpiceFarm is Spices for Catan's farm (spice.go): land that produces
	// nothing.
	SpiceFarm = "spice_farm"
)

var terrainResource = map[ string ]int{ Forest: Wood , Hills: Brick , Pasture: Wool , Fields: Grain , Mountains: Ore }

// Resource is the index of a resource id, or -1.
func Resource( name string ) ( index int ) {
	index = -1
	for i , known := range ResourceNames {
		if known == name {
			index = i
			return
		}
	}
	return
}

// Coordinates are integers: X counts half hex widths, Y quarter hex heights
// (pointy-top hexes). The page scales X by sqrt(3)/2 and Y by 1/2 of the hex
// size, so every corner lands on whole numbers here.
var cornerOffsets = [ 6 ][ 2 ]int{ { 0 , -2 } , { 1 , -1 } , { 1 , 1 } , { 0 , 2 } , { -1 , 1 } , { -1 , -1 } }

// Region numbers the islands of a sea map from 1; 0 is sea, or land that
// belongs to none.
type Hex struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Terrain  string `json:"terrain"`
	Number   int    `json:"number"`
	Vertices [ 6 ]int `json:"vertices"`
	Region   int    `json:"region,omitempty"`
	// Rivers of Catan (rivers.go): a hex of a river strip, and a second
	// number the hex also produces on.
	River    bool   `json:"river,omitempty"`
	Second   int    `json:"second,omitempty"`
	// The terrain a commodity hex with a number produces as, in some pairs of
	// scenarios (pairs.go).
	Yields   string `json:"yields,omitempty"`
	// Fishing on Catan (fishing.go): the sums a lake produces fish on.
	Lake     []int  `json:"lake,omitempty"`
	// Explorers & Pirates' Fish for Catan (fish.go): a sea hex that is a
	// fish shoal, by its die face (1 to 6), and the council hex.
	Shoal    int    `json:"shoal,omitempty"`
	Council  bool   `json:"council,omitempty"`
}

// rolls is whether the hex produces on this sum.
func ( hex Hex ) rolls( sum int ) ( result bool ) {
	result = sum > 0 && ( hex.Number == sum || hex.Second == sum )
	return
}

// pips is how often the hex produces, in pips: a lake of Fishing on Catan
// (fishing.go) on each of its numbers.
func ( hex Hex ) pips() ( count int ) {
	count = pips( hex.Number ) + pips( hex.Second )
	for _ , number := range hex.lakeNumbers() { count += pips( number ) }
	return
}

// land is a hex that can be walked on: anything but sea and fog.
func ( hex Hex ) land() ( result bool ) {
	result = hex.Terrain != Sea && hex.Terrain != Fog
	return
}

// Vertex is a corner where a settlement or city stands. Owner is a seat or -1.
// Bonus is the points its building earned for settling a new island. Mark is
// what a mode says about the corner (works.go).
type Vertex struct {
	X        int   `json:"x"`
	Y        int   `json:"y"`
	Hexes    []int `json:"hexes"`
	Edges    []int `json:"edges"`
	Harbor   int   `json:"harbor"`
	Owner    int   `json:"owner"`
	City     bool  `json:"city"`
	Bonus    int    `json:"bonus,omitempty"`
	Mark     string `json:"mark,omitempty"`
	// Cities & Knights: the knight standing here, a wall round the city, the
	// track whose metropolis it is, and a city piece pillaged down to a
	// settlement.
	Knight     *KnightPiece `json:"knight,omitempty"`
	Wall       bool         `json:"wall,omitempty"`
	Metropolis string       `json:"metropolis,omitempty"`
	Ruined     bool         `json:"ruined,omitempty"`
	// Neutral is a settlement of a color nobody plays on the 5-player
	// beginner board: it belongs to nobody and produces nothing, but still
	// keeps others from building next to it (B-9.3).
	Neutral    bool         `json:"neutral,omitempty"`
	// Side is which neutral's it is in Catan for Two, 1 or 2 (duel.go).
	Side       int          `json:"side,omitempty"`
	// Explorers & Pirates (explorers.go): a harbor settlement, worth 2
	// points in place of 1, and what waits in its two carrying spaces.
	Port       bool         `json:"port,omitempty"`
	Cargo      []string     `json:"cargo,omitempty"`
}

// Edge is a side between two vertices, where a road goes, or on a sea map a
// ship. Owner is a seat or -1, and Kind what its piece is. War marks a ship as
// a warship (corsairs.go).
type Edge struct {
	A     int   `json:"a"`
	B     int   `json:"b"`
	Hexes []int `json:"hexes"`
	Owner int   `json:"owner"`
	Kind  string `json:"kind,omitempty"`
	War   bool  `json:"war,omitempty"`
	// Damaged is a road an earthquake turned aside (traders.go).
	Damaged bool `json:"damaged,omitempty"`
	// Neutral is a road of a color nobody plays (explorers.go): it belongs
	// to nobody, but nothing else is built on its side.
	Neutral bool `json:"neutral,omitempty"`
	// Side is which neutral's it is in Catan for Two, 1 or 2 (duel.go).
	Side    int  `json:"side,omitempty"`
}

// Kinds of piece on an edge. A road is the one that needs no saying.
const (
	KindRoad = ""
	KindShip = "ship"
)

func ( edge Edge ) ship() ( result bool ) { result = edge.Kind == KindShip; return }

// lay puts a piece of seat's on the edge, and lift takes whatever is there off.
func ( edge *Edge ) lay( seat int , kind string ) { edge.Owner , edge.Kind = seat , kind }

func ( edge *Edge ) lift() { edge.Owner , edge.Kind , edge.War , edge.Damaged , edge.Neutral , edge.Side = -1 , KindRoad , false , false , false , 0 }

// Harbor trades 3:1 for anything (Resource -1) or 2:1 for one resource. It
// sits off the coast at X, Y (same units, fractional) beside Edge.
type Harbor struct {
	Resource int     `json:"resource"`
	Edge     int     `json:"edge"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

type Board struct {
	Hexes    []Hex    `json:"hexes"`
	Vertices []Vertex `json:"vertices"`
	Edges    []Edge   `json:"edges"`
	Harbors  []Harbor `json:"harbors"`
	Robber   int      `json:"robber"`
	// Berth is the fishing ground the bandit stands on, counted from 1, and
	// Robber then -1; 0 for none (ultimate.go).
	Berth    int      `json:"berth,omitempty"`
	// Pirate is the sea hex the pirate is on, -1 for none. A base game saved
	// before sea maps reads 0 here, so nothing looks at it unless the game
	// has a sea map (State.piratePlaced).
	Pirate   int      `json:"pirate"`
	// Start is the regions a starting settlement may go on; empty is any.
	Start    []int    `json:"start,omitempty"`
	// What single modes put on the board: castaways.go, weavers.go and
	// corsairs.go.
	Gifts       []Gift       `json:"gifts,omitempty"`
	Villages    []Village    `json:"villages,omitempty"`
	Strongholds []Stronghold `json:"strongholds,omitempty"`
	Loop        []int        `json:"loop,omitempty"`
	LoopAt      int          `json:"loop_at,omitempty"`
	Haven       int          `json:"haven,omitempty"`
	// Bridges is the bridge sites of Rivers of Catan, as edges (rivers.go).
	Bridges     []int        `json:"bridges,omitempty"`
	// Grounds is the fishing grounds of Fishing on Catan (fishing.go).
	Grounds     []Ground     `json:"grounds,omitempty"`
	// Plazas is the commodity hexes' middles of Traders & Barbarians
	// (commerce.go).
	Plazas      []Plaza      `json:"plazas,omitempty"`
}

// layout is what goes on one size of board.
type layout struct {
	rows     []int
	terrain  map[ string ]int
	numbers  []int
	harbors  []int // resource per harbor, -1 for 3:1
}

var standardLayout = layout{
	rows:    []int{ 3 , 4 , 5 , 4 , 3 },
	terrain: map[ string ]int{ Forest: 4 , Pasture: 4 , Fields: 4 , Hills: 3 , Mountains: 3 , Desert: 1 },
	numbers: []int{ 2 , 3 , 3 , 4 , 4 , 5 , 5 , 6 , 6 , 8 , 8 , 9 , 9 , 10 , 10 , 11 , 11 , 12 },
	harbors: []int{ -1 , -1 , -1 , -1 , Wood , Brick , Wool , Grain , Ore },
}

var largeLayout = layout{
	rows:    []int{ 3 , 4 , 5 , 6 , 5 , 4 , 3 },
	terrain: map[ string ]int{ Forest: 6 , Pasture: 6 , Fields: 6 , Hills: 5 , Mountains: 5 , Desert: 2 },
	numbers: []int{ 2 , 2 , 3 , 3 , 3 , 4 , 4 , 4 , 5 , 5 , 5 , 6 , 6 , 6 , 8 , 8 , 8 , 9 , 9 , 9 , 10 , 10 , 10 , 11 , 11 , 11 , 12 , 12 },
	harbors: []int{ -1 , -1 , -1 , -1 , -1 , Wood , Brick , Wool , Wool , Grain , Ore },
}

var hugeLayout = layout{
	rows:    []int{ 4 , 5 , 6 , 7 , 6 , 5 , 4 },
	terrain: map[ string ]int{ Forest: 7 , Pasture: 7 , Fields: 7 , Hills: 7 , Mountains: 7 , Desert: 2 },
	numbers: []int{ 2 , 2 , 3 , 3 , 3 , 3 , 4 , 4 , 4 , 4 , 5 , 5 , 5 , 5 , 5 , 6 , 6 , 6 , 8 , 8 , 8 , 9 , 9 , 9 , 9 , 10 , 10 , 10 , 10 , 11 , 11 , 11 , 11 , 12 , 12 },
	harbors: []int{ -1 , -1 , -1 , -1 , -1 , -1 , Wood , Brick , Wool , Wool , Grain , Ore },
}

// layouts is every board size by name.
var layouts = map[ string ]layout{ BoardStandard: standardLayout , BoardLarge: largeLayout , BoardHuge: hugeLayout }

// NewBoard lays out a random island of this size: standard (19 hexes),
// large (30) or huge (37).
func NewBoard( rng *rand.Rand , size string ) ( board Board ) {
	plan , found := layouts[ size ]
	if !found { plan = standardLayout }
	board = buildGrid( plan.rows )
	terrains := []string{}
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains , Desert } {
		for i := 0; i < plan.terrain[ name ]; i++ { terrains = append( terrains , name ) }
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	board.Robber , board.Pirate = -1 , -1
	for i := range board.Hexes {
		board.Hexes[ i ].Terrain = terrains[ i ]
		if terrains[ i ] == Desert && board.Robber < 0 { board.Robber = i }
	}
	placeNumbers( &board , rng , plan.numbers )
	placeHarbors( &board , rng , plan.harbors )
	return
}

// buildGrid makes the hexes row by row and finds their shared corners and
// sides.
func buildGrid( rows []int ) ( board Board ) {
	cells := [][ 2 ]int{}
	middle := len( rows ) / 2
	for row , width := range rows {
		for column := 0; column < width; column++ { cells = append( cells , [ 2 ]int{ -( width - 1 ) + 2 * column , 3 * ( row - middle ) } ) }
	}
	board = buildCells( cells )
	return
}

// buildCells makes a hex at each of these middles, in this order, and finds
// their shared corners and sides. A row is 3 apart in Y, and its hexes 2
// apart in X, offset by 1 from the rows above and below.
func buildCells( cells [][ 2 ]int ) ( board Board ) {
	vertexAt := map[ [ 2 ]int ]int{}
	edgeAt := map[ [ 2 ]int ]int{}
	for _ , cell := range cells {
		hex := Hex{ X: cell[ 0 ] , Y: cell[ 1 ] }
		hex_index := len( board.Hexes )
		for corner , offset := range cornerOffsets {
			point := [ 2 ]int{ hex.X + offset[ 0 ] , hex.Y + offset[ 1 ] }
			index , found := vertexAt[ point ]
			if !found {
				index = len( board.Vertices )
				vertexAt[ point ] = index
				board.Vertices = append( board.Vertices , Vertex{ X: point[ 0 ] , Y: point[ 1 ] , Harbor: -1 , Owner: -1 } )
			}
			hex.Vertices[ corner ] = index
			board.Vertices[ index ].Hexes = append( board.Vertices[ index ].Hexes , hex_index )
		}
		for corner := 0; corner < 6; corner++ {
			a , b := hex.Vertices[ corner ] , hex.Vertices[ ( corner + 1 ) % 6 ]
			if a > b { a , b = b , a }
			key := [ 2 ]int{ a , b }
			index , found := edgeAt[ key ]
			if !found {
				index = len( board.Edges )
				edgeAt[ key ] = index
				board.Edges = append( board.Edges , Edge{ A: a , B: b , Owner: -1 } )
				board.Vertices[ a ].Edges = append( board.Vertices[ a ].Edges , index )
				board.Vertices[ b ].Edges = append( board.Vertices[ b ].Edges , index )
			}
			board.Edges[ index ].Hexes = append( board.Edges[ index ].Hexes , hex_index )
		}
		board.Hexes = append( board.Hexes , hex )
	}
	return
}

// neighbors is the hexes that share a side with each hex.
func ( board *Board ) neighbors() ( result [][]int ) {
	result = make( [][]int , len( board.Hexes ) )
	for _ , edge := range board.Edges {
		if len( edge.Hexes ) == 2 {
			a , b := edge.Hexes[ 0 ] , edge.Hexes[ 1 ]
			result[ a ] = append( result[ a ] , b )
			result[ b ] = append( result[ b ] , a )
		}
	}
	return
}

// placeNumbers deals the number discs onto the land that produces, never putting two red
// numbers (6 and 8) side by side and, when it can, no two equal numbers.
func placeNumbers( board *Board , rng *rand.Rand , numbers []int ) {
	land := []int{}
	for i , hex := range board.Hexes {
		if _ , produces := terrainResource[ hex.source() ]; produces { land = append( land , i ) }
	}
	near := board.neighbors()
	discs := append( []int{} , numbers... )
	red := func( n int ) bool { return n == 6 || n == 8 }
	for attempt := 0; ; attempt++ {
		rng.Shuffle( len( discs ) , func( i int , j int ) { discs[ i ] , discs[ j ] = discs[ j ] , discs[ i ] } )
		for i , hex := range land { board.Hexes[ hex ].Number = discs[ i ] }
		fine := true
		for _ , hex := range land {
			number := board.Hexes[ hex ].Number
			for _ , other := range near[ hex ] {
				next := board.Hexes[ other ].Number
				if ( red( number ) && red( next ) ) || ( attempt < 2000 && number == next ) {
					fine = false
					break
				}
			}
			if !fine { break }
		}
		if fine { return }
	}
}

// placeHarbors spaces the harbors evenly round the coast, starting from a
// random place, and shuffles which is which.
func placeHarbors( board *Board , rng *rand.Rand , kinds []int ) { placeHarborsAvoiding( board , rng , kinds , nil ) }

// placeHarborsAvoiding is placeHarbors on the coast but for the skip edges.
func placeHarborsAvoiding( board *Board , rng *rand.Rand , kinds []int , skip map[ int ]bool ) {
	type coast struct {
		edge  int
		angle float64
	}
	coasts := []coast{}
	for i , edge := range board.Edges {
		if len( edge.Hexes ) != 1 || skip[ i ] { continue }
		a , b := board.Vertices[ edge.A ] , board.Vertices[ edge.B ]
		x := float64( a.X + b.X ) / 2 * math.Sqrt( 3 ) / 2
		y := float64( a.Y + b.Y ) / 2 / 2
		coasts = append( coasts , coast{ edge: i , angle: math.Atan2( y , x ) } )
	}
	sort.Slice( coasts , func( i int , j int ) bool { return coasts[ i ].angle < coasts[ j ].angle } )
	order := append( []int{} , kinds... )
	rng.Shuffle( len( order ) , func( i int , j int ) { order[ i ] , order[ j ] = order[ j ] , order[ i ] } )
	start := rng.Float64()
	count := len( coasts )
	for k , resource := range order {
		at := int( math.Floor( ( float64( k ) + start ) * float64( count ) / float64( len( order ) ) ) ) % count
		board.addCoastHarbor( coasts[ at ].edge , resource )
	}
}

// other is the far end of an edge from vertex.
func ( edge Edge ) other( vertex int ) ( result int ) {
	result = edge.A
	if edge.A == vertex { result = edge.B }
	return
}
