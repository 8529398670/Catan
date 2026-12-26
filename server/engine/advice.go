package engine

import (
	json "encoding/json"
	reflect "reflect"
	sort "sort"
)

// Advice for a person: what a computer player would do in their seat, and why,
// as data an agent can put into words. It is worked out on a copy in which the
// rivals' cards are not looked at, so it gives away nothing the seat cannot see
// (advice_test.go holds it to that).

// Advice is one suggestion. Move is ready to send, with nothing left in Needs;
// without Args the advice is to save up for the goal. Goal is the kind of move
// it works toward (an Act constant), "" for none, with its corner and side, -1
// for none, and the track of an improvement.
type Advice struct {
	Move    Move
	Goal    string
	Vertex  int
	Edge    int
	Track   string
	Reasons []Reason
}

// Reason is one fact behind an advice. What N, Cards and the places mean is said
// beside each kind; places are -1 where there is none.
type Reason struct {
	Kind   string
	N      float64
	Cards  Res
	Hex    int
	Vertex int
	Edge   int
}

const (
	// ReasonPoints: worth N points at once.
	ReasonPoints = "points"
	// ReasonDots: makes N dots, by resource in Cards, at Vertex.
	ReasonDots = "dots"
	// ReasonNew: brings resources the seat makes none of, 1 each in Cards.
	ReasonNew = "new_resource"
	// ReasonHarbor: a harbor at Vertex that trades N for 1; Cards has a 1 for its
	// resource, nothing for any resource.
	ReasonHarbor = "harbor"
	// ReasonLeads: N pieces from a spot worth building on at Vertex.
	ReasonLeads = "leads_to"
	// ReasonRoute: N pieces from taking the longest road.
	ReasonRoute = "longest_road"
	// ReasonArmy: N knights from taking the largest army.
	ReasonArmy = "largest_army"
	// ReasonMetropolis: N improvements from a metropolis.
	ReasonMetropolis = "metropolis"
	// ReasonFleet: the barbarian fleet lands in N steps.
	ReasonFleet = "fleet"
	// ReasonReady: the hand pays for it now.
	ReasonReady = "ready"
	// ReasonShort: Cards are missing.
	ReasonShort = "short"
	// ReasonWait: about N rounds until the seat can pay for it, bank trades
	// included, with everything on the way.
	ReasonWait = "wait"
	// ReasonFar: in place of ReasonWait, what the seat makes will not pay for it.
	ReasonFar = "far_off"
	// ReasonSave: the hand pays for it, but the first advice is worth saving for.
	ReasonSave = "save"
	// ReasonGets: brings Cards, or a coin when they are none.
	ReasonGets = "gets"
	// ReasonLimit: the hand is N cards over what a 7 leaves alone.
	ReasonLimit = "hand_limit"
	// ReasonBlocks: takes N dots from rivals at Hex.
	ReasonBlocks = "blocks"
	// ReasonFrees: takes the bandit off Hex, where the seat has a building.
	ReasonFrees = "frees"
	// ReasonRival: aimed at the player in seat N.
	ReasonRival = "rival"
	// ReasonLeader: the player in seat N is too close to winning to be helped.
	ReasonLeader = "leader"
	// ReasonPoor: the trade does nothing for the seat's plans.
	ReasonPoor = "poor_trade"
	// ReasonKeeps: gives up the cards the seat's plans miss least.
	ReasonKeeps = "keeps_plans"
	// ReasonAnswers: an offer of the seat's own still waits for answers.
	ReasonAnswers = "answers"
)

// ReasonKinds is every kind of reason there is.
var ReasonKinds = []string{
	ReasonPoints , ReasonDots , ReasonNew , ReasonHarbor , ReasonLeads , ReasonRoute , ReasonArmy , ReasonMetropolis , ReasonFleet , ReasonReady , ReasonShort ,
	ReasonWait , ReasonFar , ReasonSave , ReasonGets , ReasonLimit , ReasonBlocks , ReasonFrees , ReasonRival , ReasonLeader , ReasonPoor , ReasonKeeps , ReasonAnswers ,
}

// Advice is up to limit suggestions for seat, the best first, and none when the
// game does not wait for it. The state is left alone.
func ( state *State ) Advice( seat int , limit int ) ( advice []Advice ) {
	if seat < 0 || seat >= len( state.Players ) || limit <= 0 { return }
	view := state.ViewFor( seat )
	if !view.MustAct() { return }
	known , err := state.known( seat )
	if err != nil { return }
	adviser := &adviser{ state: known , p: &DefaultBot , seat: seat , moves: view.Moves() }
	advice = adviser.advise()
	if len( advice ) > limit { advice = advice[ :limit ] }
	return
}

// known is a copy of the state for working out advice: the rivals count as people
// who want to be asked, so that no offer depends on what they hold.
func ( state *State ) known( seat int ) ( known *State , err error ) {
	raw , err := json.Marshal( state )
	if err != nil { return }
	known = &State{}
	if err = json.Unmarshal( raw , known ); err != nil { return }
	known.AskAnyway = make( []bool , len( known.Players ) )
	for other := range known.Players {
		known.AskAnyway[ other ] = true
		known.Players[ other ].Bot , known.Players[ other ].Auto = false , false
	}
	return
}

type adviser struct {
	state *State
	p     *BotProfile
	seat  int
	moves []Move
}

func ( a *adviser ) advise() ( advice []Advice ) {
	state := a.state
	profiles := make( []*BotProfile , len( state.Players ) )
	profiles[ a.seat ] = a.p
	seat , action , ok := BotNextWith( state , profiles )
	if !ok {
		if state.offerWaits( profiles ) { advice = []Advice{ a.plain( Move{} , reason( ReasonAnswers ) ) } }
		return
	}
	if seat != a.seat { return }
	if move , found := a.find( action ); found { advice = append( advice , a.explain( action , move ) ) }
	switch {
	case state.Phase == PhaseSetupSettlement && !state.pirateSetup():
		advice = a.others( advice , a.starts() )
	case state.Phase == PhaseRobber && action.Type == ActMoveRobber && action.Ground == 0:
		advice = a.others( advice , a.blocks() )
	case state.Phase == PhaseMain && state.Trade == nil && !state.marching():
		advice = a.others( advice , a.builds( advice ) )
	}
	return
}

// find is the entry of the seat's moves that is this action, its open fields
// filled in.
func ( a *adviser ) find( action Action ) ( move Move , found bool ) {
	fields := func( from any ) ( result map[ string ]any ) {
		result = map[ string ]any{}
		if raw , err := json.Marshal( from ); err == nil { json.Unmarshal( raw , &result ) }
		return
	}
	sent := fields( action )
	for _ , one := range a.moves {
		if one.Args[ "type" ] != action.Type { continue }
		same := true
		for name , value := range fields( one.Args ) {
			if name != "choice" && !reflect.DeepEqual( sent[ name ] , value ) { same = false }
		}
		if !same || ( found && len( one.Needs ) >= len( move.Needs ) ) { continue }
		move , found = one , true
	}
	if !found { return }
	args := map[ string ]any{}
	for name , value := range move.Args { args[ name ] = value }
	for _ , name := range move.Needs {
		switch name {
		case "give": args[ name ] = action.Give
		case "want": args[ name ] = action.Want
		case "edge": args[ name ] = action.Edge
		case "dice": args[ name ] = action.Dice
		default: found = false
		}
	}
	// A counter-offer or an offer may name gold; no computer player does.
	move.Args , move.Needs , move.Places = args , nil , nil
	return
}

// others adds more advice, leaving out moves and goals already there.
func ( a *adviser ) others( advice []Advice , more []Advice ) ( result []Advice ) {
	result = advice
	for _ , next := range more {
		known := false
		for _ , one := range result {
			if next.Move.Args != nil && reflect.DeepEqual( next.Move.Args , one.Move.Args ) { known = true }
			if next.Goal != "" && next.Goal == one.Goal && next.Vertex == one.Vertex && next.Edge == one.Edge && next.Track == one.Track { known = true }
		}
		if !known { result = append( result , next ) }
	}
	return
}

func reason( kind string ) ( result Reason ) {
	result = Reason{ Kind: kind , Hex: -1 , Vertex: -1 , Edge: -1 }
	return
}

func figure( kind string , n float64 ) ( result Reason ) {
	result = reason( kind )
	result.N = n
	return
}

func holding( kind string , cards Res ) ( result Reason ) {
	result = reason( kind )
	result.Cards = cards
	return
}

func ( a *adviser ) plain( move Move , reasons ...Reason ) ( advice Advice ) {
	advice = Advice{ Move: move , Vertex: -1 , Edge: -1 , Reasons: reasons }
	return
}

// explain is the reasons for the move a computer player would make.
func ( a *adviser ) explain( action Action , move Move ) ( advice Advice ) {
	state , hand := a.state , a.state.Players[ a.seat ].Hand
	advice = a.plain( move )
	switch action.Type {
	case ActBuildSettlement:
		advice = a.building( move , action.Vertex , false )
		// Nothing is paid for in the setup.
		if state.Phase == PhaseMain { advice.Reasons = append( advice.Reasons , reason( ReasonReady ) ) }
	case ActMoveRobber:
		advice.Reasons = a.blocked( action.Hex )
	case ActSteal:
		advice.Reasons = []Reason{ figure( ReasonRival , float64( action.Target ) ) }
	case ActDiscard:
		advice.Reasons = []Reason{ reason( ReasonKeeps ) }
	case ActRespondTrade:
		trade := state.Trade
		if action.Answer == "accept" {
			advice.Reasons = []Reason{ holding( ReasonGets , trade.Give ) }
		} else if state.nearWin( a.p , trade.From ) {
			advice.Reasons = []Reason{ figure( ReasonLeader , float64( trade.From ) ) }
		} else if hand.Has( trade.Want ) {
			advice.Reasons = []Reason{ reason( ReasonPoor ) }
		} else {
			advice.Reasons = []Reason{ holding( ReasonShort , missing( trade.Want , hand ) ) }
		}
	case ActAcceptTrade:
		advice.Reasons = []Reason{ holding( ReasonGets , move.Trade.Want ) }
	case ActBuildRoad , ActBuildShip:
		if state.Phase == PhaseSetupRoad || state.Phase == PhaseRoadBuilding {
			from := -1
			if state.Phase == PhaseSetupRoad { from = state.SetupVertex }
			if way := state.botRoute( a.p , a.seat , from ); way.edge == action.Edge && way.target >= 0 { advice.Reasons = a.leads( way ) }
			break
		}
		a.toward( &advice , action , Res{} )
	case ActBankTrade , ActOfferTrade:
		a.toward( &advice , action , action.Want )
	case ActBuyResource:
		a.toward( &advice , action , one( Card( action.Resource ) , 1 ) )
	case ActPlayCard:
		advice.Reasons = a.card( action )
	case ActEndTurn:
		a.toward( &advice , action , Res{} )
	default:
		if plan , found := a.planOf( action ); found { advice = a.planned( plan , move , false ) }
	}
	return
}

// card is what playing a development card does for the seat.
func ( a *adviser ) card( action Action ) ( reasons []Reason ) {
	state := a.state
	switch action.Card {
	case Knight:
		if state.commerce() { return }
		if robber := state.Board.Robber; robber >= 0 && state.Board.Hexes[ robber ].pips() > 0 {
			for _ , vertex := range state.Board.Hexes[ robber ].Vertices {
				if state.Board.Vertices[ vertex ].Owner != a.seat { continue }
				free := reason( ReasonFrees )
				free.Hex = robber
				reasons = append( reasons , free )
				break
			}
		}
		if need := state.armyNeed( a.seat ); need > state.Players[ a.seat ].Knights { reasons = append( reasons , figure( ReasonArmy , float64( need - state.Players[ a.seat ].Knights ) ) ) }
	case YearOfPlenty:
		reasons = []Reason{ holding( ReasonGets , one( Card( action.Resource ) , 1 ).Plus( one( Card( action.Resource2 ) , 1 ) ) ) }
	}
	return
}

func missing( cost Res , hand Res ) ( short Res ) {
	for r := range cost { short[ r ] = max( 0 , cost[ r ] - hand[ r ] ) }
	return
}

// plans is everything the seat could work toward, best first.
func ( a *adviser ) plans() ( plans []botPlan ) {
	plans = append( a.state.weighed( a.p , a.seat ) , a.state.extraPlans( a.p , a.seat )... )
	plans = a.state.ranked( a.p , a.seat , plans )
	return
}

func ( a *adviser ) planOf( action Action ) ( plan botPlan , found bool ) {
	for _ , one := range a.plans() {
		if one.goal.action() == action { plan , found = one , true; return }
	}
	return
}

// toward explains a move that is not itself a plan's: a trade that brings cards
// for one, or the end of a turn with one still to save for.
func ( a *adviser ) toward( advice *Advice , action Action , gets Res ) {
	if plan , found := a.planOf( action ); found {
		*advice = a.planned( plan , advice.Move , false )
		return
	}
	hand := a.state.Players[ a.seat ].Hand
	for _ , plan := range a.plans() {
		short := missing( plan.goal.cost , hand )
		serves := gets.Total() == 0
		for r := range gets {
			if gets[ r ] > 0 && short[ r ] > 0 { serves = true }
		}
		if !serves { continue }
		*advice = a.planned( plan , advice.Move , false )
		break
	}
	if gets.Total() > 0 || action.WantGold > 0 { advice.Reasons = append( []Reason{ holding( ReasonGets , gets ) } , advice.Reasons... ) }
}

// builds is the seat's plans as advice: the move where the hand pays for it, and
// to save up where it does not. After an advice to do something else first, one
// the hand pays for is marked as worth holding back.
func ( a *adviser ) builds( first []Advice ) ( advice []Advice ) {
	hand := a.state.Players[ a.seat ].Hand
	saving := len( first ) > 0 && first[ 0 ].Move.Args[ "type" ] == ActEndTurn
	for _ , plan := range a.plans() {
		move := Move{}
		if hand.Has( plan.goal.cost ) {
			found := false
			if move , found = a.find( plan.goal.action() ); !found { continue }
		}
		advice = append( advice , a.planned( plan , move , saving && move.Args != nil ) )
	}
	return
}

// planned is a plan as advice.
func ( a *adviser ) planned( plan botPlan , move Move , saving bool ) ( advice Advice ) {
	state , goal := a.state , plan.goal
	advice = a.plain( move )
	switch goal.kind {
	case ActBuildSettlement: advice = a.building( move , goal.vertex , false )
	case ActBuildCity: advice = a.building( move , goal.vertex , true )
	case ActBuildRoad , ActBuildShip:
		advice.Edge = goal.edge
		if plan.way.length > 0 { advice.Reasons = a.leads( plan.way ) }
	case ActBuildBridge: advice.Edge = goal.edge
	case ActBuyCard:
		if short := state.armyShort( a.seat ); short > 0 { advice.Reasons = []Reason{ figure( ReasonArmy , float64( short ) ) } }
	case ActImprove:
		if steps := state.metropolisSteps( a.seat , goal.track ); steps > 0 { advice.Reasons = []Reason{ figure( ReasonMetropolis , float64( steps ) ) } }
	case ActRecruitKnight , ActPromoteKnight , ActActivateKnight:
		if state.Cities != nil { advice.Vertex , advice.Reasons = goal.vertex , []Reason{ figure( ReasonFleet , float64( state.shipsLeft() ) ) } }
	}
	advice.Goal , advice.Track = goal.kind , goal.track
	hand := state.Players[ a.seat ].Hand
	if short := missing( goal.cost , hand ); short.Total() > 0 {
		advice.Reasons = append( advice.Reasons , holding( ReasonShort , short ) )
	} else if saving {
		advice.Reasons = append( advice.Reasons , reason( ReasonSave ) )
	} else {
		advice.Reasons = append( advice.Reasons , reason( ReasonReady ) )
	}
	if plan.wait >= planHorizon {
		advice.Reasons = append( advice.Reasons , reason( ReasonFar ) )
	} else if plan.wait > 0 {
		advice.Reasons = append( advice.Reasons , figure( ReasonWait , plan.wait ) )
	}
	if over := hand.Total() - state.handLimit( a.seat ); over > 0 { advice.Reasons = append( advice.Reasons , figure( ReasonLimit , float64( over ) ) ) }
	return
}

func ( a *adviser ) leads( way route ) ( reasons []Reason ) {
	if way.target < 0 {
		reasons = []Reason{ figure( ReasonRoute , float64( way.length ) ) }
		return
	}
	to := figure( ReasonLeads , float64( way.length ) )
	to.Vertex = way.target
	reasons = append( []Reason{ to } , a.spot( way.target , false )... )
	return
}

// building is a settlement or a city at vertex.
func ( a *adviser ) building( move Move , vertex int , city bool ) ( advice Advice ) {
	advice = a.plain( move , append( []Reason{ figure( ReasonPoints , 1 ) } , a.spot( vertex , city )... )... )
	advice.Goal , advice.Vertex = ActBuildSettlement , vertex
	if city { advice.Goal = ActBuildCity }
	return
}

// spot is what a corner brings: its dots, resources the seat lacks and its
// harbor. A city adds what it makes beyond the settlement under it.
func ( a *adviser ) spot( vertex int , city bool ) ( reasons []Reason ) {
	state , have , made , fresh := a.state , a.state.production( a.seat ) , Res{} , Res{}
	for _ , index := range state.Board.Vertices[ vertex ].Hexes {
		hex := state.Board.Hexes[ index ]
		if state.conquered( index ) { continue }
		yield := state.hexYield( hex.source() , city )
		if city { yield = yield.Minus( state.hexYield( hex.source() , false ) ) }
		for r , count := range yield { made[ r ] += hex.pips() * count }
	}
	if made.Total() > 0 {
		dots := holding( ReasonDots , made )
		dots.N , dots.Vertex = float64( made.Total() ) , vertex
		reasons = append( reasons , dots )
	}
	for r := range made {
		if made[ r ] > 0 && have[ r ] == 0 { fresh[ r ] = 1 }
	}
	if fresh.Total() > 0 { reasons = append( reasons , holding( ReasonNew , fresh ) ) }
	if harbor := state.Board.Vertices[ vertex ].Harbor; harbor >= 0 && !city {
		port := figure( ReasonHarbor , 3 )
		port.Vertex = vertex
		if resource := state.Board.Harbors[ harbor ].Resource; resource >= 0 { port.N , port.Cards = 2 , one( resource , 1 ) }
		reasons = append( reasons , port )
	}
	return
}

// starts is the corners to start on, best first.
func ( a *adviser ) starts() ( advice []Advice ) {
	state := a.state
	scarce , have := state.scarcity( a.p ) , state.production( a.seat )
	spots := state.settlementSpots( a.seat , true )
	worth := map[ int ]int{}
	for _ , spot := range spots { worth[ spot ] = state.spotValue( a.p , a.seat , spot , scarce , have ) + state.seaStart( a.seat , spot ) }
	sort.SliceStable( spots , func( i int , j int ) bool { return worth[ spots[ i ] ] > worth[ spots[ j ] ] } )
	for _ , spot := range spots {
		if move , found := a.find( Action{ Type: ActBuildSettlement , Vertex: spot } ); found { advice = append( advice , a.building( move , spot , false ) ) }
	}
	return
}

// blocks is where else the bandit could go, best first, hurting no one of the
// seat's own.
func ( a *adviser ) blocks() ( advice []Advice ) {
	state := a.state
	spots := state.robberSpots()
	sort.SliceStable( spots , func( i int , j int ) bool { return state.blockValue( a.p , a.seat , spots[ i ] ) > state.blockValue( a.p , a.seat , spots[ j ] ) } )
	for _ , spot := range spots {
		if state.blockValue( a.p , a.seat , spot ) <= 0 { return }
		if move , found := a.find( Action{ Type: ActMoveRobber , Hex: spot } ); found { advice = append( advice , a.plain( move , a.blocked( spot )... ) ) }
	}
	return
}

// blocked is what the bandit on hex takes from the rivals, and from whom most.
func ( a *adviser ) blocked( hex int ) ( reasons []Reason ) {
	if hex < 0 { return }
	state , total , most , worst := a.state , 0 , 0 , -1
	lost := make( []int , len( state.Players ) )
	for _ , index := range state.Board.Hexes[ hex ].Vertices {
		vertex := state.Board.Vertices[ index ]
		if vertex.Owner < 0 || vertex.Owner == a.seat || vertex.Owner >= len( lost ) { continue }
		dots := state.Board.Hexes[ hex ].pips()
		if vertex.City { dots *= 2 }
		total += dots
		lost[ vertex.Owner ] += dots
	}
	for seat , dots := range lost {
		if dots > most { most , worst = dots , seat }
	}
	if total == 0 { return }
	block := figure( ReasonBlocks , float64( total ) )
	block.Hex = hex
	reasons = []Reason{ block , figure( ReasonRival , float64( worst ) ) }
	return
}
