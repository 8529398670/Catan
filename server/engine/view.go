package engine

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
}

// Legal is what the viewing seat may do right now. Spots are vertex, edge
// or hex indexes; the Can flags also check the cost and pieces left.
type Legal struct {
	Settlements    []int    `json:"settlements"`
	Roads          []int    `json:"roads"`
	Cities         []int    `json:"cities"`
	Robber         []int    `json:"robber"`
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
	Phase       string       `json:"phase"`
	Dice        [ 2 ]int     `json:"dice"`
	Rolled      bool         `json:"rolled"`
	FreeRoads   int          `json:"free_roads"`
	// Choices is who has something to choose before play goes on.
	Choices     []Choice     `json:"choices,omitempty"`
	Trade       *Trade       `json:"trade"`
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
}

// Pieces is how many of each a player starts with.
type Pieces struct {
	Roads       int `json:"roads"`
	Settlements int `json:"settlements"`
	Cities      int `json:"cities"`
	Ships       int `json:"ships"`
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
		Turn: state.Turn , TurnNo: state.TurnNo , Actor: state.Actor , Paired: state.Paired , Phase: state.Phase ,
		Dice: state.Dice , Rolled: state.Rolled , FreeRoads: state.FreeRoads , Choices: state.Choices , Trade: state.Trade ,
		LongestRoad: state.LongestRoad , LargestArmy: state.LargestArmy , Winner: state.Winner , Version: state.Version , Options: state.Rules() ,
		Costs: Costs{ Road: CostRoad , Settlement: CostSettlement , City: CostCity , Card: CostCard , Ship: CostShip } ,
		Pieces: Pieces{ Roads: PiecesRoads , Settlements: PiecesSettlements , Cities: PiecesCities , Ships: PiecesShips } ,
		Winners: state.Winners , StealBy: state.StealBy , ShipMoved: state.ShipMoved , ClothStock: state.ClothStock ,
	}
	if mode := state.mode(); mode != nil {
		view.Map = &MapRules{ ID: state.Options.Sea , Bonus: mode.bonus , Bandit: !mode.no_bandit , Pirate: !mode.no_pirate , Route: !mode.no_route , Army: mode.knight == nil }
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
			RoadLength: player.RoadLength , Discard: player.Discard , Bot: player.Bot ,
			Points: state.Points( i , i == seat || finished ) ,
			Ships: player.Ships , Finds: player.Finds , Cloth: player.Cloth , Villages: player.Villages ,
			Work: player.Work , WorkLevel: player.WorkLevel , Warships: state.warships( i ) ,
		}
		for _ , harbor := range player.Harbors { row.Harbors = append( row.Harbors , harborName( harbor ) ) }
		if len( state.Board.Strongholds ) > i { row.Lairs = state.stronghold( i ).Lairs }
		if i == seat {
			hand := player.Hand
			row.Hand = &hand
			row.Dev = append( []DevCard{} , player.Dev... )
		} else if finished {
			row.Dev = append( []DevCard{} , player.Dev... )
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
		Ships: []int{} , ShipMoves: []ShipMove{} , Pirate: []int{} , StealCloth: []int{} , Harbors: []int{} , Works: []string{} , Choice: state.choiceOf( seat ) ,
	}
	if state.Phase == PhaseFinished { return }
	if state.Trade != nil && state.Trade.From != seat && state.Phase == PhaseMain { legal.CanRespond = true }
	if seat != state.Actor { return }
	switch state.Phase {
	case PhaseSetupSettlement:
		legal.Settlements = state.settlementSpots( seat , true )
	case PhaseSetupRoad:
		legal.Roads = state.roadSpots( seat , state.SetupVertex )
		legal.Ships = state.shipSpots( seat , state.SetupVertex )
	case PhaseRoll:
		legal.CanRoll = true
	case PhaseRobber:
		legal.Robber = state.robberSpots()
		legal.Pirate = state.pirateSpots()
	case PhaseSteal:
		for _ , rival := range state.stealTargets() {
			if state.Players[ rival ].Hand.Total() > 0 { legal.Steal = append( legal.Steal , rival ) }
			if state.StealBy == StealPirate && state.Players[ rival ].Cloth > 0 { legal.StealCloth = append( legal.StealCloth , rival ) }
		}
	case PhaseRoadBuilding:
		if player.Roads > 0 { legal.Roads = state.roadSpots( seat , -1 ) }
		if player.Ships > 0 { legal.Ships = state.shipSpots( seat , -1 ) }
	case PhaseMain:
		legal.CanEnd = true
		legal.CanBankTrade = true
		legal.CanOffer = !state.Paired
		legal.CanBuy = len( state.Deck ) > 0 && player.Hand.Has( CostCard )
		if player.Roads > 0 {
			legal.Roads = state.roadSpots( seat , -1 )
			legal.CanRoad = len( legal.Roads ) > 0 && player.Hand.Has( CostRoad )
		}
		if player.Ships > 0 {
			legal.Ships = state.shipSpots( seat , -1 )
			legal.CanShip = len( legal.Ships ) > 0 && player.Hand.Has( CostShip )
		}
		legal.ShipMoves = state.shipMoves( seat )
		legal.Harbors = state.harborSpots( seat )
		for _ , work := range state.works() {
			if state.claimable( seat , work ) { legal.Works = append( legal.Works , work.ID ) }
			if player.Work == work.ID { legal.CanWork = player.Hand.Has( work.Cost ) }
		}
		if player.Settlements > 0 {
			legal.Settlements = state.settlementSpots( seat , false )
			legal.CanSettlement = len( legal.Settlements ) > 0 && player.Hand.Has( CostSettlement )
		}
		if player.Cities > 0 {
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
