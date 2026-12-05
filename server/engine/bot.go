package engine

// Computer players. A bot looks only at what the rules let a seat see, with
// one exception kept small on purpose: it reads the board and public counts
// the same way a person at the table would, and never another seat's hand
// or development cards. The reasoning behind each choice is written up in
// docs/STRATEGY.md; the numbers here are the tunable part of it.
//
// BotNext is the whole interface: given a state, it names one bot seat that
// has something to do and the move it makes. The caller applies the move and
// asks again, so a bot's turn is many small steps that a page can watch.

// The tunable part of a bot lives in a BotProfile (bot_profiles.go), so two
// versions can play each other in the arena (arena.go).

// pips is how many of the 36 rolls of two dice make number.
func pips( number int ) ( count int ) {
	if number < 2 || number > 12 || number == 7 { return }
	count = 6 - abs( 7 - number )
	return
}

func abs( n int ) ( result int ) {
	result = n
	if n < 0 { result = -n }
	return
}

// BotNext is one move for a bot seat, if any bot has one to make now. Bots
// owed a discard go first, then bots answering an open offer, then the bot
// whose turn it is.
func BotNext( state *State , bots []bool ) ( seat int , action Action , ok bool ) {
	profiles := make( []*BotProfile , len( bots ) )
	for i , bot := range bots {
		if bot { profiles[ i ] = &DefaultBot }
	}
	seat , action , ok = BotNextWith( state , profiles )
	return
}

// BotNextWith is BotNext with each seat's own profile; nil is a person.
func BotNextWith( state *State , profiles []*BotProfile ) ( seat int , action Action , ok bool ) {
	if state.Phase == PhaseFinished { return }
	isBot := func( s int ) bool { return s >= 0 && s < len( profiles ) && profiles[ s ] != nil }
	if state.Phase == PhaseDiscard {
		for s , player := range state.Players {
			if isBot( s ) && player.Discard > 0 {
				seat , action , ok = s , Action{ Type: ActDiscard , Give: state.botDiscard( profiles[ s ] , s ) } , true
				return
			}
		}
		return
	}
	if trade := state.Trade; trade != nil && state.Phase == PhaseMain {
		for s := range state.Players {
			if !isBot( s ) || s == trade.From || trade.Responses[ s ] != nil { continue }
			seat , action , ok = s , state.botRespond( profiles[ s ] , s ) , true
			return
		}
	}
	if !isBot( state.Actor ) { return }
	seat = state.Actor
	action = state.botAct( profiles[ seat ] , seat )
	ok = true
	return
}

// BotFallback is a move that is always allowed for the seat BotNext named,
// for when its first choice is refused: the simplest legal step that keeps
// the game moving.
func BotFallback( state *State , seat int ) ( action Action ) {
	switch {
	case state.Phase == PhaseDiscard:
		give , left := Res{} , state.Players[ seat ].Discard
		hand := state.Players[ seat ].Hand
		for r := 0; r < NumResources && left > 0; r++ {
			take := min( hand[ r ] , left )
			give[ r ] , left = take , left - take
		}
		action = Action{ Type: ActDiscard , Give: give }
	case seat != state.Actor:
		action = Action{ Type: ActRespondTrade , Answer: "decline" }
	case state.Phase == PhaseSetupSettlement:
		action = Action{ Type: ActBuildSettlement , Vertex: first( state.settlementSpots( seat , true ) ) }
	case state.Phase == PhaseSetupRoad:
		action = Action{ Type: ActBuildRoad , Edge: first( state.roadSpots( seat , state.SetupVertex ) ) }
	case state.Phase == PhaseRoadBuilding:
		action = Action{ Type: ActBuildRoad , Edge: first( state.roadSpots( seat , -1 ) ) }
	case state.Phase == PhaseRoll:
		action = Action{ Type: ActRoll }
	case state.Phase == PhaseRobber:
		action = Action{ Type: ActMoveRobber , Hex: first( state.robberSpots() ) }
	case state.Phase == PhaseSteal:
		action = Action{ Type: ActSteal , Target: first( state.victims( state.Board.Robber ) ) }
	case state.Trade != nil:
		action = Action{ Type: ActCancelTrade }
	default:
		action = Action{ Type: ActEndTurn }
	}
	return
}

func first( list []int ) ( value int ) {
	if len( list ) > 0 { value = list[ 0 ] }
	return
}

// ---- reading the board ------------------------------------------------------

// scarcity is a weight per resource: resources the board makes little of
// count for more, in tenths (10 = average).
func ( state *State ) scarcity( p *BotProfile ) ( weight Res ) {
	if !p.Scarcity {
		weight = Res{ 10 , 10 , 10 , 10 , 10 }
		return
	}
	total := Res{}
	all := 0
	for _ , hex := range state.Board.Hexes {
		resource , produces := terrainResource[ hex.Terrain ]
		if !produces { continue }
		total[ resource ] += pips( hex.Number )
		all += pips( hex.Number )
	}
	for r := range weight {
		weight[ r ] = 10
		if total[ r ] > 0 && all > 0 {
			// average share / this share, toned by ScarcityStrength and
			// clamped to ScarcityLow..ScarcityHigh
			ratio := all * 10 / ( NumResources * total[ r ] )
			ratio = 10 + ( ratio - 10 ) * p.ScarcityStrength / 100
			weight[ r ] = max( p.ScarcityLow , min( p.ScarcityHigh , ratio ) )
		} else {
			weight[ r ] = p.ScarcityHigh
		}
	}
	return
}

// production is the pips a seat collects of each resource, a city counting
// twice and the bandit's hex nothing.
func ( state *State ) production( seat int ) ( made Res ) {
	for hex_index , hex := range state.Board.Hexes {
		resource , produces := terrainResource[ hex.Terrain ]
		if !produces || hex_index == state.Board.Robber { continue }
		for _ , vertex_index := range hex.Vertices {
			vertex := state.Board.Vertices[ vertex_index ]
			if vertex.Owner != seat { continue }
			amount := 1
			if vertex.City { amount = 2 }
			made[ resource ] += pips( hex.Number ) * amount
		}
	}
	return
}

// vertexYield is the pips of each resource a building on vertex would make.
func ( state *State ) vertexYield( vertex int ) ( made Res ) {
	for _ , hex_index := range state.Board.Vertices[ vertex ].Hexes {
		hex := state.Board.Hexes[ hex_index ]
		if resource , produces := terrainResource[ hex.Terrain ]; produces {
			made[ resource ] += pips( hex.Number )
		}
	}
	return
}

// spotValue scores a settlement spot for seat, in tenths of a weighted pip:
// what it makes (scarce resources worth more), what it adds that the seat
// lacks, and its harbor.
func ( state *State ) spotValue( p *BotProfile , seat int , vertex int , scarce Res , have Res ) ( value int ) {
	yield := state.vertexYield( vertex )
	for r := range yield {
		if yield[ r ] == 0 { continue }
		value += yield[ r ] * p.ResourceWeight[ r ] * scarce[ r ] / 10
		if have[ r ] == 0 { value += p.DiversityBonus * 10 }
	}
	if harbor := state.Board.Vertices[ vertex ].Harbor; harbor >= 0 {
		resource := state.Board.Harbors[ harbor ].Resource
		if resource < 0 {
			value += p.HarborGeneric
		} else {
			value += p.HarborSpecific * ( have[ resource ] + yield[ resource ] )
		}
	}
	return
}

// freeSpot is a vertex nobody may be stopped from by distance: empty, with
// no building next to it.
func ( state *State ) freeSpot( vertex int ) ( result bool ) {
	result = state.settlementSpot( -2 , vertex , true )
	return
}

// roadTarget is the best open settlement spot seat can reach by road, and
// the first edge to build toward it (-1 when seat already touches it or
// nothing is in reach). distance is how many roads it still needs.
func ( state *State ) roadTarget( p *BotProfile , seat int , from_vertex int ) ( target int , edge int , distance int ) {
	board := &state.Board
	scarce , have := state.scarcity( p ) , state.production( seat )
	target , edge , distance = -1 , -1 , 0
	type step struct{ vertex , first , depth int }
	seen := map[ int ]bool{}
	queue := []step{}
	if from_vertex >= 0 {
		queue = append( queue , step{ from_vertex , -1 , 0 } )
		seen[ from_vertex ] = true
	} else {
		for v , vertex := range board.Vertices {
			reach := vertex.Owner == seat
			if !reach && vertex.Owner < 0 {
				for _ , e := range vertex.Edges {
					if board.Edges[ e ].Owner == seat { reach = true }
				}
			}
			if reach {
				queue = append( queue , step{ v , -1 , 0 } )
				seen[ v ] = true
			}
		}
	}
	best := 0
	for len( queue ) > 0 {
		current := queue[ 0 ]
		queue = queue[ 1: ]
		if current.depth > 0 && state.freeSpot( current.vertex ) {
			value := state.spotValue( p , seat , current.vertex , scarce , have ) * 10 / ( 10 + p.RoadDistancePenalty * current.depth )
			if value > best {
				best , target , edge , distance = value , current.vertex , current.first , current.depth
			}
		}
		if current.depth >= p.RoadSearchDepth { continue }
		// A rival's building blocks the way on, along our own roads too.
		if owner := board.Vertices[ current.vertex ].Owner; owner >= 0 && owner != seat { continue }
		for _ , e := range board.Vertices[ current.vertex ].Edges {
			if board.Edges[ e ].Owner >= 0 && board.Edges[ e ].Owner != seat { continue }
			next := board.Edges[ e ].other( current.vertex )
			if seen[ next ] { continue }
			seen[ next ] = true
			firstEdge := current.first
			if board.Edges[ e ].Owner == seat {
				// Our own road: free to walk, no new road needed.
				queue = append( queue , step{ next , firstEdge , current.depth } )
				continue
			}
			if firstEdge < 0 { firstEdge = e }
			queue = append( queue , step{ next , firstEdge , current.depth + 1 } )
		}
	}
	return
}

// ---- setup -----------------------------------------------------------------

func ( state *State ) botSetupSettlement( p *BotProfile , seat int ) ( vertex int ) {
	scarce , have := state.scarcity( p ) , state.production( seat )
	best := -1
	vertex = -1
	for _ , spot := range state.settlementSpots( seat , true ) {
		value := state.spotValue( p , seat , spot , scarce , have )
		if value > best { best , vertex = value , spot }
	}
	return
}

func ( state *State ) botSetupRoad( p *BotProfile , seat int ) ( edge int ) {
	_ , edge , _ = state.roadTarget( p , seat , state.SetupVertex )
	if edge < 0 || !state.roadSpot( seat , edge , state.SetupVertex ) {
		edge = first( state.roadSpots( seat , state.SetupVertex ) )
	}
	return
}

// ---- the turn --------------------------------------------------------------

func ( state *State ) botAct( p *BotProfile , seat int ) ( action Action ) {
	switch state.Phase {
	case PhaseSetupSettlement:
		action = Action{ Type: ActBuildSettlement , Vertex: state.botSetupSettlement( p , seat ) }
	case PhaseSetupRoad:
		action = Action{ Type: ActBuildRoad , Edge: state.botSetupRoad( p , seat ) }
	case PhaseRoll:
		if state.botKnightNow( p , seat , true ) {
			action = Action{ Type: ActPlayCard , Card: Knight }
			return
		}
		action = Action{ Type: ActRoll }
	case PhaseRobber:
		action = Action{ Type: ActMoveRobber , Hex: state.botRobberHex( p , seat ) }
	case PhaseSteal:
		action = Action{ Type: ActSteal , Target: state.botVictim( p , seat ) }
	case PhaseRoadBuilding:
		action = Action{ Type: ActBuildRoad , Edge: state.botRoad( p , seat ) }
	case PhaseMain:
		action = state.botMain( p , seat )
	default:
		action = BotFallback( state , seat )
	}
	return
}

// threat is how much seat wants to hold another seat back: its public
// points, squared so the leader stands out.
func ( state *State ) threat( p *BotProfile , other int ) ( value int ) {
	points := state.Points( other , false )
	value = 1
	for i := 0; i < p.LeaderPower; i++ { value *= points }
	return
}

// botRobberHex blocks the hex that costs rivals most, weighted toward the
// leader, never one of its own, and prefers a hex with someone to rob.
func ( state *State ) botRobberHex( p *BotProfile , seat int ) ( hex int ) {
	best := -1 << 30
	hex = -1
	for _ , spot := range state.robberSpots() {
		h := state.Board.Hexes[ spot ]
		value := 0
		if _ , produces := terrainResource[ h.Terrain ]; produces {
			for _ , vertex_index := range h.Vertices {
				vertex := state.Board.Vertices[ vertex_index ]
				if vertex.Owner < 0 { continue }
				amount := 1
				if vertex.City { amount = 2 }
				weight := pips( h.Number ) * amount
				if vertex.Owner == seat {
					value -= weight * 100
					continue
				}
				value += weight * ( 4 + state.threat( p , vertex.Owner ) )
				if state.Players[ vertex.Owner ].Hand.Total() > 0 { value += 5 }
			}
		}
		if value > best { best , hex = value , spot }
	}
	return
}

// botVictim robs the most dangerous rival, then the one with most cards.
func ( state *State ) botVictim( p *BotProfile , seat int ) ( target int ) {
	victims := state.victims( state.Board.Robber )
	target = first( victims )
	best := -1
	for _ , victim := range victims {
		value := state.threat( p , victim ) * 10 + state.Players[ victim ].Hand.Total()
		if value > best { best , target = value , victim }
	}
	return
}

// botKnightNow is whether to play a knight: the bandit sits on our own hex,
// or the knight takes or keeps the largest army in reach.
func ( state *State ) botKnightNow( p *BotProfile , seat int , before_roll bool ) ( result bool ) {
	if !contains( state.playable( seat ) , Knight ) { return }
	robber := state.Board.Robber
	for _ , vertex_index := range state.Board.Hexes[ robber ].Vertices {
		if state.Board.Vertices[ vertex_index ].Owner == seat && pips( state.Board.Hexes[ robber ].Number ) > 0 {
			result = true
			return
		}
	}
	if before_roll { return }
	knights := state.Players[ seat ].Knights + 1
	holder := state.LargestArmy
	if holder != seat && knights >= ArmyMin && ( holder < 0 || knights > state.Players[ holder ].Knights ) {
		result = true
		return
	}
	// Otherwise play it anyway: it steals a card, moves the bandit onto a
	// rival and counts toward the army. A knight in hand does nothing.
	result = p.KnightAlways
	return
}

func contains( list []string , value string ) ( result bool ) {
	for _ , item := range list {
		if item == value { result = true }
	}
	return
}

// goal is what a bot is saving for this turn, and where.
type botGoal struct {
	kind   string
	cost   Res
	vertex int
	edge   int
}

// botGoals is what seat would like to build, best first. A city on the best
// settlement, a settlement on the best open spot, a road toward the next
// spot when none is open, and a development card.
func ( state *State ) botGoals( p *BotProfile , seat int ) ( goals []botGoal ) {
	player := state.Players[ seat ]
	scarce , have := state.scarcity( p ) , state.production( seat )
	if player.Cities > 0 {
		best , where := -1 , -1
		for _ , spot := range state.citySpots( seat ) {
			value := state.spotValue( p , seat , spot , scarce , have )
			if value > best { best , where = value , spot }
		}
		if where >= 0 { goals = append( goals , botGoal{ kind: ActBuildCity , cost: CostCity , vertex: where } ) }
	}
	open := []int{}
	if player.Settlements > 0 { open = state.settlementSpots( seat , false ) }
	if len( open ) > 0 {
		best , where := -1 , -1
		for _ , spot := range open {
			value := state.spotValue( p , seat , spot , scarce , have )
			if value > best { best , where = value , spot }
		}
		settle := botGoal{ kind: ActBuildSettlement , cost: CostSettlement , vertex: where }
		// Early on a settlement beats a city: it adds a new number and resource.
		if len( goals ) > 0 && state.buildings( seat ) < p.SettleFirstUntil {
			goals = append( []botGoal{ settle } , goals... )
		} else {
			goals = append( goals , settle )
		}
	} else if player.Roads > 0 && player.Settlements > 0 {
		if _ , edge , _ := state.roadTarget( p , seat , -1 ); edge >= 0 && state.roadSpot( seat , edge , -1 ) {
			goals = append( goals , botGoal{ kind: ActBuildRoad , cost: CostRoad , edge: edge } )
		}
	}
	if len( state.Deck ) > 0 { goals = append( goals , botGoal{ kind: ActBuyCard , cost: CostCard } ) }
	return
}

func ( state *State ) buildings( seat int ) ( count int ) {
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat { count++ }
	}
	return
}

func ( goal botGoal ) action() ( action Action ) {
	action = Action{ Type: goal.kind , Vertex: goal.vertex , Edge: goal.edge }
	return
}

// botMain is one step of the main phase: a development card, a build, a
// bank trade toward the next build, or the end of the turn.
func ( state *State ) botMain( p *BotProfile , seat int ) ( action Action ) {
	player := state.Players[ seat ]
	if state.Trade != nil && state.Trade.From == seat {
		action = Action{ Type: ActCancelTrade }
		return
	}
	if card , ok := state.botCard( p , seat ); ok {
		action = card
		return
	}
	goals := state.botGoals( p , seat )
	// Build the first goal we can afford, in order.
	for _ , goal := range goals {
		if player.Hand.Has( goal.cost ) {
			action = goal.action()
			return
		}
	}
	// Trade with the bank toward the first goal that trading can reach.
	if state.botBankTrades( seat ) < p.BankTradesPerTurn {
		for _ , goal := range goals {
			if give , want , ok := state.botTradeToward( seat , goal.cost ); ok {
				action = Action{ Type: ActBankTrade , Give: give , Want: want }
				return
			}
		}
	}
	// Holding too many cards invites a 7: spend on a road that goes somewhere.
	if p.SpendOverLimit && player.Hand.Total() > state.Rules().DiscardLimit && player.Hand.Has( CostRoad ) && player.Roads > 0 {
		if _ , edge , _ := state.roadTarget( p , seat , -1 ); edge >= 0 && state.roadSpot( seat , edge , -1 ) {
			action = Action{ Type: ActBuildRoad , Edge: edge }
			return
		}
		if spots := state.roadSpots( seat , -1 ); len( spots ) > 0 {
			action = Action{ Type: ActBuildRoad , Edge: spots[ 0 ] }
			return
		}
	}
	action = Action{ Type: ActEndTurn }
	return
}

// botBankTrades is how many bank trades seat has made this turn, from the log.
func ( state *State ) botBankTrades( seat int ) ( count int ) {
	for i := len( state.Log ) - 1; i >= 0; i-- {
		entry := state.Log[ i ]
		if entry.Kind == "turn" || entry.Kind == "paired" { break }
		if entry.Kind == "bank_trade" && entry.Seat == seat { count++ }
	}
	return
}

// botTradeToward is one bank trade that brings cost closer: a resource we
// have more of than cost needs, at our rate, for one we are short of.
func ( state *State ) botTradeToward( seat int , cost Res ) ( give Res , want Res , ok bool ) {
	hand := state.Players[ seat ].Hand
	rates := state.Rates( seat )
	short := Res{}
	missing := 0
	for r := range cost {
		if hand[ r ] < cost[ r ] {
			short[ r ] = cost[ r ] - hand[ r ]
			missing += short[ r ]
		}
	}
	if missing == 0 { return }
	// Count what we can raise; give up if it cannot cover the whole cost.
	credit := 0
	for r := range hand {
		spare := hand[ r ] - cost[ r ]
		if spare > 0 { credit += spare / rates[ r ] }
	}
	if credit < missing { return }
	// Give from the resource we have the most spare of, cheapest rate first.
	giveFrom , bestSpare := -1 , -1
	for r := range hand {
		spare := hand[ r ] - cost[ r ]
		if spare < rates[ r ] { continue }
		score := spare * 10 / rates[ r ]
		if score > bestSpare { bestSpare , giveFrom = score , r }
	}
	wantOf := -1
	for r := range short {
		if short[ r ] > 0 && state.Bank[ r ] > 0 && ( wantOf < 0 || short[ r ] > short[ wantOf ] ) { wantOf = r }
	}
	if giveFrom < 0 || wantOf < 0 { return }
	give[ giveFrom ] = rates[ giveFrom ]
	want[ wantOf ] = 1
	ok = true
	return
}

// botCard picks a development card to play now, if one is worth it.
func ( state *State ) botCard( p *BotProfile , seat int ) ( action Action , ok bool ) {
	playable := state.playable( seat )
	if len( playable ) == 0 { return }
	player := state.Players[ seat ]
	if contains( playable , Knight ) && state.botKnightNow( p , seat , false ) {
		action , ok = Action{ Type: ActPlayCard , Card: Knight } , true
		return
	}
	goals := state.botGoals( p , seat )
	if contains( playable , YearOfPlenty ) && len( goals ) > 0 {
		short := goals[ 0 ].cost.Minus( player.Hand )
		picks := []int{}
		for r := range short {
			for n := 0; n < short[ r ] && len( picks ) < 2; n++ { picks = append( picks , r ) }
		}
		if len( picks ) > 0 {
			for len( picks ) < 2 { picks = append( picks , state.botMostWanted( p , seat ) ) }
			got := one( picks[ 0 ] , 1 ).Plus( one( picks[ 1 ] , 1 ) )
			if state.Bank.Has( got ) {
				action = Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: ResourceNames[ picks[ 0 ] ] , Resource2: ResourceNames[ picks[ 1 ] ] }
				ok = true
				return
			}
		}
	}
	if contains( playable , RoadBuilding ) && player.Roads >= 1 {
		if _ , edge , _ := state.roadTarget( p , seat , -1 ); edge >= 0 && state.roadSpot( seat , edge , -1 ) {
			action , ok = Action{ Type: ActPlayCard , Card: RoadBuilding } , true
			return
		}
	}
	if contains( playable , Monopoly ) {
		// Only cards everyone can count: rivals' hand sizes, not their contents.
		cards := 0
		for other , rival := range state.Players {
			if other != seat { cards += rival.Hand.Total() }
		}
		if cards >= p.MonopolyPerRival * ( len( state.Players ) - 1 ) {
			action = Action{ Type: ActPlayCard , Card: Monopoly , Resource: ResourceNames[ state.botMostWanted( p , seat ) ] }
			ok = true
			return
		}
	}
	return
}

// botMostWanted is the resource seat is shortest of for its plans: missing
// from its first goal, else the one it makes least of.
func ( state *State ) botMostWanted( p *BotProfile , seat int ) ( resource int ) {
	hand := state.Players[ seat ].Hand
	goals := state.botGoals( p , seat )
	if len( goals ) > 0 {
		short := goals[ 0 ].cost.Minus( hand )
		best := 0
		for r := range short {
			if short[ r ] > best { best , resource = short[ r ] , r }
		}
		if best > 0 { return }
	}
	made := state.production( seat )
	resource = 0
	for r := range made {
		if made[ r ] + hand[ r ] < made[ resource ] + hand[ resource ] { resource = r }
	}
	return
}

func ( state *State ) botRoad( p *BotProfile , seat int ) ( edge int ) {
	_ , edge , _ = state.roadTarget( p , seat , -1 )
	if edge < 0 || !state.roadSpot( seat , edge , -1 ) {
		// Nowhere new to reach: lengthen the longest road instead.
		edge = state.botLongestRoadEdge( seat )
	}
	return
}

// botLongestRoadEdge is the legal road that makes seat's road longest.
func ( state *State ) botLongestRoadEdge( seat int ) ( edge int ) {
	spots := state.roadSpots( seat , -1 )
	edge = first( spots )
	best := -1
	for _ , spot := range spots {
		state.Board.Edges[ spot ].Owner = seat
		length := state.roadLength( seat )
		state.Board.Edges[ spot ].Owner = -1
		if length > best { best , edge = length , spot }
	}
	return
}

// ---- discards and trades -----------------------------------------------------

// botNeed is how much seat wants one more of each resource: what its goals
// still lack, most for the first.
func ( state *State ) botNeed( p *BotProfile , seat int ) ( need Res ) {
	hand := state.Players[ seat ].Hand
	weight := 3
	for _ , goal := range state.botGoals( p , seat ) {
		for r := range goal.cost {
			if goal.cost[ r ] > 0 { need[ r ] += weight * goal.cost[ r ] }
		}
		if weight > 1 { weight-- }
	}
	// Cards already in hand beyond the plans are worth less.
	for r := range need { need[ r ] = need[ r ] * 4 - hand[ r ] }
	return
}

// botDiscard throws away the cards seat needs least, one at a time.
func ( state *State ) botDiscard( p *BotProfile , seat int ) ( give Res ) {
	hand := state.Players[ seat ].Hand
	need := state.botNeed( p , seat )
	for n := state.Players[ seat ].Discard; n > 0; n-- {
		pick := -1
		for r := range hand {
			if hand[ r ] - give[ r ] == 0 { continue }
			// The least needed, and among those the one we hold most of.
			score := need[ r ] * 100 - ( hand[ r ] - give[ r ] )
			if pick < 0 || score < need[ pick ] * 100 - ( hand[ pick ] - give[ pick ] ) { pick = r }
		}
		if pick < 0 { break }
		give[ pick ]++
		need[ pick ]--
	}
	return
}

// botRespond answers another player's offer: yes when the cards we get are
// worth more to us than the ones we give, and the offering player is not
// about to win.
func ( state *State ) botRespond( p *BotProfile , seat int ) ( action Action ) {
	action = Action{ Type: ActRespondTrade , Answer: "decline" }
	trade := state.Trade
	if !p.AcceptOffers || state.Points( trade.From , false ) >= state.Rules().WinPoints - p.LeaderMargin { return }
	hand := state.Players[ seat ].Hand
	// We give what they want and get what they give.
	if !hand.Has( trade.Want ) { return }
	need := state.botNeed( p , seat )
	gain , loss := 0 , 0
	for r := range need {
		gain += trade.Give[ r ] * need[ r ]
		loss += trade.Want[ r ] * need[ r ]
	}
	if gain > loss && trade.Give.Total() >= trade.Want.Total() - 1 {
		action.Answer = "accept"
	}
	return
}
