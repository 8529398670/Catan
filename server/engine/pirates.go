package engine

import (
	rand "math/rand/v2"
	strconv "strconv"
)

// Explorers & Pirates' Pirate Lairs (E-18): everything of Land Ho!
// (explorers.go) and the pirates. A gold field turned over is locked by a
// pirate lair, its number face down, until three crews stand on it; at the
// end of that turn everyone with a crew there takes 2 gold and moves a space
// along the pirate lairs mission track, and the strongest of them (a die
// and their crews) moves another and takes a crew home. The hex then shows
// its number and pays 2 gold to each building beside it.
//
// Crews are built like settlers and travel in ships and harbor settlements,
// a crew filling one of the two carrying spaces and a settler both. Every
// player has a pirate ship; a 7 puts the roller's to sea on a hex away from
// the starting island, sending home any other, and it robs a rival with a
// ship beside it. Ships pay a gold to sail past an opposing pirate, and an
// unmoved ship beside one may try to chase it away with a 6. The mission
// track pays points by space, and its leader holds a bonus tile worth one.
//
// The starting pieces are placed in three rounds (E-16.3): a harbor
// settlement on one of the starting island's marked east-coast corners, in
// turn order; a settlement anywhere on the island, in reverse order, which
// pays its resources; then a road beside the settlement and a ship carrying
// a settler beside the harbor settlement, in turn order. With two players
// each also places a neutral harbor settlement and a neutral settlement
// (E-16.5).

// Pirate Lairs' own moves.
const (
	ActBuildCrew   = "build_crew"
	ActLandCrew    = "land_crew"
	ActBoardCrew   = "board_crew"
	ActChasePirate = "chase_pirate"
)

// ChoicePirateShip is where the seat's pirate ship goes: hex, one of the
// spots. Other is the hex it may not stay on.
const ChoicePirateShip = "pirate_ship"

const (
	// LairCrews is the crews that take a lair; LairGold what each player
	// with a crew there takes, and FieldGold what a captured gold field
	// pays each building beside it (E-12).
	LairCrews = 3
	LairGold  = 2
	FieldGold = 2
	// ChaseFace is the die that chases a pirate away (E-10.4).
	ChaseFace = 6
	// TrackSpaces is the spaces of a mission track past its start, and
	// BonusPoints what its bonus tile is worth (E-11).
	TrackSpaces = 7
	BonusPoints = 1
)

// trackPoints is the points of each space of the pirate lairs track, the
// start first (E-2.6).
var trackPoints = []int{ 0 , 1 , 1 , 2 , 2 , 2 , 3 , 3 }

// lairTokens is the numbers on the lair tokens. The sources do not give
// them (E-24 item 12); these are the leftover middle numbers of the two
// stacks, avoiding the 6 and 8.
var lairTokens = []int{ 3 , 4 , 5 , 9 , 10 , 11 }

// Lair is a gold field found: its hex, the seats of the crews on it in the
// order they came, and the number of its token, which nobody sees until it
// is captured. Taken is set when the third crew lands; the capture is
// carried out at the end of that turn (E-12.3), which sets Captured.
type Lair struct {
	Hex      int   `json:"hex"`
	Crews    []int `json:"crews"`
	Number   int   `json:"number,omitempty"`
	Taken    bool  `json:"taken,omitempty"`
	Captured bool  `json:"captured,omitempty"`
}

// ---- setup --------------------------------------------------------------------

// startPirates gives everyone crews and a place on the track, shuffles the
// lair tokens, marks the starting corners, and lays out the three rounds of
// the setup.
func ( state *State ) startPirates( rng *rand.Rand ) {
	explorers := state.Explorers
	count := len( state.Players )
	if state.lairMission() {
		explorers.Tokens = append( []int{} , lairTokens... )
		if state.largeVoyage() { explorers.Tokens = append( []int{} , largeLairTokens... ) }
		rng.Shuffle( len( explorers.Tokens ) , func( i int , j int ) { explorers.Tokens[ i ] , explorers.Tokens[ j ] = explorers.Tokens[ j ] , explorers.Tokens[ i ] } )
		explorers.Track , explorers.Arrived = make( []int , count ) , make( []int , count )
	}
	for i := range state.Players { state.Players[ i ].Crews = CrewPieces }
	// Five and six players deal the island's land out in every scenario
	// (E-22.2); the others leave that to startFish.
	if state.largeVoyage() && !state.fishMission() { state.shuffleIsland( rng ) }
	// Two corners beside each row's easternmost island hex: its upper and
	// lower right (E-18).
	explorers.Starts = []int{}
	index := 0
	for _ , row := range state.pirateRows() {
		last := -1
		for column , cell := range row {
			if len( cell.kind ) > 1 { last = index + column }
		}
		corners := state.Board.Hexes[ last ].Vertices
		explorers.Starts = append( explorers.Starts , corners[ 1 ] , corners[ 2 ] )
		index += len( row )
	}
	order := []int{}
	for i := 0; i < count; i++ { order = append( order , ( state.First + i ) % count ) }
	add := func( round int , neutral bool , seats ...int ) {
		for _ , seat := range seats {
			state.SetupOrder = append( state.SetupOrder , seat )
			explorers.Rounds = append( explorers.Rounds , round )
			explorers.Neutral = append( explorers.Neutral , neutral )
		}
	}
	state.SetupOrder , state.SetupIndex = []int{} , 0
	reverse := []int{}
	for i := count - 1; i >= 0; i-- { reverse = append( reverse , order[ i ] ) }
	add( 1 , false , order... )
	if count == 2 { add( 1 , true , order... ) }
	add( 2 , false , reverse... )
	if count == 2 { add( 2 , true , reverse... ) }
	add( 3 , false , order... )
}

// lairMission is whether the scenario has pirate lairs and their track
// (E-12): every one with pirates but Spices for Catan.
func ( state *State ) lairMission() ( result bool ) {
	result = state.pirates() && !state.Options.Plays( ScenarioSpices )
	return
}

// pirateRows is the printed map the scenario is laid out from. All of them
// have the same starting island, hex for hex, and a bigger one for five and
// six players.
func ( state *State ) pirateRows() ( rows [][]mapCell ) {
	rows = pirateLairsRows
	if state.largeVoyage() {
		rows = largeRows( state.Options.voyage() )
		return
	}
	switch state.Options.voyage() {
	case ScenarioSpices:
		rows = spiceRows
	case ScenarioVoyage:
		rows = voyageRows
	}
	return
}

// pirateSetup is whether Pirate Lairs' starting pieces are being placed.
func ( state *State ) pirateSetup() ( result bool ) {
	result = state.pirates() && ( state.Phase == PhaseSetupSettlement || state.Phase == PhaseSetupRoad ) && state.SetupIndex < len( state.Explorers.Rounds )
	return
}

// setupRound is what the present setup turn places, 0 outside the setup,
// and whether it is a neutral piece.
func ( state *State ) setupRound() ( round int , neutral bool ) {
	if !state.pirateSetup() { return }
	round , neutral = state.Explorers.Rounds[ state.SetupIndex ] , state.Explorers.Neutral[ state.SetupIndex ]
	return
}

// setupSpots is where the present setup turn's building may go: a marked
// corner for a harbor settlement, any corner of the starting island for a
// settlement, clear of others by the distance rule.
func ( state *State ) setupSpots( seat int ) ( spots []int ) {
	spots = []int{}
	round , _ := state.setupRound()
	board := &state.Board
	switch round {
	case 1:
		for _ , vertex := range state.Explorers.Starts {
			if board.clearSpot( vertex ) { spots = append( spots , vertex ) }
		}
	case 2:
		for i := range board.Vertices {
			if state.settlementSpot( seat , i , true ) { spots = append( spots , i ) }
		}
	}
	return
}

// setupRoute is the road or the ship the present round 3 turn places: the
// road beside the seat's settlement first, then the ship beside its harbor
// settlement.
func ( state *State ) setupRoute( seat int ) ( roads []int , ships []int ) {
	roads , ships = []int{} , []int{}
	if round , _ := state.setupRound(); round != 3 || state.Phase != PhaseSetupRoad { return }
	if state.Explorers.Launch {
		ships = state.shipSpotsExplorers( seat )
		return
	}
	roads = state.roadSpots( seat , state.SetupVertex )
	return
}

// setupPlace puts down the present setup turn's building on vertex.
func ( state *State ) setupPlace( seat int , vertex int ) ( err error ) {
	round , neutral := state.setupRound()
	if state.Phase != PhaseSetupSettlement || !has( state.setupSpots( seat ) , vertex ) {
		err = refuse( "you cannot place that there" )
		if round == 1 { err = refuse( "a harbor settlement starts on a marked corner of the east coast, clear of the others" ) }
		return
	}
	corner := &state.Board.Vertices[ vertex ]
	switch {
	case neutral:
		corner.Neutral , corner.Port = true , round == 1
		state.log( seat , "place_neutral" , map[ string ]any{ "vertex": vertex , "harbor": round == 1 } )
	case round == 1:
		corner.Owner , corner.Port = seat , true
		state.Players[ seat ].Ports--
		state.log( seat , "build_harbor" , map[ string ]any{ "vertex": vertex } )
	default:
		corner.Owner = seat
		player := &state.Players[ seat ]
		state.startHome( seat , vertex )
		kind := "build_settlement"
		if corner.City { kind = "build_city" }
		state.log( seat , kind , map[ string ]any{ "vertex": vertex } )
		got := Res{}
		for _ , hex := range corner.Hexes {
			if made := got.Plus( state.hexYield( state.Board.Hexes[ hex ].Terrain , false ) ); state.Bank.Has( made ) { got = made }
		}
		player.Hand = player.Hand.Plus( got )
		state.Bank = state.Bank.Minus( got )
		if got.Total() > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": map[ string ]any{ strconv.Itoa( seat ): got } } ) }
		state.fishStart( seat , vertex )
	}
	state.nextPirateSetup()
	return
}

// setupRoad puts down a round 3 road beside the seat's settlement; the ship
// comes next.
func ( state *State ) setupRoad( seat int , edge int ) ( err error ) {
	roads , _ := state.setupRoute( seat )
	if !has( roads , edge ) {
		err = refuse( "the road must join your settlement" )
		return
	}
	state.Board.Edges[ edge ].lay( seat , KindRoad )
	state.Players[ seat ].Roads--
	state.log( seat , "build_road" , map[ string ]any{ "edge": edge } )
	state.Explorers.Launch = true
	return
}

// setupShip puts a round 3 ship carrying a settler beside the seat's
// harbor settlement.
func ( state *State ) setupShip( seat int , edge int ) ( err error ) {
	_ , ships := state.setupRoute( seat )
	if !has( ships , edge ) {
		err = refuse( "the ship goes on an empty sea side beside your harbor settlement" )
		return
	}
	state.launch( seat , edge , []string{ CargoSettler } )
	state.Players[ seat ].Settlers--
	state.log( seat , "build_vessel" , map[ string ]any{ "edge": edge , "ship": state.Explorers.NextID - 1 } )
	state.Explorers.Launch = false
	state.nextPirateSetup()
	return
}

// nextPirateSetup hands the setup to its next turn, or starts the game.
func ( state *State ) nextPirateSetup() {
	state.SetupIndex++
	state.SetupVertex = -1
	if state.SetupIndex < len( state.SetupOrder ) {
		state.Actor = state.SetupOrder[ state.SetupIndex ]
		state.Phase = PhaseSetupSettlement
		if state.Explorers.Rounds[ state.SetupIndex ] == 3 {
			state.Phase = PhaseSetupRoad
			state.SetupVertex = state.home( state.Actor )
		}
		return
	}
	state.Turn = state.First
	state.Actor = state.First
	state.TurnNo = 1
	state.Phase = PhaseRoll
	state.log( state.Turn , "turn" , map[ string ]any{ "turn": state.TurnNo } )
}

// home is seat's settlement on the starting island, -1 for none.
func ( state *State ) home( seat int ) ( vertex int ) {
	vertex = -1
	for i , corner := range state.Board.Vertices {
		if corner.Owner == seat && !corner.Port && vertex < 0 { vertex = i }
	}
	return
}

// ---- the board -----------------------------------------------------------------

// lairOn is the index in Lairs of the lair on hex, -1 for none.
func ( state *State ) lairOn( hex int ) ( index int ) {
	index = -1
	if state.Explorers == nil { return }
	for i , lair := range state.Explorers.Lairs {
		if lair.Hex == hex { index = i }
	}
	return
}

// locked is whether hex is a gold field whose lair is not captured yet.
func ( state *State ) locked( hex int ) ( result bool ) {
	if !state.pirates() || state.Board.Hexes[ hex ].Terrain != GoldField { return }
	index := state.lairOn( hex )
	result = index < 0 || !state.Explorers.Lairs[ index ].Captured
	return
}

// closedTo is whether hex takes no building of seat's yet (E-7.1): a locked
// gold field, or a spice farm seat has no crew on.
func ( state *State ) closedTo( seat int , hex int ) ( result bool ) {
	result = state.locked( hex )
	if index := state.farmOn( hex ); index >= 0 && !has( state.Explorers.Farms[ index ].Crews , seat ) { result = true }
	return
}

// lockedCorner and lockedSide are whether a corner or a side belongs to a
// hex that takes no building of seat's yet.
func ( state *State ) lockedCorner( seat int , vertex int ) ( result bool ) {
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.closedTo( seat , hex ) { result = true }
	}
	return
}

func ( state *State ) lockedSide( seat int , edge int ) ( result bool ) {
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.closedTo( seat , hex ) { result = true }
	}
	return
}

// touchesHex is whether a ship on edge touches hex: one of the edge's ends
// is one of its corners (E-1).
func ( board *Board ) touchesHex( edge int , hex int ) ( result bool ) {
	side := board.Edges[ edge ]
	corners := board.Hexes[ hex ].Vertices[ : ]
	result = has( corners , side.A ) || has( corners , side.B )
	return
}

// homeIsland is whether hex shares a side with a land hex of the starting
// island (whose land is all that was face up at the start).
func ( board *Board ) homeIsland( hex int ) ( result bool ) {
	for _ , edge := range board.Edges {
		if !has( edge.Hexes , hex ) { continue }
		for _ , other := range edge.Hexes {
			if other != hex && board.Hexes[ other ].land() && board.Hexes[ other ].Region == 0 { result = true }
		}
	}
	return
}

// pirateHexes is where a pirate ship may be put (E-10.1): a face-up sea hex
// not beside the starting island, other than not.
func ( state *State ) pirateHexes( not int ) ( hexes []int ) {
	hexes = []int{}
	board := &state.Board
	for i , hex := range board.Hexes {
		if hex.Terrain == Sea && i != not && !board.homeIsland( i ) { hexes = append( hexes , i ) }
	}
	return
}

// ---- the pirate ship -------------------------------------------------------------

// pirateRaid has seat put its pirate ship to sea: after a 7, or a chase
// that drove another away from the hex not.
func ( state *State ) pirateRaid( seat int , not int ) {
	spots := state.pirateHexes( not )
	if len( spots ) == 0 { return }
	state.ask( Choice{ Kind: ChoicePirateShip , Seat: seat , Other: not , Spots: spots } )
}

// placePirate puts seat's pirate ship on hex, sending any other home, and
// robs a rival with a ship beside it (E-10.2).
func ( state *State ) placePirate( rng *rand.Rand , seat int , hex int ) {
	state.sendPirate( seat , hex )
	targets := state.pirateTargets( seat , hex )
	switch {
	case len( targets ) == 1:
		state.pirateRob( rng , seat , targets[ 0 ] )
	case len( targets ) > 1:
		state.ask( Choice{ Kind: ChoiceRob , Seat: seat , Spots: targets } )
	}
}

// sendPirate is placePirate without the robbery.
func ( state *State ) sendPirate( seat int , hex int ) {
	explorers := state.Explorers
	args := map[ string ]any{ "hex": hex }
	if explorers.Captain >= 0 && explorers.Captain != seat { args[ "home" ] = explorers.Captain }
	explorers.Pirate , explorers.Captain = hex , seat
	state.log( seat , "pirate_ship" , args )
	// A fish haul on the hex goes back to the supply (E-10.2 step 4).
	state.scareFish( hex )
}

// pirateTargets is who seat's pirate on hex may rob: a rival with a ship on
// one of its sides and a card or a gold to take.
func ( state *State ) pirateTargets( seat int , hex int ) ( seats []int ) {
	seats = []int{}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat || has( seats , ship.Seat ) || !has( state.Board.Edges[ ship.Edge ].Hexes , hex ) { continue }
		rival := state.Players[ ship.Seat ]
		if rival.Hand.Total() > 0 || rival.Gold > 0 { seats = append( seats , ship.Seat ) }
	}
	return
}

// pirateRob takes a card at random from target, or a gold when it has no
// cards.
func ( state *State ) pirateRob( rng *rand.Rand , seat int , target int ) {
	if state.Players[ target ].Hand.Total() > 0 {
		state.takeRandom( rng , seat , target )
		return
	}
	if state.Players[ target ].Gold == 0 { return }
	state.Players[ target ].Gold--
	state.Players[ seat ].Gold++
	state.log( seat , "steal_gold" , map[ string ]any{ "target": target } )
}

// tollHex is the hex of an opposing pirate whose sides cost ship a gold to
// sail by, -1 when none does: its own pirate, or once paid this turn, costs
// nothing (E-10.3).
// Fish that paid the pirate off this turn cover every ship (X-25).
func ( state *State ) tollHex( ship Vessel ) ( hex int ) {
	hex = -1
	if !state.pirates() || ship.Paid || state.Explorers.Pass { return }
	explorers := state.Explorers
	if explorers.Pirate >= 0 && explorers.Captain != ship.Seat { hex = explorers.Pirate }
	return
}

// canChase is whether ship may try to chase the pirate away (E-10.4): an
// opposing one, beside a ship that has not moved or tried this turn.
func ( state *State ) canChase( ship Vessel ) ( result bool ) {
	if !state.pirates() || state.Phase != PhaseMain || state.Trade != nil { return }
	explorers := state.Explorers
	result = explorers.Pirate >= 0 && explorers.Captain != ship.Seat && ship.MP == 0 && !ship.Done && !ship.Fought && state.Board.touchesHex( ship.Edge , explorers.Pirate )
	return
}

// chasePirate rolls a die for ship against the pirate beside it: a 6, or the
// face of a pirate farm of seat's, sends it home and puts seat's own to sea
// (E-10.4).
func ( state *State ) chasePirate( rng *rand.Rand , seat int , id int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !state.canChase( *ship ) {
		err = refuse( "that ship cannot chase the pirate now" )
		return
	}
	explorers := state.Explorers
	explorers.Moving = true
	ship.Fought = true
	face := rng.IntN( 6 ) + 1
	won := state.chases( seat , face )
	from , owner := explorers.Pirate , explorers.Captain
	state.log( seat , "chase" , map[ string ]any{ "ship": id , "face": face , "won": won , "target": owner } )
	if !won { return }
	explorers.Pirate , explorers.Captain = -1 , -1
	state.pirateRaid( seat , from )
	return
}

// chooseExplorers answers where a pirate ship goes, and in Pirate Lairs a
// robbery, which takes a gold from a player with no cards; handled is false
// for other kinds.
func ( state *State ) chooseExplorers( rng *rand.Rand , choice Choice , action Action ) ( handled bool , err error ) {
	if !state.pirates() { return }
	switch choice.Kind {
	case ChoicePirateShip:
		handled = true
		if !has( choice.Spots , action.Hex ) {
			err = refuse( "choose one of the sea hexes shown" )
			return
		}
		state.placePirate( rng , choice.Seat , action.Hex )
	case ChoiceRob:
		handled = true
		if !has( choice.Spots , action.Target ) {
			err = refuse( "choose one of the players shown" )
			return
		}
		state.pirateRob( rng , choice.Seat , action.Target )
	}
	return
}

// anyExplorers is an answer always allowed: the first spot.
func ( state *State ) anyExplorers( choice Choice , action *Action ) ( handled bool ) {
	if choice.Kind != ChoicePirateShip { return }
	action.Hex = first( choice.Spots )
	handled = true
	return
}

// ---- crews -----------------------------------------------------------------------

// buildCrew puts a new crew on one of seat's harbor settlements, or in one
// of its ships touching one when ship names it (E-7.5).
func ( state *State ) buildCrew( seat int , vertex int , ship int ) ( err error ) {
	if !state.pirates() {
		err = refuse( "this scenario has no crews" )
		return
	}
	if err = state.mainPhase(); err != nil { return }
	if state.Players[ seat ].Crews == 0 {
		err = refuse( "you have no crews left" )
		return
	}
	ports , ships := state.crewSpots( seat )
	args := map[ string ]any{}
	if ship > 0 {
		if !has( ships , ship ) {
			err = refuse( "a crew goes in a ship of yours with room, beside one of your harbor settlements" )
			return
		}
		args[ "ship" ] = ship
	} else if !has( ports , vertex ) {
		err = refuse( "a crew goes on one of your harbor settlements with room" )
		return
	} else {
		args[ "vertex" ] = vertex
	}
	if err = state.pay( seat , CostCrew ); err != nil { return }
	if ship > 0 {
		target , _ := state.ownShip( seat , ship )
		target.Cargo = append( target.Cargo , CargoCrew )
	} else {
		state.Board.Vertices[ vertex ].Cargo = append( state.Board.Vertices[ vertex ].Cargo , CargoCrew )
	}
	state.Players[ seat ].Crews--
	state.log( seat , "build_crew" , args )
	return
}

// raids is the hexes a ship can put one of its crews on: lairs it touches
// with fewer than 3 crews (E-12.2), and spice farms its owner has none on.
func ( state *State ) raids( ship Vessel ) ( hexes []int ) {
	hexes = state.befriends( ship )
	if !state.pirates() || cargoCount( ship.Cargo , CargoCrew ) == 0 { return }
	for _ , lair := range state.Explorers.Lairs {
		if !lair.Captured && !lair.Taken && len( lair.Crews ) < LairCrews && state.Board.touchesHex( ship.Edge , lair.Hex ) { hexes = append( hexes , lair.Hex ) }
	}
	return
}

// boards is the captured lairs a ship can take one of its owner's crews
// back from (E-8.4): ones it touches, with room aboard.
func ( state *State ) boards( ship Vessel ) ( hexes []int ) {
	hexes = []int{}
	if !state.pirates() || room( ship.Cargo ) == 0 { return }
	for _ , lair := range state.Explorers.Lairs {
		if lair.Captured && has( lair.Crews , ship.Seat ) && state.Board.touchesHex( ship.Edge , lair.Hex ) { hexes = append( hexes , lair.Hex ) }
	}
	return
}

// landCrew puts a crew from a ship of seat's on the lair or the spice farm
// on hex; the third crew takes a lair, and the capture is carried out at the
// end of the turn.
func ( state *State ) landCrew( seat int , id int , hex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !has( state.raids( *ship ) , hex ) {
		err = refuse( "that ship cannot put a crew there" )
		return
	}
	state.Explorers.Moving = true
	if state.farmOn( hex ) >= 0 {
		state.befriend( ship , hex )
		return
	}
	lair := &state.Explorers.Lairs[ state.lairOn( hex ) ]
	ship.Cargo = cargoWithout( ship.Cargo , CargoCrew )
	lair.Crews = append( lair.Crews , seat )
	state.log( seat , "land_crew" , map[ string ]any{ "ship": id , "hex": hex , "crews": len( lair.Crews ) } )
	if len( lair.Crews ) >= LairCrews {
		lair.Taken = true
		state.log( seat , "lair_taken" , map[ string ]any{ "hex": hex } )
	}
	return
}

// boardCrew takes one of seat's crews off a captured lair into its ship.
func ( state *State ) boardCrew( seat int , id int , hex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !has( state.boards( *ship ) , hex ) {
		err = refuse( "that ship cannot take a crew from there" )
		return
	}
	state.Explorers.Moving = true
	lair := &state.Explorers.Lairs[ state.lairOn( hex ) ]
	lair.Crews = removeSeat( lair.Crews , seat )
	ship.Cargo = append( ship.Cargo , CargoCrew )
	state.log( seat , "board_crew" , map[ string ]any{ "ship": id , "hex": hex } )
	return
}

// removeSeat is crews with seat's first one taken out.
func removeSeat( crews []int , seat int ) ( rest []int ) {
	rest = []int{}
	taken := false
	for _ , one := range crews {
		if one == seat && !taken {
			taken = true
			continue
		}
		rest = append( rest , one )
	}
	return
}

// ---- capturing a lair ------------------------------------------------------------

// explorersEnding carries out the lairs taken this turn as the movement
// phase ends (E-12.3); finished is whether that won seat the game.
func ( state *State ) explorersEnding( rng *rand.Rand , seat int ) ( finished bool ) {
	if !state.pirates() { return }
	for i := range state.Explorers.Lairs {
		if state.Explorers.Lairs[ i ].Taken { state.captureLair( rng , i ) }
	}
	if state.wins( seat ) {
		state.finish( seat )
		finished = true
	}
	return
}

// captureLair pays everyone with a crew on lair, finds the hero, and turns
// its token over.
func ( state *State ) captureLair( rng *rand.Rand , index int ) {
	explorers := state.Explorers
	lair := &explorers.Lairs[ index ]
	crews := map[ int ]int{}
	for _ , seat := range lair.Crews { crews[ seat ]++ }
	involved := []int{}
	for i := range state.Players {
		seat := ( state.Actor + i ) % len( state.Players )
		if crews[ seat ] == 0 { continue }
		involved = append( involved , seat )
		state.Players[ seat ].Gold += LairGold
		state.progress( seat , MissionLairs )
	}
	state.log( -1 , "lair_captured" , map[ string ]any{ "hex": lair.Hex , "seats": involved , "gold": LairGold } )
	hero := involved[ 0 ]
	for contenders := involved; len( contenders ) > 1; {
		rolls := map[ string ]any{}
		best , most := -1 , -1
		totals := map[ int ]int{}
		for _ , seat := range contenders {
			face := rng.IntN( 6 ) + 1
			totals[ seat ] = face + crews[ seat ]
			rolls[ strconv.Itoa( seat ) ] = []int{ face , totals[ seat ] }
			best = max( best , totals[ seat ] )
		}
		state.log( -1 , "hero_roll" , map[ string ]any{ "hex": lair.Hex , "rolls": rolls } )
		tied := []int{}
		for _ , seat := range contenders {
			if totals[ seat ] == best { tied = append( tied , seat ) }
		}
		for _ , seat := range tied { most = max( most , crews[ seat ] ) }
		contenders = []int{}
		for _ , seat := range tied {
			if crews[ seat ] == most { contenders = append( contenders , seat ) }
		}
		hero = contenders[ 0 ]
	}
	state.progress( hero , MissionLairs )
	lair.Crews = removeSeat( lair.Crews , hero )
	state.Players[ hero ].Crews++
	lair.Taken , lair.Captured = false , true
	state.Board.Hexes[ lair.Hex ].Number = lair.Number
	state.log( hero , "hero" , map[ string ]any{ "hex": lair.Hex , "number": lair.Number } )
}

// ---- the mission tracks ----------------------------------------------------------

// The mission tracks (E-11): pirate lairs, fish and spices. A track the
// scenario does not have is empty.
const (
	MissionLairs  = "lairs"
	MissionFish   = "fish"
	MissionSpices = "spices"
)

// track is a mission's spaces and arrival stamps by seat.
func ( state *State ) track( mission string ) ( spaces []int , arrived []int ) {
	explorers := state.Explorers
	spaces , arrived = explorers.Track , explorers.Arrived
	if mission == MissionFish { spaces , arrived = explorers.Fish , explorers.FishArrived }
	if mission == MissionSpices { spaces , arrived = explorers.Spice , explorers.SpiceArrived }
	return
}

// progress moves seat a space along a mission track; past the last space
// it is lost (E-11).
func ( state *State ) progress( seat int , mission string ) {
	spaces , arrived := state.track( mission )
	if seat >= len( spaces ) || spaces[ seat ] >= TrackSpaces { return }
	explorers := state.Explorers
	spaces[ seat ]++
	explorers.Stamp++
	arrived[ seat ] = explorers.Stamp
	explorers.Scourge , explorers.Fisher , explorers.Merchant = state.scourge() , state.fisher() , state.merchant()
	state.log( seat , "progress" , map[ string ]any{ "space": spaces[ seat ] , "mission": mission } )
}

// leader is who holds a track's bonus tile: the furthest along, of several
// the first to get there; nobody while all are on the start.
func ( state *State ) leader( mission string ) ( seat int ) {
	seat = -1
	if !state.pirates() { return }
	spaces , arrived := state.track( mission )
	for i , space := range spaces {
		if space == 0 { continue }
		if seat < 0 || space > spaces[ seat ] || ( space == spaces[ seat ] && arrived[ i ] < arrived[ seat ] ) { seat = i }
	}
	return
}

// scourge, fisher and merchant hold the pirate lairs, fish and spice bonus
// tiles.
func ( state *State ) scourge() ( seat int ) { seat = state.leader( MissionLairs ); return }
func ( state *State ) fisher() ( seat int ) { seat = state.leader( MissionFish ); return }
func ( state *State ) merchant() ( seat int ) { seat = state.leader( MissionSpices ); return }

// missionPoints is seat's points from the tracks and their bonus tiles.
func ( state *State ) missionPoints( seat int ) ( points int ) {
	if !state.pirates() { return }
	for _ , mission := range []string{ MissionLairs , MissionFish , MissionSpices } {
		spaces , _ := state.track( mission )
		if seat >= len( spaces ) { continue }
		points += trackPoints[ spaces[ seat ] ]
		if state.leader( mission ) == seat { points += BonusPoints }
	}
	return
}

// fieldGold is what a captured gold field pays on a roll of sum: 2 gold to
// each building beside it (E-12.4).
func ( state *State ) fieldGold( sum int ) {
	if !state.pirates() { return }
	paid := map[ string ]any{}
	for _ , lair := range state.Explorers.Lairs {
		hex := state.Board.Hexes[ lair.Hex ]
		if !lair.Captured || !hex.rolls( sum ) { continue }
		for _ , vertex := range hex.Vertices {
			owner := state.Board.Vertices[ vertex ].Owner
			if owner < 0 { continue }
			state.Players[ owner ].Gold += FieldGold
			key := strconv.Itoa( owner )
			before , _ := paid[ key ].( int )
			paid[ key ] = before + FieldGold
		}
	}
	if len( paid ) > 0 { state.log( -1 , "field_gold" , map[ string ]any{ "gold": paid } ) }
}
