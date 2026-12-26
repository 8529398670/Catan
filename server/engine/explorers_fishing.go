package engine

import (
	rand "math/rand/v2"
	slices "slices"
)

// Fishing on Catan with an Explorers & Pirates scenario
// (docs/spec/06-combinations.md, X-25). The six fishing grounds lie along the
// west coast of the starting island, and the lake takes the place of its
// mountains 12. Fish buy a way past the pirate, a card, a resource, a road, and
// a second voyage for a ship. There are no harbors, bandit or development
// cards. Fish are no resources, so a roll that brings fish alone still pays the
// roller's gold (E-5.2). The scenarios keep their own points.

// voyageGrounds is where the grounds lie, as the hex positions of the frame:
// above the island's top row, left of rows 1, 3, 5 and 7, and below its bottom
// row. Each shares two sides, three corners, with the island.
var voyageGrounds = [][ 2 ]int{ { 4 , -12 } , { 1 , -9 } , { -1 , -3 } , { -1 , 3 } , { 1 , 9 } , { 4 , 12 } }

// voyageLake is where the lake lies: the hex of the disc 12, a mountains on
// every one of the maps.
var voyageLake = [ 2 ]int{ 2 , 0 }

// addVoyageFishing lays the lake and the grounds on a scenario's map.
func ( board *Board ) addVoyageFishing( rng *rand.Rand ) {
	for i := range board.Hexes {
		hex := &board.Hexes[ i ]
		if hex.X == voyageLake[ 0 ] && hex.Y == voyageLake[ 1 ] { hex.Terrain , hex.Number , hex.Lake = Lake , 0 , append( []int{} , LakeNumbers... ) }
	}
	board.addGrounds( rng , voyageGrounds , fishingSmall.numbers )
}

// passable is whether seat may buy a way past the pirate now: an opposing one
// at sea, not bought off yet this turn.
func ( state *State ) passable( seat int ) ( result bool ) {
	if !state.pirates() { return }
	explorers := state.Explorers
	result = explorers.Pirate >= 0 && explorers.Captain != seat && !explorers.Pass
	return
}

// again is the ships of seat's that fish can send on a second voyage: those
// that have moved this turn, once each.
func ( state *State ) again( seat int ) ( ships []int ) {
	ships = []int{}
	if !state.explorers() || seat != state.Actor || state.Phase != PhaseMain { return }
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat && !ship.Again && ( ship.MP > 0 || ship.Done ) { ships = append( ships , ship.ID ) }
	}
	return
}

// sailAgain gives a ship its movement points afresh.
func ( state *State ) sailAgain( id int ) {
	ship := &state.Explorers.Ships[ state.shipAt( id ) ]
	ship.MP , ship.Boost , ship.Done , ship.Again = 0 , false , false , true
	state.underWay( ship )
}

// ---- bots ----------------------------------------------------------------------

// botAgain is a second voyage worth its fish: the first ship that, with its
// movement points back, has somewhere to go.
func ( state *State ) botAgain( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if !state.explorers() || !state.fishing() || !state.fishBuyable( seat , FishSail ) { return }
	for _ , id := range state.again( seat ) {
		tried , explorers := *state , *state.Explorers
		explorers.Ships = slices.Clone( explorers.Ships )
		tried.Explorers = &explorers
		tried.sailAgain( id )
		if move , found := tried.botFleet( p , seat ); found && move.Ship == id {
			action , ok = Action{ Type: ActSpendFish , Fish: FishSail , Ship: id } , true
			return
		}
	}
	return
}
