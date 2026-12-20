package engine

import (
	rand "math/rand/v2"
)

// Into the Mist (S-8.3, S-9.2): the middle of the map is hidden, and a hex
// turns over when a road or a ship reaches one of its corners.

var mistMode = &seaMode{ win: 12 , board: mapMist , begin: mistBegin , placed: mistPlaced , aim: mistAim }

// mistBegin decides what is under the fog: about two thirds land, with gold
// among it, and discs for the land in a random order. With fishing one of the
// land hexes is the lake, in place of any desert (X-13).
func mistBegin( state *State , rng *rand.Rand ) {
	seats := len( state.Players )
	count := 0
	for _ , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { count++ }
	}
	land := count * 2 / 3
	desert := 0
	if seats >= 5 { desert = 1 }
	lakes := []string{}
	if state.fishing() { desert , lakes = 0 , []string{ Lake } }
	state.FogHexes = append( terrainMix( rng , land - len( lakes ) , 2 , desert ) , lakes... )
	for len( state.FogHexes ) < count { state.FogHexes = append( state.FogHexes , Sea ) }
	rng.Shuffle( count , func( i int , j int ) { state.FogHexes[ i ] , state.FogHexes[ j ] = state.FogHexes[ j ] , state.FogHexes[ i ] } )
	state.FogNumbers = discs( land - desert - len( lakes ) )
	rng.Shuffle( len( state.FogNumbers ) , func( i int , j int ) {
		state.FogNumbers[ i ] , state.FogNumbers[ j ] = state.FogNumbers[ j ] , state.FogNumbers[ i ]
	} )
}

// mistPlaced turns over every hidden hex at either end of the new piece, one
// after another, each with its own find.
func mistPlaced( state *State , seat int , edge int ) {
	for _ , end := range []int{ state.Board.Edges[ edge ].A , state.Board.Edges[ edge ].B } {
		for _ , hex := range state.Board.Vertices[ end ].Hexes {
			if state.Board.Hexes[ hex ].Terrain == Fog { state.discover( seat , hex ) }
		}
	}
}

func ( state *State ) discover( seat int , index int ) {
	if len( state.FogHexes ) == 0 { return }
	hex := &state.Board.Hexes[ index ]
	hex.Terrain = state.FogHexes[ 0 ]
	state.FogHexes = state.FogHexes[ 1: ]
	args := map[ string ]any{ "hex": index , "terrain": hex.Terrain }
	if hex.land() && hex.Terrain != Desert && hex.Terrain != Lake && len( state.FogNumbers ) > 0 {
		// The next disc, but the first that is not red for gold.
		pick := 0
		for i , number := range state.FogNumbers {
			if hex.Terrain == GoldField && red( number ) { continue }
			pick = i
			break
		}
		hex.Number = state.FogNumbers[ pick ]
		state.FogNumbers = append( append( []int{} , state.FogNumbers[ :pick ]... ) , state.FogNumbers[ pick + 1: ]... )
		args[ "number" ] = hex.Number
	}
	player := &state.Players[ seat ]
	// The token is drawn when the move is done (payFinds).
	if hex.Terrain == Lake {
		hex.Lake = append( []int{} , LakeNumbers... )
		state.Fishing.Finders = append( state.Fishing.Finders , seat )
	}
	if hex.Terrain == GoldField { state.owe( seat , ChoiceGold , 1 ) }
	if resource , produces := terrainResource[ hex.Terrain ]; produces && state.Bank[ resource ] > 0 {
		player.Hand[ resource ]++
		state.Bank[ resource ]--
		args[ "resource" ] = ResourceNames[ resource ]
	}
	state.log( seat , "discover" , args )
}

// mistAim: a hidden hex is worth about a card and the land behind it.
func mistAim( state *State , seat int , vertex int , edge int ) ( value int ) {
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == Fog { value += 45 }
	}
	return
}
