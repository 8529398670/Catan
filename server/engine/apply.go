package engine

import (
	errors "errors"
	strconv "strconv"
	rand "math/rand/v2"
)

// RuleError is an action the rules do not allow. Its text is shown to the
// player as it is.
type RuleError struct{ Message string }

func ( e *RuleError ) Error() ( text string ) { text = e.Message; return }

func refuse( message string ) ( err error ) {
	err = &RuleError{ Message: message }
	return
}

// IsRule reports whether err is a refused action rather than a fault.
func IsRule( err error ) ( result bool ) {
	var rule *RuleError
	result = errors.As( err , &rule )
	return
}

// Action types.
const (
	ActRoll            = "roll"
	ActBuildRoad       = "build_road"
	ActBuildSettlement = "build_settlement"
	ActBuildCity       = "build_city"
	ActBuyCard         = "buy_card"
	ActPlayCard        = "play_card"
	ActDiscard         = "discard"
	ActMoveRobber      = "move_robber"
	ActSteal           = "steal"
	ActBankTrade       = "bank_trade"
	ActOfferTrade      = "offer_trade"
	ActRespondTrade    = "respond_trade"
	ActAcceptTrade     = "accept_trade"
	ActCancelTrade     = "cancel_trade"
	ActEndTurn         = "end_turn"
	// Two gold for a resource of the seat's choosing (gold.go).
	ActBuyResource     = "buy_resource"
	// A bridge in Rivers of Catan (rivers.go).
	ActBuildBridge     = "build_bridge"
	// Fishing on Catan (fishing.go): fish spent on an action, and the old
	// boot handed on.
	ActSpendFish       = "spend_fish"
	ActPassBoot        = "pass_boot"
	// Traders & Barbarians (commerce.go): the wagon raised a level, moved a
	// side, given a grain's worth of movement, or set on a barbarian.
	ActUpgradeWagon    = "upgrade_wagon"
	ActMoveWagon       = "move_wagon"
	ActBoostWagon      = "boost_wagon"
	ActDriveOff        = "drive_off"
	// Answers one of the choices waiting for the seat (steps.go).
	ActChoose          = "choose"

	// Sea maps (sea.go), then the moves of single modes: castaways.go and
	// works.go.
	ActBuildShip       = "build_ship"
	ActMoveShip        = "move_ship"
	ActMovePirate      = "move_pirate"
	ActPlaceHarbor     = "place_harbor"
	ActClaimWork       = "claim_work"
	ActBuildWork       = "build_work"

	// Cities & Knights (cities.go, knights.go, progress.go).
	ActBuildWall       = "build_wall"
	ActImprove         = "improve"
	ActRecruitKnight   = "recruit_knight"
	ActPromoteKnight   = "promote_knight"
	ActActivateKnight  = "activate_knight"
	ActMoveKnight      = "move_knight"
	ActChaseRobber     = "chase_robber"
	ActChaseRaider     = "chase_raider"
	ActOfferHarbor     = "offer_harbor"
)

// Action is one move. Only the fields its Type needs are read.
type Action struct {
	Type      string `json:"type"`
	Vertex    int    `json:"vertex"`
	Edge      int    `json:"edge"`
	Hex       int    `json:"hex"`
	// Ground is the fishing ground the bandit moves to, counted from 1, in
	// place of Hex (X-11).
	Ground    int    `json:"ground"`
	Target    int    `json:"target"`
	Card      string `json:"card"`
	Resource  string `json:"resource"`
	Resource2 string `json:"resource2"`
	Give      Res    `json:"give"`
	Want      Res    `json:"want"`
	Answer    string `json:"answer"`
	// From is the edge a moved ship, or the corner a moved knight, leaves; Take is "cloth" to rob cloth
	// rather than a card; Work is the work claimed.
	From      int    `json:"from"`
	Take      string `json:"take"`
	Work      string `json:"work"`
	// Choice is the id of the choice answered; 0 is the seat's next.
	Choice    int    `json:"choice"`
	// Track is an improvement track, Hex2 a card's second hex and Dice the
	// roll an Alchemy card sets.
	Track     string   `json:"track"`
	Hex2      int      `json:"hex2"`
	Dice      [ 2 ]int `json:"dice"`
	// GiveGold and WantGold are gold in a trade (T-6).
	GiveGold  int      `json:"give_gold"`
	WantGold  int      `json:"want_gold"`
	// Fish is what fish buy (FishBuys).
	Fish      string   `json:"fish"`
	// Ship is the id of one of the seat's ships in Explorers & Pirates
	// (explorers.go); 0 for none. Cargo is the piece loaded or unloaded.
	Ship      int      `json:"ship"`
	Cargo     string   `json:"cargo"`
}

// Apply makes one move for seat. On a refusal the state is left as it was.
func Apply( state *State , rng *rand.Rand , seat int , action Action ) ( err error ) {
	if seat < 0 || seat >= len( state.Players ) {
		err = refuse( "you are not playing in this game" )
		return
	}
	if state.Phase == PhaseFinished {
		err = refuse( "the game is over" )
		return
	}
	switch action.Type {
	case ActDiscard:
		err = state.discard( seat , action.Give )
	case ActRespondTrade:
		err = state.respondTrade( seat , action )
	case ActChoose:
		err = state.choose( rng , seat , action )
	default:
		if seat != state.Actor {
			err = refuse( "it is not your turn" )
			return
		}
		if state.Building && !buildingMoves[ action.Type ] {
			err = refuse( "in the special building phase you may only build and buy" )
			return
		}
		err = state.act( rng , seat , action )
	}
	if err != nil { return }
	state.payFinds( rng )
	state.proceed( rng )
	state.updatePorts()
	state.crewLines()
	// Nobody wins in a special building phase: only on their own turn (B-8).
	if state.Phase != PhaseFinished && !state.Building && state.wins( state.Actor ) { state.finish( state.Actor ) }
	// After the log entries, which are stamped with the version they make.
	state.Version++
	return
}

// buildingMoves is what a seat may do in a special building phase (B-9.2):
// build and buy, but no trading, no cards played and no ships moved.
var buildingMoves = map[ string ]bool{
	ActBuildRoad: true , ActBuildSettlement: true , ActBuildCity: true , ActBuyCard: true ,
	ActBuildShip: true , ActBuildBridge: true , ActRepairRoad: true , ActPlaceHarbor: true , ActClaimWork: true , ActBuildWork: true , ActEndTurn: true ,
}

// wins is whether seat has what it takes to win on its own turn.
func ( state *State ) wins( seat int ) ( result bool ) {
	result = state.Points( seat , true ) >= state.Rules().WinPoints + state.bootBurden( seat )
	if mode := state.mode(); mode != nil && mode.won != nil { result = mode.won( state , seat , result ) }
	return
}

// finish ends the game for these winners, the first of them the Winner.
func ( state *State ) finish( seats ...int ) {
	state.Phase = PhaseFinished
	state.Winner = seats[ 0 ]
	if len( seats ) > 1 { state.Winners = seats }
	state.Trade = nil
	state.Steps , state.Choices = nil , nil
	for _ , seat := range seats { state.log( seat , "win" , map[ string ]any{ "points": state.Points( seat , true ) } ) }
}

func ( state *State ) act( rng *rand.Rand , seat int , action Action ) ( err error ) {
	if handled , refusal := state.actExplorers( rng , seat , action ); handled {
		err = refusal
		return
	}
	switch action.Type {
	case ActRoll:
		err = state.roll( rng , seat )
	case ActBuildRoad:
		err = state.buildRoad( seat , action.Edge )
	case ActBuildSettlement:
		err = state.buildSettlement( seat , action.Vertex )
	case ActBuildCity:
		err = state.buildCity( seat , action.Vertex )
	case ActBuyCard:
		err = state.buyCard( rng , seat )
	case ActPlayCard:
		if state.Cities != nil {
			err = state.playProgress( rng , seat , action )
		} else {
			err = state.playCard( seat , action )
		}
	case ActMoveRobber:
		if action.Ground != 0 {
			err = state.berthBandit( rng , seat , action.Ground )
		} else {
			err = state.moveRobber( rng , seat , action.Hex )
		}
	case ActSteal:
		err = state.steal( rng , seat , action.Target , action.Take )
	case ActBankTrade:
		err = state.bankTrade( seat , action )
	case ActOfferTrade:
		err = state.offerTrade( seat , action )
	case ActBuyResource:
		err = state.buyResource( seat , action.Resource )
	case ActBuildBridge:
		err = state.buildBridge( seat , action.Edge )
	case ActSpendFish:
		err = state.spendFish( rng , seat , action )
	case ActForcedTrade:
		err = state.forcedTrade( rng , seat , action.Take )
	case ActSendRobber:
		err = state.sendRobber( seat , action.Hex )
	case ActCashKnight:
		err = state.cashKnight( seat , action.Vertex )
	case ActPassBoot:
		err = state.passBoot( seat , action.Target )
	case ActAcceptTrade:
		err = state.acceptTrade( seat , action.Target )
	case ActCancelTrade:
		err = state.cancelTrade( seat )
	case ActEndTurn:
		err = state.endTurn( rng , seat )
	case ActBuildShip:
		err = state.buildShip( seat , action.Edge )
	case ActMoveShip:
		err = state.moveShip( seat , action.From , action.Edge )
	case ActMovePirate:
		err = state.movePirate( rng , seat , action.Hex )
	case ActBuildWall:
		err = state.buildWall( seat , action.Vertex )
	case ActImprove:
		err = state.improve( seat , action.Track )
	case ActRecruitKnight:
		err = state.recruitKnight( seat , state.knightSpot( action ) )
	case ActPromoteKnight:
		err = state.promoteKnight( seat , state.knightSpot( action ) )
	case ActUpgradeWagon:
		err = state.upgradeWagon( seat )
	case ActMoveWagon:
		err = state.moveWagon( seat , action.Vertex )
	case ActBoostWagon:
		err = state.boostWagon( seat )
	case ActDriveOff:
		err = state.driveOff( rng , seat , action.Edge )
	case ActActivateKnight:
		err = state.activateKnight( seat , state.knightSpot( action ) )
	case ActMoveKnight:
		if state.siege() {
			err = state.march( seat , action.From , action.Edge )
		} else {
			err = state.moveKnight( seat , action.From , action.Vertex )
		}
	case ActChaseRobber:
		err = state.chaseRobber( seat , action.Vertex )
	case ActChaseRaider:
		err = state.chaseRaider( seat , action.Vertex , action.Edge )
	// Explorers & Pirates has its own (pirates.go).
	case ActChasePirate:
		err = state.drivePirate( seat , action.Vertex )
	case ActOfferHarbor:
		err = state.offerHarbor( seat , action.Target , action.Resource )
	case ActRepairRoad:
		err = state.repairRoad( seat , action.Edge )
	case ActPlaceHarbor , ActClaimWork , ActBuildWork:
		if mode := state.mode(); mode != nil && mode.act != nil {
			err = mode.act( state , seat , action )
		} else {
			err = refuse( "this map has no such move" )
		}
	default:
		err = refuse( "unknown action" )
	}
	return
}

// mainPhase refuses unless the actor is free to trade and build: in the main
// phase, and in Barbarian Attack before any knight has marched (T-10.5).
func ( state *State ) mainPhase() ( err error ) {
	if state.Phase != PhaseMain {
		err = refuse( "you cannot do that now" )
		return
	}
	if state.marching() {
		err = refuse( "your knights are on the march: you may only move knights and end your turn" )
		if state.commerce() { err = refuse( "your wagon is on its way: you may only move it and end your turn" ) }
		if state.posted() { err = refuse( "your knights or your wagon are on the move: you may only move them and end your turn" ) }
		if state.explorers() { err = refuse( "your ships are under way: you may only move them and end your turn" ) }
	}
	return
}

func ( state *State ) pay( seat int , cost Res ) ( err error ) {
	player := &state.Players[ seat ]
	if !player.Hand.Has( cost ) {
		err = refuse( "you do not have the resources for that" )
		return
	}
	player.Hand = player.Hand.Minus( cost )
	state.Bank = state.Bank.Plus( cost )
	return
}

func ( state *State ) roll( rng *rand.Rand , seat int ) ( err error ) {
	if state.Phase != PhaseRoll {
		err = refuse( "you cannot roll now" )
		return
	}
	state.Dice = [ 2 ]int{ rng.IntN( 6 ) + 1 , rng.IntN( 6 ) + 1 }
	// Traders & Barbarians rolls a 2 or a 12 again (T-11.4),
	// and Catan for Two a second roll like the turn's first (T-4.4).
	for state.Events == nil && ( state.rerolls( state.Dice ) || state.repeats( state.Dice ) ) { state.Dice = [ 2 ]int{ rng.IntN( 6 ) + 1 , rng.IntN( 6 ) + 1 } }
	if state.Events != nil { state.Dice = diceFor( rng , state.drawEvent( rng ).Number ) }
	if state.Cities != nil {
		if state.Cities.Alchemy[ 0 ] > 0 { state.Dice = state.Cities.Alchemy }
		state.Cities.Event = rollEvent( rng )
	}
	state.Rolled = true
	sum := state.Dice[ 0 ] + state.Dice[ 1 ]
	args := map[ string ]any{ "dice": state.Dice , "sum": sum }
	if state.Cities != nil { args[ "event" ] = state.Cities.Event }
	if state.Events != nil { args[ "card" ] = state.Events.Card.Kind }
	state.log( seat , "roll" , args )
	next := state.rolledPhase( sum )
	state.Phase = PhaseSteps
	if state.Cities != nil {
		// The dice an Alchemy card set are for this roll alone (X-22).
		if state.Duel != nil { state.Cities.Alchemy = [ 2 ]int{} }
		state.queue( next )
		if next == PhaseMain { state.queue( StepActions ) }
		state.queue( StepEvent , StepResolve )
	} else if state.Events != nil {
		state.queue( StepCard , StepResolve , next )
	} else {
		state.queue( StepResolve , next )
	}
	if mode := state.mode(); mode != nil && mode.rolled != nil { mode.rolled( state , rng ) }
	return
}

// resolveRoll is StepResolve.
func ( state *State ) resolveRoll( rng *rand.Rand ) {
	sum := state.Dice[ 0 ] + state.Dice[ 1 ]
	if sum != 7 {
		had := state.Players[ state.Actor ].Hand
		state.produce( sum )
		// Explorers & Pirates: captured gold fields pay gold (E-12.4), and a
		// roller who got no card takes a coin (E-5.2).
		state.fieldGold( sum )
		state.compensate( had )
		state.produceFish( rng , sum )
		if mode := state.mode(); mode != nil && mode.produced != nil { mode.produced( state , sum ) }
		return
	}
	waiting := false
	for i := range state.Players {
		player := &state.Players[ i ]
		if total := player.Hand.Total(); total > state.handLimit( i ) {
			player.Discard = total / 2
			waiting = true
		}
	}
	state.queue( StepRob )
	if waiting { state.interrupt( PhaseDiscard ) }
}

// startRobbing is StepRob: the bandit moves, or on a map without one the
// player whose turn it is robs anybody.
func ( state *State ) startRobbing( rng *rand.Rand ) {
	if mode := state.mode(); mode != nil && mode.no_bandit {
		// With Cities & Knights nobody robs before the first attack (C-9.6).
		if state.Cities != nil && state.Cities.Attacks == 0 { return }
		state.startSteal( rng , state.Actor , StealAny )
		return
	}
	// Barbarian Attack has no bandit: the roller robs anybody (T-10.2).
	if state.siege() && !state.bandit() {
		state.startSteal( rng , state.Actor , StealAny )
		return
	}
	// Traders & Barbarians: the roller moves a barbarian, robbing the road it
	// lands on (T-11.4).
	if state.commerce() && !state.bandit() {
		state.raidStart( state.Actor )
		return
	}
	// Explorers & Pirates has no robber: in Pirate Lairs the roller puts
	// their pirate ship to sea, and in Land Ho! a 7 only discards (E-5.3).
	if state.explorers() {
		if state.pirates() { state.pirateRaid( state.Actor , state.Explorers.Pirate ) }
		return
	}
	// Until the barbarians first land the bandit is off the island (C-9.6).
	if state.Cities != nil && state.Cities.Attacks == 0 { return }
	state.interrupt( PhaseRobber )
}

// produce pays out a roll. When the bank is short of a resource and more
// than one player is owed it, nobody gets any of it; a lone player gets what
// is left.
func ( state *State ) produce( sum int ) {
	owed := make( []Res , len( state.Players ) )
	gold := make( []bool , len( state.Players ) )
	for hex_index , hex := range state.Board.Hexes {
		if !hex.rolls( sum ) || hex_index == state.Board.Robber || state.conquered( hex_index ) { continue }
		// Explorers & Pirates' gold fields pay gold (fieldGold).
		if hex.Terrain == GoldField && state.explorers() { continue }
		for _ , vertex_index := range hex.Vertices {
			vertex := state.Board.Vertices[ vertex_index ]
			if vertex.Owner < 0 { continue }
			if hex.Terrain == GoldField {
				amount := 1
				if vertex.City { amount = 2 }
				state.owe( vertex.Owner , ChoiceGold , amount )
				gold[ vertex.Owner ] = true
				continue
			}
			owed[ vertex.Owner ] = owed[ vertex.Owner ].Plus( state.hexYield( hex.source() , vertex.City ) )
		}
	}
	for resource := 0; resource < state.kinds(); resource++ {
		total , takers := 0 , 0
		for _ , res := range owed {
			if res[ resource ] > 0 {
				total += res[ resource ]
				takers++
			}
		}
		if total <= state.Bank[ resource ] { continue }
		if takers > 1 {
			for seat := range owed { owed[ seat ][ resource ] = 0 }
			state.log( -1 , "bank_short" , map[ string ]any{ "resource": CardNames[ resource ] } )
			continue
		}
		for seat := range owed {
			if owed[ seat ][ resource ] > 0 { owed[ seat ][ resource ] = state.Bank[ resource ] }
		}
	}
	gains := map[ string ]any{}
	for seat , res := range owed {
		if res.Total() == 0 { continue }
		state.Players[ seat ].Hand = state.Players[ seat ].Hand.Plus( res )
		state.Bank = state.Bank.Minus( res )
		gains[ strconv.Itoa( seat ) ] = res
	}
	if len( gains ) > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": gains } ) }
	state.science( owed , gold )
}

func ( state *State ) buildRoad( seat int , edge int ) ( err error ) {
	player := &state.Players[ seat ]
	if player.Roads == 0 {
		err = refuse( "you have no roads left" )
		return
	}
	switch state.Phase {
	case PhaseSetupRoad:
		if !state.roadSpot( seat , edge , state.SetupVertex ) {
			err = refuse( "the road must join the settlement you just placed" )
			return
		}
	case PhaseRoadBuilding:
		if !state.freeKind( RebuildRoad ) {
			err = refuse( "only a ship may take the place of the one you removed" )
			return
		}
		if !state.roadSpot( seat , edge , -1 ) {
			err = refuse( "you cannot build a road there" )
			return
		}
	case PhaseMain:
		if err = state.mainPhase(); err != nil { return }
		if !state.roadSpot( seat , edge , -1 ) {
			err = refuse( "you cannot build a road there" )
			return
		}
		if err = state.pay( seat , CostRoad ); err != nil { return }
	default:
		err = refuse( "you cannot build now" )
		return
	}
	state.Board.Edges[ edge ].lay( seat , KindRoad )
	player.Roads--
	state.log( seat , "build_road" , map[ string ]any{ "edge": edge } )
	state.riverRoad( seat , edge )
	setup := state.Phase == PhaseSetupRoad
	// A road put back by a Diplomacy card is not a new one (X-22).
	moved := state.Cities != nil && state.Cities.Rebuild != ""
	state.piecePlaced( seat , edge )
	if !setup && !moved { state.neutralRoad( seat ) }
	return
}

// piecePlaced is what follows a new road, bridge or ship: the route is measured, the
// map reacts, and setup or the road building card moves on.
func ( state *State ) piecePlaced( seat int , edge int ) {
	state.updateLongestRoad()
	if mode := state.mode(); mode != nil && mode.placed != nil { mode.placed( state , seat , edge ) }
	switch state.Phase {
	case PhaseSetupRoad:
		state.nextSetup()
	case PhaseRoadBuilding:
		state.spendFree( seat )
	}
}

// spendFree uses up one free road, and goes on with the turn after the last one
// seat can use.
func ( state *State ) spendFree( seat int ) {
	state.FreeRoads--
	if state.FreeRoads <= 0 || !state.freePieceFits( seat ) {
		state.FreeRoads = 0
		if state.Cities != nil { state.Cities.Rebuild = "" }
		state.resume()
	}
}

// freePieces is how many roads a Road Building card is worth to seat: two, or
// what it has left to place and to mend (T-4.3.1).
func ( state *State ) freePieces( seat int ) ( count int ) {
	count = state.Players[ seat ].Roads + len( state.damaged( seat ) )
	// Explorers & Pirates' ships are no routes: a card lays roads only (X-24).
	if !state.explorers() { count += state.Players[ seat ].Ships }
	count = min( 2 , count )
	return
}

// freePieceFits is whether seat has a road or a ship it could place now, or a
// road to mend in its place.
func ( state *State ) freePieceFits( seat int ) ( result bool ) {
	player := state.Players[ seat ]
	result = state.freeRepair( seat ) || ( player.Roads > 0 && state.freeKind( RebuildRoad ) && len( state.roadSpots( seat , -1 ) ) > 0 ) || ( player.Ships > 0 && state.freeKind( RebuildShip ) && len( state.shipSpots( seat , -1 ) ) > 0 )
	return
}

// freeKind is whether a free piece may be of this kind: after a Diplomacy card
// only the kind that was removed (C-15).
func ( state *State ) freeKind( kind string ) ( result bool ) {
	result = state.Cities == nil || state.Cities.Rebuild == "" || state.Cities.Rebuild == kind
	return
}

func ( state *State ) buildSettlement( seat int , vertex int ) ( err error ) {
	player := &state.Players[ seat ]
	setup := state.Phase == PhaseSetupSettlement
	// The last round of the setup pays, and in Cities & Knights and Barbarian
	// Attack it places a city instead (C-3.3, T-10.1).
	last := setup && state.SetupIndex >= len( state.SetupOrder ) - len( state.Players )
	city := last && ( state.Cities != nil || state.siege() || state.commerce() )
	// Barbarian Attack in Corsair Coast starts with no city (X-16.5).
	if state.siege() && state.mode() == corsairsMode { city = false }
	if player.Settlements == 0 {
		err = refuse( "you have no settlements left" )
		return
	}
	if !setup {
		if err = state.mainPhase(); err != nil { return }
	}
	if !state.settlementSpot( seat , vertex , setup ) {
		err = refuse( "you cannot build a settlement there" )
		return
	}
	if !setup {
		if err = state.pay( seat , CostSettlement ); err != nil { return }
	}
	state.Board.Vertices[ vertex ].Owner = seat
	if city {
		state.Board.Vertices[ vertex ].City = true
		player.Cities--
		state.log( seat , "build_city" , map[ string ]any{ "vertex": vertex } )
	} else {
		player.Settlements--
		state.log( seat , "build_settlement" , map[ string ]any{ "vertex": vertex } )
	}
	state.riverSettlement( seat , vertex )
	state.settledTokens( seat , vertex )
	if setup {
		state.SetupVertex = vertex
		state.Phase = PhaseSetupRoad
		state.settleRegion( seat , vertex , true )
		if last {
			got := Res{}
			for _ , hex_index := range state.Board.Vertices[ vertex ].Hexes {
				terrain := state.Board.Hexes[ hex_index ].source()
				if terrain == GoldField { state.owe( seat , ChoiceGold , 1 ) }
				if made := got.Plus( state.hexYield( terrain , false ) ); state.Bank.Has( made ) { got = made }
			}
			player.Hand = player.Hand.Plus( got )
			state.Bank = state.Bank.Minus( got )
			if got.Total() > 0 { state.log( -1 , "produce" , map[ string ]any{ "gains": map[ string ]any{ strconv.Itoa( seat ): got } } ) }
			state.fishStart( seat , vertex )
			state.parkCart( seat , vertex )
		}
		return
	}
	state.settleRegion( seat , vertex , false )
	state.updateLongestRoad()
	state.buildingRaised()
	state.neutralSettlement( seat )
	return
}

// nextSetup hands the setup to the next seat, or starts the first turn.
func ( state *State ) nextSetup() {
	state.SetupIndex++
	state.SetupVertex = -1
	if state.SetupIndex < len( state.SetupOrder ) {
		state.Actor = state.SetupOrder[ state.SetupIndex ]
		state.Phase = PhaseSetupSettlement
		return
	}
	state.Turn = state.First
	state.Actor = state.First
	state.TurnNo = 1
	state.ShipsBuilt = nil
	state.Phase = PhaseRoll
	state.log( state.Turn , "turn" , map[ string ]any{ "turn": state.TurnNo } )
}

func ( state *State ) buildCity( seat int , vertex int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if !state.cityPiece( seat ) {
		err = refuse( "you have no cities left" )
		return
	}
	if !state.citySpot( seat , vertex ) {
		err = refuse( "a city must replace one of your settlements" )
		return
	}
	if err = state.pay( seat , CostCity ); err != nil { return }
	state.raiseCity( seat , vertex )
	state.buildingRaised()
	return
}

// buildingRaised is what the scenarios do about a settlement or a city that
// went up in the action phase, the Medicine card's city too.
func ( state *State ) buildingRaised() {
	state.earnWagon()
	state.besiege()
}

func ( state *State ) buyCard( rng *rand.Rand , seat int ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.Cities != nil {
		err = refuse( "this game has no development cards" )
		return
	}
	if state.siege() {
		err = state.buySiege( rng , seat )
		return
	}
	if len( state.Deck ) == 0 {
		err = refuse( "there are no development cards left" )
		return
	}
	if err = state.pay( seat , CostCard ); err != nil { return }
	kind := state.Deck[ 0 ]
	state.Deck = state.Deck[ 1: ]
	player := &state.Players[ seat ]
	player.Dev = append( player.Dev , DevCard{ Kind: kind , Turn: state.TurnNo } )
	entry := state.log( seat , "buy_card" , nil )
	entry.Private = map[ string ]any{ "card": kind }
	entry.Only = []int{ seat }
	return
}

func ( state *State ) playCard( seat int , action Action ) ( err error ) {
	allowed := false
	for _ , kind := range state.playable( seat ) {
		if kind == action.Card { allowed = true }
	}
	if !allowed {
		err = refuse( "you cannot play that card now" )
		return
	}
	player := &state.Players[ seat ]
	args := map[ string ]any{ "card": action.Card }
	switch action.Card {
	case Knight:
		if mode := state.mode(); mode != nil && mode.knight != nil {
			if err = mode.knight( state , seat , false ); err != nil { return }
		}
	case CardJourney:
		if !state.commerce() {
			err = refuse( "you cannot play that card now" )
			return
		}
	case RoadBuilding:
		if !state.freePieceFits( seat ) {
			err = refuse( "you have nowhere to build a road" )
			return
		}
	case YearOfPlenty:
		first , second := Resource( action.Resource ) , Resource( action.Resource2 )
		if first < 0 || second < 0 {
			err = refuse( "choose two resources" )
			return
		}
		got := one( first , 1 ).Plus( one( second , 1 ) )
		if !state.Bank.Has( got ) {
			err = refuse( "the bank does not have those resources" )
			return
		}
		player.Hand = player.Hand.Plus( got )
		state.Bank = state.Bank.Minus( got )
		args[ "got" ] = got
	case Monopoly:
		resource := Resource( action.Resource )
		if resource < 0 {
			err = refuse( "choose a resource" )
			return
		}
		taken := 0
		for other := range state.Players {
			if other == seat { continue }
			taken += state.Players[ other ].Hand[ resource ]
			state.Players[ other ].Hand[ resource ] = 0
		}
		player.Hand[ resource ] += taken
		args[ "resource" ] = action.Resource
		args[ "taken" ] = taken
	default:
		err = refuse( "you cannot play that card now" )
		return
	}
	for i , card := range player.Dev {
		if card.Kind == action.Card && card.Turn < state.TurnNo {
			player.Dev = append( player.Dev[ :i ] , player.Dev[ i + 1: ]... )
			break
		}
	}
	state.DevPlayed = true
	state.log( seat , "play_card" , args )
	switch action.Card {
	case Knight:
		if mode := state.mode(); mode != nil && mode.knight != nil {
			err = mode.knight( state , seat , true )
			return
		}
		player.Knights++
		state.updateLargestArmy( seat )
		// Traders & Barbarians: a barbarian moves in place of the bandit (T-11.8).
		if state.commerce() {
			state.raidStart( seat )
			return
		}
		state.interrupt( PhaseRobber )
	case CardJourney:
		state.journey( seat )
	case RoadBuilding:
		state.FreeRoads = state.freePieces( seat )
		state.interrupt( PhaseRoadBuilding )
	}
	return
}

func ( state *State ) discard( seat int , give Res ) ( err error ) {
	player := &state.Players[ seat ]
	if state.Phase != PhaseDiscard || player.Discard == 0 {
		err = refuse( "you have nothing to discard" )
		return
	}
	if !give.valid() || give.Total() != player.Discard || !player.Hand.Has( give ) {
		err = refuse( "discard exactly the number of cards asked" )
		return
	}
	player.Hand = player.Hand.Minus( give )
	state.Bank = state.Bank.Plus( give )
	state.log( seat , "discard" , map[ string ]any{ "count": player.Discard } )
	player.Discard = 0
	for _ , other := range state.Players {
		if other.Discard > 0 { return }
	}
	state.resume()
	return
}

func ( state *State ) moveRobber( rng *rand.Rand , seat int , hex int ) ( err error ) {
	if state.Phase != PhaseRobber {
		err = refuse( "you cannot move the bandit now" )
		return
	}
	if hex < 0 || hex >= len( state.Board.Hexes ) || hex == state.Board.Robber {
		err = refuse( "move the bandit to a different hex" )
		return
	}
	if state.chased( StealPirate ) {
		err = refuse( "your knight drove the pirate off: move the pirate" )
		return
	}
	if !state.robberSpot( hex ) {
		err = refuse( "the friendly bandit cannot go next to a player with 2 points or fewer" )
		return
	}
	state.standBandit( hex )
	if state.Cities != nil { state.Cities.Chasing = "" }
	state.log( seat , "move_robber" , map[ string ]any{ "hex": hex } )
	state.startSteal( rng , seat , StealBandit )
	return
}

// What is robbing in the steal phase.
const (
	StealBandit = "robber"
	StealPirate = "pirate"
	StealAny    = "any"
)

// stealTargets is who may be robbed now.
func ( state *State ) stealTargets() ( seats []int ) {
	switch state.StealBy {
	case StealPirate:
		seats = state.pirateVictims( state.Board.Pirate )
	case StealAny:
		seats = []int{}
		for seat , player := range state.Players {
			if seat != state.Actor && player.Hand.Total() > 0 && !state.Spared( seat ) { seats = append( seats , seat ) }
		}
	default:
		seats = state.victimsAt( state.banditCorners() )
	}
	return
}

// startSteal robs a lone target at once, or waits for the choice when there
// is one to make; with nobody to rob, play goes on.
func ( state *State ) startSteal( rng *rand.Rand , seat int , by string ) {
	state.StealBy = by
	targets := state.stealTargets()
	if len( targets ) == 0 {
		state.resume()
		return
	}
	state.Phase = PhaseSteal
	if len( targets ) == 1 {
		rival := state.Players[ targets[ 0 ] ]
		cards , cloth := rival.Hand.Total() > 0 , by == StealPirate && rival.Cloth > 0
		if cards != cloth {
			take := ""
			if cloth { take = TakeCloth }
			state.steal( rng , seat , targets[ 0 ] , take )
			return
		}
	}
	state.StealFrom = targets
}

// randomCard is a card drawn blind from hand, which must not be empty.
func randomCard( rng *rand.Rand , hand Res ) ( resource int ) {
	pick := rng.IntN( hand.Total() )
	for pick >= hand[ resource ] {
		pick -= hand[ resource ]
		resource++
	}
	return
}

func ( state *State ) steal( rng *rand.Rand , seat int , target int , take string ) ( err error ) {
	if state.Phase != PhaseSteal {
		err = refuse( "there is nobody to rob now" )
		return
	}
	allowed := false
	for _ , victim := range state.stealTargets() {
		if victim == target { allowed = true }
	}
	if !allowed {
		err = refuse( "you cannot rob that player" )
		return
	}
	if take == TakeCloth {
		if state.StealBy != StealPirate || state.Players[ target ].Cloth == 0 {
			err = refuse( "there is no cloth to take" )
			return
		}
		state.Players[ target ].Cloth--
		state.Players[ seat ].Cloth++
		state.log( seat , "steal_cloth" , map[ string ]any{ "target": target } )
		state.StealFrom = nil
		state.resume()
		return
	}
	hand := &state.Players[ target ].Hand
	if hand.Total() == 0 {
		err = refuse( "that player has no cards" )
		return
	}
	state.takeRandom( rng , seat , target )
	state.StealFrom = nil
	state.resume()
	return
}

func ( state *State ) bankTrade( seat int , action Action ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	give , want := action.Give , action.Want
	if err = state.goldTerms( action.GiveGold , action.WantGold ); err != nil { return }
	if action.GiveGold > 0 {
		err = refuse( "the bank does not take gold in trade" )
		return
	}
	if !state.dealt( give ) || !state.dealt( want ) || want.Total() + action.WantGold == 0 {
		err = refuse( "choose what to trade" )
		return
	}
	rates := state.Rates( seat )
	credit := 0
	for i := 0; i < state.kinds(); i++ {
		if give[ i ] > 0 && want[ i ] > 0 {
			err = refuse( "you cannot trade a resource for itself" )
			return
		}
		if give[ i ] % rates[ i ] != 0 {
			err = refuse( "give the bank whole sets at your rate" )
			return
		}
		credit += give[ i ] / rates[ i ]
	}
	// A coin costs what a card of the kind given does (T-6).
	if credit != want.Total() + action.WantGold {
		err = refuse( "what you give does not match what you ask for" )
		return
	}
	if !state.Bank.Has( want ) {
		err = refuse( "the bank does not have that" )
		return
	}
	if err = state.pay( seat , give ); err != nil { return }
	state.Bank = state.Bank.Minus( want )
	state.Players[ seat ].Hand = state.Players[ seat ].Hand.Plus( want )
	state.Players[ seat ].Gold += action.WantGold
	args := map[ string ]any{ "give": give , "want": want }
	if action.WantGold > 0 { args[ "want_gold" ] = action.WantGold }
	state.log( seat , "bank_trade" , args )
	return
}

func ( state *State ) offerTrade( seat int , action Action ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	if state.Paired {
		err = refuse( "you cannot trade with players on a paired turn" )
		return
	}
	terms := TradeResponse{ Give: action.Give , Want: action.Want , GiveGold: action.GiveGold , WantGold: action.WantGold }
	if err = state.checkTerms( terms ); err != nil { return }
	if !state.hasTerms( seat , terms.Give , terms.GiveGold ) {
		err = refuse( "you do not have what you are offering" )
		return
	}
	state.TradeSeq++
	state.Trade = &Trade{ ID: state.TradeSeq , From: seat , Give: terms.Give , Want: terms.Want , GiveGold: terms.GiveGold , WantGold: terms.WantGold , Responses: make( []*TradeResponse , len( state.Players ) ) }
	state.passOver()
	state.remember( seat , terms.Give , terms.Want )
	state.log( seat , "offer_trade" , terms.args() )
	state.declineClosed()
	return
}

// checkTerms refuses terms that are not a trade: each side needs cards or
// gold, and nothing may be on both sides.
func ( state *State ) checkTerms( terms TradeResponse ) ( err error ) {
	if err = state.goldTerms( terms.GiveGold , terms.WantGold ); err != nil { return }
	if !state.dealt( terms.Give ) || !state.dealt( terms.Want ) || terms.Give.Total() + terms.GiveGold == 0 || terms.Want.Total() + terms.WantGold == 0 {
		err = refuse( "a trade needs something on each side" )
		return
	}
	if terms.GiveGold > 0 && terms.WantGold > 0 {
		err = refuse( "you cannot trade gold for gold" )
		return
	}
	for i := range terms.Give {
		if terms.Give[ i ] > 0 && terms.Want[ i ] > 0 {
			err = refuse( "you cannot trade a resource for itself" )
			return
		}
	}
	return
}

// args is the terms as a log entry's arguments, gold only when there is some.
func ( terms TradeResponse ) args() ( args map[ string ]any ) {
	args = map[ string ]any{ "give": terms.Give , "want": terms.Want }
	if terms.GiveGold > 0 { args[ "give_gold" ] = terms.GiveGold }
	if terms.WantGold > 0 { args[ "want_gold" ] = terms.WantGold }
	return
}

// respondTrade is another player answering the open offer: accept, decline,
// or counter with terms of their own.
func ( state *State ) respondTrade( seat int , action Action ) ( err error ) {
	trade := state.Trade
	if trade == nil || state.Phase != PhaseMain {
		err = refuse( "there is no trade on offer" )
		return
	}
	if seat == trade.From {
		err = refuse( "you cannot answer your own offer" )
		return
	}
	response := &TradeResponse{ Answer: action.Answer , Give: trade.Give , Want: trade.Want , GiveGold: trade.GiveGold , WantGold: trade.WantGold }
	switch action.Answer {
	case "accept":
	case "decline":
	case "counter":
		counter := TradeResponse{ Give: action.Give , Want: action.Want , GiveGold: action.GiveGold , WantGold: action.WantGold }
		if err = state.checkTerms( counter ); err != nil { return }
		response.Give , response.Want , response.GiveGold , response.WantGold = counter.Give , counter.Want , counter.GiveGold , counter.WantGold
	default:
		err = refuse( "answer accept, decline or counter" )
		return
	}
	if action.Answer != "decline" && !state.hasTerms( seat , response.Want , response.WantGold ) {
		err = refuse( "you do not have what they want" )
		return
	}
	trade.Responses[ seat ] = response
	args := map[ string ]any{ "answer": action.Answer }
	if action.Answer == "counter" {
		for key , value := range response.args() { args[ key ] = value }
	}
	state.log( seat , "respond_trade" , args )
	return
}

// acceptTrade is the offering player closing with one who accepted or
// countered.
func ( state *State ) acceptTrade( seat int , target int ) ( err error ) {
	trade := state.Trade
	if trade == nil || trade.From != seat || state.Phase != PhaseMain {
		err = refuse( "you have no trade on offer" )
		return
	}
	if target < 0 || target >= len( trade.Responses ) || trade.Responses[ target ] == nil || trade.Responses[ target ].Answer == "decline" {
		err = refuse( "that player has not agreed to trade" )
		return
	}
	terms := trade.Responses[ target ]
	if !state.hasTerms( seat , terms.Give , terms.GiveGold ) || !state.hasTerms( target , terms.Want , terms.WantGold ) {
		err = refuse( "one of you no longer has the cards for this trade" )
		return
	}
	me , them := &state.Players[ seat ] , &state.Players[ target ]
	me.Hand = me.Hand.Minus( terms.Give ).Plus( terms.Want )
	them.Hand = them.Hand.Minus( terms.Want ).Plus( terms.Give )
	me.Gold += terms.WantGold - terms.GiveGold
	them.Gold += terms.GiveGold - terms.WantGold
	state.Trade = nil
	args := terms.args()
	args[ "target" ] = target
	state.log( seat , "trade" , args )
	return
}

func ( state *State ) cancelTrade( seat int ) ( err error ) {
	if state.Trade == nil || state.Trade.From != seat {
		err = refuse( "you have no trade on offer" )
		return
	}
	if offered := state.Players[ seat ].Offered; state.Trade.Lapsed && len( offered ) > 0 { offered[ len( offered ) - 1 ].Lapsed = true }
	state.Trade = nil
	state.log( seat , "cancel_trade" , nil )
	return
}

// endTurn passes play on: in a 5-6 game to the paired player for their
// action phase first, or to each other seat for a special building phase,
// then to the next seat.
func ( state *State ) endTurn( rng *rand.Rand , seat int ) ( err error ) {
	if state.Phase != PhaseMain {
		err = refuse( "you cannot do that now" )
		return
	}
	// All five scenarios: the caravan vote, then the knights, then the wagon,
	// and the turn ends once more after those (X-11).
	if state.voteDue() {
		state.closeActions()
		return
	}
	// Barbarian Attack: knights on the castle ride out, then the coast is
	// checked for barbarians to drive off (T-10.5).
	if err = state.siegeEnding( rng , seat ); err != nil { return }
	if state.siege() && state.wins( seat ) {
		state.finish( seat )
		return
	}
	// Pirate Lairs: lairs taken this turn are captured as the movement phase
	// ends (E-12.3), which may win the game.
	if state.explorersEnding( rng , seat ) { return }
	state.Trade = nil
	state.DevPlayed = false
	state.ShipsBuilt = nil
	state.ShipMoved = false
	if mode := state.mode(); mode != nil && mode.ending != nil {
		mode.ending( state , rng , seat )
		if state.Phase != PhaseFinished && state.wins( seat ) { state.finish( seat ) }
		if state.Phase == PhaseFinished { return }
	}
	// Progress cards over the limit go first (C-5.1.1).
	if state.Cities != nil && state.trimProgress( seat ) {
		state.queue( StepEndTurn )
		state.resume()
		return
	}
	// A wagon earned this turn is voted on first (T-9.3).
	if state.startVote() { return }
	state.passTurn()
	return
}

// passTurn is the rest of endTurn, once nothing stands in its way.
func ( state *State ) passTurn() {
	count := len( state.Players )
	state.clearTurn()
	if state.Large() && !state.Paired {
		state.Paired = true
		state.Actor = ( state.Turn + 3 ) % count
		state.Phase = PhaseMain
		state.beginActions()
		state.log( state.Actor , "paired" , nil )
		return
	}
	if state.SpecialBuilding() {
		next := ( state.Turn + 1 ) % count
		if state.Building { next = ( state.Actor + 1 ) % count }
		if next != state.Turn {
			state.Building = true
			state.Actor = next
			state.Phase = PhaseMain
			state.log( state.Actor , "building" , nil )
			return
		}
	}
	state.Building = false
	state.Paired = false
	state.Turn = ( state.Turn + 1 ) % count
	state.Actor = state.Turn
	state.TurnNo++
	state.Rolled = false
	state.Dice = [ 2 ]int{}
	if state.Cities != nil { state.Cities.Event = "" }
	state.Phase = PhaseRoll
	state.log( state.Turn , "turn" , map[ string ]any{ "turn": state.TurnNo } )
}
