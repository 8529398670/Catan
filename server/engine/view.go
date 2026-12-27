package engine

import (
	slices "slices"
	time "time"
)

// What one seat may see of a game. Everyone sees the board, the bank, card
// counts and the public log; a player also sees their own hand and cards and
// what they may do now. Hidden victory point cards show only at the end.

type PlayerView struct {
	Seat        int       `json:"seat"`
	UserID      uint64    `json:"user_id"`
	Name        string    `json:"name"`
	Color       int       `json:"color"`
	Cards       int       `json:"cards"`
	Hand        *Res      `json:"hand,omitempty"`
	DevCount    int       `json:"dev_count"`
	Dev         []DevCard `json:"dev,omitempty"`
	Knights     int       `json:"knights"`
	Roads       int       `json:"roads"`
	Settlements int       `json:"settlements"`
	Cities      int       `json:"cities"`
	RoadLength  int       `json:"road_length"`
	Points      int       `json:"points"`
	Discard     int       `json:"discard"`
	Bot         bool      `json:"bot"`
	Auto        bool      `json:"auto"`
	// Closed is a person who is not open to trades: offers are declined for them.
	Closed      bool      `json:"closed_to_trades,omitempty"`
	// Sea maps; see Player.
	Ships       int       `json:"ships"`
	Finds       int       `json:"finds,omitempty"`
	Harbors     []string  `json:"harbors,omitempty"`
	Cloth       int       `json:"cloth,omitempty"`
	Villages    []int     `json:"villages,omitempty"`
	Work        string    `json:"work,omitempty"`
	WorkLevel   int       `json:"work_level,omitempty"`
	Warships    int       `json:"warships,omitempty"`
	Lairs       int       `json:"lairs,omitempty"`
	// Cities & Knights. Levels is in track order; ProgressCount is everyone's
	// to see, Progress the seat's own; Honors are the cards worth a point and
	// Tokens the defender points; Strength is the seat's active knights' and
	// HandLimit the most cards that are safe on a 7.
	Levels        []int    `json:"levels,omitempty"`
	ProgressCount int      `json:"progress_count,omitempty"`
	Progress      []string `json:"progress,omitempty"`
	Honors        []string `json:"honors,omitempty"`
	Tokens        int      `json:"tokens,omitempty"`
	Strength      int      `json:"strength,omitempty"`
	HandLimit     int      `json:"hand_limit"`
	// PortPoints is what the seat's buildings on harbors count toward the
	// harbor masters award.
	PortPoints    int      `json:"port_points,omitempty"`
	// TradeTokens is the seat's tokens in Catan for Two, open to everyone.
	TradeTokens   int      `json:"trade_tokens,omitempty"`
	// Gold is the seat's coins (T-6), open to everyone.
	Gold          int      `json:"gold,omitempty"`
	// Rivers of Catan: bridges left, and the wealth tiles the seat holds.
	Bridges       int      `json:"bridges,omitempty"`
	Wealthiest    bool     `json:"wealthiest,omitempty"`
	Poor          bool     `json:"poor,omitempty"`
	// Fishing on Catan: how many fish tokens the seat holds, open to
	// everyone; their worth, to the seat itself (and to all at the end);
	// and whether it has the old boot, which raises its target by 1.
	FishCount     int      `json:"fish_count,omitempty"`
	Fish          []int    `json:"fish,omitempty"`
	Boot          bool     `json:"boot,omitempty"`
	// Barbarian Attack: prisoners taken, two a point (three with cities), and knights not yet on
	// the board.
	Prisoners     int      `json:"prisoners,omitempty"`
	Lances        int      `json:"lances,omitempty"`
	// Explorers & Pirates: harbor settlements, settlers and crews left to
	// build.
	Ports         int      `json:"ports,omitempty"`
	Settlers      int      `json:"settlers,omitempty"`
	Crews         int      `json:"crews,omitempty"`
}

// Legal is what the viewing seat may do right now. Spots are vertex, edge
// or hex indexes; the Can flags also check the cost and pieces left.
type Legal struct {
	Settlements    []int    `json:"settlements"`
	Roads          []int    `json:"roads"`
	Cities         []int    `json:"cities"`
	Robber         []int    `json:"robber"`
	// Berths is the fishing grounds the bandit may go to, counted from 1
	// (X-11).
	Berths      []int        `json:"berths,omitempty"`
	Steal          []int    `json:"steal"`
	Playable       []string `json:"playable"`
	Rates          Res      `json:"rates"`
	Discard        int      `json:"discard"`
	CanRoll        bool     `json:"can_roll"`
	CanEnd         bool     `json:"can_end"`
	CanRoad        bool     `json:"can_road"`
	CanSettlement  bool     `json:"can_settlement"`
	CanCity        bool     `json:"can_city"`
	CanBuy         bool     `json:"can_buy"`
	CanBankTrade   bool     `json:"can_bank_trade"`
	CanOffer       bool     `json:"can_offer"`
	CanRespond     bool     `json:"can_respond"`
	// CanBuyResource is whether the seat may buy a resource with gold now
	// (T-6); the bank may still be out of the one it wants.
	CanBuyResource bool     `json:"can_buy_resource"`
	// Repairs is the seat's damaged roads (the event deck's earthquake), and
	// CanRepair whether it can pay to mend one now.
	Repairs        []int    `json:"repairs"`
	CanRepair      bool     `json:"can_repair"`
	// Bridges is where the seat may build a bridge in Rivers of Catan, and
	// CanBridge whether it can pay for one now.
	Bridges        []int    `json:"bridges"`
	CanBridge      bool     `json:"can_bridge"`
	// Fishing on Catan: what the seat may buy with fish now (FishBuys), the
	// players a fish theft may take from, the sides a fish road may go on,
	// and the players the seat may hand the old boot to.
	FishBuys       []string `json:"fish_buys"`
	FishSteal      []int    `json:"fish_steal"`
	// FishCards is the progress cards fish may buy now, in Cities & Knights.
	FishCards      []string `json:"fish_cards,omitempty"`
	// FishPrices is what each purchase costs this seat now, nil without fish.
	FishPrices     map[ string ]int `json:"fish_prices,omitempty"`
	FishRoads      []int    `json:"fish_roads"`
	// FishShips is where a ship bought with fish may go, on a sea map (X-13).
	FishShips      []int    `json:"fish_ships,omitempty"`
	// In pairs of scenarios (pairs.go): the knights fish may move and where,
	// and the bridge sites fish may build on.
	FishMarches    []LanceMove `json:"fish_marches,omitempty"`
	FishBridges    []int    `json:"fish_bridges,omitempty"`
	// FishSails is the ships fish can send on a second voyage, by id, in
	// Explorers & Pirates (X-25).
	FishSails      []int    `json:"fish_sails,omitempty"`
	BootTo         []int    `json:"boot_to"`

	// Choice is what this seat must choose next, if anything.
	Choice         *Choice `json:"choice,omitempty"`

	// Sea maps. Pirate is the hexes this seat may move the pirate to;
	// StealCloth whom it may rob of cloth.
	Ships          []int      `json:"ships"`
	ShipMoves      []ShipMove `json:"ship_moves"`
	Pirate         []int      `json:"pirate"`
	StealCloth     []int      `json:"steal_cloth"`
	Harbors        []int      `json:"harbors"`
	Works          []string   `json:"works"`
	CanShip        bool       `json:"can_ship"`
	CanWork        bool       `json:"can_work"`

	// Knights is what Cities & Knights adds, nil without it.
	Knights        *CitiesLegal `json:"knights,omitempty"`
	// Siege is Barbarian Attack's knight moves, nil without it.
	Siege          *SiegeLegal  `json:"siege,omitempty"`
	// Commerce is Traders & Barbarians' wagon moves, nil without it.
	Commerce       *CommerceLegal `json:"commerce,omitempty"`
	// Duel is Catan for Two's token moves, nil without it or them.
	Duel           *DuelLegal   `json:"duel,omitempty"`
	// Explorers is Explorers & Pirates' builds and ship moves, nil without
	// it or when the seat has none.
	Explorers      *ExplorersLegal `json:"explorers,omitempty"`
}

// CitiesLegal is the moves of Cities & Knights open to the seat: corners for a
// wall and for each thing a knight can do, the progress cards it may play, and
// the seats it still has a harbor offer for. In Barbarian Attack the knights
// stand on edges, so Recruit, Promote and Activate are edges, and their moves
// are in Legal.Siege (X-18). As in Legal, spots ignore the
// cost and the Can flags and Improve do not.
type CitiesLegal struct {
	Walls       []int        `json:"walls"`
	Recruit     []int        `json:"recruit"`
	Promote     []int        `json:"promote"`
	Activate    []int        `json:"activate"`
	Moves       []KnightMove `json:"moves"`
	Chase       []int        `json:"chase"`
	ChasePirate []int        `json:"chase_pirate"`
	// ChaseRaiders is the knights that may drive off a barbarian of Traders &
	// Barbarians, and which.
	ChaseRaiders []RaiderChase `json:"chase_raiders"`
	Improve     []string     `json:"improve"`
	// ImproveCosts is the next level's price on each track, in track order;
	// nothing for a track that is finished or closed to the seat now.
	ImproveCosts []Res       `json:"improve_costs"`
	Cards       []CardPlay   `json:"cards"`
	Offers      []int        `json:"offers"`
	CanWall     bool         `json:"can_wall"`
	CanRecruit  bool         `json:"can_recruit"`
	CanPromote  bool         `json:"can_promote"`
	CanActivate bool         `json:"can_activate"`
	// What a choice lets the seat look at: a rival's hand, or progress cards.
	SeenHand    *Res         `json:"seen_hand,omitempty"`
	SeenCards   []string     `json:"seen_cards,omitempty"`
}

// CitiesView is the table's side of Cities & Knights: the event die, the
// barbarians, their strength and the defense against it, the cards left per
// track, and what cards played this turn still allow.
type CitiesView struct {
	Event      string   `json:"event"`
	Ship       int      `json:"ship"`
	ShipTrack  int      `json:"ship_track"`
	Attacks    int      `json:"attacks"`
	Strength   int      `json:"strength"`
	Defense    int      `json:"defense"`
	Tracks     []string `json:"tracks"`
	Decks      []int    `json:"decks"`
	Tokens     int      `json:"tokens"`
	Merchant   int      `json:"merchant"`
	Trader     int      `json:"trader"`
	Alchemy    [ 2 ]int `json:"alchemy"`
	Cranes     int      `json:"cranes"`
	Promotions int      `json:"promotions"`
	Fleet      []string `json:"fleet"`
	KnightsEach int     `json:"knights_each"`
	// On a sea map: "robber" or "pirate" while a knight's player moves the one
	// it drove off, and "road" or "ship" while a Diplomacy card's builds again.
	Chasing    string   `json:"chasing,omitempty"`
	Rebuild    string   `json:"rebuild,omitempty"`
}

// WorkView is one great building: what a level costs and whose it is, -1 for
// nobody's yet (works.go).
type WorkView struct {
	ID    string `json:"id"`
	Cost  Res    `json:"cost"`
	Owner int    `json:"owner"`
	Level int    `json:"level"`
}

type View struct {
	You         int          `json:"you"`
	Resources   []string     `json:"resources"`
	Board       Board        `json:"board"`
	Players     []PlayerView `json:"players"`
	Bank        Res          `json:"bank"`
	DeckCount   int          `json:"deck_count"`
	Turn        int          `json:"turn"`
	TurnNo      int          `json:"turn_no"`
	Actor       int          `json:"actor"`
	Paired      bool         `json:"paired"`
	// Building is Actor's special building phase (B-9.2).
	Building    bool         `json:"building"`
	Phase       string       `json:"phase"`
	Dice        [ 2 ]int     `json:"dice"`
	Rolled      bool         `json:"rolled"`
	FreeRoads   int          `json:"free_roads"`
	// Choices is who has something to choose before play goes on.
	Choices     []Choice     `json:"choices,omitempty"`
	Trade       *Trade       `json:"trade"`
	// TradeMs is how long is left to answer a computer player's offer, in
	// milliseconds; 0 when there is no limit.
	TradeMs     int64        `json:"trade_ms,omitempty"`
	LongestRoad int          `json:"longest_road"`
	LargestArmy int          `json:"largest_army"`
	Winner      int          `json:"winner"`
	Log         []LogEntry   `json:"log"`
	Version     int          `json:"version"`
	Options     Options      `json:"options"`
	Legal       *Legal       `json:"legal,omitempty"`
	Costs       Costs        `json:"costs"`
	Pieces      Pieces       `json:"pieces"`
	Winners     []int        `json:"winners,omitempty"`
	StealBy     string       `json:"steal_by,omitempty"`
	ShipMoved   bool         `json:"ship_moved"`
	ClothStock  int          `json:"cloth_stock"`
	Works       []WorkView   `json:"works,omitempty"`
	// Map is what the sea map changes, nil on a base board.
	Map         *MapRules    `json:"map,omitempty"`
	// Cities is Cities & Knights, nil without it.
	Cities      *CitiesView  `json:"cities,omitempty"`
	// Traders & Barbarians variants: who holds the harbor masters award (-1
	// for nobody; always -1 without it) and the event deck, nil without one.
	PortsHolder int          `json:"ports_holder"`
	Events      *EventsView  `json:"events,omitempty"`
	// GoldOn is whether the game has gold (T-6), and GoldBought the resources
	// the actor has bought with it this turn.
	GoldOn      bool         `json:"gold_on,omitempty"`
	GoldBought  int          `json:"gold_bought,omitempty"`
	// Trains is Merchant Trains' wagons, trains and voting round, all public;
	// nil without it.
	Trains      *Trains      `json:"trains,omitempty"`
	// Siege is Barbarian Attack's barbarians, knights and conquests, all
	// public; nil without it.
	Siege       *Siege       `json:"siege,omitempty"`
	// Commerce is Traders & Barbarians' barbarians and wagons, public but
	// for the order of the commodity stacks; nil without it.
	Commerce    *Commerce    `json:"commerce,omitempty"`
	// Duel is Catan for Two's neutral colors, tokens and turn, all public; nil
	// without it.
	Duel        *Duel        `json:"duel,omitempty"`
	// Explorers is Explorers & Pirates' ships, public but for what the
	// face-down hexes are and the order of the number discs; nil without it.
	Explorers   *Explorers   `json:"explorers,omitempty"`
}

// MapRules is what a page needs to know of a sea map's own rules.
type MapRules struct {
	ID       string `json:"id"`
	Bonus    int    `json:"bonus"`
	Bandit   bool   `json:"bandit"`
	Pirate   bool   `json:"pirate"`
	Route    bool   `json:"route"`
	Army     bool   `json:"army"`
}

// Costs is what each build takes, in resource order.
type Costs struct {
	Road       Res `json:"road"`
	Settlement Res `json:"settlement"`
	City       Res `json:"city"`
	Card       Res `json:"card"`
	Ship       Res `json:"ship"`
	Wall       Res `json:"wall"`
	// Knight is what recruiting one or promoting it a level takes.
	Knight     Res `json:"knight"`
	Activate   Res `json:"activate"`
	// Repair is mending a road an earthquake damaged.
	Repair     Res `json:"repair"`
	Bridge     Res `json:"bridge"`
	// Explorers & Pirates: a harbor settlement, a settler, and the wool for
	// a ship's longer move.
	Port       Res `json:"port"`
	Settler    Res `json:"settler"`
	Boost      Res `json:"boost"`
	Crew       Res `json:"crew"`
}

// Pieces is how many of each a player starts with.
type Pieces struct {
	Roads       int `json:"roads"`
	Settlements int `json:"settlements"`
	Cities      int `json:"cities"`
	Ships       int `json:"ships"`
	Walls       int `json:"walls"`
	Bridges     int `json:"bridges"`
}

// SeatOf is the seat of user_id, or -1 for a spectator.
func ( state *State ) SeatOf( user_id uint64 ) ( seat int ) {
	seat = -1
	for i , player := range state.Players {
		if player.UserID == user_id {
			seat = i
			return
		}
	}
	return
}

// ViewFor is the game as seat (-1: a spectator) may see it.
func ( state *State ) ViewFor( seat int ) ( view View ) {
	finished := state.Phase == PhaseFinished
	view = View{
		You: seat , Resources: CardNames[ :state.kinds() ] , Board: state.Board , Bank: state.Bank , DeckCount: len( state.Deck ) ,
		Turn: state.Turn , TurnNo: state.TurnNo , Actor: state.Actor , Paired: state.Paired , Building: state.Building , Phase: state.Phase ,
		Dice: state.Dice , Rolled: state.Rolled , FreeRoads: state.FreeRoads , Choices: state.Choices , Trade: state.Trade ,
		LongestRoad: state.LongestRoad , LargestArmy: state.LargestArmy , Winner: state.Winner , Version: state.Version , Options: state.Rules() ,
		Costs: Costs{ Road: CostRoad , Settlement: CostSettlement , City: CostCity , Card: CostCard , Ship: CostShip , Wall: CostWall , Knight: CostKnight , Activate: CostActivate , Repair: CostRepair , Bridge: CostBridge , Port: CostPort , Settler: CostSettler , Boost: CostBoost , Crew: CostCrew } ,
		Pieces: Pieces{ Roads: PiecesRoads , Settlements: PiecesSettlements , Cities: PiecesCities , Ships: PiecesShips , Walls: PiecesWalls , Bridges: PiecesBridges } ,
		Winners: state.Winners , StealBy: state.StealBy , ShipMoved: state.ShipMoved , ClothStock: state.ClothStock , Cities: state.citiesView() ,
		PortsHolder: state.PortsHolder , Events: state.eventsView() , GoldOn: state.GoldOn , GoldBought: state.GoldBought , Trains: state.trainsView() ,
		Siege: state.siegeView() , Commerce: state.commerceView() , Duel: state.Duel , Explorers: state.explorersView() ,
	}
	if state.Trade != nil && len( state.Trade.Passed ) > 0 {
		open := *state.Trade
		open.Passed = nil
		view.Trade = &open
	}
	if trade := state.Trade; trade != nil && trade.Until > 0 && !trade.Lapsed { view.TradeMs = max( 0 , trade.Until - time.Now().UnixMilli() ) }
	if !state.Options.Ports { view.PortsHolder = -1 }
	if mode := state.mode(); mode != nil {
		view.Map = &MapRules{ ID: state.Options.Sea , Bonus: mode.bonus , Bandit: !mode.no_bandit && state.bandit() , Pirate: state.piratePlays() , Route: !mode.no_route && !state.commerce() , Army: mode.knight == nil }
	} else {
		view.Board.Pirate = -1
	}
	for _ , work := range state.works() {
		row := WorkView{ ID: work.ID , Cost: work.Cost , Owner: -1 }
		for i , player := range state.Players {
			if player.Work == work.ID { row.Owner , row.Level = i , player.WorkLevel }
		}
		view.Works = append( view.Works , row )
	}
	for i , player := range state.Players {
		row := PlayerView{
			Seat: i , UserID: player.UserID , Name: player.Name , Color: player.Color ,
			Cards: player.Hand.Total() , DevCount: len( player.Dev ) , Knights: player.Knights ,
			Roads: player.Roads , Settlements: player.Settlements , Cities: player.Cities ,
			RoadLength: player.RoadLength , Discard: player.Discard , Bot: player.Bot , Auto: player.Auto , Closed: player.Closed && !player.Bot ,
			Points: state.Points( i , i == seat || finished ) ,
			Ships: player.Ships , Finds: player.Finds , Cloth: player.Cloth , Villages: player.Villages ,
			Work: player.Work , WorkLevel: player.WorkLevel , Warships: state.warships( i ) ,
			Levels: player.Levels , ProgressCount: len( player.Progress ) , Honors: player.Honors , Tokens: player.Tokens ,
			Strength: state.contribution( i ) , HandLimit: state.handLimit( i ) , Gold: player.Gold ,
			Bridges: player.Bridges , TradeTokens: player.TradeTokens ,
		}
		row.Wealthiest , row.Poor = state.wealth( i )
		if state.fishing() {
			row.FishCount , row.Boot = len( player.Fish ) , state.Fishing.Boot == i
			if i == seat || finished { row.Fish = append( []int{} , player.Fish... ) }
		}
		if state.Options.Ports { row.PortPoints = state.portPoints( i ) }
		if state.siege() { row.Prisoners , row.Lances = player.Prisoners , state.lancesLeft( i ) }
		if state.explorers() { row.Ports , row.Settlers , row.Crews = player.Ports , player.Settlers , player.Crews }
		for _ , harbor := range player.Harbors { row.Harbors = append( row.Harbors , harborName( harbor ) ) }
		if len( state.Board.Strongholds ) > i { row.Lairs = state.stronghold( i ).Lairs }
		if i == seat {
			hand := player.Hand
			row.Hand = &hand
			row.Dev = append( []DevCard{} , player.Dev... )
			row.Progress = player.Progress
		} else if finished {
			row.Dev = append( []DevCard{} , player.Dev... )
			row.Progress = player.Progress
		}
		view.Players = append( view.Players , row )
	}
	view.Log = LogFor( state.Log , seat )
	if seat >= 0 && seat < len( state.Players ) { view.Legal = state.legal( seat ) }
	return
}

func ( state *State ) legal( seat int ) ( legal *Legal ) {
	player := state.Players[ seat ]
	legal = &Legal{
		Settlements: []int{} , Roads: []int{} , Cities: []int{} , Robber: []int{} , Steal: []int{} ,
		Playable: state.playable( seat ) , Rates: state.Rates( seat ) , Discard: player.Discard ,
		Ships: []int{} , ShipMoves: []ShipMove{} , Pirate: []int{} , StealCloth: []int{} , Harbors: []int{} , Works: []string{} , Choice: state.choiceOf( seat ) , Repairs: []int{} , Bridges: []int{} ,
		FishBuys: []string{} , FishSteal: []int{} , FishRoads: []int{} , BootTo: []int{} ,
	}
	if state.Phase == PhaseFinished { return }
	if state.Cities != nil {
		legal.Knights = state.citiesLegal( seat )
		for _ , play := range legal.Knights.Cards { legal.Playable = append( legal.Playable , play.Card ) }
	}
	if state.Trade != nil && state.Trade.From != seat && state.Phase == PhaseMain && !slices.Contains( state.Trade.Passed , seat ) { legal.CanRespond = true }
	legal.Siege = state.siegeLegal( seat )
	legal.Commerce = state.commerceLegal( seat )
	legal.Explorers = state.explorersLegal( seat )
	legal.Duel = state.duelLegal( seat )
	if state.fishing() { legal.FishPrices = state.fishPrices( seat ) }
	if seat != state.Actor { return }
	if state.fishing() && state.fishTime() == nil {
		for _ , kind := range state.fishKinds() {
			if state.fishBuyable( seat , kind ) { legal.FishBuys = append( legal.FishBuys , kind ) }
		}
		if contains( legal.FishBuys , FishMarch ) { legal.FishMarches = state.fishMarches( seat ) }
		if contains( legal.FishBuys , FishSail ) { legal.FishSails = state.again( seat ) }
		if contains( legal.FishBuys , FishBridge ) { legal.FishBridges = state.bridgeSpots( seat ) }
		if contains( legal.FishBuys , FishCard ) { legal.FishCards = state.fishCards() }
		legal.FishSteal = state.fishVictims( seat )
		if player.Roads > 0 { legal.FishRoads = state.roadSpots( seat , -1 ) }
		if player.Ships > 0 { legal.FishShips = state.shipSpots( seat , -1 ) }
		legal.BootTo = state.bootTargets( seat )
	}
	switch state.Phase {
	case PhaseSetupSettlement:
		legal.Settlements = state.settlementSpots( seat , true )
		// Pirate Lairs: a harbor settlement on a marked corner, then a
		// settlement on the starting island (E-16.3).
		if state.pirateSetup() { legal.Settlements = state.setupSpots( seat ) }
	case PhaseSetupRoad:
		legal.Roads = state.roadSpots( seat , state.SetupVertex )
		legal.Ships = state.shipSpots( seat , state.SetupVertex )
		// Pirate Lairs: the road, then the ship carrying a settler.
		if state.pirateSetup() { legal.Roads , legal.Ships = state.setupRoute( seat ) }
	case PhaseRoll:
		legal.CanRoll = true
	case PhaseRobber:
		legal.Robber = state.robberSpots()
		legal.Berths = state.berths()
		legal.Pirate = state.pirateSpots()
	case PhaseSteal:
		for _ , rival := range state.stealTargets() {
			if state.Players[ rival ].Hand.Total() > 0 { legal.Steal = append( legal.Steal , rival ) }
			if state.StealBy == StealPirate && state.Players[ rival ].Cloth > 0 { legal.StealCloth = append( legal.StealCloth , rival ) }
		}
	case PhaseRoadBuilding:
		if state.freeRepair( seat ) { legal.Repairs , legal.CanRepair = state.damaged( seat ) , true }
		if player.Roads > 0 && state.freeKind( RebuildRoad ) { legal.Roads = state.roadSpots( seat , -1 ) }
		if player.Ships > 0 && state.freeKind( RebuildShip ) { legal.Ships = state.shipSpots( seat , -1 ) }
	case PhaseMain:
		legal.CanEnd = legal.Siege == nil || len( legal.Siege.Bound ) == 0
		// Once a knight marches only marching and the end are left (T-10.5).
		if state.marching() { return }
		legal.CanBankTrade = !state.Building
		legal.CanOffer = !state.Paired && !state.Building
		legal.CanBuy = state.cardsLeft() > 0 && player.Hand.Has( CostCard )
		legal.CanBuyResource = state.canBuy( seat )
		if player.Roads > 0 {
			legal.Roads = state.roadSpots( seat , -1 )
			legal.CanRoad = len( legal.Roads ) > 0 && player.Hand.Has( CostRoad )
		}
		if player.Ships > 0 {
			legal.Ships = state.shipSpots( seat , -1 )
			legal.CanShip = len( legal.Ships ) > 0 && player.Hand.Has( CostShip )
		}
		if !state.Building { legal.ShipMoves = state.shipMoves( seat ) }
		legal.Repairs = state.damaged( seat )
		legal.CanRepair = len( legal.Repairs ) > 0 && player.Hand.Has( CostRepair )
		if player.Bridges > 0 {
			legal.Bridges = state.bridgeSpots( seat )
			legal.CanBridge = len( legal.Bridges ) > 0 && player.Hand.Has( CostBridge )
		}
		legal.Harbors = state.harborSpots( seat )
		for _ , work := range state.works() {
			if state.claimable( seat , work ) { legal.Works = append( legal.Works , work.ID ) }
			if player.Work == work.ID { legal.CanWork = player.Hand.Has( work.Cost ) && state.workable( seat ) }
		}
		if player.Settlements > 0 {
			legal.Settlements = state.settlementSpots( seat , false )
			legal.CanSettlement = len( legal.Settlements ) > 0 && player.Hand.Has( CostSettlement )
		}
		if state.cityPiece( seat ) {
			legal.Cities = state.citySpots( seat )
			legal.CanCity = len( legal.Cities ) > 0 && player.Hand.Has( CostCity )
		}
	}
	return
}

// LogFor is entries as seat may see them: private parts only where seat is
// one of the entry's Only.
func LogFor( entries []LogEntry , seat int ) ( shown []LogEntry ) {
	shown = make( []LogEntry , 0 , len( entries ) )
	for _ , entry := range entries {
		visible := entry
		visible.Only = nil
		visible.Private = nil
		for _ , allowed := range entry.Only {
			if allowed == seat { visible.Private = entry.Private }
		}
		shown = append( shown , visible )
	}
	return
}
