package engine

import (
	rand "math/rand/v2"
)

// Explorers & Pirates' Fish for Catan (E-19): everything of Pirate Lairs
// (pirates.go) on the same map, with the starting island's land shuffled
// (its numbers stay put), no sea among the face-down hexes, one goose gold
// field fewer, and five fish shoals in their place: sea hexes that carry a
// die face. A council hex east of the island takes deliveries at two docks.
//
// Once a movement phase the player on turn may cast for fish: a die that
// matches a shoal found and free puts a fish haul on it. A ship with both
// carrying spaces empty takes a haul from a shoal it touches, and a ship
// with a haul touching a dock delivers it, a space along the fish track. A
// pirate ship put on a shoal scares its haul back to the supply. The track
// pays like the lairs one, and its leader holds a bonus tile. Played to 15.

// Fish for Catan's own moves.
const (
	ActCastNet     = "cast_net"
	ActCatchFish   = "catch_fish"
	ActDeliverFish = "deliver_fish"
)

const (
	// CargoFish is a fish haul aboard: it fills both carrying spaces.
	CargoFish = "fish_haul"
	// FishHauls is the hauls in the supply (E-2.2).
	FishHauls = 6
)

// shoalFaces is the die faces of each region's three shoals, parrot then
// goose (E-2.3). Fish for Catan uses two of the parrot ones, picked at
// random, and all three goose ones (E-19).
var shoalFaces = [][]int{ { 1 , 2 , 3 } , { 4 , 5 , 6 } }

// The council hex's place in pirateLairsRows: the first sea east of the
// island in the fixed pasture's row (E-16.4). Its docks are its upper right
// and lower left sides, opposite each other and away from the land (E-24
// item 9: the printed hex is not in the sources).
const (
	councilRow    = 3
	councilColumn = 3
)

// councilDocks is the docked sides, by the corners (of cornerOffsets) at
// their ends.
var councilDocks = [][ 2 ]int{ { 0 , 1 } , { 3 , 4 } }

// NewFishBoard lays out the map of E-19: Pirate Lairs' with the council hex.
func NewFishBoard() ( board Board ) {
	rows := make( [][]mapCell , len( pirateLairsRows ) )
	for i , row := range pirateLairsRows { rows[ i ] = append( []mapCell{} , row... ) }
	rows[ councilRow ][ councilColumn ].kind = "c"
	board = explorersBoard( rows )
	return
}

// fishMission is whether the game is Fish for Catan.
func ( state *State ) fishMission() ( result bool ) {
	result = state.explorers() && state.Options.Scenario == ScenarioFish
	return
}

// startFish deals the shoals' faces, shuffles the starting island, puts the
// hauls beside the board, readies the fish track and marks the docks.
func ( state *State ) startFish( rng *rand.Rand ) {
	explorers := state.Explorers
	explorers.Faces = [][]int{}
	for deck , faces := range shoalFaces {
		faces = append( []int{} , faces... )
		rng.Shuffle( len( faces ) , func( i int , j int ) { faces[ i ] , faces[ j ] = faces[ j ] , faces[ i ] } )
		// The parrot region has two shoals: the third face stays in the box.
		if deck == 0 { faces = faces[ :2 ] }
		explorers.Faces = append( explorers.Faces , faces )
	}
	state.shuffleIsland( rng )
	count := len( state.Players )
	explorers.HaulSupply = FishHauls
	explorers.Hauls = []int{}
	explorers.Fish , explorers.FishArrived = make( []int , count ) , make( []int , count )
	explorers.Fisher = -1
	explorers.Docks = []int{}
	board := &state.Board
	for _ , hex := range board.Hexes {
		if !hex.Council { continue }
		for _ , dock := range councilDocks { explorers.Docks = append( explorers.Docks , board.sideBetween( hex.Vertices[ dock[ 0 ] ] , hex.Vertices[ dock[ 1 ] ] ) ) }
	}
}

// shuffleIsland lays the starting island's land hexes out at random, all
// but the pasture printed on the frame; the number discs stay where they
// are (E-16.1).
func ( state *State ) shuffleIsland( rng *rand.Rand ) {
	board := &state.Board
	frame := len( pirateLairsRows[ 0 ] ) + len( pirateLairsRows[ 1 ] ) + len( pirateLairsRows[ 2 ] )
	spots , terrains := []int{} , []string{}
	for i , hex := range board.Hexes {
		if i == frame || !hex.land() || hex.Region != 0 { continue }
		spots , terrains = append( spots , i ) , append( terrains , hex.Terrain )
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	for i , spot := range spots { board.Hexes[ spot ].Terrain = terrains[ i ] }
}

// councilSea is whether edge is a side of the council hex away from land:
// nothing is built there, ships included (E-16.4, E-24 item 18).
func ( board *Board ) councilSea( edge int ) ( result bool ) {
	council , land := false , false
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Council { council = true }
		if board.Hexes[ hex ].land() { land = true }
	}
	result = council && !land
	return
}

// atDock is whether a ship on edge may deliver at the council: it lies on a
// docked side or touches one of its ends (E-16.4).
func ( state *State ) atDock( edge int ) ( result bool ) {
	side := state.Board.Edges[ edge ]
	for _ , dock := range state.Explorers.Docks {
		other := state.Board.Edges[ dock ]
		if edge == dock || side.A == other.A || side.A == other.B || side.B == other.A || side.B == other.B { result = true }
	}
	return
}

// hasHaul is whether a fish haul lies on hex.
func ( state *State ) hasHaul( hex int ) ( result bool ) {
	result = state.Explorers != nil && has( state.Explorers.Hauls , hex )
	return
}

// scareFish sends a haul on hex back to the supply: a pirate ship came
// (E-10.2 step 4).
func ( state *State ) scareFish( hex int ) {
	if !state.fishMission() || !state.hasHaul( hex ) { return }
	explorers := state.Explorers
	explorers.Hauls = without( explorers.Hauls , []int{ hex } )
	explorers.HaulSupply++
	state.log( -1 , "fish_scared" , map[ string ]any{ "hex": hex } )
}

// canNet is whether the player on turn may still cast for fish: once a
// movement phase, in the main phase with no trade open (E-13.2).
func ( state *State ) canNet() ( result bool ) {
	result = state.fishMission() && state.Phase == PhaseMain && state.Trade == nil && !state.Explorers.Netted
	return
}

// castNet rolls a die for seat: a shoal found with that face, free of a
// haul and of the pirate, gets a haul from the supply. It starts the
// movement phase and ends the movement of the ship under way, as a cast is
// made between ships (E-13.2).
func ( state *State ) castNet( rng *rand.Rand , seat int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	if !state.fishMission() {
		err = refuse( "this scenario has no fish" )
		return
	}
	explorers := state.Explorers
	if explorers.Netted {
		err = refuse( "you have already cast for fish this turn" )
		return
	}
	explorers.Netted , explorers.Moving = true , true
	if index := state.shipAt( explorers.Sailing ); index >= 0 { explorers.Ships[ index ].Done = true }
	explorers.Sailing = 0
	face := rng.IntN( 6 ) + 1
	args := map[ string ]any{ "face": face , "hex": -1 }
	for i , hex := range state.Board.Hexes {
		if hex.Shoal != face { continue }
		if state.hasHaul( i ) || explorers.Pirate == i || explorers.HaulSupply == 0 { break }
		explorers.Hauls = append( explorers.Hauls , i )
		explorers.HaulSupply--
		args[ "hex" ] = i
	}
	state.log( seat , "cast_net" , args )
	return
}

// catches is the shoals a ship can take a haul from: ones it touches with a
// haul on them, while both its carrying spaces are free (E-13.3).
func ( state *State ) catches( ship Vessel ) ( hexes []int ) {
	hexes = []int{}
	if !state.fishMission() || room( ship.Cargo ) < cargoSize( CargoFish ) { return }
	for _ , hex := range state.Explorers.Hauls {
		if state.Board.touchesHex( ship.Edge , hex ) { hexes = append( hexes , hex ) }
	}
	return
}

// canDeliver is whether a ship carrying a haul is at a dock (E-13.3).
func ( state *State ) canDeliver( ship Vessel ) ( result bool ) {
	result = state.fishMission() && cargoCount( ship.Cargo , CargoFish ) > 0 && state.atDock( ship.Edge )
	return
}

// catchFish loads the haul on hex into a ship of seat's. The ship may sail
// on afterward.
func ( state *State ) catchFish( seat int , id int , hex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !has( state.catches( *ship ) , hex ) {
		err = refuse( "that ship cannot take a fish haul there" )
		return
	}
	explorers := state.Explorers
	explorers.Moving = true
	explorers.Hauls = without( explorers.Hauls , []int{ hex } )
	ship.Cargo = append( ship.Cargo , CargoFish )
	state.log( seat , "catch_fish" , map[ string ]any{ "ship": id , "hex": hex } )
	return
}

// deliverFish hands a ship's haul in at the council: it goes back to the
// supply and seat moves a space along the fish track.
func ( state *State ) deliverFish( seat int , id int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !state.canDeliver( *ship ) {
		err = refuse( "that ship has no fish haul at a dock" )
		return
	}
	explorers := state.Explorers
	explorers.Moving = true
	ship.Cargo = cargoWithout( ship.Cargo , CargoFish )
	explorers.HaulSupply++
	state.log( seat , "deliver_fish" , map[ string ]any{ "ship": id } )
	state.progress( seat , MissionFish )
	return
}
