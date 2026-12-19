package engine

import (
	json "encoding/json"
	rand "math/rand/v2"
)

// Res counts cards, one count per kind in CardNames order: the resources, then
// the commodities.
type Res [ NumCards ]int

// MarshalJSON leaves the commodities out where there are none, so a game
// without them has five counts everywhere. Reading fills in what is missing.
func ( r Res ) MarshalJSON() ( data []byte , err error ) {
	counts := r[ :NumResources ]
	if r.Total() != r.resources() { counts = r[ : ] }
	data , err = json.Marshal( counts )
	return
}

// APILength is how many counts a list of cards has in the API (apidoc.Sized).
func ( Res ) APILength() ( least int , most int ) { least , most = NumResources , NumCards; return }

// resources is how many of the cards are resources.
func ( r Res ) resources() ( total int ) {
	for _ , n := range r[ :NumResources ] { total += n }
	return
}

func ( r Res ) Total() ( total int ) {
	for _ , n := range r { total += n }
	return
}

// Has reports whether r holds at least every count in need.
func ( r Res ) Has( need Res ) ( result bool ) {
	for i := range r {
		if r[ i ] < need[ i ] { return }
	}
	result = true
	return
}

func ( r Res ) Plus( o Res ) ( result Res ) {
	for i := range r { result[ i ] = r[ i ] + o[ i ] }
	return
}

func ( r Res ) Minus( o Res ) ( result Res ) {
	for i := range r { result[ i ] = r[ i ] - o[ i ] }
	return
}

// valid is no negative counts.
func ( r Res ) valid() ( result bool ) {
	for _ , n := range r {
		if n < 0 { return }
	}
	result = true
	return
}

func one( resource int , count int ) ( result Res ) {
	result[ resource ] = count
	return
}

// Building costs.
var (
	CostRoad       = Res{ 1 , 1 , 0 , 0 , 0 }
	CostSettlement = Res{ 1 , 1 , 1 , 1 , 0 }
	CostCity       = Res{ 0 , 0 , 0 , 2 , 3 }
	CostCard       = Res{ 0 , 0 , 1 , 1 , 1 }
	CostShip       = Res{ 1 , 0 , 1 , 0 , 0 }
)

// Development card kinds.
const (
	Knight       = "knight"
	RoadBuilding = "road_building"
	YearOfPlenty = "year_of_plenty"
	Monopoly     = "monopoly"
	VictoryPoint = "victory_point"
)

// Phases. A turn is roll, then main; a 7 goes through discard, robber and
// steal first. Setup places two settlements and roads each, snake order.
const (
	PhaseSetupSettlement = "setup_settlement"
	PhaseSetupRoad       = "setup_road"
	PhaseRoll            = "roll"
	PhaseDiscard         = "discard"
	PhaseRobber          = "robber"
	PhaseSteal           = "steal"
	PhaseMain            = "main"
	PhaseRoadBuilding    = "road_building"
	// PhaseChoice waits for every seat with something to choose
	// (State.Choices); what was going on resumes after it.
	PhaseChoice          = "choice"
	// PhaseSteps is play carrying on by itself (steps.go). It never outlasts
	// a move.
	PhaseSteps           = "steps"
	PhaseFinished        = "finished"
)

const (
	PiecesRoads       = 15
	PiecesSettlements = 5
	PiecesCities      = 4
	PiecesShips       = 15

	WinningPoints = 10
	HandLimit     = 7
	WinMin        = 8
	WinMax        = 17
	HandLimitMax  = 12
	LongestMin    = 5
	ArmyMin       = 3
	LogKeep       = 80
)

// Board sizes.
const (
	BoardStandard = "standard"
	BoardLarge    = "large"
	BoardHuge     = "huge"
)

// Options are the table's house settings, chosen when the game is created.
// Board is the island size; WinPoints the points that win; DiscardLimit the
// most cards a player may hold on a 7 without discarding half; a friendly
// robber cannot be put next to, or rob, a player with 2 points or fewer;
// Paired turns the 5-6 player paired phase on. Sea is a sea map's id
// (sea_modes.go) or empty for the base game; a sea map's size follows the
// seats, so it ignores Board.
type Options struct {
	Board          string `json:"board"`
	Sea            string `json:"sea"`
	WinPoints      int    `json:"win_points"`
	DiscardLimit   int    `json:"discard_limit"`
	FriendlyRobber bool   `json:"friendly_robber"`
	Paired         bool   `json:"paired"`
	// Building is the special building phase (B-9.2) in a 5-6 player game,
	// in place of paired turns: after each turn every other seat in turn
	// order may build and buy, but not trade or play cards.
	Building       bool   `json:"building"`
	// Fixed is the beginner board (B-3.1) with the starting pieces already
	// placed: the 3-4 player board, or the 5-6 one for five or more seats.
	// Base game only, so not with a sea map or Cities & Knights.
	Fixed          bool   `json:"fixed"`
	// Cities is Cities & Knights (cities.go), on a base board or one of the sea
	// maps that take it (ValidCitiesSea).
	Cities         bool   `json:"cities"`
	// Traders & Barbarians variants (traders.go): the harbor masters award,
	// and the event deck in place of the dice, on a base board only.
	Ports          bool   `json:"ports"`
	Events         bool   `json:"events"`
	// Duel is Catan for Two (duel.go): two seats and two neutral colors, on
	// the standard island, alone or with a Traders & Barbarians scenario.
	Duel           bool   `json:"duel"`
	// Scenario is a Traders & Barbarians scenario's id (rivers.go,
	// fishing.go, trains.go, siege.go, commerce.go), or empty
	// for none; or an Explorers & Pirates one (explorers.go). A scenario has
	// its own board, so not with a sea map, Cities & Knights, the beginner
	// board or more seats than it takes (ScenarioMaxSeats).
	Scenario       string `json:"scenario,omitempty"`
	// Take-backs (models/takeback.go). Takebacks is what players other than
	// the host may do: TakebacksOff, TakebacksRequest (the host allows each
	// one) or TakebacksFree. SameDice keeps a roll or a draw made again after
	// an undo the same as it was the first time.
	Takebacks      string `json:"takebacks"`
	SameDice       bool   `json:"same_dice"`
}

// What Options.Takebacks lets players other than the host do.
const (
	TakebacksOff     = "off"
	TakebacksRequest = "request"
	TakebacksFree    = "free"
)

// ValidTakebacks is whether mode names a take-back setting.
func ValidTakebacks( mode string ) ( result bool ) {
	result = mode == TakebacksOff || mode == TakebacksRequest || mode == TakebacksFree
	return
}

// FriendlyPoints is the most public points a player can have and still be
// spared by a friendly robber.
const FriendlyPoints = 2

// DefaultOptions is the standard rules for this many seats.
func DefaultOptions( seats int ) ( options Options ) {
	options = Options{ Board: BoardStandard , WinPoints: WinningPoints , DiscardLimit: HandLimit , Paired: true , Takebacks: TakebacksOff }
	if seats >= 5 { options.Board = BoardLarge }
	return
}

// SeaOptions is DefaultOptions on a sea map, with that map's own points.
func SeaOptions( seats int , sea string ) ( options Options ) {
	options = DefaultOptions( seats )
	if mode , found := seaModes[ sea ]; found {
		options.Sea = sea
		options.WinPoints = mode.win
	}
	return
}

// ValidBoard is whether size names a board.
func ValidBoard( size string ) ( result bool ) {
	_ , result = layouts[ size ]
	return
}

// Normalize fills what is unset and clamps the numbers. Options with no
// board at all (a game saved before options existed) become the defaults.
func ( options Options ) Normalize( seats int ) ( result Options ) {
	if options.Board == "" {
		result = SeaOptions( seats , options.Sea )
		if options.Cities && result.Sea == "" { result = CitiesOptions( seats ) }
		if options.Cities && ValidCitiesSea( result.Sea ) { result = CitiesSeaOptions( seats , result.Sea ) }
		result.Ports = options.Ports
		result.Events = options.Events && !result.Cities && result.Sea == ""
		if result.Sea == "" && !result.Cities && ValidScenario( options.Scenario ) { result.Scenario = options.Scenario }
		if ExplorersScenario( result.Scenario ) { result.Ports , result.Events = false , false }
		result.Duel = options.Duel && DuelAllowed( result , seats )
		result.Takebacks , result.SameDice = options.Takebacks , options.SameDice
		if !ValidTakebacks( result.Takebacks ) { result.Takebacks = TakebacksOff }
		return
	}
	defer func() {
		if result.Building { result.Paired = false }
		if result.Sea != "" || result.Cities { result.Fixed , result.Building = false , false }
		if result.Sea != "" || result.Cities || result.Fixed || seats > ScenarioMaxSeats( result.Scenario ) || !ValidScenario( result.Scenario ) { result.Scenario = "" }
		if result.Scenario != "" {
			result.Board = BoardStandard
			if seats > ScenarioSeats { result.Board = BoardLarge }
			// Traders & Barbarians has the 37-hex island (T-12.7).
			if seats > ScenarioSeats && result.Scenario == ScenarioCommerce { result.Board = BoardHuge }
		}
		// The scenarios pair their turns with five or six players; they have
		// no special building phase (T-12.1, E-22.3).
		if result.Scenario != "" && result.Building { result.Building , result.Paired = false , true }
		// Explorers & Pirates has no harbors to master and no event deck.
		if ExplorersScenario( result.Scenario ) { result.Ports , result.Events , result.FriendlyRobber = false , false , false }
		if result.Fixed {
			result.Board = BoardStandard
			if seats >= 5 { result.Board = BoardLarge }
		}
		result.Duel = result.Duel && DuelAllowed( result , seats )
		if result.Duel { result.Board = BoardStandard }
	}()
	result = options
	if !ValidTakebacks( result.Takebacks ) { result.Takebacks = TakebacksOff }
	mode , at_sea := seaModes[ result.Sea ]
	if !at_sea { result.Sea = "" }
	if at_sea {
		result.Cities = options.Cities && mode.cities
		if result.WinPoints == 0 {
			result.WinPoints = mode.win
			if result.Cities { result.WinPoints += CitiesSeaPoints }
		}
	}
	if result.Cities && result.WinPoints == 0 { result.WinPoints = CitiesWinPoints }
	if result.Sea != "" || result.Cities { result.Events = false }
	if !ValidBoard( result.Board ) { result.Board = BoardStandard }
	if result.WinPoints == 0 && seats <= ScenarioMaxSeats( result.Scenario ) { result.WinPoints = ScenarioWinPoints( result.Scenario ) }
	if result.WinPoints == 0 { result.WinPoints = WinningPoints }
	if result.WinPoints < WinMin { result.WinPoints = WinMin }
	if result.WinPoints > WinMax { result.WinPoints = WinMax }
	if result.DiscardLimit == 0 { result.DiscardLimit = HandLimit }
	if result.DiscardLimit < HandLimit { result.DiscardLimit = HandLimit }
	if result.DiscardLimit > HandLimitMax { result.DiscardLimit = HandLimitMax }
	return
}

// DevCard is one development card in a hand. Turn is the turn it was bought
// on: it can be played from the next turn on.
type DevCard struct {
	Kind string `json:"kind"`
	Turn int    `json:"turn"`
}

// SeatInfo is who sits where when the game starts.
type SeatInfo struct {
	UserID uint64
	Name   string
	Color  int
	Bot    bool
}

type Player struct {
	UserID      uint64    `json:"user_id"`
	Name        string    `json:"name"`
	Color       int       `json:"color"`
	Hand        Res       `json:"hand"`
	Dev         []DevCard `json:"dev"`
	Knights     int       `json:"knights"`
	Roads       int       `json:"roads"`
	Settlements int       `json:"settlements"`
	Cities      int       `json:"cities"`
	RoadLength  int       `json:"road_length"`
	Discard     int       `json:"discard"`
	Bot         bool      `json:"bot,omitempty"`
	// Auto is a person's seat the computer plays for them while they have
	// autoplay on (SetAuto); the seat stays theirs.
	Auto        bool      `json:"auto,omitempty"`
	// Sea maps. Settled is the regions the seat has built on, its home islands
	// included.
	Ships       int       `json:"ships,omitempty"`
	Settled     []int     `json:"settled,omitempty"`
	// Single modes: points and harbors picked up (castaways.go), cloth and
	// the villages traded with (weavers.go), the work being built (works.go),
	// and the line of ships to the stronghold, as edges from its start with
	// the corner it starts at (corsairs.go).
	Finds       int       `json:"finds,omitempty"`
	Harbors     []int     `json:"harbors,omitempty"`
	Cloth       int       `json:"cloth,omitempty"`
	Villages    []int     `json:"villages,omitempty"`
	Work        string    `json:"work,omitempty"`
	WorkLevel   int       `json:"work_level,omitempty"`
	Line        []int     `json:"line,omitempty"`
	LineFrom    int       `json:"line_from,omitempty"`
	// Cities & Knights: the level on each improvement track, the progress
	// cards in hand, those worth a point lying open, and defender points won.
	Levels      []int     `json:"levels,omitempty"`
	Progress    []string  `json:"progress,omitempty"`
	Honors      []string  `json:"honors,omitempty"`
	Tokens      int       `json:"tokens,omitempty"`
	// Gold coins (T-6, gold.go): a count, not a card.
	Gold        int       `json:"gold,omitempty"`
	// Bridges left to build in Rivers of Catan (rivers.go).
	Bridges     int       `json:"bridges,omitempty"`
	// Fishing on Catan (fishing.go): the worth of each fish token held, kept
	// from the others, and one more than the turn the seat last swapped a
	// token at the limit.
	Fish        []int     `json:"fish,omitempty"`
	FishSwap    int       `json:"fish_swap,omitempty"`
	// Barbarians taken prisoner in Barbarian Attack (siege.go).
	Prisoners   int       `json:"prisoners,omitempty"`
	// Explorers & Pirates (explorers.go): harbor settlements and settlers
	// left to build. Ships counts their ships in stock.
	Ports       int       `json:"ports,omitempty"`
	Settlers    int       `json:"settlers,omitempty"`
	// Crews in stock, in Pirate Lairs (pirates.go).
	Crews       int       `json:"crews,omitempty"`
	// Offers made to the other players lately (bot_trade.go).
	Offered     []Offered `json:"offered,omitempty"`
	// Trade tokens held in Catan for Two (duel.go).
	TradeTokens int       `json:"trade_tokens,omitempty"`
}

// TradeResponse is one other player's answer to an offer. A counter carries
// its own terms, from the offering player's side like the offer's.
type TradeResponse struct {
	Answer string `json:"answer"`
	Give   Res    `json:"give"`
	Want   Res    `json:"want"`
	// Gold on each side (T-6), from the offering player's side too.
	GiveGold int  `json:"give_gold,omitempty"`
	WantGold int  `json:"want_gold,omitempty"`
}

// Trade is the turn player's open offer: they give Give and want Want.
// Responses has one entry per seat (nil until that seat answers).
type Trade struct {
	ID        int              `json:"id"`
	From      int              `json:"from"`
	Give      Res              `json:"give"`
	Want      Res              `json:"want"`
	GiveGold  int              `json:"give_gold,omitempty"`
	WantGold  int              `json:"want_gold,omitempty"`
	Responses []*TradeResponse `json:"responses"`
	// Until is when a computer player stops waiting for people to answer its
	// offer, in Unix milliseconds, and Lapsed that it has (bot_trade.go).
	Until     int64            `json:"until,omitempty"`
	Lapsed    bool             `json:"lapsed,omitempty"`
}

// LogEntry is one thing that happened. Args are public; Private is shown only
// to the seats in Only (a stolen card, for one).
type LogEntry struct {
	N       int            `json:"n"`
	Seat    int            `json:"seat"`
	Kind    string         `json:"kind"`
	Args    map[ string ]any `json:"args,omitempty"`
	Private map[ string ]any `json:"private,omitempty"`
	Only    []int          `json:"only,omitempty"`
	// V is the state version this entry's move produced: the history
	// snapshot to show for it (see models/history.go).
	V       int            `json:"v"`
}

// State is a whole game. Turn is the seat whose turn it is; Actor is who acts
// now (the turn player, or in a 5-6 game the paired player after them).
type State struct {
	Board       Board    `json:"board"`
	Players     []Player `json:"players"`
	Bank        Res      `json:"bank"`
	Deck        []string `json:"deck"`
	First       int      `json:"first"`
	Turn        int      `json:"turn"`
	TurnNo      int      `json:"turn_no"`
	Actor       int      `json:"actor"`
	Paired      bool     `json:"paired"`
	// Building is Actor's special building phase after Turn's turn (B-9.2).
	Building    bool     `json:"building,omitempty"`
	Phase       string   `json:"phase"`
	SetupOrder  []int    `json:"setup_order"`
	SetupIndex  int      `json:"setup_index"`
	SetupVertex int      `json:"setup_vertex"`
	Dice        [ 2 ]int `json:"dice"`
	Rolled      bool     `json:"rolled"`
	DevPlayed   bool     `json:"dev_played"`
	FreeRoads   int      `json:"free_roads"`
	// Steps is what is left to do, and Choices what players must decide first
	// (steps.go).
	Steps       []string `json:"steps,omitempty"`
	Choices     []Choice `json:"choices,omitempty"`
	ChoiceSeq   int      `json:"choice_seq,omitempty"`
	StealFrom   []int    `json:"steal_from"`
	Trade       *Trade   `json:"trade"`
	TradeSeq    int      `json:"trade_seq"`
	LongestRoad int      `json:"longest_road"`
	LargestArmy int      `json:"largest_army"`
	Winner      int      `json:"winner"`
	Log         []LogEntry `json:"log"`
	LogSeq      int      `json:"log_seq"`
	Version     int      `json:"version"`
	Options     Options  `json:"options"`
	// Winners is every seat that shares a win; empty when Winner alone has it.
	Winners     []int    `json:"winners,omitempty"`
	// StealBy is what is robbing in the steal phase: StealBandit, StealPirate
	// or StealAny.
	StealBy     string   `json:"steal_by,omitempty"`
	// ShipsBuilt is the edges that got a ship this turn, which cannot move
	// yet; ShipMoved is whether this turn's one ship move is used.
	ShipsBuilt  []int    `json:"ships_built,omitempty"`
	ShipMoved   bool     `json:"ship_moved,omitempty"`
	// What nobody may see yet. It lives here and not on the board because
	// every view carries the whole board.
	FogHexes    []string `json:"fog_hexes,omitempty"`
	// Gold (T-6, gold.go): GoldOn is set by the scenarios that pay gold;
	// GoldBought is how many resources the actor has bought this turn.
	GoldOn      bool     `json:"gold_on,omitempty"`
	GoldBought  int      `json:"gold_bought,omitempty"`
	FogNumbers  []int    `json:"fog_numbers,omitempty"`
	GiftCards   []string `json:"gift_cards,omitempty"`
	// ClothStock is the cloth kept beside the board (weavers.go).
	ClothStock  int      `json:"cloth_stock,omitempty"`
	// Cities is the table's side of Cities & Knights, nil without it.
	Cities      *Cities  `json:"cities,omitempty"`
	// Traders & Barbarians variants (traders.go): who holds the harbor
	// masters award, -1 for nobody, and the event deck, nil without it.
	PortsHolder int      `json:"ports_holder"`
	Events      *Events  `json:"events,omitempty"`
	// Fishing on Catan's pile and boot (fishing.go), nil without it.
	Fishing     *Fishing `json:"fishing,omitempty"`
	// Merchant Trains' wagons and voting round (trains.go), nil without it.
	Trains      *Trains  `json:"trains,omitempty"`
	// Barbarian Attack's barbarians and knights (siege.go), nil without it.
	Siege       *Siege   `json:"siege,omitempty"`
	// Traders & Barbarians' wagons and barbarians (commerce.go), nil without
	// it.
	Commerce    *Commerce `json:"commerce,omitempty"`
	// Catan for Two's neutral colors and tokens (duel.go), nil without it.
	Duel        *Duel    `json:"duel,omitempty"`
	// Explorers & Pirates' ships and face-down hexes (explorers.go), nil
	// without it.
	Explorers   *Explorers `json:"explorers,omitempty"`
	// Seed is where the next move's dice and shuffles come from when the
	// game keeps the same dice after an undo (Options.SameDice): rewinding
	// brings back the seed with the rest of the state. Never in a view.
	Seed        []byte   `json:"seed,omitempty"`
}

// New starts a game for these seats, in this order: a random board, a
// shuffled deck, a random first player, and the setup round. A bigger board
// or five or more players get the bigger bank and deck.
func New( rng *rand.Rand , seats []SeatInfo , options Options ) ( state *State ) {
	options = options.Normalize( len( seats ) )
	mode := seaModes[ options.Sea ]
	large := len( seats ) >= 5 || ( mode == nil && options.Board != BoardStandard )
	state = &State{
		Options:     options,
		LongestRoad: -1,
		LargestArmy: -1,
		PortsHolder: -1,
		Winner:      -1,
		SetupVertex: -1,
		Phase:       PhaseSetupSettlement,
	}
	if mode == nil && options.Fixed {
		state.Board = NewFixedBoard( len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioRivers {
		state.Board = NewRiversBoard( rng , len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioFishing {
		state.Board = NewFishingBoard( rng , len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioTrains {
		state.Board = NewTrainsBoard( rng , len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioBarbarians {
		state.Board = NewSiegeBoard( rng , len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioCommerce {
		state.Board = NewCommerceBoard( rng , len( seats ) )
	} else if mode == nil && options.Scenario == ScenarioLandHo {
		state.Board = NewLandHoBoard()
	} else if mode == nil && len( seats ) > ScenarioSeats && ExplorersScenario( options.Scenario ) {
		state.Board = NewLargeExplorersBoard( options.Scenario )
	} else if mode == nil && options.Scenario == ScenarioPirateLairs {
		state.Board = NewPirateLairsBoard()
	} else if mode == nil && options.Scenario == ScenarioFish {
		state.Board = NewFishBoard()
	} else if mode == nil && options.Scenario == ScenarioSpices {
		state.Board = NewSpiceBoard()
	} else if mode == nil && options.Scenario == ScenarioVoyage {
		state.Board = NewVoyageBoard()
	} else if mode == nil {
		state.Board = NewBoard( rng , options.Board )
	} else {
		state.Board = mode.board( rng , len( seats ) )
	}
	bank := 19
	deck := map[ string ]int{ Knight: 14 , VictoryPoint: 5 , RoadBuilding: 2 , YearOfPlenty: 2 , Monopoly: 2 }
	if large {
		bank = 24
		deck = map[ string ]int{ Knight: 20 , VictoryPoint: 5 , RoadBuilding: 3 , YearOfPlenty: 3 , Monopoly: 3 }
	}
	for i := 0; i < NumResources; i++ { state.Bank[ i ] = bank }
	for _ , kind := range []string{ Knight , VictoryPoint , RoadBuilding , YearOfPlenty , Monopoly } {
		for i := 0; i < deck[ kind ]; i++ { state.Deck = append( state.Deck , kind ) }
	}
	rng.Shuffle( len( state.Deck ) , func( i int , j int ) { state.Deck[ i ] , state.Deck[ j ] = state.Deck[ j ] , state.Deck[ i ] } )
	for _ , seat := range seats {
		state.Players = append( state.Players , Player{
			UserID: seat.UserID , Name: seat.Name , Color: seat.Color , Bot: seat.Bot , Dev: []DevCard{} ,
			Roads: PiecesRoads , Settlements: PiecesSettlements , Cities: PiecesCities ,
		} )
	}
	if options.Cities { state.startCities( rng , large ) }
	if options.Events { state.Events = &Events{ Deck: eventDeck( rng ) } }
	if options.Scenario == ScenarioRivers { state.startRivers() }
	if options.Scenario == ScenarioFishing { state.startFishing( rng ) }
	if options.Scenario == ScenarioTrains { state.startTrains() }
	if options.Scenario == ScenarioBarbarians { state.startSiege( rng ) }
	if options.Scenario == ScenarioCommerce { state.startCommerce( rng ) }
	state.startDuel()
	count := len( seats )
	state.First = rng.IntN( count )
	for i := 0; i < count; i++ { state.SetupOrder = append( state.SetupOrder , ( state.First + i ) % count ) }
	for i := count - 1; i >= 0; i-- { state.SetupOrder = append( state.SetupOrder , ( state.First + i ) % count ) }
	// Explorers & Pirates: Pirate Lairs lays out its own setup.
	if ExplorersScenario( options.Scenario ) { state.startExplorers( rng ) }
	if mode != nil {
		for i := range state.Players { state.Players[ i ].Ships = PiecesShips }
		if mode.begin != nil { mode.begin( state , rng ) }
	}
	state.Turn = state.First
	state.Actor = state.First
	state.log( -1 , "start" , map[ string ]any{ "first": state.First } ).V = 0
	// The beginner board, and Land Ho!, start with the pieces placed and the
	// first turn.
	if options.Fixed || options.Scenario == ScenarioLandHo {
		state.SetupOrder , state.SetupIndex = nil , 0
		if options.Fixed { state.placeFixedStarts( rng ) }
		state.TurnNo = 1
		state.Phase = PhaseRoll
		state.log( state.Turn , "turn" , map[ string ]any{ "turn": state.TurnNo } ).V = 0
	}
	return
}

// Bots is which seats the computer plays: the bots, and the people who
// have autoplay on.
func ( state *State ) Bots() ( bots []bool ) {
	bots = make( []bool , len( state.Players ) )
	for i , player := range state.Players { bots[ i ] = player.Bot || player.Auto }
	return
}

// Rules is the game's options, with defaults for a game saved before
// options existed.
func ( state *State ) Rules() ( options Options ) {
	options = state.Options.Normalize( len( state.Players ) )
	return
}

// Large is a five- or six-player game with paired turns on.
func ( state *State ) Large() ( result bool ) {
	result = len( state.Players ) >= 5 && state.Rules().Paired
	return
}

// SpecialBuilding is a five- or six-player game with the special building
// phase (B-9.2).
func ( state *State ) SpecialBuilding() ( result bool ) {
	result = len( state.Players ) >= 5 && state.Rules().Building
	return
}

// Spared is whether a friendly robber leaves seat alone.
func ( state *State ) Spared( seat int ) ( result bool ) {
	// Barbarian Attack and Traders & Barbarians have no robber to be friendly
	// (T-4.1).
	result = state.Rules().FriendlyRobber && !state.siege() && !state.commerce() && !state.explorers() && seat != state.Actor && state.Points( seat , false ) <= FriendlyPoints
	return
}

// EndGame stops a game with no winner, as when the host ends it.
func EndGame( state *State ) {
	if state.Phase == PhaseFinished { return }
	state.Phase = PhaseFinished
	state.Winner = -1
	state.Trade = nil
	state.log( -1 , "ended" , nil )
	state.Version++
}

func ( state *State ) log( seat int , kind string , args map[ string ]any ) ( entry *LogEntry ) {
	state.LogSeq++
	state.Log = append( state.Log , LogEntry{ N: state.LogSeq , Seat: seat , Kind: kind , Args: args , V: state.Version + 1 } )
	if len( state.Log ) > LogKeep { state.Log = append( []LogEntry{} , state.Log[ len( state.Log ) - LogKeep: ]... ) }
	entry = &state.Log[ len( state.Log ) - 1 ]
	return
}

// Points is a seat's victory points. Hidden victory point cards count only
// when hidden is true (the seat itself, or the end of the game).
func ( state *State ) Points( seat int , hidden bool ) ( points int ) {
	for i , vertex := range state.Board.Vertices {
		// A conquered building is worth nothing (T-10.3).
		if vertex.Owner != seat || state.fallen( i ) { continue }
		if vertex.City {
			points += 2
		} else {
			points++
		}
		points += vertex.Bonus
	}
	if mode := state.mode(); mode != nil && mode.points != nil { points += mode.points( state , seat ) }
	points += state.citiesPoints( seat )
	if state.LongestRoad == seat { points += 2 }
	if state.LargestArmy == seat { points += 2 }
	if state.Options.Ports && state.PortsHolder == seat { points += PortsWorth }
	points += state.wealthPoints( seat )
	points += state.trainPoints( seat )
	points += state.prisonerPoints( seat )
	points += state.commercePoints( seat )
	points += state.explorersPoints( seat )
	if hidden {
		for _ , card := range state.Players[ seat ].Dev {
			if card.Kind == VictoryPoint { points++ }
		}
	}
	return
}

// kinds is how many kinds of card this game has: the first so many of CardNames.
func ( state *State ) kinds() ( count int ) {
	count = NumResources
	if state.Cities != nil { count = NumCards }
	return
}

// dealt is whether cards are counts of kinds this game has.
func ( state *State ) dealt( cards Res ) ( result bool ) {
	for _ , n := range cards[ state.kinds(): ] {
		if n != 0 { return }
	}
	result = cards.valid()
	return
}

// hexYield is the cards a building takes from a hex of this terrain, as
// production or, for a settlement, at the end of the setup. A gold field is
// not among them: what it pays is chosen.
func ( state *State ) hexYield( terrain string , city bool ) ( made Res ) {
	resource , produces := terrainResource[ terrain ]
	if !produces { return }
	made[ resource ] = 1
	// A fever this turn leaves a city one card (T-4.3).
	if !city || state.event() == EventFever { return }
	if commodity , found := terrainCommodity[ terrain ]; found && state.Cities != nil {
		made[ commodity ] = 1
		return
	}
	made[ resource ] = 2
	return
}

// Rates is what a seat pays the bank for one card of each kind in the game.
func ( state *State ) Rates( seat int ) ( rates Res ) {
	general := 4
	for i := 0; i < state.kinds(); i++ { rates[ i ] = 4 }
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner != seat || vertex.Harbor < 0 || state.fallen( i ) { continue }
		resource := state.Board.Harbors[ vertex.Harbor ].Resource
		if resource < 0 {
			general = 3
		} else {
			rates[ resource ] = 2
		}
	}
	for i := range rates {
		if rates[ i ] > general { rates[ i ] = general }
	}
	state.citiesRates( seat , &rates )
	// Explorers & Pirates: the supply trades 3:1 for anything (E-6.2).
	if state.explorers() {
		for i := range rates { rates[ i ] = min( rates[ i ] , ExplorerRate ) }
	}
	return
}

// Restore makes an earlier state of a game the current one: target is the
// state as it was at version to, and current is the state now. The result
// keeps counting versions and log numbers on from current, so clients and
// the history see it as one more move, and the log says who rewound it.
//
// kind is the log entry's: "rollback" for an admin's rewind, "undo" or
// "redo" for a take-back.
func Restore( current *State , target *State , to int , by string , kind string ) ( state *State ) {
	state = target
	state.Version = current.Version
	state.LogSeq = current.LogSeq
	state.log( -1 , kind , map[ string ]any{ "to": to , "by": by } )
	state.Version++
	return
}
