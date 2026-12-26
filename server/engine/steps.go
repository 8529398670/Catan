package engine

import (
	rand "math/rand/v2"
)

// What is left to do before play stands still again, and what players owe the
// table in between.
//
// State.Steps is a queue: each entry is something to carry out (the Step
// constants) or the phase to go back to. While Phase is PhaseSteps the queue
// runs, from the front; it stops when a step sets a phase that waits for
// somebody. Whatever interrupts play goes to the front (interrupt), so
// interruptions nest, and when it is over resume carries on with the rest.
//
// State.Choices is what players must decide before the queue goes on. Several
// seats may owe one at once, and they answer in any order.

const (
	// StepResolve is what the dice do: pay out, or on a 7 the discards and
	// then the bandit.
	StepResolve = "resolve"
	// StepRob moves the bandit after a 7, once nobody owes a discard.
	StepRob     = "rob"
	// Cities & Knights: the event die, before the others count; the start of
	// an action phase; and the end of a turn that waited for something.
	StepEvent   = "event"
	StepActions = "actions"
	StepEndTurn = "end_turn"
	// StepCard is what the event card drawn in place of the dice does
	// (traders.go).
	StepCard    = "card"
	// StepVote asks the next seat for its bid in a Merchant Trains voting
	// round, or counts the votes (trains.go).
	StepVote    = "vote"
)

// Kinds of choice.
const (
	// ChoiceGold is Count cards of the seat's own choosing from the bank.
	ChoiceGold = "gold"
)

// Choice is one thing a seat must decide. ID tells one from the next, so a
// late answer never lands on another choice. The rest is set where the kind
// has it (progress.go): Other is the seat at the other end of it, Spots the
// corners or hexes to pick from, Knight the piece being placed, Track the
// metropolis' track and Resource what is offered.
type Choice struct {
	ID       int          `json:"id"`
	Kind     string       `json:"kind"`
	Seat     int          `json:"seat"`
	Count    int          `json:"count"`
	Other    int          `json:"other"`
	Track    string       `json:"track,omitempty"`
	Resource string       `json:"resource,omitempty"`
	Spots    []int        `json:"spots,omitempty"`
	// Gold is what the seat may pay to answer "pay" instead (X-21).
	Gold     int          `json:"gold,omitempty"`
	Knight   *KnightPiece `json:"knight,omitempty"`
	// Sides is the places open to each neutral color (duel.go).
	Sides    [][]int      `json:"sides,omitempty"`
	// Plain is whether the cards must be resources, no commodities (X-22).
	Plain    bool         `json:"plain,omitempty"`
}

// queue puts steps at the front, in this order.
func ( state *State ) queue( steps ...string ) {
	state.Steps = append( append( []string{} , steps... ) , state.Steps... )
}

// interrupt goes to phase, to come back to the present one afterwards.
func ( state *State ) interrupt( phase string ) {
	if state.Phase != PhaseSteps { state.queue( state.Phase ) }
	state.Phase = phase
}

// resume ends an interruption: the next step follows.
func ( state *State ) resume() { state.Phase = PhaseSteps }

// proceed runs steps until a phase waits for somebody. It ends every move.
func ( state *State ) proceed( rng *rand.Rand ) {
	for state.Phase != PhaseFinished {
		if state.Phase != PhaseChoice { state.openChoices() }
		if state.Phase != PhaseSteps { return }
		if len( state.Steps ) == 0 {
			// A game saved in the middle of something before steps existed.
			state.Phase = PhaseMain
			if !state.Rolled && !state.Paired { state.Phase = PhaseRoll }
			return
		}
		step := state.Steps[ 0 ]
		state.Steps = append( []string{} , state.Steps[ 1: ]... )
		switch step {
		case StepResolve:
			state.resolveRoll( rng )
		case StepRob:
			state.startRobbing( rng )
		case StepEvent:
			state.resolveEvent()
		case StepActions:
			state.beginActions()
		case StepEndTurn:
			// The progress cards over the limit went first: a wagon may
			// still be waiting for its vote (X-19).
			if !state.startVote() { state.passTurn() }
		case StepCard:
			state.drawnEvent( rng )
		case StepGifts:
			state.handGifts()
		case StepVote:
			state.nextBid()
		case StepLanding:
			state.landing( rng )
		case StepFound:
			state.playFound( rng )
		case StepIncursion:
			state.incursion( rng )
		default:
			state.Phase = step
		}
	}
}

// ---- choices -----------------------------------------------------------------

// owe adds count to what seat must choose of this kind.
func ( state *State ) owe( seat int , kind string , count int ) {
	for i := range state.Choices {
		choice := &state.Choices[ i ]
		if choice.Seat == seat && choice.Kind == kind {
			choice.Count += count
			return
		}
	}
	state.ChoiceSeq++
	state.Choices = append( state.Choices , Choice{ ID: state.ChoiceSeq , Kind: kind , Seat: seat , Count: count } )
}

// choiceOf is the choice seat has to make next, nil for none.
func ( state *State ) choiceOf( seat int ) ( choice *Choice ) {
	for i := range state.Choices {
		if state.Choices[ i ].Seat == seat {
			choice = &state.Choices[ i ]
			return
		}
	}
	return
}

// openChoices stops play while anybody has a choice to make.
func ( state *State ) openChoices() {
	if len( state.Choices ) == 0 { return }
	state.trimGold()
	state.trimDraws()
	if len( state.Choices ) > 0 { state.interrupt( PhaseChoice ) }
}

// fromBank is a choice of resources the bank pays.
func ( choice Choice ) fromBank() ( result bool ) {
	result = choice.Kind == ChoiceGold || choice.Kind == ChoiceScience || choice.Kind == ChoiceBounty
	return
}

// trimDraws drops the draws owed when every progress deck is empty.
func ( state *State ) trimDraws() {
	if state.Cities == nil || len( state.decksLeft() ) > 0 { return }
	kept := []Choice{}
	for _ , choice := range state.Choices {
		if choice.Kind != ChoiceDraw { kept = append( kept , choice ) }
	}
	state.Choices = kept
}

// trimGold keeps the picks owed to what the bank can still pay, the actor
// counted first (S-4.1). An empty bank pays nobody.
func ( state *State ) trimGold() {
	left := state.Bank.resources()
	for i := range state.Players {
		seat := ( state.Actor + i ) % len( state.Players )
		for j := range state.Choices {
			choice := &state.Choices[ j ]
			if choice.Seat != seat || !choice.fromBank() { continue }
			choice.Count = min( choice.Count , left )
			left -= choice.Count
		}
	}
	kept := []Choice{}
	for _ , choice := range state.Choices {
		if !choice.fromBank() || choice.Count > 0 { kept = append( kept , choice ) }
	}
	state.Choices = kept
}

// choose answers one of seat's choices: the one action names, or its next.
func ( state *State ) choose( rng *rand.Rand , seat int , action Action ) ( err error ) {
	index := -1
	if state.Phase == PhaseChoice {
		for i , choice := range state.Choices {
			if choice.Seat == seat && ( action.Choice == 0 || action.Choice == choice.ID ) {
				index = i
				break
			}
		}
	}
	if index < 0 {
		err = refuse( "you have nothing to choose" )
		return
	}
	choice := state.Choices[ index ]
	switch choice.Kind {
	case ChoiceGold:
		err = state.takeGold( seat , choice.Count , action.Want )
	default:
		var handled bool
		if handled , err = state.chooseExplorers( rng , choice , action ); handled { break }
		if handled , err = state.chooseDuel( choice , action ); handled { break }
		if handled , err = state.chooseTrains( choice , action ); handled { break }
		if handled , err = state.chooseSiege( choice , action ); handled { break }
		if handled , err = state.chooseUltimate( choice , action ); handled { break }
		if handled , err = state.choosePair( choice , action ); handled { break }
		if handled , err = state.chooseCommerce( rng , choice , action ); handled { break }
		if handled , err = state.chooseTraders( rng , choice , action ); !handled { err = state.chooseCities( choice , action ) }
	}
	if err != nil { return }
	state.Choices = append( append( []Choice{} , state.Choices[ :index ]... ) , state.Choices[ index + 1: ]... )
	if len( state.Choices ) == 0 { state.resume() }
	return
}

// anyChoice is an answer to choice that is always allowed.
func ( state *State ) anyChoice( choice Choice ) ( action Action ) {
	action = Action{ Type: ActChoose , Choice: choice.ID }
	switch choice.Kind {
	case ChoiceGold:
		action.Want = state.botGold( Res{} , choice.Count )
	default:
		if !state.anyExplorers( choice , &action ) && !state.anyDuel( choice , &action ) && !state.anyTrains( choice , &action ) && !state.anySiege( choice , &action ) && !state.anyUltimate( choice , &action ) && !state.anyPair( choice , &action ) && !state.anyCommerce( choice , &action ) && !state.anyTraders( choice , &action ) { state.anyCities( choice , &action ) }
	}
	return
}

// botChoice is how a computer player answers choice.
func ( state *State ) botChoice( p *BotProfile , choice Choice ) ( action Action ) {
	action = state.anyChoice( choice )
	switch choice.Kind {
	case ChoiceGold:
		action.Want = state.botGold( state.botNeed( p , choice.Seat ) , choice.Count )
	default:
		if !state.botExplorersChoice( p , choice , &action ) && !state.botDuelChoice( p , choice , &action ) && !state.botTrainsChoice( choice , &action ) && !state.botSiegeChoice( choice , &action ) && !state.botUltimateChoice( choice , &action ) && !state.botPairChoice( p , choice , &action ) && !state.botCommerceChoice( p , choice , &action ) && !state.botTradersChoice( p , choice , &action ) { state.botCitiesChoice( p , choice , &action ) }
	}
	return
}
