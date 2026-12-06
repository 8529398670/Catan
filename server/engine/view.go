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
}

// Costs is what each build takes, in resource order.
type Costs struct {
	Road       Res `json:"road"`
	Settlement Res `json:"settlement"`
	City       Res `json:"city"`
	Card       Res `json:"card"`
}

// Pieces is how many of each a player starts with.
type Pieces struct {
	Roads       int `json:"roads"`
	Settlements int `json:"settlements"`
	Cities      int `json:"cities"`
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
		You: seat , Resources: ResourceNames , Board: state.Board , Bank: state.Bank , DeckCount: len( state.Deck ) ,
		Turn: state.Turn , TurnNo: state.TurnNo , Actor: state.Actor , Paired: state.Paired , Phase: state.Phase ,
		Dice: state.Dice , Rolled: state.Rolled , FreeRoads: state.FreeRoads , Trade: state.Trade ,
		LongestRoad: state.LongestRoad , LargestArmy: state.LargestArmy , Winner: state.Winner , Version: state.Version , Options: state.Rules() ,
		Costs: Costs{ Road: CostRoad , Settlement: CostSettlement , City: CostCity , Card: CostCard } ,
		Pieces: Pieces{ Roads: PiecesRoads , Settlements: PiecesSettlements , Cities: PiecesCities } ,
	}
	for i , player := range state.Players {
		row := PlayerView{
			Seat: i , UserID: player.UserID , Name: player.Name , Color: player.Color ,
			Cards: player.Hand.Total() , DevCount: len( player.Dev ) , Knights: player.Knights ,
			Roads: player.Roads , Settlements: player.Settlements , Cities: player.Cities ,
			RoadLength: player.RoadLength , Discard: player.Discard , Bot: player.Bot ,
			Points: state.Points( i , i == seat || finished ) ,
		}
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
	}
	if state.Phase == PhaseFinished { return }
	if state.Trade != nil && state.Trade.From != seat && state.Phase == PhaseMain { legal.CanRespond = true }
	if seat != state.Actor { return }
	switch state.Phase {
	case PhaseSetupSettlement:
		legal.Settlements = state.settlementSpots( seat , true )
	case PhaseSetupRoad:
		legal.Roads = state.roadSpots( seat , state.SetupVertex )
	case PhaseRoll:
		legal.CanRoll = true
	case PhaseRobber:
		legal.Robber = state.robberSpots()
	case PhaseSteal:
		legal.Steal = state.victims( state.Board.Robber )
	case PhaseRoadBuilding:
		legal.Roads = state.roadSpots( seat , -1 )
	case PhaseMain:
		legal.CanEnd = true
		legal.CanBankTrade = true
		legal.CanOffer = !state.Paired
		legal.CanBuy = len( state.Deck ) > 0 && player.Hand.Has( CostCard )
		if player.Roads > 0 {
			legal.Roads = state.roadSpots( seat , -1 )
			legal.CanRoad = len( legal.Roads ) > 0 && player.Hand.Has( CostRoad )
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
