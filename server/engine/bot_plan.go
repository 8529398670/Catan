package engine

import (
	sort "sort"
)

// How a bot weighs its builds against each other. Each plan is a build with
// what it is worth (points, and the production it adds) and how many rounds it
// takes to pay for from this hand, this production and these trade rates. The
// plan with the most worth per round of waiting comes first, and a lesser one
// is only built when that does not hold the better one up too long.
// theory/01-base.md has the reasoning.

// botPlan is one goal being weighed.
type botPlan struct {
	goal  botGoal
	// full is everything still to pay before the plan is done: for a road
	// toward a spot, the roads on the way and the settlement at the end.
	full  Res
	// way is where a road or ship leads: way.target the spot at its end, or -1
	// for a piece toward the longest road.
	way   route
	worth float64
	wait  float64
	score float64
}

// planHorizon is the most rounds a bot plans ahead.
const planHorizon = 30.0

// botIncome is the cards seat can expect of each kind from one of its turns to
// its next.
func ( state *State ) botIncome( seat int ) ( income [ NumCards ]float64 ) {
	rolls := float64( len( state.Players ) )
	for r , count := range state.production( seat ) { income[ r ] = float64( count ) * rolls / 36 }
	return
}

// botWait is how many rounds it takes until hand and income pay cost, trading
// what is spare at these rates: 0 when it can be paid this turn.
func botWait( hand Res , cost Res , income [ NumCards ]float64 , rates Res ) ( rounds float64 ) {
	short , credit := 0 , 0
	for r := range cost {
		if spare := hand[ r ] - cost[ r ]; spare < 0 { short -= spare } else if rates[ r ] > 0 { credit += spare / rates[ r ] }
	}
	if credit >= short { return }
	enough := func( rounds float64 ) ( result bool ) {
		short , credit := 0.0 , 0.0
		for r := range cost {
			spare := float64( hand[ r ] - cost[ r ] ) + income[ r ] * rounds
			if spare < 0 { short -= spare } else if rates[ r ] > 0 { credit += spare / float64( rates[ r ] ) }
		}
		result = credit >= short
		return
	}
	low , high := 0.0 , planHorizon
	if !enough( high ) { rounds = high; return }
	for i := 0; i < 8; i++ {
		if middle := ( low + high ) / 2; enough( middle ) { high = middle } else { low = middle }
	}
	// A turn has to come round first.
	rounds = max( high , 0.5 )
	return
}

// botSpend is hand after paying cost now, with the bank trades that takes.
func botSpend( hand Res , cost Res , rates Res ) ( left Res ) {
	left = hand
	short := 0
	for r := range cost {
		left[ r ] -= cost[ r ]
		if left[ r ] < 0 { short , left[ r ] = short - left[ r ] , 0 }
	}
	for ; short > 0; short-- {
		pick := -1
		for r := range left {
			if rates[ r ] > 0 && left[ r ] >= rates[ r ] && ( pick < 0 || left[ r ] * rates[ pick ] > left[ pick ] * rates[ r ] ) { pick = r }
		}
		if pick < 0 { return }
		left[ pick ] -= rates[ pick ]
	}
	return
}

func times( cost Res , count int ) ( total Res ) {
	for r := range cost { total[ r ] = cost[ r ] * count }
	return
}

// gameLeft is how much of the game is still to play, 1 at the start and 0 when
// someone is about to win: what new production is still good for.
func ( state *State ) gameLeft() ( left float64 ) {
	win := state.Rules().WinPoints
	if win <= 2 { return }
	left = 1
	for seat := range state.Players {
		left = max( 0 , min( left , float64( win - state.Points( seat , false ) ) / float64( win - 2 ) ) )
	}
	return
}

// weighed is every build of the base game open to seat with what it is worth,
// whatever the hand: botPlans ranks them by one.
func ( state *State ) weighed( p *BotProfile , seat int ) ( plans []botPlan ) {
	player := &state.Players[ seat ]
	scarce , have := state.scarcity( p ) , state.production( seat )
	left := state.gameLeft()
	point , pip := float64( p.PlanPoint ) , float64( p.PlanPip ) / 100 * left
	plans = []botPlan{}
	add := func( goal botGoal , full Res , worth float64 ) {
		plans = append( plans , botPlan{ goal: goal , full: full , worth: worth } )
	}
	leads := func( way route ) { plans[ len( plans ) - 1 ].way = way }
	if state.cityPiece( seat ) {
		best , where := -1 , -1
		for _ , spot := range state.citySpots( seat ) {
			if value := state.spotValue( p , seat , spot , scarce , have ); value > best { best , where = value , spot }
		}
		if where >= 0 { add( botGoal{ kind: ActBuildCity , cost: CostCity , vertex: where } , CostCity , point + pip * float64( best ) ) }
	}
	if player.Settlements > 0 {
		best , where := -1 , -1
		for _ , spot := range state.settlementSpots( seat , false ) {
			if value := state.spotValue( p , seat , spot , scarce , have ); value > best { best , where = value , spot }
		}
		if where >= 0 { add( botGoal{ kind: ActBuildSettlement , cost: CostSettlement , vertex: where } , CostSettlement , point + pip * float64( best ) ) }
	}
	if player.Settlements > 0 || state.lures() {
		if way := state.botRoute( p , seat , -1 ); way.edge >= 0 && state.fits( seat , way , -1 ) {
			goal := way.goal()
			if player.Settlements > 0 && state.freeSpot( seat , way.target ) {
				value := float64( state.spotValue( p , seat , way.target , scarce , have ) )
				if state.lures() { value = max( value , float64( way.value ) ) }
				worth := ( point + pip * value ) * float64( p.PlanRoad ) / 100
				add( goal , times( goal.cost , way.length ).Plus( CostSettlement ) , worth )
			} else {
				add( goal , times( goal.cost , way.length ) , pip * float64( way.value ) )
			}
			leads( way )
		}
	}
	if way , more := state.botLongest( p , seat ); way.edge >= 0 {
		goal := way.goal()
		add( goal , times( goal.cost , more ) , 2 * point * float64( p.PlanRoute ) / 100 )
		leads( way )
	}
	if edge := state.botBridge( seat ); edge >= 0 { add( botGoal{ kind: ActBuildBridge , cost: CostBridge , edge: edge } , CostBridge , point * 0.8 ) }
	if goal , ok := state.botUpgradeGoal( seat ); ok { add( goal , goal.cost , point ) }
	if state.cardsLeft() > 0 { add( botGoal{ kind: ActBuyCard , cost: CostCard } , CostCard , state.cardWorth( p , seat , point ) ) }
	if state.Cities != nil { plans = append( plans , state.weighedCities( p , seat , point , left ) ... ) }
	if state.explorers() { plans = append( plans , state.weighedVoyage( p , seat , point , pip ) ... ) }
	return
}

// weighedCities is the improvements open to seat: each brings progress cards
// and abilities, and a step toward a metropolis nobody has a hold on.
func ( state *State ) weighedCities( p *BotProfile , seat int , point float64 , left float64 ) ( plans []botPlan ) {
	for track , name := range TrackNames {
		if !state.improvable( seat , track ) { continue }
		level , cost , holder := state.level( seat , track ) , state.improveCost( seat , track ) , state.holder( track )
		worth := float64( p.PlanImprove ) * ( 0.3 + 0.7 * left )
		if level + 1 == ImproveSkill { worth += float64( p.PlanImprove ) / 2 }
		if holder != seat {
			if steps := state.metropolisSteps( seat , name ); steps > 0 { worth += 2 * point * float64( p.PlanMetropolis ) / 100 / float64( steps * steps ) }
		} else if level + 1 == ImproveMax {
			worth += point / 2
		}
		plans = append( plans , botPlan{ goal: botGoal{ kind: ActImprove , cost: cost , track: name } , full: cost , worth: worth } )
	}
	return
}

// metropolisSteps is how many improvements more would take a track's metropolis:
// 0 when seat has it or it is out of reach.
func ( state *State ) metropolisSteps( seat int , name string ) ( steps int ) {
	for track , one := range TrackNames {
		if one != name { continue }
		holder , need := state.holder( track ) , ImproveClaim
		if holder == seat { return }
		if holder >= 0 {
			if state.level( holder , track ) >= ImproveMax { return }
			need = ImproveMax
		}
		steps = max( 0 , need - state.level( seat , track ) )
	}
	return
}

// weighedVoyage is the builds of Explorers & Pirates: a settler is a
// settlement once it lands, a harbor settlement a point, a crew part of a
// lair or a farm, and a ship what the others travel in.
func ( state *State ) weighedVoyage( p *BotProfile , seat int , point float64 , pip float64 ) ( plans []botPlan ) {
	for _ , goal := range state.botExplorersGoals( p , seat ) {
		worth := point
		switch goal.kind {
		case ActBuildSettler:
			best := 0
			for _ , value := range state.botLandingSides( p , seat ) { best = max( best , value ) }
			worth = ( point + pip * float64( best ) ) * float64( p.PlanRoad ) / 100
		case ActBuildCrew:
			worth = point * float64( p.PlanCrew ) / 100
		case ActBuildShip:
			worth = point * float64( p.PlanShip ) / 100
		}
		plans = append( plans , botPlan{ goal: goal , full: goal.cost , worth: worth } )
	}
	return
}

// extraPlans is what counts for a hand's worth but keeps its own place among
// the goals: the map's own builds, and the knights the defense needs.
func ( state *State ) extraPlans( p *BotProfile , seat int ) ( plans []botPlan ) {
	point := float64( p.PlanPoint )
	if mode := state.mode(); mode != nil && mode.goals != nil {
		for _ , goal := range mode.goals( state , p , seat ) {
			if goal.cost.Total() > 0 { plans = append( plans , botPlan{ goal: goal , full: goal.cost , worth: point * float64( p.PlanMode ) / 100 } ) }
		}
	}
	if state.Cities != nil {
		wake , grow := state.knightGoals( seat )
		for _ , goal := range append( wake , grow... ) {
			worth := point * float64( p.PlanKnights ) / 100
			if state.botAlarm( seat ) { worth *= 2 }
			plans = append( plans , botPlan{ goal: goal , full: goal.cost , worth: worth } )
		}
	}
	return
}

// ranked is plans with how long each takes from seat's hand, best first.
func ( state *State ) ranked( p *BotProfile , seat int , plans []botPlan ) ( result []botPlan ) {
	hand , income , rates := state.Players[ seat ].Hand , state.botIncome( seat ) , state.Rates( seat )
	patience := float64( p.PlanPatience ) / 10
	for i := range plans {
		plans[ i ].wait = botWait( hand , plans[ i ].full , income , rates )
		plans[ i ].score = plans[ i ].worth / ( plans[ i ].wait + patience )
	}
	sort.SliceStable( plans , func( i int , j int ) bool { return plans[ i ].score > plans[ j ].score } )
	result = plans
	return
}

// botPlans is the base game's goals for seat, best first, leaving out those it
// could pay for now but should save its cards instead of building.
func ( state *State ) botPlans( p *BotProfile , seat int ) ( goals []botGoal ) {
	plans := state.ranked( p , seat , state.weighed( p , seat ) )
	hand , income , rates := state.Players[ seat ].Hand , state.botIncome( seat ) , state.Rates( seat )
	patience := float64( p.PlanPatience ) / 10
	for i , plan := range plans {
		if i > 0 && botWait( hand , plan.goal.cost , income , rates ) == 0 {
			// Building this one first against saving for the best: which order
			// gets more, sooner.
			top := plans[ 0 ]
			after := botSpend( hand , plan.goal.cost , rates )
			first := plan.worth / ( plan.wait + patience ) + top.worth / ( botWait( after , top.full , income , rates ) + patience )
			later := top.wait + botWait( botSpend( hand , top.full , rates ) , plan.full , income , rates )
			second := top.score + plan.worth / ( later + patience )
			second = second * float64( p.PlanHold ) / 100
			if hand.Total() > state.handLimit( seat ) { second = second * float64( p.PlanRisk ) / 100 }
			if first < second { continue }
		}
		goals = append( goals , plan.goal )
	}
	return
}

// cardWorth is what a development card is worth to seat: its chance of a
// point, what the other cards do, and a step toward the largest army.
func ( state *State ) cardWorth( p *BotProfile , seat int , point float64 ) ( worth float64 ) {
	worth = float64( p.PlanCard ) + point / 5
	// With wagons on the road the army counts, but a bot that saves up for it
	// wins less often.
	if state.commerce() { return }
	if short := state.armyShort( seat ); short > 0 { worth += 2 * point * float64( p.PlanArmy ) / 100 / float64( short ) }
	return
}

// armyNeed is how many knights played take the largest army: 0 when seat has it
// or there is none to win.
func ( state *State ) armyNeed( seat int ) ( need int ) {
	// Barbarian Attack has none (T-10).
	if state.LargestArmy == seat || state.siege() { return }
	if mode := state.mode(); mode != nil && mode.knight != nil { return }
	need = ArmyMin
	if state.LargestArmy >= 0 { need = max( need , state.Players[ state.LargestArmy ].Knights + 1 ) }
	return
}

// armyShort is how many knights more seat has to buy for the largest army,
// counting the ones it holds.
func ( state *State ) armyShort( seat int ) ( short int ) {
	need := state.armyNeed( seat )
	if need == 0 { return }
	knights := state.Players[ seat ].Knights
	for _ , card := range state.Players[ seat ].Dev {
		if card.Kind == Knight { knights++ }
	}
	short = max( 0 , need - knights )
	return
}

// botLongest is the first piece toward taking the longest road, and how many
// pieces that takes: edge -1 when it is out of reach or already seat's.
func ( state *State ) botLongest( p *BotProfile , seat int ) ( way route , more int ) {
	way = route{ target: -1 , edge: -1 }
	if p.PlanRoute == 0 || state.LongestRoad == seat || state.commerce() || state.explorers() { return }
	if mode := state.mode(); mode != nil && mode.no_route { return }
	player := &state.Players[ seat ]
	need := LongestMin
	for other , rival := range state.Players {
		if other != seat { need = max( need , rival.RoadLength + 1 ) }
	}
	if state.Duel != nil {
		for _ , side := range state.Duel.Neutrals { need = max( need , side.RoadLength + 1 ) }
	}
	length := player.RoadLength
	if need - length > p.PlanReach { return }
	laid := []int{}
	defer func() {
		for _ , edge := range laid { state.Board.Edges[ edge ].lift() }
	}()
	for length < need {
		best , pick , ship := length , -1 , false
		try := func( spots []int , kind string ) {
			for _ , spot := range spots {
				edge := &state.Board.Edges[ spot ]
				edge.lay( seat , kind )
				if got := state.roadLength( seat ); got > best { best , pick , ship = got , spot , kind == KindShip }
				edge.lift()
			}
		}
		if player.Roads > len( laid ) && state.freeKind( RebuildRoad ) { try( state.roadSpots( seat , -1 ) , KindRoad ) }
		if state.mode() != nil && player.Ships > len( laid ) && state.freeKind( RebuildShip ) { try( state.shipSpots( seat , -1 ) , KindShip ) }
		if pick < 0 {
			way.edge = -1
			return
		}
		kind := KindRoad
		if ship { kind = KindShip }
		state.Board.Edges[ pick ].lay( seat , kind )
		laid = append( laid , pick )
		length = best
		if way.edge < 0 { way = route{ target: -1 , edge: pick , ship: ship } }
	}
	more = len( laid )
	way.length = more
	return
}

// ---- what a hand is worth -------------------------------------------------------

// botScale is a seat's plans with its income and rates, for asking what one
// hand after another would be worth to it.
type botScale struct {
	plans    []botPlan
	income   [ NumCards ]float64
	rates    Res
	patience float64
	second   float64
}

func ( state *State ) scale( p *BotProfile , seat int ) ( scale botScale ) {
	scale = botScale{ plans: append( state.weighed( p , seat ) , state.extraPlans( p , seat )... ) , income: state.botIncome( seat ) , rates: state.Rates( seat ) ,
		patience: float64( p.PlanPatience ) / 10 , second: float64( p.PlanSecond ) / 100 }
	return
}

// of is what hand is worth: the best plan's worth per round of waiting, a part
// of the next one's from what is left over, and a little for every card.
func ( scale botScale ) of( hand Res ) ( value float64 ) {
	best , pick := 0.0 , -1
	for i , plan := range scale.plans {
		if score := plan.worth / ( botWait( hand , plan.full , scale.income , scale.rates ) + scale.patience ); score > best { best , pick = score , i }
	}
	value = best + float64( hand.Total() ) * 0.05
	if pick < 0 || scale.second == 0 { return }
	left , next := botSpend( hand , scale.plans[ pick ].full , scale.rates ) , 0.0
	for i , plan := range scale.plans {
		if i == pick { continue }
		next = max( next , plan.worth / ( botWait( left , plan.full , scale.income , scale.rates ) + scale.patience ) )
	}
	value += next * scale.second
	return
}

// planning is whether a bot weighs its builds here. On Corsair Coast points
// and knights race each other and the fixed order did as well in the arena
// (theory/02-seafarers.md).
func ( state *State ) planning( p *BotProfile ) ( result bool ) {
	result = p.Plan && state.mode() != corsairsMode
	return
}

// weighs is whether a bot judges cards by what its hand is worth.
func ( state *State ) weighs( p *BotProfile ) ( result bool ) {
	result = state.planning( p ) && p.PlanHands
	return
}

// leastLoss is count cards whose loss costs seat's plans least, one at a time.
func ( state *State ) leastLoss( p *BotProfile , seat int , count int ) ( give Res ) {
	hand , scale := state.Players[ seat ].Hand , state.scale( p , seat )
	for ; count > 0; count-- {
		pick , best := -1 , 0.0
		for r := range hand {
			if hand[ r ] == 0 { continue }
			hand[ r ]--
			value := scale.of( hand ) + float64( hand[ r ] ) * 0.001
			hand[ r ]++
			if pick < 0 || value > best { pick , best = r , value }
		}
		if pick < 0 { return }
		hand[ pick ]--
		give[ pick ]++
	}
	return
}

// bestPair is the two resources from the bank that do most for seat, and how
// much they add to what its hand is worth.
func ( state *State ) bestPair( p *BotProfile , seat int ) ( one int , two int , ok bool ) {
	hand , scale , best := state.Players[ seat ].Hand , state.scale( p , seat ) , 0.0
	for a := 0; a < NumResources; a++ {
		for b := a; b < NumResources; b++ {
			hand[ a ]++
			hand[ b ]++
			enough := state.Bank[ a ] > 0 && state.Bank[ b ] > 0 && ( a != b || state.Bank[ a ] > 1 )
			if value := scale.of( hand ); enough && value > best { best , one , two , ok = value , a , b , true }
			hand[ a ]--
			hand[ b ]--
		}
	}
	return
}

// bestMonopoly is the resource worth most to seat to take from everyone, with
// how many cards it expects: each rival's hand shared out by what they make,
// which anyone can work out from the board.
func ( state *State ) bestMonopoly( p *BotProfile , seat int ) ( resource int , cards float64 ) {
	hand , scale , best := state.Players[ seat ].Hand , state.scale( p , seat ) , 0.0
	expect := [ NumResources ]float64{}
	for other := range state.Players {
		if other == seat { continue }
		made := state.production( other )
		total := float64( made.resources() ) + NumResources
		for r := range expect { expect[ r ] += float64( state.Players[ other ].Hand.Total() ) * ( float64( made[ r ] ) + 1 ) / total }
	}
	for r , count := range expect {
		got := hand
		got[ r ] += int( count + 0.5 )
		if value := scale.of( got ); value > best { best , resource , cards = value , r , count }
	}
	return
}
