package engine

import (
	rand "math/rand/v2"
)

// The progress cards (spec C-10 and C-11): what each needs to be played, what
// it does, and the choices it leaves to others.

// Progress card kinds. Road building is RoadBuilding, as in the base game.
const (
	Alchemy          = "alchemy"
	Crane            = "crane"
	Engineering      = "engineering"
	Invention        = "invention"
	Irrigation       = "irrigation"
	Medicine         = "medicine"
	Mining           = "mining"
	Smithing         = "smithing"
	Printing         = "printing"
	CommercialHarbor = "commercial_harbor"
	GuildDues        = "guild_dues"
	Merchant         = "merchant"
	MerchantFleet    = "merchant_fleet"
	ResourceMonopoly = "resource_monopoly"
	TradeMonopoly    = "trade_monopoly"
	Constitution     = "constitution"
	Diplomacy        = "diplomacy"
	Encouragement    = "encouragement"
	Espionage        = "espionage"
	Intrigue         = "intrigue"
	Sabotage         = "sabotage"
	Taxation         = "taxation"
	Treason          = "treason"
	Wedding          = "wedding"
)

// progressCards is every deck's contents (C-2.6). worth is how much a bot
// minds losing one.
var progressCards = []struct {
	kind   string
	track  int
	copies int
	worth  int
}{
	{ Alchemy , Science , 2 , 3 } , { Crane , Science , 2 , 4 } , { Engineering , Science , 1 , 3 } , { Invention , Science , 2 , 3 } ,
	{ Irrigation , Science , 2 , 5 } , { Medicine , Science , 2 , 7 } , { Mining , Science , 2 , 6 } , { RoadBuilding , Science , 2 , 6 } ,
	{ Smithing , Science , 2 , 5 } , { Printing , Science , 1 , 9 } ,
	{ CommercialHarbor , Trading , 2 , 4 } , { GuildDues , Trading , 2 , 6 } , { Merchant , Trading , 6 , 7 } , { MerchantFleet , Trading , 2 , 3 } ,
	{ ResourceMonopoly , Trading , 4 , 7 } , { TradeMonopoly , Trading , 2 , 6 } ,
	{ Constitution , Politics , 1 , 9 } , { Diplomacy , Politics , 2 , 2 } , { Encouragement , Politics , 2 , 4 } , { Espionage , Politics , 3 , 5 } ,
	{ Intrigue , Politics , 2 , 2 } , { Sabotage , Politics , 2 , 4 } , { Taxation , Politics , 2 , 6 } , { Treason , Politics , 2 , 5 } , { Wedding , Politics , 2 , 6 } ,
}

// progressTrack is the deck a kind of card belongs to, -1 for none.
func progressTrack( kind string ) ( track int ) {
	track = -1
	for _ , card := range progressCards {
		if card.kind == kind { track = card.track }
	}
	return
}

func progressWorth( kind string ) ( worth int ) {
	for _ , card := range progressCards {
		if card.kind == kind { worth = card.worth }
	}
	return
}

// What a card asks for when it is played (CardPlay.Needs): the Action field
// that answers is named beside each.
const (
	NeedNothing   = ""
	NeedVertex    = "vertex"    // vertex
	NeedEdge      = "edge"      // edge
	NeedHex       = "hex"       // hex
	NeedHexes     = "hexes"     // hex and hex2
	NeedSeat      = "seat"      // target
	NeedResource  = "resource"  // resource, one of the five
	NeedCommodity = "commodity" // resource, a commodity
	NeedCard      = "card"      // resource, either
	NeedDice      = "dice"      // dice
)

// CardPlay is a progress card seat may play now, and what it may be aimed at.
type CardPlay struct {
	Card  string `json:"card"`
	Needs string `json:"needs"`
	Spots []int  `json:"spots"`
	// Ports is the settlements a Medicine card may make harbor settlements, in
	// Explorers & Pirates (X-24).
	Ports []int  `json:"ports,omitempty"`
}

// AnswerPort is the answer that has a Medicine card make a harbor settlement
// and not a city.
const AnswerPort = "harbor"

// cardPlays is every kind of progress card seat may play right now.
func ( state *State ) cardPlays( seat int ) ( plays []CardPlay ) {
	plays = []CardPlay{}
	if state.Cities == nil || seat != state.Actor { return }
	seen := map[ string ]bool{}
	for _ , kind := range state.Players[ seat ].Progress {
		if seen[ kind ] { continue }
		seen[ kind ] = true
		if play := state.cardPlay( seat , kind ); play != nil { plays = append( plays , *play ) }
	}
	return
}

// cardPlay is how seat could play this kind now, nil when it cannot or when it
// would do nothing.
func ( state *State ) cardPlay( seat int , kind string ) ( play *CardPlay ) {
	if kind == Alchemy {
		if state.Phase == PhaseRoll && !state.betweenRolls() && state.Cities.Alchemy[ 0 ] == 0 { play = &CardPlay{ Card: kind , Needs: NeedDice , Spots: []int{} } }
		return
	}
	// Once a wagon is on its way the turn holds nothing else (T-11.6).
	if state.Phase != PhaseMain || state.marching() { return }
	player := state.Players[ seat ]
	needs , spots , fine := NeedNothing , []int{} , false
	aim := func( need string , list []int ) { needs , spots , fine = need , list , len( list ) > 0 }
	switch kind {
	case Crane:
		for track := range TrackNames {
			if state.improvable( seat , track ) { fine = true }
		}
	case Engineering:
		aim( NeedVertex , state.wallSpots( seat ) )
	case Invention:
		aim( NeedHexes , state.swappable() )
	case Irrigation , Mining:
		fine = state.harvest( seat , kind ).Total() > 0
	case Medicine:
		if player.Hand.Has( CostMedicine ) && state.cityPiece( seat ) { aim( NeedVertex , state.citySpots( seat ) ) }
		if state.explorers() && player.Hand.Has( CostMedicinePort ) {
			if ports := state.portSpots( seat ); len( ports ) > 0 {
				play = &CardPlay{ Card: kind , Needs: NeedVertex , Spots: spots , Ports: ports }
				return
			}
		}
	case RoadBuilding:
		fine = state.freePieceFits( seat )
	case Smithing:
		fine = len( state.promotable( seat ) ) > 0
	case CommercialHarbor:
		fine = player.Hand.resources() > 0
	case GuildDues:
		aim( NeedSeat , state.rivals( seat , func( rival int ) bool { return state.Points( rival , false ) > state.Points( seat , false ) && state.Players[ rival ].Hand.Total() > 0 } ) )
	case Merchant:
		aim( NeedHex , state.merchantSpots( seat ) )
	case MerchantFleet:
		needs , fine = NeedCard , true
	case ResourceMonopoly:
		needs , fine = NeedResource , true
	case TradeMonopoly:
		needs , fine = NeedCommodity , true
	case Diplomacy:
		aim( NeedEdge , state.removable( seat ) )
	case Encouragement:
		fine = len( state.knightSpots( seat , func( piece KnightPiece ) bool { return !piece.Active } ) ) > 0
	case Espionage:
		aim( NeedSeat , state.rivals( seat , func( rival int ) bool { return len( state.Players[ rival ].Progress ) > 0 } ) )
	case Intrigue:
		// In Barbarian Attack it takes a barbarian prisoner (X-18).
		if state.siege() {
			aim( NeedHex , state.captives() )
			break
		}
		list := []int{}
		for i := range state.Board.Vertices {
			if state.rivalKnight( i , seat ) && state.onRoute( seat , i ) { list = append( list , i ) }
		}
		aim( NeedVertex , list )
	case Sabotage:
		fine = len( state.saboteurs( seat ) ) > 0
	case Taxation:
		// In Traders & Barbarians it moves a barbarian (X-17).
		if state.commerce() {
			fine = true
			break
		}
		// In Explorers & Pirates it puts one's own pirate ship to sea (X-24).
		if state.pirates() {
			aim( NeedHex , state.pirateHexes( state.Explorers.Pirate ) )
			break
		}
		// With no bandit to move it draws cards round any hex: in Barbarian
		// Attack (X-18), and on Corsair Coast (C-15) and in Land Ho! (X-24) once
		// the fleet has landed.
		if state.unpoliced() {
			if !state.siege() && state.Cities.Attacks == 0 { break }
			list := []int{}
			for i := range state.Board.Hexes {
				if len( state.victims( i ) ) > 0 { list = append( list , i ) }
			}
			aim( NeedHex , list )
			break
		}
		if state.Cities.Attacks > 0 { aim( NeedHex , state.robberSpots() ) }
	case Treason:
		aim( NeedSeat , state.rivals( seat , func( rival int ) bool { return len( state.knightSpots( rival , anyKnight ) ) > 0 } ) )
		// A neutral color's knights may desert too (X-22): its number follows
		// the seats'.
		if state.Duel != nil {
			for side := range state.Duel.Neutrals {
				if owner := state.neutralOwner( side ); len( state.knightSpots( owner , anyKnight ) ) > 0 { spots = append( spots , owner ) }
			}
			fine = len( spots ) > 0
		}
	case Wedding:
		fine = len( state.guests( seat ) ) > 0
	}
	if fine { play = &CardPlay{ Card: kind , Needs: needs , Spots: spots } }
	return
}

// unpoliced is whether the game has no bandit at all, so that a Taxation card
// only draws cards.
func ( state *State ) unpoliced() ( result bool ) {
	mode := state.mode()
	result = state.siege() || state.explorers() || ( mode != nil && mode.no_bandit )
	return
}

// rivals is the other seats ok accepts, in turn order after seat.
func ( state *State ) rivals( seat int , ok func( rival int ) bool ) ( seats []int ) {
	seats = []int{}
	for i := 1; i < len( state.Players ); i++ {
		if rival := ( seat + i ) % len( state.Players ); ok( rival ) { seats = append( seats , rival ) }
	}
	return
}

// saboteurs is who a Sabotage hits: no fewer points, and a hand to halve.
func ( state *State ) saboteurs( seat int ) ( seats []int ) {
	seats = state.rivals( seat , func( rival int ) bool { return state.Points( rival , false ) >= state.Points( seat , false ) && state.Players[ rival ].Hand.Total() >= 2 } )
	return
}

// guests is who brings a gift to a Wedding: more points, and a card to give.
func ( state *State ) guests( seat int ) ( seats []int ) {
	seats = state.rivals( seat , func( rival int ) bool { return state.Points( rival , false ) > state.Points( seat , false ) && state.Players[ rival ].Hand.Total() > 0 } )
	return
}

// swappable is the hexes whose numbers an Invention may move.
func ( state *State ) swappable() ( hexes []int ) {
	hexes = []int{}
	for i , hex := range state.Board.Hexes {
		// In Barbarian Attack only the middle of the island (X-18).
		if state.siege() && has( state.Siege.Coast , i ) { continue }
		switch hex.Number {
		case 0 , 2 , 6 , 8 , 12:
		default: hexes = append( hexes , i )
		}
	}
	return
}

// beside is the hexes that touch a building of seat's, those the barbarians
// have conquered aside: they make nothing and take no merchant (X-18).
func ( state *State ) beside( seat int ) ( hexes []int ) {
	hexes = []int{}
	for i , hex := range state.Board.Hexes {
		if state.conquered( i ) { continue }
		for _ , vertex := range hex.Vertices {
			if state.Board.Vertices[ vertex ].Owner == seat {
				hexes = append( hexes , i )
				break
			}
		}
	}
	return
}

func ( state *State ) merchantSpots( seat int ) ( hexes []int ) {
	hexes = []int{}
	for _ , hex := range state.beside( seat ) {
		// Never on gold (C-15), nor on a spice farm, which makes nothing (X-24).
		if state.Board.Hexes[ hex ].land() && state.Board.Hexes[ hex ].Terrain != GoldField && state.Board.Hexes[ hex ].Terrain != SpiceFarm && !( state.Cities.Trader == seat && state.Cities.Merchant == hex ) { hexes = append( hexes , hex ) }
	}
	return
}

// harvest is what Irrigation or Mining pays seat: 2 for each hex, or what the
// bank still has.
func ( state *State ) harvest( seat int , kind string ) ( got Res ) {
	terrain , resource := Fields , Grain
	if kind == Mining { terrain , resource = Mountains , Ore }
	for _ , hex := range state.beside( seat ) {
		if state.Board.Hexes[ hex ].Terrain == terrain { got[ resource ] += 2 }
	}
	got[ resource ] = min( got[ resource ] , state.Bank[ resource ] )
	return
}

// openRoads is every open road or ship, whoever owns it (C-11.3.1).
func ( state *State ) openRoads() ( edges []int ) {
	edges = []int{}
	for i , edge := range state.Board.Edges {
		if edge.Owner >= 0 && state.openPiece( i ) { edges = append( edges , i ) }
	}
	return
}

// removable is the open roads a Diplomacy card of seat's may take up: not one a
// knight needs to stand on, nor a damaged one of seat's own (X-17). In
// Rivers of Catan it never touches a bridge, and a road at the river costs a
// gold (X-21). At sea it leaves the ships a map holds in place (C-15).
func ( state *State ) removable( seat int ) ( edges []int ) {
	edges = []int{}
	for _ , edge := range state.openRoads() {
		side := state.Board.Edges[ edge ]
		if state.strands( side.Owner , edge ) || ( side.Owner == seat && side.Damaged ) { continue }
		if state.Board.bridgeSite( edge ) || state.Players[ seat ].Gold < state.riverToll( edge ) { continue }
		if mode := state.mode(); mode != nil && mode.moored != nil && state.Board.Edges[ edge ].ship() && mode.moored( state , state.Board.Edges[ edge ].Owner , edge ) { continue }
		edges = append( edges , edge )
	}
	edges = append( edges , state.neutralRemovable()... )
	return
}

// dealProgress is seat's progress cards and the decks after an admin gives it
// exactly these kinds. Nothing is changed here.
func ( state *State ) dealProgress( seat int , kinds []string ) ( hand []string , decks [ NumTracks ][]string , err error ) {
	for track , deck := range state.Cities.Decks { decks[ track ] = append( []string{} , deck... ) }
	for _ , kind := range state.Players[ seat ].Progress {
		track := progressTrack( kind )
		decks[ track ] = append( decks[ track ] , kind )
	}
	hand = []string{}
	for _ , kind := range kinds {
		track , index := progressTrack( kind ) , -1
		if track < 0 || kind == Printing || kind == Constitution {
			err = refuse( "not a progress card for a hand: " + kind )
			return
		}
		for i , card := range decks[ track ] {
			if card == kind { index = i }
		}
		if index < 0 {
			err = refuse( "the deck has no " + kind + " card left to give" )
			return
		}
		decks[ track ] = append( decks[ track ][ :index ] , decks[ track ][ index + 1: ]... )
		hand = append( hand , kind )
	}
	return
}

// ---- playing one -------------------------------------------------------------

func ( state *State ) playProgress( rng *rand.Rand , seat int , action Action ) ( err error ) {
	var play *CardPlay
	for _ , held := range state.cardPlays( seat ) {
		if held.Card == action.Card { play = &held }
	}
	if play == nil {
		err = refuse( "you cannot play that card now" )
		return
	}
	if err = state.aimed( *play , action ); err != nil { return }
	state.dropProgress( seat , action.Card )
	args := map[ string ]any{ "card": action.Card }
	switch play.Needs {
	case NeedSeat: args[ "target" ] = action.Target
	case NeedResource , NeedCommodity , NeedCard: args[ "resource" ] = action.Resource
	case NeedDice: args[ "dice" ] = action.Dice
	case NeedHex , NeedHexes: args[ "hex" ] = action.Hex
	}
	state.log( seat , "play_card" , args )
	cities , player := state.Cities , &state.Players[ seat ]
	switch action.Card {
	case Alchemy:
		cities.Alchemy = action.Dice
	case Crane:
		cities.Cranes++
	case Engineering:
		state.raiseWall( seat , action.Vertex )
	case Invention:
		a , b := &state.Board.Hexes[ action.Hex ] , &state.Board.Hexes[ action.Hex2 ]
		a.Number , b.Number = b.Number , a.Number
		// A captured lair shows its number too (X-24).
		for _ , hex := range []int{ action.Hex , action.Hex2 } {
			if index := state.lairOn( hex ); index >= 0 { state.Explorers.Lairs[ index ].Number = state.Board.Hexes[ hex ].Number }
		}
		state.log( seat , "swap_numbers" , map[ string ]any{ "numbers": []int{ a.Number , b.Number } } )
	case Irrigation , Mining:
		state.gain( seat , state.harvest( seat , action.Card ) )
	case Medicine:
		if action.Answer == AnswerPort {
			state.pay( seat , CostMedicinePort )
			state.raisePort( seat , action.Vertex )
			break
		}
		state.pay( seat , CostMedicine )
		state.raiseCity( seat , action.Vertex )
		state.buildingRaised()
	case RoadBuilding:
		state.FreeRoads = state.freePieces( seat )
		state.interrupt( PhaseRoadBuilding )
	case Smithing:
		cities.Promotions += 2
	case CommercialHarbor:
		if cities.Offers == nil { cities.Offers = make( []int , len( state.Players ) ) }
		for rival := range cities.Offers {
			if rival != seat { cities.Offers[ rival ]++ }
		}
	case GuildDues:
		if count := state.Players[ action.Target ].Hand.Total(); count <= 2 {
			state.handOver( action.Target , seat , state.Players[ action.Target ].Hand )
		} else {
			state.ask( Choice{ Kind: ChoiceDues , Seat: seat , Count: 2 , Other: action.Target } )
		}
	case Merchant:
		cities.Merchant , cities.Trader = action.Hex , seat
	case MerchantFleet:
		cities.Fleet = append( cities.Fleet , Card( action.Resource ) )
	case ResourceMonopoly , TradeMonopoly:
		card , most := Card( action.Resource ) , 2
		if action.Card == TradeMonopoly { most = 1 }
		taken := 0
		for rival := range state.Players {
			if rival == seat { continue }
			count := min( most , state.Players[ rival ].Hand[ card ] )
			state.Players[ rival ].Hand[ card ] -= count
			taken += count
		}
		player.Hand[ card ] += taken
		state.log( seat , "card_gain" , map[ string ]any{ "got": one( card , taken ) } )
	case Diplomacy:
		edge := &state.Board.Edges[ action.Edge ]
		if side := edge.Side; side > 0 {
			edge.lift()
			state.Duel.Neutrals[ side - 1 ].Roads++
			state.log( seat , "remove_neutral_road" , map[ string ]any{ "edge": action.Edge , "side": side - 1 } )
			state.updateLongestRoad()
			break
		}
		owner , removed := edge.Owner , RebuildRoad
		if edge.ship() { removed = RebuildShip }
		edge.lift()
		if removed == RebuildShip { state.Players[ owner ].Ships++ } else { state.Players[ owner ].Roads++ }
		removal := map[ string ]any{ "target": owner , "edge": action.Edge }
		if toll := state.riverToll( action.Edge ); toll > 0 {
			player.Gold -= toll
			removal[ "gold" ] = toll
		}
		state.log( seat , "remove_" + removed , removal )
		if owner != seat {
			state.updateLongestRoad()
			break
		}
		// Its own player builds another of the same kind (C-11.3.1, C-15).
		cities.Rebuild = removed
		if state.freePieceFits( seat ) {
			// The longest route is settled once the piece is down again.
			state.FreeRoads = 1
			state.interrupt( PhaseRoadBuilding )
		} else {
			cities.Rebuild = ""
			state.updateLongestRoad()
		}
	case Encouragement:
		for _ , vertex := range state.knightSpots( seat , anyKnight ) { state.knightOn( vertex ).Active = true }
	case Espionage:
		state.ask( Choice{ Kind: ChoiceSpy , Seat: seat , Count: 1 , Other: action.Target } )
	case Intrigue:
		if state.siege() {
			state.capture( seat , action.Hex )
			break
		}
		piece := state.liftKnight( action.Vertex )
		state.logDisplaced( seat , piece , map[ string ]any{ "vertex": action.Vertex } )
		state.rehome( action.Vertex , piece )
		state.updateLongestRoad()
	case Sabotage:
		for _ , rival := range state.saboteurs( seat ) { state.Players[ rival ].Discard = state.Players[ rival ].Hand.Total() / 2 }
		state.interrupt( PhaseDiscard )
	case Taxation:
		if state.commerce() {
			state.raidStart( seat )
			break
		}
		// Everybody with a ship beside the pirate pays (X-24).
		if state.pirates() {
			state.sendPirate( seat , action.Hex )
			for _ , rival := range state.pirateTargets( seat , action.Hex ) { state.pirateRob( rng , seat , rival ) }
			break
		}
		if !state.unpoliced() {
			state.Board.Robber = action.Hex
			state.log( seat , "move_robber" , map[ string ]any{ "hex": action.Hex } )
		}
		for _ , rival := range state.victims( action.Hex ) { state.takeRandom( rng , seat , rival ) }
	case Treason:
		spots := state.knightSpots( action.Target , anyKnight )
		if side := state.neutralSide( action.Target ); side >= 0 {
			state.neutralTreason( seat , side )
		} else if len( spots ) == 1 {
			state.desert( action.Target , seat , spots[ 0 ] )
		} else {
			state.ask( Choice{ Kind: ChoiceDesertion , Seat: action.Target , Count: 1 , Other: seat , Spots: spots } )
		}
	case Wedding:
		for _ , rival := range state.guests( seat ) {
			hand := state.Players[ rival ].Hand
			if hand.Total() <= 2 {
				state.handOver( rival , seat , hand )
			} else {
				state.ask( Choice{ Kind: ChoiceGift , Seat: rival , Count: 2 , Other: seat } )
			}
		}
	}
	return
}

// aimed checks what an action aims a card at.
func ( state *State ) aimed( play CardPlay , action Action ) ( err error ) {
	fine := true
	switch play.Needs {
	case NeedVertex:
		fine = has( play.Spots , action.Vertex )
		if play.Card == Medicine && action.Answer == AnswerPort { fine = has( play.Ports , action.Vertex ) }
	case NeedEdge: fine = has( play.Spots , action.Edge )
	case NeedHex: fine = has( play.Spots , action.Hex )
	case NeedHexes: fine = action.Hex != action.Hex2 && has( play.Spots , action.Hex ) && has( play.Spots , action.Hex2 )
	case NeedSeat: fine = has( play.Spots , action.Target )
	case NeedResource: fine = Resource( action.Resource ) >= 0
	case NeedCommodity: fine = Card( action.Resource ) >= NumResources
	case NeedCard: fine = Card( action.Resource ) >= 0
	case NeedDice:
		for _ , n := range action.Dice {
			if n < 1 || n > 6 { fine = false }
		}
		// A roll that does not count cannot be chosen either (T-11.4).
		if fine && state.rerolls( action.Dice ) {
			err = refuse( "a 2 or a 12 is rolled again on this map: choose other dice" )
			return
		}
	}
	if !fine { err = refuse( "you cannot play that card that way" ) }
	return
}

// gain pays seat cards from the bank.
func ( state *State ) gain( seat int , got Res ) {
	state.Players[ seat ].Hand = state.Players[ seat ].Hand.Plus( got )
	state.Bank = state.Bank.Minus( got )
	state.log( seat , "card_gain" , map[ string ]any{ "got": got } )
}

// handOver moves cards from one hand to another. Which ones is between them.
func ( state *State ) handOver( from int , to int , cards Res ) {
	giver , taker := &state.Players[ from ] , &state.Players[ to ]
	giver.Hand = giver.Hand.Minus( cards )
	taker.Hand = taker.Hand.Plus( cards )
	entry := state.log( to , "hand_over" , map[ string ]any{ "target": from , "count": cards.Total() } )
	entry.Private = map[ string ]any{ "cards": cards }
	entry.Only = []int{ to , from }
}

// takeRandom moves a card drawn blind from rival to seat.
func ( state *State ) takeRandom( rng *rand.Rand , seat int , rival int ) {
	card := randomCard( rng , state.Players[ rival ].Hand )
	state.Players[ rival ].Hand[ card ]--
	state.Players[ seat ].Hand[ card ]++
	entry := state.log( seat , "steal" , map[ string ]any{ "target": rival } )
	entry.Private = map[ string ]any{ "resource": CardNames[ card ] }
	entry.Only = []int{ seat , rival }
}

// desert takes seat's knight off the board and lets by place one no stronger
// in the same state, free to act at once if it is active (Treason).
func ( state *State ) desert( seat int , by int , spot int ) {
	gone := state.liftKnight( spot )
	args := state.spotArgs( spot )
	args[ "level" ] = gone.Level
	if side := state.neutralSide( seat ); side >= 0 {
		args[ "side" ] = side
		state.log( by , "neutral_deserts" , args )
	} else {
		state.log( seat , "knight_deserts" , args )
	}
	state.updateLongestRoad()
	level := gone.Level
	for level > 0 && state.knightsLeft( by , level ) <= 0 { level-- }
	// In Barbarian Attack it stands where the other stood (X-18).
	if state.lances() {
		if level == 0 { return }
		joins := state.spotArgs( spot )
		joins[ "level" ] = level
		state.log( by , "knight_joins" , joins )
		state.placeKnight( spot , KnightPiece{ Seat: by , Level: level , Active: gone.Active , Ready: gone.Active } )
		return
	}
	spots := state.recruitSpots( by )
	if level == 0 || len( spots ) == 0 { return }
	state.ask( Choice{ Kind: ChoiceTurncoat , Seat: by , Count: 1 , Other: seat , Spots: spots , Knight: &KnightPiece{ Seat: by , Level: level , Active: gone.Active , Ready: gone.Active } } )
}

// offerHarbor is one Commercial Harbor exchange: a resource of seat's for a
// commodity target picks, or nothing when they have none (C-11.2).
func ( state *State ) offerHarbor( seat int , target int , name string ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if target < 0 || target >= len( state.Cities.Offers ) || state.Cities.Offers[ target ] == 0 {
		err = refuse( "you have no harbor offer left for that player" )
		return
	}
	card := Resource( name )
	if card < 0 || state.Players[ seat ].Hand[ card ] == 0 {
		err = refuse( "offer a resource you have" )
		return
	}
	state.Cities.Offers[ target ]--
	kinds , held := 0 , -1
	for _ , commodity := range trackCard {
		if state.Players[ target ].Hand[ commodity ] > 0 { kinds , held = kinds + 1 , commodity }
	}
	switch kinds {
	case 0:
		state.log( seat , "harbor_refused" , map[ string ]any{ "target": target } )
	case 1:
		state.swapHarbor( seat , target , card , held )
	default:
		state.ask( Choice{ Kind: ChoiceHarbor , Seat: target , Count: 1 , Other: seat , Resource: name } )
	}
	return
}

func ( state *State ) swapHarbor( seat int , target int , resource int , commodity int ) {
	mine , theirs := &state.Players[ seat ].Hand , &state.Players[ target ].Hand
	mine[ resource ]--
	theirs[ resource ]++
	theirs[ commodity ]--
	mine[ commodity ]++
	state.log( seat , "harbor_swap" , map[ string ]any{ "target": target , "give": one( resource , 1 ) , "want": one( commodity , 1 ) } )
}

// ---- what others choose --------------------------------------------------------

// Kinds of choice the expansion adds. The field of the action that answers is
// named beside each.
const (
	ChoiceScience    = "science"    // want: a resource, after a roll that paid nothing
	ChoiceMetropolis = "metropolis" // vertex: the city that gets it
	ChoicePillage    = "pillage"    // vertex: the city lost, or answer pay
	ChoiceDesert     = "desert"     // hex: the desert the bandit lands on
	ChoiceDraw       = "draw"       // track: the deck to draw from
	ChoiceProgress   = "progress"   // card: a progress card over the limit
	ChoiceRetreat    = "retreat"    // vertex: where a displaced knight goes
	ChoiceDues       = "dues"       // want: cards from the other's hand
	ChoiceGift       = "gift"       // give: cards for the other
	ChoiceHarbor     = "harbor"     // resource: the commodity given for Resource
	ChoiceSpy        = "spy"        // card: the other's progress card, or answer decline
	ChoiceDesertion  = "desertion"  // vertex: the knight that leaves
	ChoiceTurncoat   = "turncoat"   // vertex: where a knight joins, or answer decline
)

// AnswerPay is the answer that pays a choice's Gold instead of choosing.
const AnswerPay = "pay"

// ask puts a choice to a seat. Unlike owe it never adds to one already open.
func ( state *State ) ask( choice Choice ) {
	state.ChoiceSeq++
	choice.ID = state.ChoiceSeq
	state.Choices = append( state.Choices , choice )
}

// chooseCities answers a choice of the kinds above.
func ( state *State ) chooseCities( choice Choice , action Action ) ( err error ) {
	seat := choice.Seat
	spot := func( index int ) ( fine bool ) {
		fine = has( choice.Spots , index )
		if !fine { err = refuse( "choose one of the places shown" ) }
		return
	}
	switch choice.Kind {
	case ChoiceScience:
		err = state.takeGold( seat , choice.Count , action.Want )
	case ChoiceMetropolis:
		if spot( action.Vertex ) { state.claimMetropolis( seat , Track( choice.Track ) , action.Vertex ) }
	case ChoicePillage:
		if action.Answer == AnswerPay {
			err = state.saveCity( choice )
			return
		}
		if spot( action.Vertex ) { state.pillage( seat , action.Vertex ) }
	case ChoiceDesert:
		if spot( action.Hex ) { state.landRobber( action.Hex ) }
	case ChoiceDraw:
		track := Track( action.Track )
		if track < 0 || len( state.Cities.Decks[ track ] ) == 0 {
			err = refuse( "choose a track with cards left" )
			return
		}
		state.drawProgress( seat , track )
	case ChoiceProgress:
		if !state.dropProgress( seat , action.Card ) {
			err = refuse( "choose one of your progress cards" )
			return
		}
		state.log( seat , "drop_progress" , map[ string ]any{ "track": TrackNames[ progressTrack( action.Card ) ] } )
		if choice.Count > 1 { state.ask( Choice{ Kind: ChoiceProgress , Seat: seat , Count: choice.Count - 1 } ) }
	case ChoiceRetreat:
		if at := state.knightSpot( action ); spot( at ) { state.retreat( at , *choice.Knight ) }
	case ChoiceDues:
		if !action.Want.valid() || action.Want.Total() != choice.Count || !state.Players[ choice.Other ].Hand.Has( action.Want ) {
			err = refuse( "choose exactly the number of cards asked" )
			return
		}
		state.handOver( choice.Other , seat , action.Want )
	case ChoiceGift:
		if !action.Give.valid() || action.Give.Total() != choice.Count || !state.Players[ seat ].Hand.Has( action.Give ) {
			err = refuse( "choose exactly the number of cards asked" )
			return
		}
		state.handOver( seat , choice.Other , action.Give )
	case ChoiceHarbor:
		card := Card( action.Resource )
		if card < NumResources || state.Players[ seat ].Hand[ card ] == 0 {
			err = refuse( "choose a commodity you have" )
			return
		}
		state.swapHarbor( choice.Other , seat , Card( choice.Resource ) , card )
	case ChoiceSpy:
		if action.Answer == "decline" { return }
		if !contains( state.Players[ choice.Other ].Progress , action.Card ) {
			err = refuse( "choose one of their progress cards" )
			return
		}
		rival := &state.Players[ choice.Other ]
		for i , kind := range rival.Progress {
			if kind != action.Card { continue }
			rival.Progress = append( append( []string{} , rival.Progress[ :i ]... ) , rival.Progress[ i + 1: ]... )
			break
		}
		state.Players[ seat ].Progress = append( state.Players[ seat ].Progress , action.Card )
		entry := state.log( seat , "spy_card" , map[ string ]any{ "target": choice.Other } )
		entry.Private = map[ string ]any{ "card": action.Card }
		entry.Only = []int{ seat , choice.Other }
	case ChoiceDesertion:
		if at := state.knightSpot( action ); spot( at ) { state.desert( seat , choice.Other , at ) }
	case ChoiceTurncoat:
		if action.Answer == "decline" { return }
		if !spot( action.Vertex ) { return }
		state.log( seat , "knight_joins" , map[ string ]any{ "vertex": action.Vertex , "level": choice.Knight.Level } )
		state.placeKnight( action.Vertex , *choice.Knight )
	default:
		err = refuse( "you have nothing to choose" )
	}
	return
}
