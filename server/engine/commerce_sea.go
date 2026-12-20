package engine

import (
	rand "math/rand/v2"
	slices "slices"
)

// Traders & Barbarians on a sea map (docs/spec/06-combinations.md, X-12). Only
// maps that are one round land mass, or that can be laid out like one, work:
// Outlying Isles (Heading for New Shores), The Great Waste (Through the
// Desert) and Open Sea (New World). The sheet gives changes to the printed
// boards; ours are dealt fresh, so the three commodity hexes are put where
// the routes between them come out longest and most even (X-26).
//
// A wagon may cross the sea: 2 movement points a side, or 1 along a ship,
// whose owner takes a gold as for a road. Barbarians may stand at sea too, and
// rob a ship's owner as they would a road's. There is no bandit and no pirate.

// SeaScenario is a scenario that can be played on sea maps: the maps it goes
// with, and the points it adds to a map's.
type SeaScenario struct {
	Scenario string   `json:"scenario"`
	Maps     []string `json:"maps"`
	Points   int      `json:"points" jsonschema_description:"What it adds to the sea map's points."`
}

// SeaScenarios is every scenario that can be played at sea.
var SeaScenarios = []SeaScenario{
	{ ScenarioCommerce , []string{ "islets" , "divide" , "open" } , 3 } , // X-12
}

// seaScenario is the scenario at sea these options play, ok false when they
// are not one.
func ( options Options ) seaScenario() ( found SeaScenario , ok bool ) {
	if options.Sea == "" || len( options.Scenarios ) != 1 { return }
	for _ , one := range SeaScenarios {
		if one.Scenario == options.Scenarios[ 0 ] && slices.Contains( one.Maps , options.Sea ) { found , ok = one , true }
	}
	return
}

// commerceKinds is the commodity hexes a sea map gets, one of each.
var commerceKinds = []string{ Quarry , Palace , Glassworks }

// commerceAtSea turns three hexes of a sea map into commodity hexes (X-12):
// coastal resource hexes of the starting island, or on a map with no starting
// island the ones against its outer ring, chosen as far apart from each other
// as they come, and of those as evenly. The land they are on is numbered
// again. Each is open, with six paths, as the sea leaves nothing to close.
func commerceAtSea( board Board , rng *rand.Rand ) ( result Board ) {
	near := board.neighbors()
	resource := func( hex int ) bool {
		switch board.Hexes[ hex ].Terrain {
		case Forest , Pasture , Fields , Hills , Mountains: return true
		}
		return false
	}
	mine := func( hex int ) bool {
		return board.Hexes[ hex ].land() && ( len( board.Start ) == 0 || has( board.Start , board.Hexes[ hex ].Region ) )
	}
	candidates := []int{}
	for i := range board.Hexes {
		if !resource( i ) || !mine( i ) { continue }
		fits := false
		for _ , next := range near[ i ] {
			// Against the open water: any sea, or the outer ring on a map
			// with no starting island.
			if board.Hexes[ next ].Terrain == Sea && ( len( board.Start ) > 0 || len( near[ next ] ) < 6 ) { fits = true }
		}
		if fits { candidates = append( candidates , i ) }
	}
	rng.Shuffle( len( candidates ) , func( i int , j int ) { candidates[ i ] , candidates[ j ] = candidates[ j ] , candidates[ i ] } )
	far := make( [][]int , len( candidates ) )
	for i , from := range candidates { far[ i ] = hexSteps( near , from ) }
	best , shortest , spread := []int{} , -1 , 0
	for a := 0; a < len( candidates ); a++ {
		for b := a + 1; b < len( candidates ); b++ {
			for c := b + 1; c < len( candidates ); c++ {
				steps := []int{ far[ a ][ candidates[ b ] ] , far[ a ][ candidates[ c ] ] , far[ b ][ candidates[ c ] ] }
				low , high := slices.Min( steps ) , slices.Max( steps )
				if low > shortest || ( low == shortest && high - low < spread ) {
					best , shortest , spread = []int{ candidates[ a ] , candidates[ b ] , candidates[ c ] } , low , high - low
				}
			}
		}
	}
	result = board
	if len( best ) < len( commerceKinds ) { return }
	kinds := slices.Clone( commerceKinds )
	rng.Shuffle( len( kinds ) , func( i int , j int ) { kinds[ i ] , kinds[ j ] = kinds[ j ] , kinds[ i ] } )
	for i , hex := range best { board.Hexes[ hex ].Terrain , board.Hexes[ hex ].Number = kinds[ i ] , 0 }
	cells := []int{}
	for i , hex := range board.Hexes {
		if mine( i ) && !commodityHex( hex.Terrain ) { cells = append( cells , i ) }
	}
	c := &chart{ board: board , rng: rng , near: near }
	if !c.number( cells ) {
		// The old numbers stay on the rest; the commodity hexes keep none.
		for _ , hex := range best { c.board.Hexes[ hex ].Number = 0 }
	}
	result = c.board
	result.Robber , result.Pirate = -1 , -1
	for i , hex := range best { result.addPlaza( hex , kinds[ i ] , true ) }
	return
}

// hexSteps is how many hexes away from start every hex is.
func hexSteps( near [][]int , start int ) ( steps []int ) {
	steps = make( []int , len( near ) )
	for i := range steps { steps[ i ] = -1 }
	steps[ start ] = 0
	for queue := []int{ start }; len( queue ) > 0; queue = queue[ 1: ] {
		for _ , next := range near[ queue[ 0 ] ] {
			if steps[ next ] < 0 {
				steps[ next ] = steps[ queue[ 0 ] ] + 1
				queue = append( queue , next )
			}
		}
	}
	return
}

// seaRaiders is where the three barbarians start on a sea map: sides between
// two resource hexes of the starting island, no two on the same hex.
func seaRaiders( board *Board , rng *rand.Rand ) ( edges []int ) {
	edges = []int{}
	sides := []int{}
	for i , edge := range board.Edges {
		if len( edge.Hexes ) != 2 || !board.roadSide( i ) { continue }
		fine := true
		for _ , hex := range edge.Hexes {
			terrain := board.Hexes[ hex ]
			if !terrain.land() || terrain.Terrain == Desert || commodityHex( terrain.Terrain ) || ( len( board.Start ) > 0 && !has( board.Start , terrain.Region ) ) { fine = false }
		}
		if fine { sides = append( sides , i ) }
	}
	rng.Shuffle( len( sides ) , func( i int , j int ) { sides[ i ] , sides[ j ] = sides[ j ] , sides[ i ] } )
	used := []int{}
	for _ , side := range sides {
		hexes := board.Edges[ side ].Hexes
		if len( edges ) == len( commerceSmall.raiders ) || has( used , hexes[ 0 ] ) || has( used , hexes[ 1 ] ) { continue }
		edges = append( edges , side )
		used = append( used , hexes... )
	}
	return
}
