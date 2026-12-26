package engine

import (
	slices "slices"
)

// Every move open to a seat, spelled out: what an agent playing for somebody
// reads in place of the map. It is made from the seat's own view (Legal and
// what else the view shows), so it can tell nobody anything the page does not.
// moves_test.go plays whole games and holds the list against Apply.

// Move is one thing the seat may do. Args is the action to send, its type and
// the fields that type needs. A move with Needs is open-ended (a discard, an
// offer): the fields named there are for the player to fill in, Count is how
// many cards they come to where that is fixed, and Places the edges the edge
// field may name.
type Move struct {
	Args   map[ string ]any
	Needs  []string
	Count  int
	Places []int
	// Free is a build that costs nothing: in the setup, or by a card.
	Free   bool
	// Trade is the terms accept_trade closes on, from the offering side.
	Trade  *TradeResponse
	// MP and Gold are what a wagon's step costs.
	MP     int
	Gold   int
}

// Args of a Move, in pairs.
type arg struct {
	name  string
	value any
}

type moveList struct {
	view  *View
	moves []Move
}

func ( list *moveList ) add( kind string , args ...arg ) ( move *Move ) {
	filled := map[ string ]any{ "type": kind }
	for _ , one := range args { filled[ one.name ] = one.value }
	list.moves = append( list.moves , Move{ Args: filled } )
	move = &list.moves[ len( list.moves ) - 1 ]
	return
}

// each adds a move for every spot, named in field.
func ( list *moveList ) each( kind string , field string , spots []int , args ...arg ) {
	for _ , spot := range spots { list.add( kind , append( slices.Clone( args ) , arg{ field , spot } )... ) }
}

// free is each for pieces that cost nothing now.
func ( list *moveList ) free( kind string , field string , spots []int ) {
	from := len( list.moves )
	list.each( kind , field , spots )
	for i := from; i < len( list.moves ); i++ { list.moves[ i ].Free = true }
}

// MustAct is whether the game waits for the viewing seat: its turn, or a
// discard, a choice or an answer to an offer that it owes.
func ( view *View ) MustAct() ( result bool ) {
	if view.Legal == nil || view.You < 0 || view.Phase == PhaseFinished || view.Players[ view.You ].Auto { return }
	switch view.Phase {
	case PhaseDiscard:
		result = view.Legal.Discard > 0
	case PhaseChoice:
		result = view.Legal.Choice != nil
	default:
		result = view.You == view.Actor || ( view.Legal.CanRespond && view.Trade.Responses[ view.You ] == nil )
	}
	return
}

// Moves is every move the viewing seat may make now, none for a spectator.
func ( view *View ) Moves() ( moves []Move ) {
	if view.Legal == nil || view.You < 0 || view.Phase == PhaseFinished { return }
	list := &moveList{ view: view }
	switch {
	case view.Phase == PhaseDiscard:
		if view.Legal.Discard > 0 {
			move := list.add( ActDiscard )
			move.Needs , move.Count = []string{ "give" } , view.Legal.Discard
		}
	case view.Phase == PhaseChoice:
		if view.Legal.Choice != nil { list.choice( *view.Legal.Choice ) }
	case view.You != view.Actor:
		if view.Legal.CanRespond { list.answers() }
	default:
		list.turn()
	}
	moves = list.moves
	return
}

func ( list *moveList ) hand() ( hand Res ) {
	if own := list.view.Players[ list.view.You ].Hand; own != nil { hand = *own }
	return
}

// answers is what may be said to the open offer. Its terms are the offering
// player's: what they want is what the seat would give.
func ( list *moveList ) answers() {
	trade , me := list.view.Trade , list.view.Players[ list.view.You ]
	if list.hand().Has( trade.Want ) && me.Gold >= trade.WantGold { list.add( ActRespondTrade , arg{ "answer" , "accept" } ) }
	list.add( ActRespondTrade , arg{ "answer" , "decline" } )
	list.add( ActRespondTrade , arg{ "answer" , "counter" } ).Needs = []string{ "give" , "want" }
}

// turn is the moves of the seat whose turn it is.
func ( list *moveList ) turn() {
	view , legal := list.view , list.view.Legal
	switch view.Phase {
	case PhaseSetupSettlement:
		list.free( ActBuildSettlement , "vertex" , legal.Settlements )
	case PhaseSetupRoad , PhaseRoadBuilding:
		list.free( ActBuildRoad , "edge" , legal.Roads )
		list.free( ActBuildShip , "edge" , legal.Ships )
		if legal.CanRepair { list.free( ActRepairRoad , "edge" , legal.Repairs ) }
	case PhaseRobber:
		list.each( ActMoveRobber , "hex" , legal.Robber )
		list.each( ActMoveRobber , "ground" , legal.Berths )
		list.each( ActMovePirate , "hex" , legal.Pirate )
	case PhaseSteal:
		list.each( ActSteal , "target" , legal.Steal )
		list.each( ActSteal , "target" , legal.StealCloth , arg{ "take" , "cloth" } )
	case PhaseRoll , PhaseMain:
		if legal.CanRoll { list.add( ActRoll ) }
		list.trades()
		list.builds()
		list.cards()
		list.knights()
		list.fish()
		list.tokens()
		list.wagon()
		list.voyage()
		if legal.CanEnd { list.add( ActEndTurn ) }
	}
}

func ( list *moveList ) builds() {
	view , legal := list.view , list.view.Legal
	if legal.CanRoad { list.each( ActBuildRoad , "edge" , legal.Roads ) }
	if legal.CanShip { list.each( ActBuildShip , "edge" , legal.Ships ) }
	for _ , move := range legal.ShipMoves { list.each( ActMoveShip , "edge" , move.To , arg{ "from" , move.From } ) }
	if legal.CanSettlement { list.each( ActBuildSettlement , "vertex" , legal.Settlements ) }
	if legal.CanCity { list.each( ActBuildCity , "vertex" , legal.Cities ) }
	if legal.CanBridge { list.each( ActBuildBridge , "edge" , legal.Bridges ) }
	if legal.CanRepair { list.each( ActRepairRoad , "edge" , legal.Repairs ) }
	if legal.CanBuy && view.Cities == nil { list.add( ActBuyCard ) }
	held := slices.Clone( view.Players[ view.You ].Harbors )
	slices.Sort( held )
	for _ , harbor := range slices.Compact( held ) { list.each( ActPlaceHarbor , "edge" , legal.Harbors , arg{ "resource" , harbor } ) }
	for _ , work := range legal.Works { list.add( ActClaimWork , arg{ "work" , work } ) }
	if legal.CanWork { list.add( ActBuildWork ) }
}

// trades is trading with the bank, one card (or coin) at a time, and with the
// other players.
func ( list *moveList ) trades() {
	view , legal , hand := list.view , list.view.Legal , list.hand()
	if trade := view.Trade; trade != nil && trade.From == view.You {
		for seat , terms := range trade.Responses {
			if terms == nil || terms.Answer == "decline" || !hand.Has( terms.Give ) || view.Players[ view.You ].Gold < terms.GiveGold { continue }
			list.add( ActAcceptTrade , arg{ "target" , seat } ).Trade = terms
		}
		list.add( ActCancelTrade )
	}
	if legal.CanBankTrade {
		for give := range view.Resources {
			rate := legal.Rates[ give ]
			if rate <= 0 || hand[ give ] < rate { continue }
			set := one( give , rate )
			for want := range view.Resources {
				if want != give && view.Bank[ want ] > 0 { list.add( ActBankTrade , arg{ "give" , set } , arg{ "want" , one( want , 1 ) } ) }
			}
			if view.GoldOn { list.add( ActBankTrade , arg{ "give" , set } , arg{ "want_gold" , 1 } ) }
		}
	}
	if legal.CanBuyResource { list.bank( ActBuyResource ) }
	if legal.CanOffer && ( hand.Total() > 0 || view.Players[ view.You ].Gold > 0 ) { list.add( ActOfferTrade ).Needs = []string{ "give" , "want" } }
}

// bank adds a move for each resource the bank has.
func ( list *moveList ) bank( kind string , args ...arg ) {
	for r , name := range ResourceNames {
		if list.view.Bank[ r ] > 0 { list.add( kind , append( slices.Clone( args ) , arg{ "resource" , name } )... ) }
	}
}

func ( list *moveList ) cards() {
	view := list.view
	if view.Cities == nil {
		for _ , card := range view.Legal.Playable {
			named := arg{ "card" , card }
			switch card {
			case Monopoly:
				for _ , name := range ResourceNames { list.add( ActPlayCard , named , arg{ "resource" , name } ) }
			case YearOfPlenty:
				for a , first := range ResourceNames {
					for b , second := range ResourceNames[ a: ] {
						if view.Bank.Has( one( a , 1 ).Plus( one( a + b , 1 ) ) ) { list.add( ActPlayCard , named , arg{ "resource" , first } , arg{ "resource2" , second } ) }
					}
				}
			default:
				list.add( ActPlayCard , named )
			}
		}
		return
	}
	if view.Legal.Knights == nil { return }
	for _ , play := range view.Legal.Knights.Cards {
		named := arg{ "card" , play.Card }
		names := []string{}
		switch play.Needs {
		case NeedNothing: list.add( ActPlayCard , named )
		case NeedVertex: list.each( ActPlayCard , "vertex" , play.Spots , named )
		case NeedEdge: list.each( ActPlayCard , "edge" , play.Spots , named )
		case NeedHex: list.each( ActPlayCard , "hex" , play.Spots , named )
		case NeedSeat: list.each( ActPlayCard , "target" , play.Spots , named )
		case NeedHexes:
			for i , hex := range play.Spots { list.each( ActPlayCard , "hex2" , play.Spots[ i + 1: ] , named , arg{ "hex" , hex } ) }
		case NeedResource: names = CardNames[ :NumResources ]
		case NeedCommodity: names = CardNames[ NumResources: ]
		case NeedCard: names = CardNames
		case NeedDice: list.add( ActPlayCard , named ).Needs = []string{ "dice" }
		}
		for _ , name := range names { list.add( ActPlayCard , named , arg{ "resource" , name } ) }
		list.each( ActPlayCard , "vertex" , play.Ports , named , arg{ "answer" , AnswerPort } )
	}
}

// knights is the builds and knights of Cities & Knights, and the knights of
// Barbarian Attack, which stand on edges.
func ( list *moveList ) knights() {
	view := list.view
	spot := "vertex"
	if view.Siege != nil { spot = "edge" }
	if legal := view.Legal.Knights; legal != nil {
		for _ , track := range legal.Improve { list.add( ActImprove , arg{ "track" , track } ) }
		if legal.CanWall { list.each( ActBuildWall , "vertex" , legal.Walls ) }
		if legal.CanRecruit { list.each( ActRecruitKnight , spot , legal.Recruit ) }
		if legal.CanPromote { list.each( ActPromoteKnight , spot , legal.Promote ) }
		if legal.CanActivate { list.each( ActActivateKnight , spot , legal.Activate ) }
		for _ , move := range legal.Moves {
			list.each( ActMoveKnight , "vertex" , move.To , arg{ "from" , move.From } )
			list.each( ActMoveKnight , "vertex" , move.Foes , arg{ "from" , move.From } )
		}
		list.each( ActChaseRobber , "vertex" , legal.Chase )
		list.each( ActChasePirate , "vertex" , legal.ChasePirate )
		for _ , chase := range legal.ChaseRaiders { list.each( ActChaseRaider , "edge" , chase.Edges , arg{ "vertex" , chase.From } ) }
		for _ , seat := range legal.Offers {
			for r , name := range ResourceNames {
				if list.hand()[ r ] > 0 { list.add( ActOfferHarbor , arg{ "target" , seat } , arg{ "resource" , name } ) }
			}
		}
	}
	if view.Legal.Siege == nil { return }
	for _ , move := range view.Legal.Siege.Marches {
		from := arg{ "from" , move.From }
		list.each( ActMoveKnight , "edge" , move.Near , from )
		if view.Cities != nil || view.Siege.Spurred || list.hand().Has( MarchCost ) { list.each( ActMoveKnight , "edge" , move.Far , from ) }
		list.each( ActMoveKnight , "edge" , move.Foes , from )
	}
}

func ( list *moveList ) fish() {
	legal := list.view.Legal
	for _ , kind := range legal.FishBuys {
		buy := arg{ "fish" , kind }
		switch kind {
		case FishSteal: list.each( ActSpendFish , "target" , legal.FishSteal , buy )
		case FishResource: list.bank( ActSpendFish , buy )
		case FishRoad: list.each( ActSpendFish , "edge" , legal.FishRoads , buy )
		case FishShip: list.each( ActSpendFish , "edge" , legal.FishShips , buy )
		case FishBridge: list.each( ActSpendFish , "edge" , legal.FishBridges , buy )
		case FishSail: list.each( ActSpendFish , "ship" , legal.FishSails , buy )
		case FishMarch:
			for _ , move := range legal.FishMarches {
				list.each( ActSpendFish , "edge" , move.Near , buy , arg{ "from" , move.From } )
				list.each( ActSpendFish , "edge" , move.Far , buy , arg{ "from" , move.From } )
			}
		case FishCard:
			if list.view.Cities == nil { list.add( ActSpendFish , buy ) }
			for _ , card := range legal.FishCards { list.add( ActSpendFish , buy , arg{ "card" , card } ) }
		default:
			list.add( ActSpendFish , buy )
		}
	}
	list.each( ActPassBoot , "target" , legal.BootTo )
}

// tokens is what trade tokens buy in Catan for Two.
func ( list *moveList ) tokens() {
	legal := list.view.Legal.Duel
	if legal == nil { return }
	if legal.CanTrade { list.add( ActForcedTrade ) }
	if legal.CanTradeAll { list.add( ActForcedTrade , arg{ "take" , TakeAll } ) }
	if legal.CanSend {
		list.each( ActSendRobber , "hex" , legal.SendTo )
		if len( legal.SendTo ) == 0 { list.add( ActSendRobber ) }
	}
	if legal.CanCash {
		list.each( ActCashKnight , "vertex" , legal.Cash )
		if len( legal.Cash ) == 0 { list.add( ActCashKnight ) }
	}
}

func ( list *moveList ) wagon() {
	legal := list.view.Legal.Commerce
	if legal == nil { return }
	if legal.CanUpgrade { list.add( ActUpgradeWagon ) }
	for _ , step := range legal.Steps {
		move := list.add( ActMoveWagon , arg{ "vertex" , step.To } )
		move.MP , move.Gold = step.MP , step.Gold
	}
	if legal.CanBoost { list.add( ActBoostWagon ) }
	list.each( ActDriveOff , "edge" , legal.Drives )
	if legal.DriveBandit { list.add( ActDriveOff , arg{ "edge" , -1 } ) }
}

// voyage is the builds and ships of Explorers & Pirates.
func ( list *moveList ) voyage() {
	view , legal := list.view , list.view.Legal.Explorers
	if legal == nil { return }
	if legal.CanPort { list.each( ActBuildPort , "vertex" , legal.Ports ) }
	if legal.CanShip && !legal.Scrap { list.each( ActBuildShip , "edge" , legal.Ships ) }
	if legal.CanShip && legal.Scrap {
		// None left in stock: one on the board makes way.
		for _ , ship := range view.Explorers.Ships {
			if ship.Seat == view.You { list.each( ActBuildShip , "edge" , legal.Ships , arg{ "ship" , ship.ID } ) }
		}
	}
	if legal.CanSettler {
		list.each( ActBuildSettler , "vertex" , legal.SettlerPorts )
		list.each( ActBuildSettler , "ship" , legal.SettlerShips )
	}
	if legal.CanCrew {
		list.each( ActBuildCrew , "vertex" , legal.CrewPorts )
		list.each( ActBuildCrew , "ship" , legal.CrewShips )
	}
	if legal.CanNet { list.add( ActCastNet ) }
	if legal.CanSell {
		for r , name := range view.Resources {
			if list.hand()[ r ] > 0 { list.add( ActSellCard , arg{ "resource" , name } ) }
		}
	}
	// No ship moves while the seat's own offer is open.
	if view.Trade != nil { return }
	for _ , ship := range legal.Fleet {
		id := arg{ "ship" , ship.Ship }
		for _ , reach := range ship.Reach { list.add( ActSail , id , arg{ "edge" , reach.Edge } ).MP = reach.MP }
		if ship.CanBoost { list.add( ActBoostShip , id ) }
		for _ , stow := range ship.Loads { list.add( ActLoad , id , arg{ "vertex" , stow.Vertex } , arg{ "cargo" , stow.Cargo } ) }
		for _ , stow := range ship.Unloads { list.add( ActUnload , id , arg{ "vertex" , stow.Vertex } , arg{ "cargo" , stow.Cargo } ) }
		list.each( ActLandSettler , "vertex" , ship.Landings , id )
		list.each( ActLandCrew , "hex" , ship.Raids , id )
		list.each( ActBoardCrew , "hex" , ship.Boards , id )
		if ship.CanChase { list.add( ActChasePirate , id ) }
		list.each( ActCatchFish , "hex" , ship.Catches , id )
		if ship.Deliver { list.add( ActDeliverFish , id ) }
		if ship.DeliverSpice { list.add( ActDeliverSpice , id ) }
	}
}

// ---- choices -----------------------------------------------------------------

// choiceFields is the field that answers a kind of choice with one of its
// spots. The other kinds are in choice.
var choiceFields = map[ string ]string{
	ChoiceMetropolis: "vertex" , ChoicePillage: "vertex" , ChoiceRetreat: "vertex" , ChoiceDesertion: "vertex" , ChoiceTurncoat: "vertex" ,
	ChoiceNeutralRetreat: "vertex" , ChoiceNeutralDesertion: "vertex" ,
	ChoiceDesert: "hex" , ChoiceCapture: "hex" , ChoiceBribeFrom: "hex" , ChoiceBribeTo: "hex" , ChoiceLanding: "hex" , ChoicePush: "hex" ,
	ChoicePirateShip: "hex" , ChoiceDriveBandit: "hex" ,
	ChoiceQuake: "edge" , ChoiceWagon: "edge" , ChoiceMuster: "edge" , ChoiceRider: "edge" , ChoiceRaidFrom: "edge" , ChoiceRaidTo: "edge" ,
	ChoiceDrive: "edge" , ChoicePost: "edge" , ChoiceNeutralKnight: "edge" ,
	ChoiceRob: "target" ,
}

func ( list *moveList ) choice( choice Choice ) {
	view , legal , id := list.view , list.view.Legal , arg{ "choice" , choice.ID }
	resources := list.hand()
	for card := NumResources; card < NumCards; card++ { resources[ card ] = 0 }
	if field , found := choiceFields[ choice.Kind ]; found {
		// Where knights stand on edges, so do the choices about them.
		if view.Siege != nil && ( choice.Kind == ChoiceRetreat || choice.Kind == ChoiceDesertion ) { field = "edge" }
		list.each( ActChoose , field , choice.Spots , id )
	}
	switch choice.Kind {
	case ChoicePillage:
		if choice.Gold > 0 && view.Players[ view.You ].Gold >= choice.Gold { list.add( ActChoose , id , arg{ "answer" , AnswerPay } ) }
	case ChoiceTurncoat:
		list.add( ActChoose , id , arg{ "answer" , "decline" } )
	case ChoiceGold , ChoiceScience , ChoiceBounty:
		bank := view.Bank
		for card := NumResources; card < NumCards; card++ { bank[ card ] = 0 }
		list.pick( "want" , bank , choice.Count , id )
	case ChoiceDues:
		if legal.Knights != nil && legal.Knights.SeenHand != nil { list.pick( "want" , *legal.Knights.SeenHand , choice.Count , id ) }
	case ChoiceGift:
		list.pick( "give" , list.hand() , choice.Count , id )
	case ChoiceHandOver:
		if choice.Plain { list.pick( "give" , resources , choice.Count , id ) } else { list.pick( "give" , list.hand() , choice.Count , id ) }
	case ChoicePass:
		list.pick( "give" , resources , 1 , id )
	case ChoiceHelp:
		for _ , seat := range choice.Spots { list.pick( "give" , resources , 1 , id , arg{ "target" , seat } ) }
	case ChoiceDraw:
		for track , left := range view.Cities.Decks {
			if left > 0 { list.add( ActChoose , id , arg{ "track" , TrackNames[ track ] } ) }
		}
	case ChoiceProgress:
		for _ , card := range distinct( view.Players[ view.You ].Progress ) { list.add( ActChoose , id , arg{ "card" , card } ) }
	case ChoiceSpy:
		for _ , card := range distinct( legal.Knights.SeenCards ) { list.add( ActChoose , id , arg{ "card" , card } ) }
		list.add( ActChoose , id , arg{ "answer" , "decline" } )
	case ChoiceHarbor:
		for card := NumResources; card < NumCards; card++ {
			if list.hand()[ card ] > 0 { list.add( ActChoose , id , arg{ "resource" , CardNames[ card ] } ) }
		}
	case ChoiceNeutralRoad , ChoiceNeutralBridge , ChoiceNeutralSettlement , ChoiceNeutralPost , ChoiceNeutralPromotion:
		field := "vertex"
		if choice.Kind == ChoiceNeutralRoad || choice.Kind == ChoiceNeutralBridge { field = "edge" }
		for side , spots := range choice.Sides { list.each( ActChoose , field , spots , id , arg{ "target" , side } ) }
	case ChoiceBid:
		// Passing first; a bid is any number of the two cards that vote.
		list.add( ActChoose , id , arg{ "give" , Res{} } )
		if votes := view.votes( resources ); votes > 0 || view.votes( list.hand() ) > 0 {
			move := list.add( ActChoose , id )
			move.Needs = []string{ "give" }
			if view.Duel == nil { move.Needs , move.Places = []string{ "give" , "edge" } , choice.Spots }
		}
	}
}

// votes is how many cards of hand count in a Merchant Trains vote.
func ( view *View ) votes( hand Res ) ( count int ) {
	if view.Trains == nil { return }
	for _ , name := range view.Trains.Cards { count += hand[ Card( name ) ] }
	return
}

// pick adds each way to take count cards from these: spelled out for one or
// two cards, left open for more.
func ( list *moveList ) pick( field string , from Res , count int , args ...arg ) {
	send := func( cards Res ) { list.add( ActChoose , append( slices.Clone( args ) , arg{ field , cards } )... ) }
	switch count {
	case 1:
		for card , n := range from {
			if n > 0 { send( one( card , 1 ) ) }
		}
	case 2:
		for a := range from {
			for b := a; b < NumCards; b++ {
				if pair := one( a , 1 ).Plus( one( b , 1 ) ); from.Has( pair ) { send( pair ) }
			}
		}
	default:
		move := list.add( ActChoose , args... )
		move.Needs , move.Count = []string{ field } , count
	}
}

func distinct( names []string ) ( result []string ) {
	for _ , name := range names {
		if !slices.Contains( result , name ) { result = append( result , name ) }
	}
	return
}
