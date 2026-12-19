package engine

import (
	rand "math/rand/v2"
)

// seaMode is one sea map and what its rules change. A nil hook changes
// nothing. The rest of the engine asks State.mode and never names a mode.
type seaMode struct {
	// win is the points the map is played to, bonus what the first settlement
	// on each new island pays.
	win   int
	bonus int
	// Pieces and awards the mode plays without. On a map with no_pirate any
	// figure on the sea is the mode's own and keeps no ship away.
	no_bandit bool
	no_pirate bool
	no_route  bool
	// cities is whether the map can be played with Cities & Knights (C-15).
	cities    bool

	board func( rng *rand.Rand , seats int ) Board
	// begin runs once the seats, the bank and the deck are there.
	begin func( state *State , rng *rand.Rand )
	// settle, sail and bandit narrow where a settlement, a ship and the
	// bandit may go; moored is a ship that may not move.
	settle func( state *State , seat int , vertex int , setup bool ) bool
	sail   func( state *State , seat int , edge int ) bool
	moored func( state *State , seat int , edge int ) bool
	bandit func( state *State , hex int ) bool
	// pirate_ready is whether seat may move the pirate yet.
	pirate_ready func( state *State , seat int ) bool
	// placed follows a new or moved piece; rolled the dice, before they pay;
	// produced the payout; ending the end of an action phase.
	placed   func( state *State , seat int , edge int )
	rolled   func( state *State , rng *rand.Rand )
	produced func( state *State , sum int )
	ending   func( state *State , rng *rand.Rand , seat int )
	// knight replaces what a knight does: called to ask, then with play set.
	knight func( state *State , seat int , play bool ) error
	// act is the mode's own moves.
	act func( state *State , seat int , action Action ) error
	// points adds to a seat's points; won has the last word on winning, given
	// whether the points are enough.
	points func( state *State , seat int ) int
	won    func( state *State , seat int , enough bool ) bool

	// For the bots (bot_routes.go): aim is what reaching a corner or sailing an
	// edge is worth beyond a settlement there, goals the mode's own builds.
	aim   func( state *State , seat int , vertex int , edge int ) int
	goals func( state *State , p *BotProfile , seat int ) []botGoal
}

// SeaMaps is every sea map's id, in the order the page lists them.
var SeaMaps = []string{ "islets" , "archipelago" , "mist" , "divide" , "castaways" , "weavers" , "corsairs" , "works" , "open" }

// seaModes is filled in here rather than where it is declared, as the hooks
// themselves look modes up.
var seaModes map[ string ]*seaMode

func init() {
	seaModes = map[ string ]*seaMode{
		"islets":      { win: 14 , bonus: 2 , cities: true , board: mapIslets },
		"archipelago": { win: 13 , bonus: 2 , board: mapArchipelago },
		"mist":        mistMode,
		"divide":      { win: 14 , bonus: 2 , cities: true , board: mapDivide },
		"castaways":   castawaysMode,
		"weavers":     weaversMode,
		"corsairs":    corsairsMode,
		"works":       worksMode,
		"open":        { win: 12 , bonus: 1 , board: mapOpen },
	}
}

// ValidSea is whether id names a sea map.
func ValidSea( id string ) ( result bool ) {
	_ , result = seaModes[ id ]
	return
}

// ValidCitiesSea is whether id names a sea map that Cities & Knights can be
// played on.
func ValidCitiesSea( id string ) ( result bool ) {
	mode , found := seaModes[ id ]
	result = found && mode.cities
	return
}

// mode is the sea map this game is played on, nil for the base game.
func ( state *State ) mode() ( result *seaMode ) {
	result = seaModes[ state.Options.Sea ]
	return
}
