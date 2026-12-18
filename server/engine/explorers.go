package engine

import (
	rand "math/rand/v2"
	strconv "strconv"
)

// Explorers & Pirates (spec/05). Land Ho! (E-17) is the first scenario: a
// fixed starting island in the west, two regions of face-down hexes in the
// east, and open sea between. Every player starts with a settlement and a
// road on the island and a harbor settlement on its east coast with a ship
// beside it carrying a settler.
//
// A turn is production, then the action phase (trade and build), then the
// movement phase. Ships are not routes here: each is a piece of its own on a
// sea side, up to two to a side, with 4 movement points a turn (6 for a
// wool). A ship that comes to touch a corner of a face-down hex turns that
// hex over and stops; a ship carrying a settler founds a settlement on a
// corner it touches, and goes back to stock with the settler.
//
// There are no cities, development cards, robber, longest route or
// harbors; the supply trades 3:1 for a card or a coin, and 2 gold buy a
// resource twice a turn. A roller who gets nothing from the dice takes a
// coin.
//
// The face-down hexes and the number discs left are known to nobody: they
// live in State.Explorers and never go into a view.

// ScenarioLandHo is Options.Scenario for Explorers & Pirates' Land Ho!.
const ScenarioLandHo = "land_ho"

const (
	// LandHoWinPoints is the scenario's points to win (E-15).
	LandHoWinPoints = 8
	// What each player has (E-2.1): ships, harbor settlements and settlers,
	// and the gold everyone starts with (E-16.2).
	VesselPieces  = 3
	PortPieces    = 4
	SettlerPieces = 2
	ExplorerGold  = 2
	// VesselMP is a ship's movement points a turn, BoostMP what a wool adds
	// (E-8.2), VesselRoom how many ships may share a side, and
	// ExploreGold what turning over a hex that produces nothing pays (E-9).
	VesselMP    = 4
	VesselBoost = 2
	VesselRoom  = 2
	ExploreGold = 2
	// ExplorerRate is what the supply asks for one card or one coin (E-6.2).
	ExplorerRate = 3
)

// Costs (E-2.4): a harbor settlement, a settler (as a settlement), and the
// wool that lets a ship go further.
var (
	CostPort    = Res{ 0 , 0 , 0 , 2 , 2 }
	CostSettler = CostSettlement
	CostBoost   = Res{ 0 , 0 , 1 , 0 , 0 }
)

// What a ship or a harbor settlement carries.
const CargoSettler = "settler"

// The two regions of face-down hexes: the parrot hexes in the north and the
// goose hexes in the south. A face-down hex is Fog with one of these as its
// Region.
const (
	DeckNorth = 1
	DeckSouth = 2
)

// Vessel is one ship on the board: its id (from 1), owner, side and cargo,
// and its turn so far: movement points used, whether a wool was paid for
// more, and Done once its movement is over (it explored, or another ship
// began moving after it).
type Vessel struct {
	ID    int      `json:"id"`
	Seat  int      `json:"seat"`
	Edge  int      `json:"edge"`
	Cargo []string `json:"cargo,omitempty"`
	MP    int      `json:"mp"`
	Boost bool     `json:"boost,omitempty"`
	Done  bool     `json:"done,omitempty"`
}

// carries is whether the ship holds a settler.
func ( ship Vessel ) carries() ( result bool ) { result = len( ship.Cargo ) > 0; return }

// left is the movement points the ship has left this turn.
func ( ship Vessel ) left() ( mp int ) {
	if ship.Done { return }
	mp = VesselMP - ship.MP
	if ship.Boost { mp += VesselBoost }
	return
}

// Explorers is the table's side of the scenario. Ships is every ship on the
// board; NextID numbers the next one built. Moving is set once the turn's
// movement phase has begun, which ends trading and building; Sailing is the
// ship under way (0 for none), whose movement ends when another starts.
//
// Hidden is what each face-down hex really is, by hex ("" for the rest),
// and Discs the number discs left in each region's stack, top first: never
// in a view, where DiscsLeft counts them instead.
type Explorers struct {
	Ships     []Vessel `json:"ships"`
	NextID    int      `json:"next_id"`
	Moving    bool     `json:"moving,omitempty"`
	Sailing   int      `json:"sailing,omitempty"`
	Hidden    []string `json:"hidden,omitempty"`
	Discs     [][]int  `json:"discs,omitempty"`
	DiscsLeft []int    `json:"discs_left,omitempty"`
}

// Reach is a side a ship can sail to now, what getting there costs, and
// whether arriving turns a hex over (which ends its movement).
type Reach struct {
	Edge    int  `json:"edge"`
	MP      int  `json:"mp"`
	Explore bool `json:"explore,omitempty"`
}

// FleetMove is what one of the seat's ships can do now: the sides it can
// reach, its movement points left, whether a wool may add more, the harbor
// settlements it can load from or unload to, and the corners where its
// settler may found a settlement.
type FleetMove struct {
	Ship      int     `json:"ship"`
	Edge      int     `json:"edge"`
	Left      int     `json:"left"`
	Reach     []Reach `json:"reach"`
	CanBoost  bool    `json:"can_boost"`
	Transfers []int   `json:"transfers"`
	Landings  []int   `json:"landings"`
}

// ExplorersLegal is the scenario's moves open to the seat. In the action
// phase: settlements that may become harbor settlements, sides for a new
// ship (Scrap: every ship is on the board, so building one first takes one
// of the seat's off, named by ship), and the harbor settlements and ships
// with room for a new settler. Fleet is every ship of the seat's that can
// still do something this turn. The Can flags also check the cost.
type ExplorersLegal struct {
	Ports          []int       `json:"ports"`
	CanPort        bool        `json:"can_port"`
	Ships          []int       `json:"ships"`
	CanShip        bool        `json:"can_ship"`
	Scrap          bool        `json:"scrap,omitempty"`
	SettlerPorts   []int       `json:"settler_ports"`
	SettlerShips   []int       `json:"settler_ships"`
	CanSettler     bool        `json:"can_settler"`
	Fleet          []FleetMove `json:"fleet"`
}

// ---- the board ---------------------------------------------------------------

// The map of E-17, read from the printed one: seven rows of hexes with
// middles in buildCells' units, the starting island in the west (its first
// hex in row 4 is the pasture printed on the frame), the parrot region in
// the north-east and the goose region in the south-east, and open sea
// between. Each cell is X, then a letter: land is its terrain and number,
// "s" sea, "n" a parrot hex and "g" a goose hex.
var landHoRows = [][]struct {
	x      int
	kind   string
	number int
}{
	{ { 3 , Mountains , 11 } , { 5 , Forest , 9 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "n" , 0 } , { 13 , "n" , 0 } },
	{ { 2 , Fields , 3 } , { 4 , Pasture , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "n" , 0 } , { 12 , "n" , 0 } , { 14 , "n" , 0 } },
	{ { 1 , Hills , 4 } , { 3 , Pasture , 10 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "n" , 0 } , { 11 , "s" , 0 } , { 13 , "n" , 0 } , { 15 , "n" , 0 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 12 } , { 4 , Forest , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "s" , 0 } , { 12 , "s" , 0 } , { 14 , "s" , 0 } },
	{ { 1 , Fields , 10 } , { 3 , Pasture , 4 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "g" , 0 } , { 11 , "s" , 0 } , { 13 , "g" , 0 } , { 15 , "g" , 0 } },
	{ { 2 , Forest , 11 } , { 4 , Hills , 6 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "g" , 0 } , { 12 , "g" , 0 } , { 14 , "g" , 0 } },
	{ { 3 , Mountains , 3 } , { 5 , Forest , 5 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "g" , 0 } , { 13 , "g" , 0 } },
}

// What each region's face-down hexes are, and its number discs (E-17).
var (
	landHoNorth      = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 }
	landHoSouth      = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 }
	landHoNorthDiscs = []int{ 3 , 4 , 5 , 6 , 9 , 10 }
	landHoSouthDiscs = []int{ 4 , 5 , 8 , 9 , 10 , 11 }
)

// landHoStarts in seat order: blue, red, white, orange. A 3-seat game leaves
// orange out; 2 seats play blue and red, and the others' pieces stay as
// neutral ones.
var landHoStarts = []struct {
	color                 string
	settleRow , settleCol , settleCorner , roadCorner int
	portRow , portCol , portCorner , shipCorner       int
}{
	// Blue: below mountains 11, the road toward pasture 8; the harbor below
	// hills 6, the ship along forest 5's top right side.
	{ "blue" , 0 , 0 , 3 , 2 , 6 , 1 , 0 , 1 },
	// Red: above mountains 3, the road along its top right side; the
	// harbor below forest 9, the ship along its bottom right side.
	{ "red" , 6 , 0 , 0 , 1 , 0 , 1 , 3 , 2 },
	// White: below the frame pasture's right, the road along mountains 12's
	// bottom left side; the harbor below forest 8, the ship along its bottom
	// right side.
	{ "white" , 3 , 1 , 4 , 3 , 3 , 2 , 3 , 2 },
	// Orange: hills 4's bottom left corner on the west coast, the road along
	// its bottom left side; the harbor above forest 8, the ship along its
	// top right side.
	{ "orange" , 2 , 0 , 4 , 3 , 3 , 2 , 0 , 1 },
}

// NewLandHoBoard lays out the map of E-17: the island and the sea face up,
// and both regions face down (what they hide is dealt in startExplorers).
func NewLandHoBoard() ( board Board ) {
	cells := [][ 2 ]int{}
	for row , hexes := range landHoRows {
		for _ , cell := range hexes { cells = append( cells , [ 2 ]int{ cell.x , 3 * ( row - 3 ) } ) }
	}
	board = buildCells( cells )
	board.Robber , board.Pirate = -1 , -1
	board.Harbors = []Harbor{}
	index := 0
	for _ , hexes := range landHoRows {
		for _ , cell := range hexes {
			hex := &board.Hexes[ index ]
			switch cell.kind {
			case "s":
				hex.Terrain = Sea
			case "n":
				hex.Terrain , hex.Region = Fog , DeckNorth
			case "g":
				hex.Terrain , hex.Region = Fog , DeckSouth
			default:
				hex.Terrain , hex.Number = cell.kind , cell.number
			}
			index++
		}
	}
	return
}

// landHoHex is the index in the board of the hex at row, column of
// landHoRows.
func landHoHex( row int , column int ) ( index int ) {
	for r := 0; r < row; r++ { index += len( landHoRows[ r ] ) }
	index += column
	return
}

// sideBetween is the side joining two corners, -1 for none.
func ( board *Board ) sideBetween( a int , b int ) ( index int ) {
	index = -1
	for _ , edge := range board.Vertices[ a ].Edges {
		if board.Edges[ edge ].other( a ) == b { index = edge }
	}
	return
}

// ---- the game -----------------------------------------------------------------

// explorers is whether the game is an Explorers & Pirates scenario.
func ( state *State ) explorers() ( result bool ) {
	result = state.Options.Scenario == ScenarioLandHo && state.Explorers != nil
	return
}

// startExplorers deals the face-down hexes and the number discs, gives
// everyone the scenario's pieces and gold, puts the starting pieces on the
// board, and starts the first turn: there is no setup round (E-17). No
// development cards; gold is on.
func ( state *State ) startExplorers( rng *rand.Rand ) {
	board := &state.Board
	explorers := &Explorers{ Ships: []Vessel{} , NextID: 1 , Hidden: make( []string , len( board.Hexes ) ) }
	for _ , deck := range []struct {
		region int
		hexes  map[ string ]int
		discs  []int
	}{ { DeckNorth , landHoNorth , landHoNorthDiscs } , { DeckSouth , landHoSouth , landHoSouthDiscs } } {
		pile := []string{}
		for _ , name := range []string{ Sea , Hills , Forest , Pasture , Fields , Mountains } {
			for i := 0; i < deck.hexes[ name ]; i++ { pile = append( pile , name ) }
		}
		rng.Shuffle( len( pile ) , func( i int , j int ) { pile[ i ] , pile[ j ] = pile[ j ] , pile[ i ] } )
		for i , hex := range board.Hexes {
			if hex.Terrain == Fog && hex.Region == deck.region { explorers.Hidden[ i ] , pile = pile[ 0 ] , pile[ 1: ] }
		}
		discs := append( []int{} , deck.discs... )
		rng.Shuffle( len( discs ) , func( i int , j int ) { discs[ i ] , discs[ j ] = discs[ j ] , discs[ i ] } )
		explorers.Discs = append( explorers.Discs , discs )
	}
	state.Deck = []string{}
	for i := range state.Players {
		player := &state.Players[ i ]
		player.Cities = 0
		player.Ships , player.Ports , player.Settlers , player.Gold = VesselPieces , PortPieces , SettlerPieces , ExplorerGold
	}
	state.GoldOn = true
	state.Explorers = explorers
	state.placeLandHo()
}

// placeLandHo puts every seat's starting pieces on the board and pays each
// the resources round its settlement (E-17). With two seats the other
// colors' settlements, roads and harbor settlements stay as neutral ones,
// without ships.
func ( state *State ) placeLandHo() {
	board := &state.Board
	seats := len( state.Players )
	gains := map[ string ]any{}
	for i , start := range landHoStarts {
		seat := i
		if seats == 3 && start.color == "orange" { continue }
		neutral := seats == 2 && i >= 2
		if !neutral && seat >= seats { continue }
		settle := board.Hexes[ landHoHex( start.settleRow , start.settleCol ) ].Vertices
		port := board.Hexes[ landHoHex( start.portRow , start.portCol ) ].Vertices
		home , road := settle[ start.settleCorner ] , board.sideBetween( settle[ start.settleCorner ] , settle[ start.roadCorner ] )
		harbor , side := port[ start.portCorner ] , board.sideBetween( port[ start.portCorner ] , port[ start.shipCorner ] )
		if neutral {
			board.Vertices[ home ].Neutral = true
			board.Vertices[ harbor ].Neutral , board.Vertices[ harbor ].Port = true , true
			board.Edges[ road ].Neutral = true
			continue
		}
		player := &state.Players[ seat ]
		board.Vertices[ home ].Owner = seat
		player.Settlements--
		board.Edges[ road ].lay( seat , KindRoad )
		player.Roads--
		board.Vertices[ harbor ].Owner , board.Vertices[ harbor ].Port = seat , true
		player.Ports--
		state.launch( seat , side , []string{ CargoSettler } )
		player.Settlers--
		got := Res{}
		for _ , hex := range board.Vertices[ home ].Hexes { got = got.Plus( state.hexYield( board.Hexes[ hex ].Terrain , false ) ) }
		player.Hand = player.Hand.Plus( got )
		state.Bank = state.Bank.Minus( got )
		if got.Total() > 0 { gains[ strconv.Itoa( seat ) ] = got }
	}
	if len( gains ) > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": gains } ).V = 0 }
}

// launch puts a new ship of seat's on edge.
func ( state *State ) launch( seat int , edge int , cargo []string ) {
	explorers := state.Explorers
	explorers.Ships = append( explorers.Ships , Vessel{ ID: explorers.NextID , Seat: seat , Edge: edge , Cargo: cargo } )
	explorers.NextID++
	state.Players[ seat ].Ships--
}

// explorersPoints is what seat's harbor settlements add: a point each, on
// top of the settlement's.
func ( state *State ) explorersPoints( seat int ) ( points int ) {
	if !state.explorers() { return }
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Port { points++ }
	}
	return
}

// explorersView is the scenario as anyone may see it: everything but what
// the face-down hexes are and the order of the discs.
func ( state *State ) explorersView() ( view *Explorers ) {
	if !state.explorers() { return }
	copied := *state.Explorers
	copied.Ships = append( []Vessel{} , state.Explorers.Ships... )
	copied.Hidden , copied.Discs = nil , nil
	copied.DiscsLeft = []int{}
	for _ , discs := range state.Explorers.Discs { copied.DiscsLeft = append( copied.DiscsLeft , len( discs ) ) }
	view = &copied
	return
}

// clearExplorers readies the ships for the next turn.
func ( state *State ) clearExplorers() {
	if !state.explorers() { return }
	explorers := state.Explorers
	explorers.Moving , explorers.Sailing = false , 0
	for i := range explorers.Ships {
		ship := &explorers.Ships[ i ]
		ship.MP , ship.Boost , ship.Done = 0 , false , false
	}
}

// compensate is the gold a roller takes who got nothing from the dice
// (E-5.2); had is what their hand held before the payout.
func ( state *State ) compensate( had Res ) {
	if !state.explorers() { return }
	seat := state.Actor
	if state.Players[ seat ].Hand != had { return }
	state.Players[ seat ].Gold++
	state.log( seat , "compensation" , map[ string ]any{ "gold": 1 } )
}

// ---- the sea ------------------------------------------------------------------

// shipAt is the index in Ships of the ship with this id, -1 for none.
func ( state *State ) shipAt( id int ) ( index int ) {
	index = -1
	for i , ship := range state.Explorers.Ships {
		if ship.ID == id { index = i }
	}
	return
}

// ownShip is seat's ship with this id, or an error.
func ( state *State ) ownShip( seat int , id int ) ( ship *Vessel , err error ) {
	index := state.shipAt( id )
	if index < 0 || state.Explorers.Ships[ index ].Seat != seat {
		err = refuse( "that is not one of your ships" )
		return
	}
	ship = &state.Explorers.Ships[ index ]
	return
}

// shipsOn is how many ships lie on edge.
func ( state *State ) shipsOn( edge int ) ( count int ) {
	for _ , ship := range state.Explorers.Ships {
		if ship.Edge == edge { count++ }
	}
	return
}

// voyageSide is a side a ship may lie on: one of a sea hex's (E-1).
func ( board *Board ) voyageSide( edge int ) ( result bool ) {
	for _ , hex := range board.Edges[ edge ].Hexes {
		if board.Hexes[ hex ].Terrain == Sea { result = true }
	}
	return
}

// hiddenAt is the face-down hexes a ship on edge touches: those with a
// corner at either end of it (E-9).
func ( board *Board ) hiddenAt( edge int ) ( hexes []int ) {
	side := board.Edges[ edge ]
	for _ , end := range []int{ side.A , side.B } {
		for _ , hex := range board.Vertices[ end ].Hexes {
			if board.Hexes[ hex ].Terrain == Fog && !has( hexes , hex ) { hexes = append( hexes , hex ) }
		}
	}
	return
}

// portAt is whether vertex holds one of seat's harbor settlements.
func ( board *Board ) portAt( vertex int , seat int ) ( result bool ) {
	result = board.Vertices[ vertex ].Owner == seat && board.Vertices[ vertex ].Port
	return
}

// nearPort is whether a ship on edge touches one of seat's harbor
// settlements.
func ( board *Board ) nearPort( edge int , seat int ) ( result bool ) {
	side := board.Edges[ edge ]
	result = board.portAt( side.A , seat ) || board.portAt( side.B , seat )
	return
}

// coastal is whether a building on vertex is on the coast: beside a sea hex,
// or the frame (E-7.3).
func ( board *Board ) coastal( vertex int ) ( result bool ) {
	result = len( board.Vertices[ vertex ].Hexes ) < 3 || board.touches( vertex , Sea )
	return
}

// voyage is where a ship can sail now and what each costs (E-8.2): along sea
// sides one movement point a step, through sides with two ships but not
// ending on one, and never on past a side that turns a hex over. The
// distances are from the ship's side; unreached sides are -1, and the
// ship's own side is 0. With all set the movement points left do not
// limit it (the bots' look ahead).
func ( state *State ) voyage( ship Vessel , all bool ) ( cost []int , came []int ) {
	board := &state.Board
	count := len( board.Edges )
	cost , came = make( []int , count ) , make( []int , count )
	for i := range cost { cost[ i ] , came[ i ] = -1 , -1 }
	cost[ ship.Edge ] = 0
	limit := ship.left()
	queue := []int{ ship.Edge }
	for len( queue ) > 0 {
		at := queue[ 0 ]
		queue = queue[ 1: ]
		if !all && cost[ at ] >= limit { continue }
		if at != ship.Edge && len( board.hiddenAt( at ) ) > 0 { continue }
		side := board.Edges[ at ]
		for _ , end := range []int{ side.A , side.B } {
			for _ , next := range board.Vertices[ end ].Edges {
				if cost[ next ] >= 0 || !board.voyageSide( next ) { continue }
				cost[ next ] , came[ next ] = cost[ at ] + 1 , at
				queue = append( queue , next )
			}
		}
	}
	return
}

// reaches is the sides a ship can end its move on now.
func ( state *State ) reaches( ship Vessel ) ( list []Reach ) {
	list = []Reach{}
	if ship.left() == 0 { return }
	cost , _ := state.voyage( ship , false )
	for edge , mp := range cost {
		if mp <= 0 || state.shipsOn( edge ) >= VesselRoom { continue }
		list = append( list , Reach{ Edge: edge , MP: mp , Explore: len( state.Board.hiddenAt( edge ) ) > 0 } )
	}
	return
}

// landings is where a ship's settler may found a settlement (E-8.5): a
// corner at either end of its side, on land that is face up, clear of other
// buildings by the distance rule.
func ( state *State ) landings( ship Vessel ) ( corners []int ) {
	corners = []int{}
	if !ship.carries() || state.Players[ ship.Seat ].Settlements == 0 { return }
	board := &state.Board
	side := board.Edges[ ship.Edge ]
	for _ , end := range []int{ side.A , side.B } {
		if board.dry( end ) && !board.touches( end , Fog ) && board.clearSpot( end ) { corners = append( corners , end ) }
	}
	return
}

// transfers is the seat's harbor settlements a ship can trade its settler
// with: one it touches, where exactly one of the two holds one (E-8.3).
func ( state *State ) transfers( ship Vessel ) ( corners []int ) {
	corners = []int{}
	board := &state.Board
	side := board.Edges[ ship.Edge ]
	for _ , end := range []int{ side.A , side.B } {
		if board.portAt( end , ship.Seat ) && ship.carries() != ( len( board.Vertices[ end ].Cargo ) > 0 ) { corners = append( corners , end ) }
	}
	return
}

// shipSpotsExplorers is where seat may build a ship (E-7.4): a sea side
// with no ship, touching one of seat's harbor settlements, and turning no
// hex over.
func ( state *State ) shipSpotsExplorers( seat int ) ( spots []int ) {
	spots = []int{}
	board := &state.Board
	for i := range board.Edges {
		if board.voyageSide( i ) && board.nearPort( i , seat ) && state.shipsOn( i ) == 0 && len( board.hiddenAt( i ) ) == 0 { spots = append( spots , i ) }
	}
	return
}

// portSpots is seat's settlements that may become harbor settlements.
func ( state *State ) portSpots( seat int ) ( spots []int ) {
	spots = []int{}
	if state.Players[ seat ].Ports == 0 { return }
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && !vertex.Port && !vertex.City && state.Board.coastal( i ) { spots = append( spots , i ) }
	}
	return
}

// settlerSpots is where seat may put a new settler (E-7.5): an empty
// harbor settlement of theirs, or an empty ship of theirs touching one.
func ( state *State ) settlerSpots( seat int ) ( ports []int , ships []int ) {
	ports , ships = []int{} , []int{}
	if state.Players[ seat ].Settlers == 0 { return }
	for i , vertex := range state.Board.Vertices {
		if state.Board.portAt( i , seat ) && len( vertex.Cargo ) == 0 { ports = append( ports , i ) }
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat && !ship.carries() && state.Board.nearPort( ship.Edge , seat ) { ships = append( ships , ship.ID ) }
	}
	return
}

// explorersLegal is the scenario's moves for seat, nil when it has none:
// only the player on turn in the main phase.
func ( state *State ) explorersLegal( seat int ) ( legal *ExplorersLegal ) {
	if !state.explorers() || seat != state.Actor || state.Phase != PhaseMain { return }
	player := state.Players[ seat ]
	legal = &ExplorersLegal{ Ports: []int{} , Ships: []int{} , SettlerPorts: []int{} , SettlerShips: []int{} , Fleet: []FleetMove{} }
	if !state.Explorers.Moving {
		legal.Ports = state.portSpots( seat )
		legal.CanPort = len( legal.Ports ) > 0 && player.Hand.Has( CostPort )
		legal.Ships = state.shipSpotsExplorers( seat )
		legal.Scrap = player.Ships == 0
		legal.CanShip = len( legal.Ships ) > 0 && player.Hand.Has( CostShip )
		legal.SettlerPorts , legal.SettlerShips = state.settlerSpots( seat )
		legal.CanSettler = len( legal.SettlerPorts ) + len( legal.SettlerShips ) > 0 && player.Hand.Has( CostSettler )
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat { continue }
		move := FleetMove{ Ship: ship.ID , Edge: ship.Edge , Left: ship.left() , Reach: state.reaches( ship ) , Transfers: state.transfers( ship ) , Landings: state.landings( ship ) }
		move.CanBoost = !ship.Done && !ship.Boost && player.Hand.Has( CostBoost )
		if len( move.Reach ) + len( move.Transfers ) + len( move.Landings ) > 0 || move.CanBoost { legal.Fleet = append( legal.Fleet , move ) }
	}
	return
}

// ---- moves --------------------------------------------------------------------

// Explorers & Pirates' own moves.
const (
	ActBuildPort    = "build_harbor"
	ActBuildSettler = "build_settler"
	ActSail         = "sail"
	ActBoostShip    = "boost_ship"
	ActTransfer     = "transfer"
	ActLandSettler  = "land_settler"
)

// actExplorers is the scenario's own moves, and building a ship; handled is
// false for any other move.
func ( state *State ) actExplorers( seat int , action Action ) ( handled bool , err error ) {
	if !state.explorers() { return }
	handled = true
	switch action.Type {
	case ActBuildPort:
		err = state.buildPort( seat , action.Vertex )
	case ActBuildShip:
		err = state.buildVessel( seat , action.Edge , action.Ship )
	case ActBuildSettler:
		err = state.buildSettler( seat , action.Vertex , action.Ship )
	case ActSail:
		err = state.sail( seat , action.Ship , action.Edge )
	case ActBoostShip:
		err = state.boostShip( seat , action.Ship )
	case ActTransfer:
		err = state.transfer( seat , action.Ship , action.Vertex )
	case ActLandSettler:
		err = state.landSettler( seat , action.Ship , action.Vertex )
	case ActMoveShip , ActBuildCity , ActBuyCard , ActPlayCard , ActMoveRobber , ActMovePirate:
		err = refuse( "this scenario has no such move" )
	default:
		handled = false
	}
	return
}

// buildPort turns a coastal settlement of seat's into a harbor settlement
// (E-7.3); the settlement goes back to stock.
func ( state *State ) buildPort( seat int , vertex int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.Players[ seat ].Ports == 0 {
		err = refuse( "you have no harbor settlements left" )
		return
	}
	if vertex < 0 || vertex >= len( state.Board.Vertices ) || !has( state.portSpots( seat ) , vertex ) {
		err = refuse( "a harbor settlement must replace one of your settlements on the coast" )
		return
	}
	if err = state.pay( seat , CostPort ); err != nil { return }
	state.Board.Vertices[ vertex ].Port = true
	player := &state.Players[ seat ]
	player.Ports--
	player.Settlements++
	state.log( seat , "build_harbor" , map[ string ]any{ "vertex": vertex } )
	return
}

// buildVessel puts a new ship of seat's on edge (E-7.4). With every ship on
// the board, the one named by scrap comes off first, its cargo back to stock.
func ( state *State ) buildVessel( seat int , edge int , scrap int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	player := &state.Players[ seat ]
	if edge < 0 || edge >= len( state.Board.Edges ) || !has( state.shipSpotsExplorers( seat ) , edge ) {
		err = refuse( "a new ship goes on an empty sea side beside one of your harbor settlements" )
		return
	}
	var old *Vessel
	if player.Ships == 0 {
		if old , err = state.ownShip( seat , scrap ); err != nil {
			err = refuse( "all your ships are on the board: name the one to take off first" )
			return
		}
	}
	if err = state.pay( seat , CostShip ); err != nil { return }
	args := map[ string ]any{ "edge": edge }
	if old != nil {
		args[ "scrapped" ] = old.Edge
		state.sink( old.ID )
	}
	state.launch( seat , edge , nil )
	args[ "ship" ] = state.Explorers.NextID - 1
	state.log( seat , "build_vessel" , args )
	return
}

// sink takes a ship off the board, back to its owner's stock with its cargo.
func ( state *State ) sink( id int ) {
	explorers := state.Explorers
	index := state.shipAt( id )
	ship := explorers.Ships[ index ]
	player := &state.Players[ ship.Seat ]
	player.Ships++
	player.Settlers += len( ship.Cargo )
	explorers.Ships = append( explorers.Ships[ :index:index ] , explorers.Ships[ index + 1: ]... )
	if explorers.Sailing == id { explorers.Sailing = 0 }
}

// buildSettler puts a new settler on one of seat's harbor settlements, or
// in one of its ships touching one when ship names it (E-7.5).
func ( state *State ) buildSettler( seat int , vertex int , ship int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.Players[ seat ].Settlers == 0 {
		err = refuse( "you have no settlers left" )
		return
	}
	ports , ships := state.settlerSpots( seat )
	args := map[ string ]any{}
	if ship > 0 {
		if !has( ships , ship ) {
			err = refuse( "a settler goes in an empty ship of yours beside one of your harbor settlements" )
			return
		}
		args[ "ship" ] = ship
	} else if !has( ports , vertex ) {
		err = refuse( "a settler goes on one of your harbor settlements with room" )
		return
	} else {
		args[ "vertex" ] = vertex
	}
	if err = state.pay( seat , CostSettler ); err != nil { return }
	if ship > 0 {
		target , _ := state.ownShip( seat , ship )
		target.Cargo = []string{ CargoSettler }
	} else {
		state.Board.Vertices[ vertex ].Cargo = []string{ CargoSettler }
	}
	state.Players[ seat ].Settlers--
	state.log( seat , "build_settler" , args )
	return
}

// underWay starts the movement phase, if it has not begun, and the movement
// of ship: the one under way before it is done (E-8.2).
func ( state *State ) underWay( ship *Vessel ) {
	explorers := state.Explorers
	explorers.Moving = true
	if explorers.Sailing == ship.ID { return }
	if index := state.shipAt( explorers.Sailing ); index >= 0 { explorers.Ships[ index ].Done = true }
	explorers.Sailing = ship.ID
}

// movementPhase refuses a movement move when the seat is not free to make
// one: on its turn, in the main phase.
func ( state *State ) movementPhase() ( err error ) {
	if state.Phase != PhaseMain || state.Trade != nil {
		err = refuse( "you cannot do that now" )
		if state.Trade != nil { err = refuse( "close your trade offer first" ) }
	}
	return
}

// sail moves a ship of seat's to edge along the cheapest way (E-8.2); a side
// that touches a face-down hex turns it over and ends the ship's movement
// (E-9).
func ( state *State ) sail( seat int , id int , edge int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if ship.Done {
		err = refuse( "that ship has finished moving this turn" )
		return
	}
	var cost int
	found := false
	for _ , target := range state.reaches( *ship ) {
		if target.Edge == edge { cost , found = target.MP , true }
	}
	if !found {
		err = refuse( "that ship cannot reach there now" )
		return
	}
	state.underWay( ship )
	from := ship.Edge
	ship.Edge , ship.MP = edge , ship.MP + cost
	state.log( seat , "sail" , map[ string ]any{ "ship": id , "from": from , "edge": edge , "mp": cost } )
	if hidden := state.Board.hiddenAt( edge ); len( hidden ) > 0 {
		ship.Done = true
		for _ , hex := range hidden { state.explore( seat , hex ) }
	}
	return
}

// explore turns hex face up for seat (E-9): land takes the top disc of its
// region's stack and pays its resource; sea pays gold.
func ( state *State ) explore( seat int , hex int ) {
	explorers := state.Explorers
	tile := &state.Board.Hexes[ hex ]
	terrain := explorers.Hidden[ hex ]
	explorers.Hidden[ hex ] = ""
	tile.Terrain = terrain
	args := map[ string ]any{ "hex": hex , "terrain": terrain }
	if resource , produces := terrainResource[ terrain ]; produces {
		deck := tile.Region - 1
		if deck >= 0 && deck < len( explorers.Discs ) && len( explorers.Discs[ deck ] ) > 0 {
			tile.Number , explorers.Discs[ deck ] = explorers.Discs[ deck ][ 0 ] , explorers.Discs[ deck ][ 1: ]
			args[ "number" ] = tile.Number
		}
		if state.Bank[ resource ] > 0 {
			state.Bank[ resource ]--
			state.Players[ seat ].Hand[ resource ]++
			args[ "resource" ] = ResourceNames[ resource ]
		}
	} else {
		state.Players[ seat ].Gold += ExploreGold
		args[ "gold" ] = ExploreGold
	}
	state.log( seat , "explore" , args )
}

// boostShip is seat paying a wool for 2 more movement points for a ship
// this turn, once a ship (E-8.2).
func ( state *State ) boostShip( seat int , id int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if ship.Done || ship.Boost {
		err = refuse( "that ship cannot go further this turn" )
		return
	}
	if err = state.pay( seat , CostBoost ); err != nil { return }
	state.underWay( ship )
	ship.Boost = true
	state.log( seat , "boost_ship" , map[ string ]any{ "ship": id } )
	return
}

// transfer moves the settler between a ship of seat's and a harbor
// settlement of theirs it touches, whichever way it can go (E-8.3).
func ( state *State ) transfer( seat int , id int , vertex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !has( state.transfers( *ship ) , vertex ) {
		err = refuse( "that ship cannot load or unload there" )
		return
	}
	state.Explorers.Moving = true
	corner := &state.Board.Vertices[ vertex ]
	load := !ship.carries()
	if load {
		ship.Cargo , corner.Cargo = corner.Cargo , nil
	} else {
		corner.Cargo , ship.Cargo = ship.Cargo , nil
	}
	kind := "unload"
	if load { kind = "load" }
	state.log( seat , kind , map[ string ]any{ "ship": id , "vertex": vertex } )
	return
}

// landSettler founds a settlement on vertex from a ship of seat's carrying
// a settler (E-8.5): the ship and the settler go back to stock.
func ( state *State ) landSettler( seat int , id int , vertex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !ship.carries() {
		err = refuse( "that ship carries no settler" )
		return
	}
	if state.Players[ seat ].Settlements == 0 {
		err = refuse( "you have no settlements left" )
		return
	}
	if !has( state.landings( *ship ) , vertex ) {
		err = refuse( "the settler cannot found a settlement there" )
		return
	}
	state.Explorers.Moving = true
	from := ship.Edge
	state.sink( id )
	state.Board.Vertices[ vertex ].Owner = seat
	state.Players[ seat ].Settlements--
	state.log( seat , "land_settler" , map[ string ]any{ "ship": id , "edge": from , "vertex": vertex } )
	return
}
