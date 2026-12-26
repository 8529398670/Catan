package engine

import (
	rand "math/rand/v2"
)

// Traders & Barbarians, the table variants (docs/spec/04, T-4).
//
// Harbor masters (option Ports, T-4.2) is an award worth 2 points for the
// most points standing on harbor corners. The event deck (option Events,
// T-4.3) draws a card in place of rolling the dice: the card says the number
// that produces and may carry an event first. Its earthquake damages roads
// (T-4.3.1), which then block building until they are repaired.
//
// The ids here are our own; docs/spec/04 gives each card's rule.

const (
	// PortsMin is the fewest harbor points that take the award, and
	// PortsWorth what it is worth. PortsPoints is how much further a game
	// with it is usually played.
	PortsMin    = 3
	PortsWorth  = 2
	PortsPoints = 1
)

// Kinds of event card, with the number each produces on in eventCards.
const (
	EventRaid      = "raid"       // a 7 (Robber Attacks)
	EventFever     = "fever"      // cities yield one card this turn (Epidemic)
	EventQuake     = "quake"      // everyone damages a road (Earthquake)
	EventNeighbors = "neighbors"  // everyone passes a card to the left (Good Neighbors)
	EventJoust     = "joust"      // most knights played take a card (Tournament)
	EventTradeWind = "trade_wind" // longest road robs anybody (Trade Advantage)
	EventCalm      = "calm"       // most harbor buildings take a card (Calm Seas)
	EventRetreat   = "retreat"    // the bandit goes back to the desert (Robber Flees)
	EventHelp      = "help"       // the leaders each give a card down (Helpful Neighbor)
	EventFeud      = "feud"       // largest army robs anybody (Conflict)
	EventPlenty    = "plenty"     // everyone takes a card (Plentiful Year)
	EventFair      = "fair"       // nothing happens (A Beautiful Day)
	EventNewYear   = "new_year"   // the deck is built again
)

// EventCard is one card of the event deck: what happens, then the number
// that produces.
type EventCard struct {
	Kind   string `json:"kind"`
	Number int    `json:"number"`
}

// eventCards is the deck without its new year card (T-4.3): together the
// numbers are the spread of two dice.
var eventCards = func() ( cards []EventCard ) {
	add := func( kind string , numbers ...int ) {
		for _ , number := range numbers { cards = append( cards , EventCard{ Kind: kind , Number: number } ) }
	}
	add( EventRaid , 7 , 7 , 7 , 7 , 7 , 7 )
	add( EventFever , 6 , 8 )
	add( EventQuake , 6 )
	add( EventNeighbors , 6 )
	add( EventJoust , 5 )
	add( EventTradeWind , 5 )
	add( EventCalm , 9 , 12 )
	add( EventRetreat , 4 , 4 )
	add( EventHelp , 10 , 11 )
	add( EventFeud , 3 )
	add( EventPlenty , 2 )
	add( EventFair , 3 , 4 , 5 , 5 , 6 , 6 , 8 , 8 , 8 , 8 , 9 , 9 , 9 , 10 , 10 , 11 )
	return
}()

// eventsBuried is how many cards lie under the new year card, never drawn.
const eventsBuried = 5

// Events is the table's side of the event deck. Deck is drawn from the
// front; Card is the one drawn this turn. Gifts are cards handed over by an
// event, held aside until everyone has chosen theirs.
type Events struct {
	Deck  []EventCard `json:"deck"`
	Card  *EventCard  `json:"card,omitempty"`
	Gifts []Handover      `json:"gifts,omitempty"`
}

// Handover is cards on their way from one seat to another.
type Handover struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Cards Res `json:"cards"`
}

// EventsView is what everyone sees of the deck: the card drawn this turn and
// how many are left above the new year card.
type EventsView struct {
	Card *EventCard `json:"card,omitempty"`
	Left int        `json:"left"`
}

// Kinds of choice an event puts to a player.
const (
	ChoiceQuake  = "quake"  // edge: the road of yours that is damaged
	ChoicePass   = "pass"   // give: one card for the seat on your left
	ChoiceHelp   = "help"   // give and target: one card for a seat behind you
	ChoiceRob    = "rob"    // target: whom to take a card from at random
	ChoiceBounty = "bounty" // want: Count cards from the bank
)

// StepGifts hands over the cards an event set aside.
const StepGifts = "gifts"

// ActRepairRoad mends a damaged road of the actor's.
const ActRepairRoad = "repair_road"

// CostRepair is what mending a damaged road takes.
var CostRepair = Res{ 1 , 1 , 0 , 0 , 0 }

// ---- harbor masters ----------------------------------------------------------

// portPoints is the points seat's buildings on harbor corners are worth.
func ( state *State ) portPoints( seat int ) ( points int ) {
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner != seat || vertex.Harbor < 0 || state.fallen( i ) { continue }
		points++
		if vertex.City { points++ }
	}
	return
}

// updatePorts moves the award like the longest road (T-4.2): the holder
// keeps it on a tie, and a holder passed by two at once loses it to nobody.
func ( state *State ) updatePorts() {
	if !state.Options.Ports { return }
	most := 0
	counts := make( []int , len( state.Players ) )
	for seat := range state.Players {
		counts[ seat ] = state.portPoints( seat )
		most = max( most , counts[ seat ] )
	}
	holder := state.PortsHolder
	if holder >= 0 && counts[ holder ] == most && most >= PortsMin { return }
	leaders := []int{}
	for seat , count := range counts {
		if count == most { leaders = append( leaders , seat ) }
	}
	next := -1
	if most >= PortsMin && len( leaders ) == 1 { next = leaders[ 0 ] }
	if next == holder { return }
	state.PortsHolder = next
	state.log( next , "ports" , map[ string ]any{ "points": most , "from": holder } )
}

// ---- the event deck ----------------------------------------------------------

// eventDeck is a fresh deck: shuffled, with the new year card above the last
// few, which are never drawn.
func eventDeck( rng *rand.Rand ) ( deck []EventCard ) {
	cards := append( []EventCard{} , eventCards... )
	rng.Shuffle( len( cards ) , func( i int , j int ) { cards[ i ] , cards[ j ] = cards[ j ] , cards[ i ] } )
	deck = append( deck , cards[ eventsBuried: ]... )
	deck = append( deck , EventCard{ Kind: EventNewYear } )
	deck = append( deck , cards[ :eventsBuried ]... )
	return
}

// drawEvent turns up the next card in place of a roll. The new year card
// builds the deck again and the card under it is drawn instead.
func ( state *State ) drawEvent( rng *rand.Rand ) ( card EventCard ) {
	events := state.Events
	for {
		if len( events.Deck ) == 0 { events.Deck = eventDeck( rng ) }
		card = events.Deck[ 0 ]
		events.Deck = append( []EventCard{} , events.Deck[ 1: ]... )
		if card.Kind != EventNewYear { break }
		events.Deck = eventDeck( rng )
		state.log( -1 , "new_year" , nil )
	}
	// Explorers & Pirates reads the numbers alone (X-25).
	if state.explorers() && card.Kind != EventRaid { card.Kind = EventFair }
	events.Card = &card
	return
}

// diceFor is a pair of dice that add up to sum, for the page to show.
func diceFor( rng *rand.Rand , sum int ) ( dice [ 2 ]int ) {
	low , high := max( 1 , sum - 6 ) , min( 6 , sum - 1 )
	dice[ 0 ] = low + rng.IntN( high - low + 1 )
	dice[ 1 ] = sum - dice[ 0 ]
	return
}

// event is the kind of card drawn this turn, or "".
func ( state *State ) event() ( kind string ) {
	if state.Events != nil && state.Events.Card != nil { kind = state.Events.Card.Kind }
	return
}

// eventsView is the deck as everyone sees it, nil without one.
func ( state *State ) eventsView() ( view *EventsView ) {
	if state.Events == nil { return }
	view = &EventsView{ Card: state.Events.Card }
	for _ , card := range state.Events.Deck {
		if card.Kind == EventNewYear { break }
		view.Left++
	}
	return
}

// drawnEvent is StepCard: what the card does before the number produces.
func ( state *State ) drawnEvent( rng *rand.Rand ) {
	kind := state.event()
	count := len( state.Players )
	switch kind {
	case EventQuake:
		for seat := range state.Players {
			spots := state.sound( seat )
			switch len( spots ) {
			case 0:
			case 1: state.damage( seat , spots[ 0 ] )
			default: state.ask( Choice{ Kind: ChoiceQuake , Seat: seat , Spots: spots } )
			}
		}
	case EventNeighbors:
		for seat , player := range state.Players {
			if player.Hand.resources() > 0 { state.ask( Choice{ Kind: ChoicePass , Seat: seat , Count: 1 , Other: ( seat + 1 ) % count } ) }
		}
		state.queue( StepGifts )
	case EventJoust:
		state.bounty( state.mostOf( func( seat int ) int { return state.Players[ seat ].Knights } ) )
	case EventCalm:
		state.bounty( state.mostOf( state.harborBuildings ) )
	case EventPlenty:
		all := []int{}
		for seat := range state.Players { all = append( all , seat ) }
		state.bounty( all )
	case EventTradeWind:
		state.robAnyone( state.LongestRoad )
	case EventFeud:
		// Barbarian Attack: whoever alone has the most knights standing (T-4.3.1).
		if state.siege() {
			if leaders := state.mostOf( state.knightsOnBoard ); len( leaders ) == 1 { state.robAnyone( leaders[ 0 ] ) }
			return
		}
		robber := state.LargestArmy
		if robber < 0 {
			if leaders := state.mostOf( func( seat int ) int { return state.Players[ seat ].Knights } ); len( leaders ) == 1 { robber = leaders[ 0 ] }
		}
		state.robAnyone( robber )
	case EventRetreat:
		// Barbarian Attack and Traders & Barbarians have no bandit to flee
		// (T-4.3.1).
		if !state.bandit() { return }
		// With no desert (Rivers of Catan) the bandit leaves the island (T-8.6).
		to := -1
		for hex , tile := range state.Board.Hexes {
			if tile.Terrain == Desert {
				to = hex
				break
			}
		}
		if state.Board.Robber != to || state.Board.Berth > 0 {
			state.standBandit( to )
			state.log( -1 , "bandit_retreats" , map[ string ]any{ "hex": to } )
		}
	case EventHelp:
		points := make( []int , count )
		most := 0
		for seat := range state.Players {
			points[ seat ] = state.Points( seat , true )
			most = max( most , points[ seat ] )
		}
		behind := []int{}
		for seat := range state.Players {
			if points[ seat ] < most { behind = append( behind , seat ) }
		}
		if len( behind ) == 0 { return }
		for seat , player := range state.Players {
			if points[ seat ] == most && player.Hand.resources() > 0 { state.ask( Choice{ Kind: ChoiceHelp , Seat: seat , Count: 1 , Spots: behind } ) }
		}
		state.queue( StepGifts )
	}
}

// mostOf is the seats with the highest count, when it is 1 or more.
func ( state *State ) mostOf( count func( seat int ) int ) ( seats []int ) {
	most := 1
	for seat := range state.Players { most = max( most , count( seat ) ) }
	for seat := range state.Players {
		if count( seat ) == most { seats = append( seats , seat ) }
	}
	return
}

// harborBuildings is how many of seat's buildings stand on harbor corners.
func ( state *State ) harborBuildings( seat int ) ( count int ) {
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Harbor >= 0 && !state.fallen( i ) { count++ }
	}
	return
}

// bounty lets each of these seats take a card of their choice from the bank.
func ( state *State ) bounty( seats []int ) {
	for _ , seat := range seats { state.owe( seat , ChoiceBounty , 1 ) }
}

// robAnyone lets robber take a card at random from any rival who has one.
func ( state *State ) robAnyone( robber int ) {
	if robber < 0 { return }
	targets := state.rivals( robber , func( rival int ) bool { return state.Players[ rival ].Hand.Total() > 0 } )
	if len( targets ) > 0 { state.ask( Choice{ Kind: ChoiceRob , Seat: robber , Spots: targets } ) }
}

// handGifts is StepGifts: the cards an event set aside reach their new owners.
func ( state *State ) handGifts() {
	if state.Events == nil { return }
	for _ , gift := range state.Events.Gifts {
		state.Players[ gift.To ].Hand = state.Players[ gift.To ].Hand.Plus( gift.Cards )
		entry := state.log( gift.From , "gift" , map[ string ]any{ "target": gift.To , "count": gift.Cards.Total() } )
		entry.Private = map[ string ]any{ "cards": gift.Cards }
		entry.Only = []int{ gift.From , gift.To }
	}
	state.Events.Gifts = nil
}

// setAside takes one card out of seat's hand for to, until StepGifts.
func ( state *State ) setAside( seat int , to int , give Res ) ( err error ) {
	if !give.valid() || give.Total() != 1 || give.resources() != 1 || !state.Players[ seat ].Hand.Has( give ) {
		err = refuse( "choose one card from your hand" )
		return
	}
	state.Players[ seat ].Hand = state.Players[ seat ].Hand.Minus( give )
	state.Events.Gifts = append( state.Events.Gifts , Handover{ From: seat , To: to , Cards: give } )
	return
}

// chooseTraders answers a choice an event put to seat; handled is false for
// a kind that is not this file's.
func ( state *State ) chooseTraders( rng *rand.Rand , choice Choice , action Action ) ( handled bool , err error ) {
	seat := choice.Seat
	handled = true
	switch choice.Kind {
	case ChoiceQuake:
		if !has( choice.Spots , action.Edge ) {
			err = refuse( "choose one of your roads" )
			return
		}
		state.damage( seat , action.Edge )
	case ChoicePass:
		err = state.setAside( seat , choice.Other , action.Give )
	case ChoiceHelp:
		if !has( choice.Spots , action.Target ) {
			err = refuse( "choose a player behind you" )
			return
		}
		err = state.setAside( seat , action.Target , action.Give )
	case ChoiceRob:
		if !has( choice.Spots , action.Target ) || state.Players[ action.Target ].Hand.Total() == 0 {
			err = refuse( "choose a player with cards" )
			return
		}
		state.takeRandom( rng , seat , action.Target )
	case ChoiceBounty:
		err = state.takeGold( seat , choice.Count , action.Want )
	default:
		handled = false
	}
	return
}

// ---- the earthquake ----------------------------------------------------------

// sound is seat's roads that are not damaged.
func ( state *State ) sound( seat int ) ( edges []int ) {
	for i , edge := range state.Board.Edges {
		if edge.Owner == seat && edge.Kind == KindRoad && !edge.Damaged { edges = append( edges , i ) }
	}
	return
}

// damage turns one of seat's roads aside (T-4.3.1).
func ( state *State ) damage( seat int , edge int ) {
	state.Board.Edges[ edge ].Damaged = true
	state.log( seat , "road_damaged" , map[ string ]any{ "edge": edge } )
}

// damaged is seat's roads waiting to be mended.
func ( state *State ) damaged( seat int ) ( edges []int ) {
	edges = []int{}
	for i , edge := range state.Board.Edges {
		if edge.Owner == seat && edge.Damaged { edges = append( edges , i ) }
	}
	return
}

// cracked is whether seat has a damaged road, which stops their road building.
func ( state *State ) cracked( seat int ) ( result bool ) {
	for _ , edge := range state.Board.Edges {
		if edge.Owner == seat && edge.Damaged { return true }
	}
	return
}

// freeRepair is whether seat may mend a road in place of building one of a
// Road Building card's. The road a Diplomacy card gives back must be built.
func ( state *State ) freeRepair( seat int ) ( result bool ) {
	result = ( state.Cities == nil || state.Cities.Rebuild == "" ) && state.cracked( seat )
	return
}

// repairRoad mends one of seat's damaged roads, for its price or as one of the
// roads of a Road Building card.
func ( state *State ) repairRoad( seat int , edge int ) ( err error ) {
	free := state.Phase == PhaseRoadBuilding && state.freeRepair( seat )
	if !free {
		if err = state.mainPhase(); err != nil { return }
	}
	if !has( state.damaged( seat ) , edge ) {
		err = refuse( "choose one of your damaged roads" )
		return
	}
	if !free {
		if err = state.pay( seat , CostRepair ); err != nil { return }
	}
	state.Board.Edges[ edge ].Damaged = false
	state.log( seat , "repair_road" , map[ string ]any{ "edge": edge } )
	if free { state.spendFree( seat ) }
	return
}

// ---- computer players --------------------------------------------------------

// anyTraders fills in an answer to an event's choice that is always allowed;
// false for a kind that is not this file's.
func ( state *State ) anyTraders( choice Choice , action *Action ) ( handled bool ) {
	handled = true
	one := func( hand Res ) ( give Res ) {
		for r := 0; r < NumResources; r++ {
			if hand[ r ] > 0 {
				give[ r ] = 1
				return
			}
		}
		return
	}
	switch choice.Kind {
	case ChoiceQuake:
		action.Edge = first( choice.Spots )
	case ChoicePass:
		action.Give = one( state.Players[ choice.Seat ].Hand )
	case ChoiceHelp:
		action.Give = one( state.Players[ choice.Seat ].Hand )
		action.Target = first( choice.Spots )
	case ChoiceRob:
		action.Target = first( choice.Spots )
	case ChoiceBounty:
		action.Want = state.botGold( Res{} , choice.Count )
	default:
		handled = false
	}
	return
}

// botTradersChoice betters anyTraders for a computer player: it damages a
// road at the end of a line, gives away what it needs least, helps the
// weakest and robs the strongest.
func ( state *State ) botTradersChoice( p *BotProfile , choice Choice , action *Action ) ( handled bool ) {
	seat := choice.Seat
	if handled = state.anyTraders( choice , action ); !handled { return }
	switch choice.Kind {
	case ChoiceQuake:
		best := -1
		for _ , edge := range choice.Spots {
			// A road that joins fewer of our own pieces matters less.
			value := 0
			for _ , end := range []int{ state.Board.Edges[ edge ].A , state.Board.Edges[ edge ].B } {
				if state.Board.Vertices[ end ].Owner == seat { value += 10 }
				for _ , next := range state.Board.Vertices[ end ].Edges {
					if next != edge && state.Board.Edges[ next ].Owner == seat { value++ }
				}
			}
			if best < 0 || value < best { best , action.Edge = value , edge }
		}
	case ChoicePass , ChoiceHelp:
		action.Give = state.botSpare( p , seat , 1 )
		if choice.Kind == ChoiceHelp {
			least := -1
			for _ , target := range choice.Spots {
				if value := state.threat( p , target ); least < 0 || value < least { least , action.Target = value , target }
			}
		}
	case ChoiceRob:
		best := -1
		for _ , target := range choice.Spots {
			if value := state.threat( p , target ) * 10 + state.Players[ target ].Hand.Total(); value > best { best , action.Target = value , target }
		}
	case ChoiceBounty:
		action.Want = state.botGold( state.botNeed( p , seat ) , choice.Count )
	}
	return
}

// botRepair mends a damaged road when it can, before anything else is built.
func ( state *State ) botRepair( seat int ) ( action Action , ok bool ) {
	edges := state.damaged( seat )
	if len( edges ) == 0 || !state.Players[ seat ].Hand.Has( CostRepair ) { return }
	action , ok = Action{ Type: ActRepairRoad , Edge: edges[ 0 ] } , true
	return
}
