package engine

import (
	rand "math/rand/v2"
	strconv "strconv"
)

// Explorers & Pirates (docs/spec/05). Land Ho! (E-17) is the first scenario: a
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
//
// Pirate Lairs (E-18, pirates.go) is the second scenario: a wider map with
// gold fields among the face-down hexes, each locked by a pirate lair until
// three crews take it, a pirate ship for every player that a 7 puts to sea,
// and the pirate lairs mission track. Its starting pieces are placed in a
// setup of three rounds (E-16.3) instead of standing ready. Fish for Catan
// (E-19, fish.go) and Spices for Catan (E-20, spice.go) build on it, and
// Explorers & Pirates (E-21, voyage.go) is all of them at once. Those four
// have bigger maps for five and six players (E-22, explorers_large.go).

// Options.Scenarios ids for Explorers & Pirates' Land Ho!, Pirate Lairs, Fish for
// Catan, Spices for Catan, and the one named after the expansion.
const (
	ScenarioLandHo      = "land_ho"
	ScenarioPirateLairs = "pirate_lairs"
	ScenarioFish        = "fish_for_catan"
	ScenarioSpices      = "spices_for_catan"
	ScenarioVoyage      = "explorers_and_pirates"
)

// ExplorersScenario is whether id is an Explorers & Pirates scenario.
func ExplorersScenario( id string ) ( result bool ) {
	result = id == ScenarioLandHo || id == ScenarioPirateLairs || id == ScenarioFish || id == ScenarioSpices || id == ScenarioVoyage
	return
}

const (
	// LandHoWinPoints, PirateLairsWinPoints, FishWinPoints, SpiceWinPoints
	// and VoyageWinPoints are the scenarios' points to win (E-15).
	LandHoWinPoints      = 8
	PirateLairsWinPoints = 12
	FishWinPoints        = 15
	SpiceWinPoints       = 15
	VoyageWinPoints      = 17
	// CrewPieces is the crews each player has (E-2.1).
	CrewPieces = 9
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
	CostCrew    = Res{ 0 , 0 , 1 , 0 , 1 }
)

// What a ship or a harbor settlement carries (E-8.1): a settler fills both
// of its carrying spaces, a crew one. Fish hauls (fish.go) and sacks of spice
// (spice.go) are the rest.
const (
	CargoSettler = "settler"
	CargoCrew    = "crew"
	CargoRoom    = 2
)

// cargoSize is the carrying spaces a piece takes: a settler or a fish haul
// both (E-8.1).
func cargoSize( piece string ) ( size int ) {
	size = 1
	if piece == CargoSettler || piece == CargoFish { size = 2 }
	return
}

// room is the carrying spaces left beside what cargo holds.
func room( cargo []string ) ( free int ) {
	free = CargoRoom
	for _ , piece := range cargo { free -= cargoSize( piece ) }
	return
}

// cargoCount is how many of piece cargo holds.
func cargoCount( cargo []string , piece string ) ( n int ) {
	for _ , one := range cargo {
		if one == piece { n++ }
	}
	return
}

// cargoWithout is cargo with one piece of this kind taken out.
func cargoWithout( cargo []string , piece string ) ( rest []string ) {
	rest = []string{}
	taken := false
	for _ , one := range cargo {
		if one == piece && !taken {
			taken = true
			continue
		}
		rest = append( rest , one )
	}
	if len( rest ) == 0 { rest = nil }
	return
}

// The two regions of face-down hexes: the parrot hexes in the north and the
// goose hexes in the south. A face-down hex is Fog with one of these as its
// Region.
const (
	DeckNorth = 1
	DeckSouth = 2
)

// Vessel is one ship on the board: its id (from 1), owner, side and cargo,
// and its turn so far: movement points used, whether a wool was paid for
// more, Done once its movement is over (it explored, or another ship began
// moving after it), Fought once it has tried to chase the pirate away, and
// Paid once it has paid the pirate's tribute (pirates.go). Swift is the
// movement points its owner's spice farms add every turn (spice.go).
type Vessel struct {
	ID     int      `json:"id"`
	Seat   int      `json:"seat"`
	Edge   int      `json:"edge"`
	Cargo  []string `json:"cargo,omitempty"`
	MP     int      `json:"mp"`
	Boost  bool     `json:"boost,omitempty"`
	Done   bool     `json:"done,omitempty"`
	Fought bool     `json:"fought,omitempty"`
	Paid   bool     `json:"paid,omitempty"`
	// Again is a second voyage bought with fish this turn (X-25).
	Again  bool     `json:"again,omitempty"`
	Swift  int      `json:"swift,omitempty"`
}

// carries is whether the ship holds anything.
func ( ship Vessel ) carries() ( result bool ) { result = len( ship.Cargo ) > 0; return }

// settler is whether the ship holds a settler.
func ( ship Vessel ) settler() ( result bool ) { result = cargoCount( ship.Cargo , CargoSettler ) > 0; return }

// left is the movement points the ship has left this turn.
func ( ship Vessel ) left() ( mp int ) {
	if ship.Done { return }
	mp = VesselMP + ship.Swift - ship.MP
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
//
// Pirate Lairs (pirates.go) adds the rest. Pirate is the sea hex the pirate
// ship stands on (-1 for none) and Captain the seat it belongs to. Lairs is
// every gold field found so far; Tokens the face-down lair tokens left, top
// first (never in a view, where TokensLeft counts them). Track is each
// seat's space on the pirate lairs mission track (0 the start), and Arrived
// when it got there (from Stamp), so that of several on the furthest space
// the first to arrive holds the bonus tile. Starts are the marked corners of
// the starting island's east coast. In the setup, Rounds says what each
// entry of State.SetupOrder places (1 a harbor settlement, 2 a settlement, 3
// a road and a ship with a settler) and Neutral which are pieces of a color
// nobody plays; Launch is set once a round 3 road is down and the ship is
// next. Round and ForNeutral say the same of the present setup turn, for a
// view.
type Explorers struct {
	Ships      []Vessel `json:"ships"`
	NextID     int      `json:"next_id"`
	Moving     bool     `json:"moving,omitempty"`
	Sailing    int      `json:"sailing,omitempty"`
	Hidden     []string `json:"hidden,omitempty"`
	Discs      [][]int  `json:"discs,omitempty"`
	DiscsLeft  []int    `json:"discs_left,omitempty"`
	Pirate     int      `json:"pirate"`
	Captain    int      `json:"captain"`
	Lairs      []Lair   `json:"lairs,omitempty"`
	Tokens     []int    `json:"tokens,omitempty"`
	TokensLeft int      `json:"tokens_left,omitempty"`
	Track      []int    `json:"track,omitempty"`
	Arrived    []int    `json:"arrived,omitempty"`
	Stamp      int      `json:"stamp,omitempty"`
	Scourge    int      `json:"scourge"`
	Starts     []int    `json:"starts,omitempty"`
	Rounds     []int    `json:"rounds,omitempty"`
	Neutral    []bool   `json:"neutral,omitempty"`
	Launch     bool     `json:"launch,omitempty"`
	Round      int      `json:"round,omitempty"`
	ForNeutral bool     `json:"for_neutral,omitempty"`
	// Fish for Catan (fish.go). Faces is the die faces of each region's
	// face-down shoals, in the order they are found (never in a view).
	// Hauls is the shoals with a fish haul on them, and HaulSupply the hauls
	// beside the board. Fish and FishArrived are the fish mission track as
	// Track and Arrived are the lairs one, and Fisher who leads it. Netted
	// is set once the player on turn has cast for fish this turn. Docks are
	// the council hex's two docked corners, filled in for a view.
	Faces       [][]int `json:"faces,omitempty"`
	Hauls       []int   `json:"hauls,omitempty"`
	HaulSupply  int     `json:"haul_supply,omitempty"`
	Fish        []int   `json:"fish,omitempty"`
	FishArrived []int   `json:"fish_arrived,omitempty"`
	Fisher      int     `json:"fisher"`
	Netted      bool    `json:"netted,omitempty"`
	// Pass is the player on turn having paid the pirate off with fish, for all
	// their ships (X-25).
	Pass        bool    `json:"pass,omitempty"`
	Docks       []int   `json:"docks,omitempty"`
	// Spices for Catan (spice.go). Perks is the advantages of each region's
	// face-down farms, in the order they are found (never in a view). Farms
	// is every farm found, and SackSupply the sacks beside the board. Spice,
	// SpiceArrived and Merchant are the spice mission track as Fish,
	// FishArrived and Fisher are the fish one. Sold is the cards the player
	// on turn has sold for gold this turn.
	Perks        [][]string `json:"perks,omitempty"`
	Farms        []Farm     `json:"farms,omitempty"`
	SackSupply   int        `json:"sack_supply,omitempty"`
	Spice        []int      `json:"spice,omitempty"`
	SpiceArrived []int      `json:"spice_arrived,omitempty"`
	Merchant     int        `json:"merchant"`
	Sold         int        `json:"sold,omitempty"`
}

// Reach is a side a ship can sail to now, what getting there costs, whether
// arriving turns a hex over (which ends its movement), and whether the way
// there passes an opposing pirate, which costs a gold (E-10.3).
type Reach struct {
	Edge    int  `json:"edge"`
	MP      int  `json:"mp"`
	Explore bool `json:"explore,omitempty"`
	Tribute bool `json:"tribute,omitempty"`
}

// Stow is one piece a ship can move between itself and a harbor settlement
// of its owner's: the corner and the piece.
type Stow struct {
	Vertex int    `json:"vertex"`
	Cargo  string `json:"cargo"`
}

// FleetMove is what one of the seat's ships can do now: the sides it can
// reach, its movement points left, whether a wool may add more, the pieces
// it can load from or unload to its harbor settlements, the corners where
// its settler may found a settlement, the lairs and spice farms it can put a
// crew on and the lairs it can take one of its crews back from, whether it
// may try to chase the pirate away, the shoals it can take a haul from, and
// whether it can deliver a haul, or spice, at a dock.
type FleetMove struct {
	Ship     int     `json:"ship"`
	Edge     int     `json:"edge"`
	Left     int     `json:"left"`
	Reach    []Reach `json:"reach"`
	CanBoost bool    `json:"can_boost"`
	Loads    []Stow  `json:"loads"`
	Unloads  []Stow  `json:"unloads"`
	Landings []int   `json:"landings"`
	Raids    []int   `json:"raids"`
	Boards   []int   `json:"boards"`
	CanChase bool    `json:"can_chase"`
	Catches  []int   `json:"catches"`
	Deliver  bool    `json:"deliver"`
	DeliverSpice bool `json:"deliver_spice"`
}

// ExplorersLegal is the scenario's moves open to the seat. In the action
// phase: settlements that may become harbor settlements, sides for a new
// ship (Scrap: every ship is on the board, so building one first takes one
// of the seat's off, named by ship), and the harbor settlements and ships
// with room for a new settler or a new crew. CanNet is whether the seat may
// still cast for fish this turn (fish.go). CanSell is whether it may sell a
// card for a gold now, and Sales how many more this turn (spice.go). Fleet is
// every ship of the seat's that can still do something this turn. The Can
// flags also check the cost.
type ExplorersLegal struct {
	Ports        []int       `json:"ports"`
	CanPort      bool        `json:"can_port"`
	Ships        []int       `json:"ships"`
	CanShip      bool        `json:"can_ship"`
	Scrap        bool        `json:"scrap,omitempty"`
	SettlerPorts []int       `json:"settler_ports"`
	SettlerShips []int       `json:"settler_ships"`
	CanSettler   bool        `json:"can_settler"`
	CrewPorts    []int       `json:"crew_ports"`
	CrewShips    []int       `json:"crew_ships"`
	CanCrew      bool        `json:"can_crew"`
	CanNet       bool        `json:"can_net"`
	CanSell      bool        `json:"can_sell"`
	Sales        int         `json:"sales"`
	Fleet        []FleetMove `json:"fleet"`
}

// ---- the board ---------------------------------------------------------------

// mapCell is one hex of a printed map: its X in buildCells' units, then a
// letter: land is its terrain and number, "s" sea, "n" a parrot hex and "g"
// a goose hex.
type mapCell struct {
	x      int
	kind   string
	number int
}

// The map of E-17, read from the printed one: seven rows of hexes with
// middles in buildCells' units, the starting island in the west (its first
// hex in row 4 is the pasture printed on the frame), the parrot region in
// the north-east and the goose region in the south-east, and open sea
// between.
var landHoRows = [][]mapCell{
	{ { 3 , Mountains , 11 } , { 5 , Forest , 9 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "n" , 0 } , { 13 , "n" , 0 } },
	{ { 2 , Fields , 3 } , { 4 , Pasture , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "n" , 0 } , { 12 , "n" , 0 } , { 14 , "n" , 0 } },
	{ { 1 , Hills , 4 } , { 3 , Pasture , 10 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "n" , 0 } , { 11 , "s" , 0 } , { 13 , "n" , 0 } , { 15 , "n" , 0 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 12 } , { 4 , Forest , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "s" , 0 } , { 12 , "s" , 0 } , { 14 , "s" , 0 } },
	{ { 1 , Fields , 10 } , { 3 , Pasture , 4 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "g" , 0 } , { 11 , "s" , 0 } , { 13 , "g" , 0 } , { 15 , "g" , 0 } },
	{ { 2 , Forest , 11 } , { 4 , Hills , 6 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "g" , 0 } , { 12 , "g" , 0 } , { 14 , "g" , 0 } },
	{ { 3 , Mountains , 3 } , { 5 , Forest , 5 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "g" , 0 } , { 13 , "g" , 0 } },
}

// The map of E-18, read from the printed one: the same island with four
// hexes changed, and both regions a hex wider, three of their eleven hexes
// gold fields. Row 4 runs one sea hex further east.
var pirateLairsRows = [][]mapCell{
	{ { 3 , Pasture , 11 } , { 5 , Forest , 9 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "n" , 0 } , { 13 , "n" , 0 } , { 15 , "n" , 0 } },
	{ { 2 , Fields , 3 } , { 4 , Pasture , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "n" , 0 } , { 12 , "n" , 0 } , { 14 , "n" , 0 } , { 16 , "n" , 0 } },
	{ { 1 , Hills , 4 } , { 3 , Mountains , 10 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "n" , 0 } , { 11 , "n" , 0 } , { 13 , "s" , 0 } , { 15 , "n" , 0 } , { 17 , "n" , 0 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 12 } , { 4 , Forest , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "s" , 0 } , { 12 , "s" , 0 } , { 14 , "s" , 0 } , { 16 , "s" , 0 } },
	{ { 1 , Fields , 10 } , { 3 , Pasture , 4 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "g" , 0 } , { 11 , "g" , 0 } , { 13 , "s" , 0 } , { 15 , "g" , 0 } , { 17 , "g" , 0 } },
	{ { 2 , Forest , 11 } , { 4 , Mountains , 6 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "g" , 0 } , { 12 , "g" , 0 } , { 14 , "g" , 0 } , { 16 , "g" , 0 } },
	{ { 3 , Hills , 3 } , { 5 , Forest , 5 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "g" , 0 } , { 13 , "g" , 0 } , { 15 , "g" , 0 } },
}

// What each region's face-down hexes are, and its number discs (E-17,
// E-18, E-19, E-20; voyage.go has E-21's): the same discs in every scenario, as gold fields take
// their number from a lair token and shoals and farms have none.
var (
	landHoNorth      = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 }
	landHoSouth      = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 }
	landHoNorthDiscs = []int{ 3 , 4 , 5 , 6 , 9 , 10 }
	landHoSouthDiscs = []int{ 4 , 5 , 8 , 9 , 10 , 11 }
	lairsNorth       = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 , GoldField: 3 }
	lairsSouth       = map[ string ]int{ Sea: 2 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 , GoldField: 3 }
	fishNorth        = map[ string ]int{ Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 , GoldField: 3 , FishShoal: 2 }
	fishSouth        = map[ string ]int{ Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 , GoldField: 2 , FishShoal: 3 }
	spiceNorth       = map[ string ]int{ Sea: 1 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 , FishShoal: 3 , SpiceFarm: 3 }
	spiceSouth       = map[ string ]int{ Sea: 1 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 , FishShoal: 3 , SpiceFarm: 3 }
)

// hiddenKinds is the order a region's face-down pile is laid out in before
// it is shuffled.
var hiddenKinds = []string{ Sea , Hills , Forest , Pasture , Fields , Mountains , GoldField , FishShoal , SpiceFarm }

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
	board = explorersBoard( landHoRows )
	return
}

// NewPirateLairsBoard lays out the map of E-18 the same way.
func NewPirateLairsBoard() ( board Board ) {
	board = explorersBoard( pirateLairsRows )
	return
}

// explorersBoard lays out a printed map of rows.
func explorersBoard( rows [][]mapCell ) ( board Board ) {
	cells := [][ 2 ]int{}
	for row , hexes := range rows {
		for _ , cell := range hexes { cells = append( cells , [ 2 ]int{ cell.x , 3 * ( row - len( rows ) / 2 ) } ) }
	}
	board = buildCells( cells )
	board.Robber , board.Pirate = -1 , -1
	board.Harbors = []Harbor{}
	index := 0
	for _ , hexes := range rows {
		for _ , cell := range hexes {
			hex := &board.Hexes[ index ]
			switch cell.kind {
			case "s":
				hex.Terrain = Sea
			case "n":
				hex.Terrain , hex.Region = Fog , DeckNorth
			case "g":
				hex.Terrain , hex.Region = Fog , DeckSouth
			case "c":
				hex.Terrain , hex.Council = Sea , true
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
	result = state.Options.voyage() != "" && state.Explorers != nil
	return
}

// pirates is whether the scenario has pirate ships and crews: every one but
// Land Ho! (E-17).
func ( state *State ) pirates() ( result bool ) {
	result = state.explorers() && !state.Options.Plays( ScenarioLandHo )
	return
}

// startExplorers deals the face-down hexes and the number discs, and gives
// everyone the scenario's pieces and gold. Land Ho! puts the starting pieces
// on the board, and its first turn starts at once (E-17); Pirate Lairs sets
// up its own three rounds of placing them (E-16.3). No development cards;
// gold is on.
func ( state *State ) startExplorers( rng *rand.Rand ) {
	board := &state.Board
	explorers := &Explorers{ Ships: []Vessel{} , NextID: 1 , Hidden: make( []string , len( board.Hexes ) ) , Pirate: -1 , Captain: -1 , Scourge: -1 }
	north , south := landHoNorth , landHoSouth
	switch state.Options.voyage() {
	case ScenarioPirateLairs:
		north , south = lairsNorth , lairsSouth
	case ScenarioFish:
		north , south = fishNorth , fishSouth
	case ScenarioSpices:
		north , south = spiceNorth , spiceSouth
	case ScenarioVoyage:
		north , south = voyageNorth , voyageSouth
	}
	// With Cities & Knights a forest of the starting island is fields (X-24).
	if state.Cities != nil {
		forests := []int{}
		for i , hex := range board.Hexes {
			if hex.Terrain == Forest { forests = append( forests , i ) }
		}
		board.Hexes[ forests[ rng.IntN( len( forests ) ) ] ].Terrain = Fields
	}
	northDiscs , southDiscs := landHoNorthDiscs , landHoSouthDiscs
	if len( state.Players ) > ScenarioSeats {
		north , south = largeDeck( largeNorthLand , state.Options.voyage() ) , largeDeck( largeSouthLand , state.Options.voyage() )
		northDiscs , southDiscs = largeNorthDiscs , largeSouthDiscs
	}
	for _ , deck := range []struct {
		region int
		hexes  map[ string ]int
		discs  []int
	}{ { DeckNorth , north , northDiscs } , { DeckSouth , south , southDiscs } } {
		pile := []string{}
		for _ , name := range hiddenKinds {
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
		if state.Cities == nil { player.Cities = 0 }
		player.Ships , player.Ports , player.Settlers , player.Gold = VesselPieces , PortPieces , SettlerPieces , ExplorerGold
	}
	state.GoldOn = true
	state.Explorers = explorers
	if state.Options.Plays( ScenarioLandHo ) {
		state.placeLandHo()
		return
	}
	state.startPirates( rng )
	if state.fishMission() { state.startFish( rng ) }
	if state.spiceMission() { state.startSpices( rng ) }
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
		state.startHome( seat , home )
		board.Edges[ road ].lay( seat , KindRoad )
		player.Roads--
		board.Vertices[ harbor ].Owner , board.Vertices[ harbor ].Port = seat , true
		player.Ports--
		state.launch( seat , side , []string{ CargoSettler } )
		player.Settlers--
		logged := len( state.Log )
		state.fishStart( seat , home )
		for n := logged; n < len( state.Log ); n++ { state.Log[ n ].V = 0 }
		got := Res{}
		for _ , hex := range board.Vertices[ home ].Hexes { got = got.Plus( state.hexYield( board.Hexes[ hex ].Terrain , false ) ) }
		player.Hand = player.Hand.Plus( got )
		state.Bank = state.Bank.Minus( got )
		if got.Total() > 0 { gains[ strconv.Itoa( seat ) ] = got }
	}
	if len( gains ) > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": gains } ).V = 0 }
}

// startHome takes the piece for seat's starting settlement from its stock: with
// Cities & Knights it is a city (X-24).
func ( state *State ) startHome( seat int , vertex int ) {
	player := &state.Players[ seat ]
	if state.Cities == nil {
		player.Settlements--
		return
	}
	state.Board.Vertices[ vertex ].City = true
	player.Cities--
}

// launch puts a new ship of seat's on edge.
func ( state *State ) launch( seat int , edge int , cargo []string ) {
	explorers := state.Explorers
	explorers.Ships = append( explorers.Ships , Vessel{ ID: explorers.NextID , Seat: seat , Edge: edge , Cargo: cargo , Swift: state.perks( seat , PerkSwift ) } )
	explorers.NextID++
	state.Players[ seat ].Ships--
}

// explorersPoints is what seat's harbor settlements add, a point each on top
// of the settlement's, and its mission track and bonus tile (E-15).
func ( state *State ) explorersPoints( seat int ) ( points int ) {
	if !state.explorers() { return }
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Port { points++ }
	}
	points += state.missionPoints( seat )
	return
}

// explorersView is the scenario as anyone may see it: everything but what
// the face-down hexes are, the order of the discs, and the lair tokens' face
// until a lair is captured.
func ( state *State ) explorersView() ( view *Explorers ) {
	if !state.explorers() { return }
	copied := *state.Explorers
	copied.Ships = append( []Vessel{} , state.Explorers.Ships... )
	copied.Hidden , copied.Discs , copied.Tokens , copied.Faces , copied.Perks = nil , nil , nil , nil , nil
	copied.Docks = state.docks()
	copied.Farms = []Farm{}
	for _ , farm := range state.Explorers.Farms {
		farm.Crews = append( []int{} , farm.Crews... )
		copied.Farms = append( copied.Farms , farm )
	}
	copied.Hauls = append( []int{} , state.Explorers.Hauls... )
	copied.DiscsLeft = []int{}
	for _ , discs := range state.Explorers.Discs { copied.DiscsLeft = append( copied.DiscsLeft , len( discs ) ) }
	copied.TokensLeft = len( state.Explorers.Tokens )
	copied.Lairs = []Lair{}
	for _ , lair := range state.Explorers.Lairs {
		lair.Crews = append( []int{} , lair.Crews... )
		if !lair.Captured { lair.Number = 0 }
		copied.Lairs = append( copied.Lairs , lair )
	}
	copied.Scourge , copied.Fisher , copied.Merchant = state.scourge() , state.fisher() , state.merchant()
	copied.Round , copied.ForNeutral = state.setupRound()
	view = &copied
	return
}

// clearExplorers readies the ships for the next turn.
func ( state *State ) clearExplorers() {
	if !state.explorers() { return }
	explorers := state.Explorers
	explorers.Moving , explorers.Sailing , explorers.Netted , explorers.Pass = false , 0 , false , false
	explorers.Sold = 0
	for i := range explorers.Ships {
		ship := &explorers.Ships[ i ]
		ship.MP , ship.Boost , ship.Done , ship.Fought , ship.Paid , ship.Again = 0 , false , false , false , false , false
	}
}

// compensate is the gold a roller takes who got nothing from the dice
// (E-5.2); had is their hand before the payout. Gold from a captured gold field
// does not take its place.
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
	cost , came = state.voyageAvoiding( ship , all , -1 )
	return
}

// voyageAvoiding is voyage on a way that never uses a side of the hex
// avoid (-1 for none): a ship on one of its sides goes nowhere.
func ( state *State ) voyageAvoiding( ship Vessel , all bool , avoid int ) ( cost []int , came []int ) {
	board := &state.Board
	size := len( board.Edges )
	cost , came = make( []int , size ) , make( []int , size )
	for i := range cost { cost[ i ] , came[ i ] = -1 , -1 }
	cost[ ship.Edge ] = 0
	if avoid >= 0 && has( board.Edges[ ship.Edge ].Hexes , avoid ) { return }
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
				if avoid >= 0 && has( board.Edges[ next ].Hexes , avoid ) { continue }
				cost[ next ] , came[ next ] = cost[ at ] + 1 , at
				queue = append( queue , next )
			}
		}
	}
	return
}

// reaches is the sides a ship can end its move on now. Near an opposing
// pirate a side the ship can reach only past it costs a gold, once a ship a
// turn, and is out of reach for a seat with none (E-10.3); a side it can
// reach either way goes the free way.
func ( state *State ) reaches( ship Vessel ) ( list []Reach ) {
	list = []Reach{}
	if ship.left() == 0 { return }
	cost , _ := state.voyage( ship , false )
	free := cost
	toll := state.tollHex( ship )
	if toll >= 0 { free , _ = state.voyageAvoiding( ship , false , toll ) }
	for edge , mp := range cost {
		if mp <= 0 || state.shipsOn( edge ) >= VesselRoom { continue }
		reach := Reach{ Edge: edge , MP: mp , Explore: len( state.Board.hiddenAt( edge ) ) > 0 }
		if free[ edge ] > 0 {
			reach.MP = free[ edge ]
		} else {
			if state.Players[ ship.Seat ].Gold == 0 { continue }
			reach.Tribute = true
		}
		list = append( list , reach )
	}
	return
}

// landings is where a ship's settler may found a settlement (E-8.5): a
// corner at either end of its side, on land that is face up and not beside
// a lair or a farm without a crew of its owner's, clear of other buildings by
// the distance rule.
func ( state *State ) landings( ship Vessel ) ( corners []int ) {
	corners = []int{}
	if !ship.settler() || state.Players[ ship.Seat ].Settlements == 0 { return }
	board := &state.Board
	side := board.Edges[ ship.Edge ]
	for _ , end := range []int{ side.A , side.B } {
		if board.dry( end ) && !board.touches( end , Fog ) && !state.lockedCorner( ship.Seat , end ) && board.clearSpot( end ) { corners = append( corners , end ) }
	}
	return
}

// stows is what a ship can load from and unload to the seat's harbor
// settlements it touches (E-8.3): each kind of piece once, where the other
// end has room for it.
func ( state *State ) stows( ship Vessel ) ( loads []Stow , unloads []Stow ) {
	loads , unloads = []Stow{} , []Stow{}
	board := &state.Board
	side := board.Edges[ ship.Edge ]
	for _ , end := range []int{ side.A , side.B } {
		if !board.portAt( end , ship.Seat ) { continue }
		ashore := board.Vertices[ end ].Cargo
		for _ , piece := range []string{ CargoSettler , CargoCrew , CargoFish , CargoSack } {
			if cargoCount( ashore , piece ) > 0 && room( ship.Cargo ) >= cargoSize( piece ) { loads = append( loads , Stow{ Vertex: end , Cargo: piece } ) }
			if cargoCount( ship.Cargo , piece ) > 0 && room( ashore ) >= cargoSize( piece ) { unloads = append( unloads , Stow{ Vertex: end , Cargo: piece } ) }
		}
	}
	return
}

// shipSpotsExplorers is where seat may build a ship (E-7.4): a sea side
// with no ship, touching one of seat's harbor settlements, turning no hex
// over, and not on a side of the council hex away from land (E-16.4).
func ( state *State ) shipSpotsExplorers( seat int ) ( spots []int ) {
	spots = []int{}
	board := &state.Board
	for i := range board.Edges {
		if board.voyageSide( i ) && board.nearPort( i , seat ) && state.shipsOn( i ) == 0 && len( board.hiddenAt( i ) ) == 0 && !board.councilSea( i ) { spots = append( spots , i ) }
	}
	return
}

// portSpots is seat's settlements that may become harbor settlements.
func ( state *State ) portSpots( seat int ) ( spots []int ) {
	spots = []int{}
	if state.Players[ seat ].Ports == 0 { return }
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && !vertex.Port && !vertex.City && !vertex.Ruined && state.Board.coastal( i ) { spots = append( spots , i ) }
	}
	return
}

// settlerSpots is where seat may put a new settler (E-7.5): an empty
// harbor settlement of theirs, or an empty ship of theirs touching one.
func ( state *State ) settlerSpots( seat int ) ( ports []int , ships []int ) {
	ports , ships = state.cargoSpots( seat , CargoSettler )
	if state.Players[ seat ].Settlers == 0 { ports , ships = []int{} , []int{} }
	return
}

// crewSpots is where seat may put a new crew (E-7.5): a harbor settlement
// of theirs with a space free, or a ship of theirs touching one.
func ( state *State ) crewSpots( seat int ) ( ports []int , ships []int ) {
	ports , ships = state.cargoSpots( seat , CargoCrew )
	if !state.pirates() || state.Players[ seat ].Crews == 0 { ports , ships = []int{} , []int{} }
	return
}

// cargoSpots is seat's harbor settlements, and ships touching one, with
// room for piece.
func ( state *State ) cargoSpots( seat int , piece string ) ( ports []int , ships []int ) {
	ports , ships = []int{} , []int{}
	for i , vertex := range state.Board.Vertices {
		if state.Board.portAt( i , seat ) && room( vertex.Cargo ) >= cargoSize( piece ) { ports = append( ports , i ) }
	}
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat && room( ship.Cargo ) >= cargoSize( piece ) && state.Board.nearPort( ship.Edge , seat ) { ships = append( ships , ship.ID ) }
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
	legal.CrewPorts , legal.CrewShips = []int{} , []int{}
	if !state.Explorers.Moving {
		legal.CrewPorts , legal.CrewShips = state.crewSpots( seat )
		legal.CanCrew = len( legal.CrewPorts ) + len( legal.CrewShips ) > 0 && player.Hand.Has( CostCrew )
	}
	legal.CanNet = state.canNet()
	legal.CanSell , legal.Sales = state.canSell( seat ) , state.sales( seat )
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat != seat { continue }
		move := FleetMove{ Ship: ship.ID , Edge: ship.Edge , Left: ship.left() , Reach: state.reaches( ship ) , Landings: state.landings( ship ) , Raids: state.raids( ship ) , Boards: state.boards( ship ) }
		move.Loads , move.Unloads = state.stows( ship )
		move.CanBoost = !ship.Done && !ship.Boost && player.Hand.Has( CostBoost )
		move.CanChase = state.canChase( ship )
		move.Catches , move.Deliver , move.DeliverSpice = state.catches( ship ) , state.canDeliver( ship ) , state.canDeliverSpice( ship )
		if len( move.Reach ) + len( move.Loads ) + len( move.Unloads ) + len( move.Landings ) + len( move.Raids ) + len( move.Boards ) + len( move.Catches ) > 0 || move.CanBoost || move.CanChase || move.Deliver || move.DeliverSpice {
			legal.Fleet = append( legal.Fleet , move )
		}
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
	ActLoad         = "load"
	ActUnload       = "unload"
	ActLandSettler  = "land_settler"
)

// actExplorers is the scenario's own moves, building a ship, and the
// placing of Pirate Lairs' setup; handled is false for any other move.
func ( state *State ) actExplorers( rng *rand.Rand , seat int , action Action ) ( handled bool , err error ) {
	if !state.explorers() { return }
	handled = true
	if state.pirateSetup() {
		switch action.Type {
		case ActBuildSettlement:
			err = state.setupPlace( seat , action.Vertex )
		case ActBuildRoad:
			err = state.setupRoad( seat , action.Edge )
		case ActBuildShip:
			err = state.setupShip( seat , action.Edge )
		default:
			err = refuse( "place your starting pieces first" )
		}
		return
	}
	switch action.Type {
	case ActBuildPort:
		err = state.buildPort( seat , action.Vertex )
	case ActBuildShip:
		err = state.buildVessel( seat , action.Edge , action.Ship )
	case ActBuildSettler:
		err = state.buildSettler( seat , action.Vertex , action.Ship )
	case ActBuildCrew:
		err = state.buildCrew( seat , action.Vertex , action.Ship )
	case ActSail:
		err = state.sail( seat , action.Ship , action.Edge )
	case ActBoostShip:
		err = state.boostShip( seat , action.Ship )
	case ActLoad:
		err = state.stow( seat , action.Ship , action.Vertex , action.Cargo , true )
	case ActUnload:
		err = state.stow( seat , action.Ship , action.Vertex , action.Cargo , false )
	case ActLandSettler:
		err = state.landSettler( seat , action.Ship , action.Vertex )
	case ActLandCrew:
		err = state.landCrew( seat , action.Ship , action.Hex )
	case ActBoardCrew:
		err = state.boardCrew( seat , action.Ship , action.Hex )
	case ActChasePirate:
		err = state.chasePirate( rng , seat , action.Ship )
	case ActCastNet:
		err = state.castNet( rng , seat )
	case ActCatchFish:
		err = state.catchFish( seat , action.Ship , action.Hex )
	case ActDeliverFish:
		err = state.deliverFish( seat , action.Ship )
	case ActDeliverSpice:
		err = state.deliverSpice( seat , action.Ship )
	case ActSellCard:
		err = state.sellCard( seat , action.Resource )
	case ActBuildCity , ActPlayCard:
		// Cities & Knights has both (X-24).
		if handled = state.Cities == nil; handled { err = refuse( "this scenario has no such move" ) }
	case ActMoveShip , ActBuyCard , ActMoveRobber , ActMovePirate:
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
	state.raisePort( seat , vertex )
	return
}

// raisePort turns a settlement of seat's into a harbor settlement.
func ( state *State ) raisePort( seat int , vertex int ) {
	state.Board.Vertices[ vertex ].Port = true
	player := &state.Players[ seat ]
	player.Ports--
	player.Settlements++
	state.log( seat , "build_harbor" , map[ string ]any{ "vertex": vertex } )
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
	player.Settlers += cargoCount( ship.Cargo , CargoSettler )
	player.Crews += cargoCount( ship.Cargo , CargoCrew )
	explorers.HaulSupply += cargoCount( ship.Cargo , CargoFish )
	explorers.SackSupply += cargoCount( ship.Cargo , CargoSack )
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
		target.Cargo = append( target.Cargo , CargoSettler )
	} else {
		state.Board.Vertices[ vertex ].Cargo = append( state.Board.Vertices[ vertex ].Cargo , CargoSettler )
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
	var way Reach
	found := false
	for _ , target := range state.reaches( *ship ) {
		if target.Edge == edge { way , found = target , true }
	}
	if !found {
		err = refuse( "that ship cannot reach there now" )
		return
	}
	state.underWay( ship )
	from := ship.Edge
	ship.Edge , ship.MP = edge , ship.MP + way.MP
	args := map[ string ]any{ "ship": id , "from": from , "edge": edge , "mp": way.MP }
	if way.Tribute {
		state.Players[ seat ].Gold--
		ship.Paid = true
		args[ "tribute" ] = state.Explorers.Captain
	}
	state.log( seat , "sail" , args )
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
	// A fish shoal is a sea hex with a die face (E-13.1).
	if terrain == FishShoal {
		tile.Terrain = Sea
		deck := tile.Region - 1
		if deck >= 0 && deck < len( explorers.Faces ) && len( explorers.Faces[ deck ] ) > 0 {
			tile.Shoal , explorers.Faces[ deck ] = explorers.Faces[ deck ][ 0 ] , explorers.Faces[ deck ][ 1: ]
			args[ "shoal" ] = tile.Shoal
		}
	}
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
	// A gold field is locked by a pirate lair, its token face down (E-12.1).
	if terrain == GoldField && state.lairMission() {
		lair := Lair{ Hex: hex , Crews: []int{} }
		if len( explorers.Tokens ) > 0 { lair.Number , explorers.Tokens = explorers.Tokens[ 0 ] , explorers.Tokens[ 1: ] }
		explorers.Lairs = append( explorers.Lairs , lair )
		args[ "lair" ] = true
	}
	if terrain == SpiceFarm { args[ "perk" ] = state.foundFarm( hex ).Perk }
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

// stow moves a piece between a ship of seat's and a harbor settlement of
// theirs it touches (E-8.3): aboard when load is set, ashore otherwise.
func ( state *State ) stow( seat int , id int , vertex int , piece string , load bool ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	loads , unloads := state.stows( *ship )
	moves := unloads
	if load { moves = loads }
	if !stowable( moves , vertex , piece ) {
		err = refuse( "that ship cannot unload that there" )
		if load { err = refuse( "that ship cannot load that there" ) }
		return
	}
	state.Explorers.Moving = true
	corner := &state.Board.Vertices[ vertex ]
	kind := "unload"
	if load {
		corner.Cargo , ship.Cargo = cargoWithout( corner.Cargo , piece ) , append( ship.Cargo , piece )
		kind = "load"
	} else {
		ship.Cargo , corner.Cargo = cargoWithout( ship.Cargo , piece ) , append( corner.Cargo , piece )
	}
	state.log( seat , kind , map[ string ]any{ "ship": id , "vertex": vertex , "cargo": piece } )
	return
}

// stowable is whether moves has this corner and piece.
func stowable( moves []Stow , vertex int , piece string ) ( result bool ) {
	for _ , move := range moves {
		if move.Vertex == vertex && move.Cargo == piece { result = true }
	}
	return
}

// landSettler founds a settlement on vertex from a ship of seat's carrying
// a settler (E-8.5): the ship and the settler go back to stock.
func ( state *State ) landSettler( seat int , id int , vertex int ) ( err error ) {
	if err = state.movementPhase(); err != nil { return }
	ship , err := state.ownShip( seat , id )
	if err != nil { return }
	if !ship.settler() {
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
