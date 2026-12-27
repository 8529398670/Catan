package engine

// Computer players. A bot looks only at what the rules let a seat see, with
// one exception kept small on purpose: it reads the board and public counts
// the same way a person at the table would, and never another seat's hand
// or development cards. The reasoning behind each choice is written up in
// theory/01-base.md; the numbers here are the tunable part of it.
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
// owing a discard or owed gold go first, then bots answering an open offer, then the bot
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
	if seat , ok = state.botSeat( profiles ); !ok { return }
	p := profiles[ seat ]
	switch {
	case state.Phase == PhaseChoice:
		action = state.botChoice( p , *state.choiceOf( seat ) )
	case state.Phase == PhaseDiscard:
		action = Action{ Type: ActDiscard , Give: state.botDiscard( p , seat ) }
	case state.owesAnswer( seat ):
		action = state.botRespond( p , seat )
	default:
		action = state.botAct( p , seat )
	}
	return
}

// BotSeat is the bot seat that has something to do now, without working out
// what: cheap enough to ask on every look at a table.
func BotSeat( state *State , bots []bool ) ( seat int , ok bool ) {
	profiles := make( []*BotProfile , len( bots ) )
	for i , bot := range bots {
		if bot { profiles[ i ] = &DefaultBot }
	}
	seat , ok = state.botSeat( profiles )
	return
}

func ( state *State ) botSeat( profiles []*BotProfile ) ( seat int , ok bool ) {
	if state.Phase == PhaseFinished { return }
	isBot := func( s int ) bool { return s >= 0 && s < len( profiles ) && profiles[ s ] != nil }
	for s , player := range state.Players {
		if !isBot( s ) { continue }
		if ( state.Phase == PhaseChoice && state.choiceOf( s ) != nil ) || ( state.Phase == PhaseDiscard && player.Discard > 0 ) || state.owesAnswer( s ) {
			seat , ok = s , true
			return
		}
	}
	if state.Phase == PhaseChoice || state.Phase == PhaseDiscard { return }
	if !isBot( state.Actor ) || state.offerWaits( profiles ) { return }
	seat , ok = state.Actor , true
	return
}

// owesAnswer is whether an open offer still waits for seat to answer.
func ( state *State ) owesAnswer( seat int ) ( result bool ) {
	trade := state.Trade
	result = trade != nil && state.Phase == PhaseMain && seat != trade.From && trade.Responses[ seat ] == nil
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
		for r := 0; r < NumCards && left > 0; r++ {
			take := min( hand[ r ] , left )
			give[ r ] , left = take , left - take
		}
		action = Action{ Type: ActDiscard , Give: give }
	case state.Phase == PhaseChoice:
		if choice := state.choiceOf( seat ); choice != nil { action = state.anyChoice( *choice ) }
	case seat != state.Actor:
		action = Action{ Type: ActRespondTrade , Answer: "decline" }
	case state.pirateSetup():
		action = state.anyPirateSetup( seat )
	case state.Phase == PhaseSetupSettlement:
		action = Action{ Type: ActBuildSettlement , Vertex: first( state.settlementSpots( seat , true ) ) }
	case state.Phase == PhaseSetupRoad:
		action = state.anyRoute( seat , state.SetupVertex )
	case state.Phase == PhaseRoadBuilding:
		action = state.anyRoute( seat , -1 )
	case state.Phase == PhaseRoll:
		action = Action{ Type: ActRoll }
	case state.Phase == PhaseRobber:
		action = Action{ Type: ActMoveRobber , Hex: first( state.robberSpots() ) }
	case state.Phase == PhaseSteal:
		action = state.robbing( first( state.stealTargets() ) )
	case state.Trade != nil:
		action = Action{ Type: ActCancelTrade }
	case len( state.bound( seat ) ) > 0 && state.knightsHeld() == nil:
		from := state.bound( seat )[ 0 ]
		near , _ := state.marchSpots( from )
		action = Action{ Type: ActMoveKnight , From: from , Edge: first( near ) }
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
		resource , produces := terrainResource[ hex.source() ]
		if !produces { continue }
		total[ resource ] += hex.pips()
		all += hex.pips()
	}
	for r := 0; r < NumResources; r++ {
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
		if hex.Number == 0 || hex_index == state.Board.Robber || state.conquered( hex_index ) { continue }
		for _ , vertex_index := range hex.Vertices {
			vertex := state.Board.Vertices[ vertex_index ]
			if vertex.Owner != seat { continue }
			for r , count := range state.hexYield( hex.source() , vertex.City ) { made[ r ] += hex.pips() * count }
		}
	}
	return
}

// vertexYield is the pips of each resource a building on vertex would make.
func ( state *State ) vertexYield( vertex int ) ( made Res ) {
	for _ , hex_index := range state.Board.Vertices[ vertex ].Hexes {
		hex := state.Board.Hexes[ hex_index ]
		if state.conquered( hex_index ) { continue }
		for r , count := range state.hexYield( hex.source() , false ) { made[ r ] += hex.pips() * count }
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
	value += state.seaValue( seat , vertex ) + state.riverValue( vertex ) + state.fishValue( vertex )
	if harbor := state.Board.Vertices[ vertex ].Harbor; harbor >= 0 {
		resource , worth := state.Board.Harbors[ harbor ].Resource , 0
		if resource < 0 {
			worth = p.HarborGeneric
		} else {
			worth = p.HarborSpecific * ( have[ resource ] + yield[ resource ] )
		}
		if state.Cities != nil { worth = worth * p.CitiesHarbors / 100 }
		value += worth
	}
	return
}

// freeSpot is a vertex seat could settle once a road or ship gets there:
// empty, with no building next to it, and open to it on this map.
func ( state *State ) freeSpot( seat int , vertex int ) ( result bool ) {
	result = state.Board.clearSpot( vertex ) && state.settleable( seat , vertex , false )
	return
}

// ---- setup -----------------------------------------------------------------

func ( state *State ) botSetupSettlement( p *BotProfile , seat int ) ( vertex int ) {
	scarce , have := state.scarcity( p ) , state.production( seat )
	best := -1
	vertex = -1
	for _ , spot := range state.settlementSpots( seat , true ) {
		value := state.spotValue( p , seat , spot , scarce , have ) + state.seaStart( seat , spot )
		if value > best { best , vertex = value , spot }
	}
	return
}

func ( state *State ) botSetupRoad( p *BotProfile , seat int ) ( action Action ) {
	way := state.botRoute( p , seat , state.SetupVertex )
	if way.edge < 0 || !state.fits( seat , way , state.SetupVertex ) {
		action = state.anyRoute( seat , state.SetupVertex )
		return
	}
	action = way.action()
	return
}

// ---- the turn --------------------------------------------------------------

func ( state *State ) botAct( p *BotProfile , seat int ) ( action Action ) {
	// Pirate Lairs places its starting pieces its own way (E-16.3).
	if state.pirateSetup() {
		action = state.botPirateSetup( p , seat )
		return
	}
	switch state.Phase {
	case PhaseSetupSettlement:
		action = Action{ Type: ActBuildSettlement , Vertex: state.botSetupSettlement( p , seat ) }
	case PhaseSetupRoad:
		action = state.botSetupRoad( p , seat )
	case PhaseRoll:
		if state.Cities != nil {
			if move , ok := state.botAlchemy( p , seat ); ok {
				action = move
				return
			}
		}
		if state.botKnightNow( p , seat , true ) {
			action = Action{ Type: ActPlayCard , Card: Knight }
			return
		}
		if move , ok := state.botFish( p , seat ); ok {
			action = move
			return
		}
		if move , ok := state.botTokens( p , seat , false ); ok {
			action = move
			return
		}
		action = Action{ Type: ActRoll }
	case PhaseRobber:
		action = state.botRob( p , seat )
	case PhaseSteal:
		action = state.robbing( state.botVictim( p , seat ) )
	case PhaseRoadBuilding:
		action = state.botFreeRoad( p , seat )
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
func ( state *State ) botRobberHex( p *BotProfile , seat int ) ( hex int , best int ) {
	best = -1 << 30
	hex = -1
	for _ , spot := range state.robberSpots() {
		value := state.blockValue( p , seat , spot )
		if value > best { best , hex = value , spot }
	}
	return
}

// blockValue is how good it is for seat that the bandit stands on hex.
func ( state *State ) blockValue( p *BotProfile , seat int , hex int ) ( value int ) {
	if hex < 0 { return }
	h := state.Board.Hexes[ hex ]
	if _ , produces := terrainResource[ h.source() ]; !produces && h.Terrain != GoldField { return }
	for _ , vertex_index := range h.Vertices {
		vertex := state.Board.Vertices[ vertex_index ]
		if vertex.Owner < 0 { continue }
		amount := 1
		if vertex.City { amount = 2 }
		weight := h.pips() * amount
		if vertex.Owner == seat {
			value -= weight * 100
			continue
		}
		value += weight * ( 4 + state.threat( p , vertex.Owner ) )
		if state.Players[ vertex.Owner ].Hand.Total() > 0 { value += 5 }
	}
	return
}

// botVictim robs the most dangerous rival, then the one with most cards.
func ( state *State ) botVictim( p *BotProfile , seat int ) ( target int ) {
	victims := state.stealTargets()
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
	// In Traders & Barbarians a knight moves a barbarian (bot_commerce.go).
	if state.commerce() {
		result = state.botCommerceKnight( seat )
		return
	}
	// Where a knight does something else it is only playable when it helps.
	if mode := state.mode(); mode != nil && mode.knight != nil { return true }
	if robber := state.Board.Robber; robber >= 0 && state.Board.Hexes[ robber ].pips() > 0 {
		for _ , vertex_index := range state.Board.Hexes[ robber ].Vertices {
			if state.Board.Vertices[ vertex_index ].Owner == seat {
				result = true
				return
			}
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
	// For the moves of single sea maps, and Cities & Knights' improvements.
	resource string
	track    string
	work     string
	// Explorers & Pirates: the ship a settler goes aboard.
	ship int
}

// botGoals is what seat would like to build, best first: a city on the best
// settlement, a settlement on the best open spot, a road toward the next
// spot or the longest road, and a development card, weighed by botPlans.
func ( state *State ) botGoals( p *BotProfile , seat int ) ( goals []botGoal ) {
	if state.planning( p ) {
		goals = state.botPlans( p , seat )
	} else {
		goals = state.fixedGoals( p , seat )
	}
	if mode := state.mode(); mode != nil && mode.goals != nil { goals = append( mode.goals( state , p , seat ) , goals... ) }
	if state.Cities != nil { goals = state.citiesGoals( p , seat , goals ) }
	if !state.planning( p ) { goals = append( state.botExplorersGoals( p , seat ) , goals... ) }
	return
}

// fixedGoals is the base game's goals in a set order, without weighing them.
func ( state *State ) fixedGoals( p *BotProfile , seat int ) ( goals []botGoal ) {
	player := state.Players[ seat ]
	scarce , have := state.scarcity( p ) , state.production( seat )
	if state.cityPiece( seat ) {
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
	}
	if ( len( open ) == 0 && player.Settlements > 0 ) || state.lures() {
		if way := state.botRoute( p , seat , -1 ); way.edge >= 0 && state.fits( seat , way , -1 ) { goals = append( goals , way.goal() ) }
	}
	if edge := state.botBridge( seat ); edge >= 0 { goals = append( goals , botGoal{ kind: ActBuildBridge , cost: CostBridge , edge: edge } ) }
	if goal , ok := state.botUpgradeGoal( seat ); ok { goals = append( goals , goal ) }
	if state.cardsLeft() > 0 { goals = append( goals , botGoal{ kind: ActBuyCard , cost: CostCard } ) }
	return
}

func ( state *State ) buildings( seat int ) ( count int ) {
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat { count++ }
	}
	return
}

func ( goal botGoal ) action() ( action Action ) {
	action = Action{ Type: goal.kind , Vertex: goal.vertex , Edge: goal.edge , Resource: goal.resource , Work: goal.work , Track: goal.track , Ship: goal.ship }
	return
}

// botMain is one step of the main phase: a development card, a build, a
// bank trade toward the next build, or the end of the turn.
func ( state *State ) botMain( p *BotProfile , seat int ) ( action Action ) {
	player := state.Players[ seat ]
	if state.Trade != nil && state.Trade.From == seat {
		action = state.botClose( p , seat )
		return
	}
	// Once its knights march, or its wagon moves, the turn holds nothing
	// else (T-10.5, T-11.6).
	if state.marching() {
		// The knights go before the wagon with all five scenarios (X-11).
		if state.ultimate() {
			if move , ok := state.botMarch( seat ); ok {
				action = move
				return
			}
		}
		if move , ok := state.botFleet( p , seat ); ok {
			action = move
			return
		}
		if move , ok := state.botAgain( p , seat ); ok {
			action = move
			return
		}
		if move , ok := state.botWagon( p , seat ); ok {
			action = move
			return
		}
		if move , ok := state.botMarch( seat ); ok {
			action = move
			return
		}
		action = Action{ Type: ActEndTurn }
		return
	}
	if card , ok := state.botCard( p , seat ); ok {
		action = card
		return
	}
	if mend , ok := state.botRepair( seat ); ok {
		action = mend
		return
	}
	if state.Cities != nil {
		if move , ok := state.botCities( p , seat ); ok {
			action = move
			return
		}
	}
	goals := state.botGoals( p , seat )
	// Build the first goal we can afford, in order, asking the others first
	// for what the best one lacks.
	for i , goal := range goals {
		if i == 0 && p.OfferFirst {
			if offer , ok := state.botOffer( p , seat , goals[ :1 ] ); ok {
				action = offer
				return
			}
		}
		if player.Hand.Has( goal.cost ) {
			action = goal.action()
			return
		}
	}
	if move , ok := state.botFish( p , seat ); ok {
		action = move
		return
	}
	if move , ok := state.botTokens( p , seat , true ); ok {
		action = move
		return
	}
	// Buy with gold toward the first goal short of a resource the bank has.
	if state.canBuy( seat ) {
		for _ , goal := range goals {
			if name , ok := state.botBuyToward( seat , goal.cost ); ok {
				action = Action{ Type: ActBuyResource , Resource: name }
				return
			}
		}
	}
	// Ask the other players, who may take one card for one.
	if offer , ok := state.botOffer( p , seat , goals ); ok {
		action = offer
		return
	}
	// Trade with the bank toward the first goal that trading can reach.
	if !state.Building && state.botBankTrades( seat ) < p.BankTradesPerTurn {
		for _ , goal := range goals {
			if give , want , ok := state.botTradeToward( seat , goal.cost ); ok {
				action = Action{ Type: ActBankTrade , Give: give , Want: want }
				return
			}
		}
	}
	// Holding too many cards invites a 7: spend on a road that goes somewhere.
	if p.SpendOverLimit && player.Hand.Total() > state.handLimit( seat ) && player.Hand.Has( CostRoad ) && player.Roads > 0 {
		if way := state.botRoute( p , seat , -1 ); way.edge >= 0 && !way.ship && state.fits( seat , way , -1 ) {
			action = way.action()
			return
		}
		if spots := state.roadSpots( seat , -1 ); len( spots ) > 0 {
			action = Action{ Type: ActBuildRoad , Edge: spots[ 0 ] }
			return
		}
	}
	if move , ok := state.botMarch( seat ); ok {
		action = move
		return
	}
	if move , ok := state.botFleet( p , seat ); ok {
		action = move
		return
	}
	if move , ok := state.botWagon( p , seat ); ok {
		action = move
		return
	}
	action = Action{ Type: ActEndTurn }
	return
}

// botBankTrades is how many bank trades seat has made this turn, from the log.
func ( state *State ) botBankTrades( seat int ) ( count int ) {
	for i := len( state.Log ) - 1; i >= 0; i-- {
		entry := state.Log[ i ]
		if entry.Kind == "turn" || entry.Kind == "paired" || entry.Kind == "building" { break }
		if entry.Kind == "bank_trade" && entry.Seat == seat { count++ }
	}
	return
}

// botBuyToward picks the resource cost is most short of, among those the
// bank still has, to buy with gold (T-6).
func ( state *State ) botBuyToward( seat int , cost Res ) ( name string , ok bool ) {
	hand := state.Players[ seat ].Hand
	pick := -1
	for r := 0; r < NumResources; r++ {
		short := cost[ r ] - hand[ r ]
		if short > 0 && state.Bank[ r ] > 0 && ( pick < 0 || short > cost[ pick ] - hand[ pick ] ) { pick = r }
	}
	if pick < 0 { return }
	name , ok = ResourceNames[ pick ] , true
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
	for r := 0; r < state.kinds(); r++ {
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
	// Swift Journey: another move for the wagon this turn.
	if contains( playable , CardJourney ) {
		action , ok = Action{ Type: ActPlayCard , Card: CardJourney } , true
		return
	}
	goals := state.botGoals( p , seat )
	if contains( playable , YearOfPlenty ) && state.weighs( p ) {
		if a , b , found := state.bestPair( p , seat ); found {
			action = Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: ResourceNames[ a ] , Resource2: ResourceNames[ b ] }
			ok = true
			return
		}
	} else if contains( playable , YearOfPlenty ) && len( goals ) > 0 {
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
	if contains( playable , RoadBuilding ) {
		if way := state.botRoute( p , seat , -1 ); state.cracked( seat ) || ( way.edge >= 0 && state.fits( seat , way , -1 ) ) {
			action , ok = Action{ Type: ActPlayCard , Card: RoadBuilding } , true
			return
		}
	}
	if contains( playable , Monopoly ) && state.weighs( p ) {
		if resource , cards := state.bestMonopoly( p , seat ); cards * 10 >= float64( p.MonopolyCards ) {
			action , ok = Action{ Type: ActPlayCard , Card: Monopoly , Resource: ResourceNames[ resource ] } , true
			return
		}
	} else if contains( playable , Monopoly ) {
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
	for r := 0; r < NumResources; r++ {
		if made[ r ] + hand[ r ] < made[ resource ] + hand[ resource ] { resource = r }
	}
	return
}

// ---- needs and discards -----------------------------------------------------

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

// botDiscard throws away the cards seat needs least.
func ( state *State ) botDiscard( p *BotProfile , seat int ) ( give Res ) {
	give = state.botSpare( p , seat , state.Players[ seat ].Discard )
	return
}

// botSpare is count cards seat needs least, picked one at a time.
func ( state *State ) botSpare( p *BotProfile , seat int , count int ) ( give Res ) {
	if state.weighs( p ) {
		give = state.leastLoss( p , seat , count )
		return
	}
	hand := state.Players[ seat ].Hand
	need := state.botNeed( p , seat )
	for n := count; n > 0; n-- {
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
