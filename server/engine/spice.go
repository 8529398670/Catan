package engine

import (
	rand "math/rand/v2"
)

// Explorers & Pirates' Spices for Catan (E-20): the fish of Fish for Catan
// (fish.go) and a spice mission in place of the pirate lairs one. Its map is
// a hex wider, with no gold fields: all six fish shoals and six spice farms
// are among the face-down hexes.
//
// A farm found holds a sack of spice for every player. A ship touching one
// puts a crew on it, once a player, and takes a sack aboard in the crew's
// place; the crew stays for good. From then on its owner may build on the
// farm's sides and corners, and has its advantage: a movement point more for
// every ship, a second face that chases a pirate away, or a card sold for a
// gold each action phase. Each region has one farm of each kind, and both of
// a kind add up. A ship at a dock of the council delivers its sacks, a space
// along the spice track each. Played to 15.

// Spices for Catan's own moves.
const (
	ActDeliverSpice = "deliver_spice"
	ActSellCard     = "sell_card"
)

const (
	// CargoSack is a sack of spice aboard: it fills one carrying space.
	CargoSack = "spice_sack"
	// SpiceSacks is the sacks in the supply (E-2.2).
	SpiceSacks = 24
)

// What a spice farm gives whoever has a crew there (E-14.4).
const (
	PerkSwift  = "swift"
	PerkPirate = "pirate"
	PerkGold   = "fast_gold"
)

// perkFaces is the die face on each region's pirate farm, parrot then goose.
// The sources give a 5 and a 4 but not which region has which (E-24 item 20).
var perkFaces = []int{ 5 , 4 }

// Farm is a spice farm found: its hex, its advantage and, for a pirate one,
// the die face that chases a pirate away; the sacks left on it, and the
// seats with a crew there, in the order they came.
type Farm struct {
	Hex   int    `json:"hex"`
	Perk  string `json:"perk"`
	Face  int    `json:"face,omitempty"`
	Sacks int    `json:"sacks"`
	Crews []int  `json:"crews"`
}

// The map of E-20, read from the printed one: the island and the council hex
// of Fish for Catan, and both regions a hex wider, with two gaps in the row
// nearest the middle. The island's land is shuffled in startFish.
var spiceRows = [][]mapCell{
	{ { 3 , Pasture , 11 } , { 5 , Forest , 9 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "n" , 0 } , { 13 , "n" , 0 } , { 15 , "n" , 0 } , { 17 , "n" , 0 } },
	{ { 2 , Fields , 3 } , { 4 , Pasture , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "n" , 0 } , { 12 , "n" , 0 } , { 14 , "n" , 0 } , { 16 , "n" , 0 } , { 18 , "n" , 0 } },
	{ { 1 , Hills , 4 } , { 3 , Mountains , 10 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "n" , 0 } , { 11 , "n" , 0 } , { 13 , "s" , 0 } , { 15 , "n" , 0 } , { 17 , "s" , 0 } , { 19 , "n" , 0 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 12 } , { 4 , Forest , 8 } , { 6 , "c" , 0 } , { 8 , "s" , 0 } , { 10 , "s" , 0 } , { 12 , "s" , 0 } , { 14 , "s" , 0 } , { 16 , "s" , 0 } , { 18 , "s" , 0 } },
	{ { 1 , Fields , 10 } , { 3 , Pasture , 4 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "g" , 0 } , { 11 , "g" , 0 } , { 13 , "s" , 0 } , { 15 , "g" , 0 } , { 17 , "s" , 0 } , { 19 , "g" , 0 } },
	{ { 2 , Forest , 11 } , { 4 , Mountains , 6 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "g" , 0 } , { 12 , "g" , 0 } , { 14 , "g" , 0 } , { 16 , "g" , 0 } , { 18 , "g" , 0 } },
	{ { 3 , Hills , 3 } , { 5 , Forest , 5 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "g" , 0 } , { 13 , "g" , 0 } , { 15 , "g" , 0 } , { 17 , "g" , 0 } },
}

// NewSpiceBoard lays out the map of E-20.
func NewSpiceBoard() ( board Board ) {
	board = explorersBoard( spiceRows )
	return
}

// spiceMission is whether the scenario has spice farms and the spice track:
// Spices for Catan and Explorers & Pirates (voyage.go).
func ( state *State ) spiceMission() ( result bool ) {
	result = state.explorers() && ( state.Options.Plays( ScenarioSpices ) || state.Options.Plays( ScenarioVoyage ) )
	return
}

// startSpices shuffles each region's three farms, puts the sacks beside the
// board and readies the spice track.
func ( state *State ) startSpices( rng *rand.Rand ) {
	explorers := state.Explorers
	explorers.Perks = [][]string{}
	for range perkFaces {
		perks := []string{ PerkSwift , PerkPirate , PerkGold }
		rng.Shuffle( len( perks ) , func( i int , j int ) { perks[ i ] , perks[ j ] = perks[ j ] , perks[ i ] } )
		explorers.Perks = append( explorers.Perks , perks )
	}
	count := len( state.Players )
	explorers.SackSupply = state.spiceSacks()
	explorers.Farms = []Farm{}
	explorers.Spice , explorers.SpiceArrived = make( []int , count ) , make( []int , count )
	explorers.Merchant = -1
}

// foundFarm puts a farm just turned over on the board, a sack on it for each
// player (E-14.1), and is what it turned out to be.
func ( state *State ) foundFarm( hex int ) ( farm Farm ) {
	explorers := state.Explorers
	farm = Farm{ Hex: hex , Crews: []int{} , Sacks: min( len( state.Players ) , explorers.SackSupply ) }
	deck := state.Board.Hexes[ hex ].Region - 1
	if deck >= 0 && deck < len( explorers.Perks ) && len( explorers.Perks[ deck ] ) > 0 {
		farm.Perk , explorers.Perks[ deck ] = explorers.Perks[ deck ][ 0 ] , explorers.Perks[ deck ][ 1: ]
		if farm.Perk == PerkPirate { farm.Face = perkFaces[ deck ] }
	}
	explorers.SackSupply -= farm.Sacks
	explorers.Farms = append( explorers.Farms , farm )
	return
}

// farmOn is the index in Farms of the farm on hex, -1 for none.
func ( state *State ) farmOn( hex int ) ( index int ) {
	index = -1
	if state.Explorers == nil { return }
	for i , farm := range state.Explorers.Farms {
		if farm.Hex == hex { index = i }
	}
	return
}

// perks is how many farms with this advantage seat has a crew on.
func ( state *State ) perks( seat int , perk string ) ( count int ) {
	if state.Explorers == nil { return }
	for _ , farm := range state.Explorers.Farms {
		if farm.Perk == perk && has( farm.Crews , seat ) { count++ }
	}
	return
}

// chases is whether seat's roll of face drives a pirate away: a 6, or the
// face of a pirate farm it has a crew on (E-10.4).
func ( state *State ) chases( seat int , face int ) ( result bool ) {
	result = face >= ChaseFace
	for _ , farm := range state.Explorers.Farms {
		if farm.Perk == PerkPirate && farm.Face == face && has( farm.Crews , seat ) { result = true }
	}
	return
}

// befriends is the farms a ship can put a crew on (E-14.2): ones it touches
// where its owner has none yet.
func ( state *State ) befriends( ship Vessel ) ( hexes []int ) {
	hexes = []int{}
	if !state.spiceMission() || cargoCount( ship.Cargo , CargoCrew ) == 0 { return }
	for _ , farm := range state.Explorers.Farms {
		if farm.Sacks > 0 && !has( farm.Crews , ship.Seat ) && state.Board.touchesHex( ship.Edge , farm.Hex ) { hexes = append( hexes , farm.Hex ) }
	}
	return
}

// befriend puts a crew from ship on the farm on hex, which landCrew has
// checked, and takes a sack aboard in its place. The advantage holds at once.
func ( state *State ) befriend( ship *Vessel , hex int ) {
	explorers := state.Explorers
	farm := &explorers.Farms[ state.farmOn( hex ) ]
	ship.Cargo = append( cargoWithout( ship.Cargo , CargoCrew ) , CargoSack )
	farm.Crews = append( farm.Crews , ship.Seat )
	farm.Sacks--
	swift := state.perks( ship.Seat , PerkSwift )
	for i := range explorers.Ships {
		if explorers.Ships[ i ].Seat == ship.Seat { explorers.Ships[ i ].Swift = swift }
	}
	args := map[ string ]any{ "ship": ship.ID , "hex": hex , "perk": farm.Perk }
	if farm.Face > 0 { args[ "face" ] = farm.Face }
	state.log( ship.Seat , "befriend" , args )
}

// canDeliverSpice is whether a ship carrying sacks is at a dock (E-14.3).
func ( state *State ) canDeliverSpice( ship Vessel ) ( result bool ) {
	result = state.spiceMission() && cargoCount( ship.Cargo , CargoSack ) > 0 && state.atDock( ship.Edge )
	return
}

// deliverSpice hands in every sack a ship carries at the council: they go
// back to the supply and seat moves a space along the spice track for each.
func ( state *State ) deliverSpice( seat int , id int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !state.canDeliverSpice( *ship ) {
		err = refuse( "that ship has no spice at a dock" )
		return
	}
	state.Explorers.Moving = true
	sacks := cargoCount( ship.Cargo , CargoSack )
	for i := 0; i < sacks; i++ { ship.Cargo = cargoWithout( ship.Cargo , CargoSack ) }
	state.Explorers.SackSupply += sacks
	state.log( seat , "deliver_spice" , map[ string ]any{ "ship": id , "sacks": sacks } )
	for i := 0; i < sacks; i++ { state.progress( seat , MissionSpices ) }
	return
}

// sales is how many cards seat may still sell for a gold this turn: one for
// each fast gold farm with its crew (E-6.3).
func ( state *State ) sales( seat int ) ( count int ) {
	if !state.spiceMission() || seat != state.Actor { return }
	count = max( 0 , state.perks( seat , PerkGold ) - state.Explorers.Sold )
	return
}

// canSell is whether seat may sell a card now: in its action phase, with a
// sale left and a card to sell.
func ( state *State ) canSell( seat int ) ( result bool ) {
	result = state.sales( seat ) > 0 && state.Trade == nil && state.mainPhase() == nil && state.Players[ seat ].Hand.Total() > 0
	return
}

// sellCard is seat selling one card to the supply for a gold (E-6.3).
func ( state *State ) sellCard( seat int , name string ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.Trade != nil {
		err = refuse( "close your trade offer first" )
		return
	}
	if state.sales( seat ) == 0 {
		err = refuse( "you have no sale of a card for gold left this turn" )
		return
	}
	resource := Resource( name )
	// With Cities & Knights a commodity sells too (X-24).
	if state.Cities != nil { resource = Card( name ) }
	if resource < 0 {
		err = refuse( "choose a resource" )
		return
	}
	player := &state.Players[ seat ]
	if player.Hand[ resource ] == 0 {
		err = refuse( "you do not have that card" )
		return
	}
	player.Hand[ resource ]--
	state.Bank[ resource ]++
	player.Gold++
	state.Explorers.Sold++
	state.log( seat , "sell_card" , map[ string ]any{ "resource": name } )
	return
}
