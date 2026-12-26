package engine

// How a computer player plays Cities & Knights. Like the rest of bot.go it
// sees only what its seat may. theory/03-cities-and-knights.md has the reasoning.

const (
	// botWatch is how many ships away from landing the barbarians are when a
	// bot starts to wake its knights.
	botWatch = 4
	// botSwapGain is what an Invention must gain a bot by more than, in pips
	// times cards, to be worth playing.
	botSwapGain = 2
	// botCampaign is the strength a bot wants for its stronghold on Corsair
	// Coast: one more than any die.
	botCampaign = 7
)

// shipsLeft is how many ship faces it takes for the barbarians to land.
func ( state *State ) shipsLeft() ( left int ) { left = ShipTrack - state.Cities.Ship; return }

// knightAim is the strength seat wants on the board: its share of what the
// barbarians bring and one more, so it is neither the weakest when they win
// nor out of the running for the point when they lose.
// In Barbarian Attack there is no fleet: it wants enough to free the worst hex
// beside its buildings (X-18).
func ( state *State ) knightAim( seat int ) ( strength int ) {
	if state.lances() {
		strength = max( 3 , state.worstCamp( seat ) + 1 )
		return
	}
	total , _ := state.defense()
	strength = ( total + len( state.Players ) - 1 ) / len( state.Players )
	if len( state.cityCorners( seat , true ) ) > 0 { strength++ }
	// On Corsair Coast they also arm the line: enough to beat any die (C-15).
	if state.campaigning( seat ) { strength = max( strength , botCampaign ) }
	return
}

// campaigning is whether seat's line on Corsair Coast is far enough out that
// its knights are what it needs next.
func ( state *State ) campaigning( seat int ) ( result bool ) {
	if state.mode() != corsairsMode { return }
	result = state.stronghold( seat ).Lairs > 0 && len( state.Players[ seat ].Line ) >= 3
	return
}

// botAlarm is whether seat's knights are needed soon: the fleet is close, in
// Barbarian Attack a hex of its own is one barbarian from falling, or on
// Corsair Coast its line is on the way.
func ( state *State ) botAlarm( seat int ) ( result bool ) {
	result = state.shipsLeft() <= botWatch || state.campaigning( seat )
	if state.lances() { result = state.worstCamp( seat ) >= SiegeFull - 1 }
	return
}

// knightGoals is what seat's defense wants: a knight to wake, and one to
// recruit or promote.
func ( state *State ) knightGoals( seat int ) ( wake []botGoal , grow []botGoal ) {
	asleep := state.knightSpots( seat , func( piece KnightPiece ) bool { return !piece.Active } )
	levels , awake := 0 , state.contribution( seat )
	for _ , vertex := range state.knightSpots( seat , anyKnight ) { levels += state.knightOn( vertex ).Level }
	aim := state.knightAim( seat )
	if len( asleep ) > 0 && awake < aim {
		best := asleep[ 0 ]
		for _ , vertex := range asleep {
			if state.knightOn( vertex ).Level > state.knightOn( best ).Level { best = vertex }
		}
		wake = []botGoal{ { kind: ActActivateKnight , cost: CostActivate , vertex: best , edge: best } }
	}
	if levels < aim {
		if state.knightsLeft( seat , 1 ) > 0 {
			if vertex := state.botPost( seat ); vertex >= 0 { grow = []botGoal{ { kind: ActRecruitKnight , cost: CostKnight , vertex: vertex , edge: vertex } } }
		}
		if up := state.promotable( seat ); len( grow ) == 0 && len( up ) > 0 { grow = []botGoal{ { kind: ActPromoteKnight , cost: CostKnight , vertex: up[ 0 ] , edge: up[ 0 ] } } }
	}
	return
}

// citiesGoals is the base game's goals with the expansion's among them: what
// the defense needs now first, an improvement it can pay for, the base goals,
// and then the rest.
func ( state *State ) citiesGoals( p *BotProfile , seat int , base []botGoal ) ( goals []botGoal ) {
	near := state.botAlarm( seat )
	wake , grow := state.knightGoals( seat )
	improve , ready := state.botImprove( seat )
	// A planning bot has weighed the improvements among the base goals.
	if state.planning( p ) { improve , ready = botGoal{} , false }
	if near { goals = append( append( goals , wake... ) , grow... ) }
	if ready { goals = append( goals , improve ) }
	goals = append( goals , base... )
	if !near { goals = append( goals , grow... ) }
	if improve.kind != "" && !ready { goals = append( goals , improve ) }
	if walls := state.wallSpots( seat ); len( walls ) > 0 { goals = append( goals , botGoal{ kind: ActBuildWall , cost: CostWall , vertex: walls[ 0 ] } ) }
	return
}

// botImprove is the improvement seat wants next: the one it can pay for that
// gets furthest, or else the one it is fewest cards short of.
func ( state *State ) botImprove( seat int ) ( goal botGoal , ready bool ) {
	hand , best := state.Players[ seat ].Hand , -1 << 30
	for track , name := range TrackNames {
		if !state.improvable( seat , track ) { continue }
		level , cost := state.level( seat , track ) , state.improveCost( seat , track )
		value := level
		// A metropolis in reach is worth two points.
		if level + 1 >= ImproveClaim && state.holder( track ) != seat && ( state.holder( track ) < 0 || ( level + 1 == ImproveMax && state.level( state.holder( track ) , track ) < ImproveMax ) ) { value += 20 }
		if state.holder( track ) == seat { value += 5 }
		if hand.Has( cost ) { value += 100 } else { value -= 3 * max( 0 , cost[ trackCard[ track ] ] - hand[ trackCard[ track ] ] ) }
		if value > best {
			best , ready = value , hand.Has( cost )
			goal = botGoal{ kind: ActImprove , cost: cost , track: name }
		}
	}
	return
}

// botPost is where seat would recruit: a corner it could never settle before
// one it could, -1 for nowhere worth it.
func ( state *State ) botPost( seat int ) ( vertex int ) {
	vertex = -1
	if state.lances() {
		if spots := state.recruitSpots( seat ); len( spots ) > 0 { vertex = spots[ 0 ] }
		return
	}
	for _ , spot := range state.recruitSpots( seat ) {
		if !state.Board.clearSpot( spot ) {
			vertex = spot
			return
		}
		if vertex < 0 { vertex = spot }
	}
	if len( state.settlementSpots( seat , false ) ) == 1 && state.Players[ seat ].Settlements > 0 { vertex = -1 }
	return
}

// botCities is a move the goals do not cover: one that costs nothing.
func ( state *State ) botCities( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if state.Cities.Promotions > 0 {
		if spots := state.promotable( seat ); len( spots ) > 0 {
			action , ok = Action{ Type: ActPromoteKnight , Vertex: spots[ 0 ] , Edge: spots[ 0 ] } , true
			return
		}
	}
	// Drive the bandit off our own hexes, or the pirate off our ships, when
	// there is time to wake again.
	if state.shipsLeft() > 2 || state.Players[ seat ].Hand[ Grain ] > 0 {
		if chasers := state.chasers( seat , state.Board.Robber ); len( chasers ) > 0 && state.blockValue( p , seat , state.Board.Robber ) < 0 {
			action , ok = Action{ Type: ActChaseRobber , Vertex: chasers[ 0 ] } , true
			return
		}
		if chasers := state.pirateChasers( seat ); len( chasers ) > 0 && state.shipsBeside( seat , state.Board.Pirate ) > 0 {
			action , ok = Action{ Type: ActChasePirate , Vertex: chasers[ 0 ] } , true
			return
		}
		// Or a barbarian off our road or out of our wagon's way (X-17).
		for _ , chase := range state.raiderChases( seat ) {
			for _ , edge := range chase.Edges {
				if state.raiderWorth( p , seat , edge , false ) >= 0 { continue }
				action , ok = Action{ Type: ActChaseRaider , Vertex: chase.From , Edge: edge } , true
				return
			}
		}
	}
	// And a weaker knight off our routes.
	if state.shipsLeft() > botWatch && state.Players[ seat ].Hand[ Grain ] > 0 {
		for _ , move := range state.knightMoves( seat ) {
			if len( move.Foes ) == 0 { continue }
			action , ok = Action{ Type: ActMoveKnight , From: move.From , Vertex: move.Foes[ 0 ] } , true
			return
		}
	}
	for rival , left := range state.Cities.Offers {
		if left == 0 { continue }
		if card := state.botLeast( p , seat ); card >= 0 {
			action , ok = Action{ Type: ActOfferHarbor , Target: rival , Resource: CardNames[ card ] } , true
			return
		}
	}
	for _ , play := range state.cardPlays( seat ) {
		if action , ok = state.botProgress( p , seat , play ); ok { return }
	}
	return
}

// botLeast is the resource in seat's hand it needs least, -1 for none.
func ( state *State ) botLeast( p *BotProfile , seat int ) ( card int ) {
	need , hand := state.botNeed( p , seat ) , state.Players[ seat ].Hand
	card = -1
	for r := 0; r < NumResources; r++ {
		if hand[ r ] > 0 && ( card < 0 || need[ r ] < need[ card ] ) { card = r }
	}
	return
}

// botWish is the card from..to seat needs most.
func ( state *State ) botWish( p *BotProfile , seat int , from int , to int ) ( card int ) {
	need := state.botNeed( p , seat )
	card = from
	for r := from; r < to; r++ {
		if need[ r ] > need[ card ] { card = r }
	}
	return
}

// botAlchemy sets the dice: the sum that pays seat most, with the red die
// where it also draws a card.
func ( state *State ) botAlchemy( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if state.cardPlay( seat , Alchemy ) == nil || !contains( state.Players[ seat ].Progress , Alchemy ) { return }
	pays := map[ int ]int{}
	for i , hex := range state.Board.Hexes {
		if i == state.Board.Robber || state.conquered( i ) { continue }
		for _ , index := range hex.Vertices {
			vertex := state.Board.Vertices[ index ]
			if vertex.Owner < 0 { continue }
			got := state.hexYield( hex.Terrain , vertex.City ).Total()
			if hex.Terrain == GoldField { got = state.hexYield( Fields , vertex.City ).Total() }
			if vertex.Owner == seat { pays[ hex.Number ] += 3 * got } else { pays[ hex.Number ] -= got }
		}
	}
	best := -1 << 30
	for red := 1; red <= 6; red++ {
		for white := 1; white <= 6; white++ {
			if red + white == 7 || state.rerolls( [ 2 ]int{ red , white } ) { continue }
			value := pays[ red + white ] * 10 - red
			if value > best { best , action = value , Action{ Type: ActPlayCard , Card: Alchemy , Dice: [ 2 ]int{ red , white } } }
		}
	}
	ok = true
	return
}

// botProgress plays a progress card when it does seat some good now.
func ( state *State ) botProgress( p *BotProfile , seat int , play CardPlay ) ( action Action , ok bool ) {
	action = Action{ Type: ActPlayCard , Card: play.Card }
	leader := func() ( rival int ) {
		best := -1
		rival = play.Spots[ 0 ]
		for _ , spot := range play.Spots {
			// A neutral color only when no rival can be hit (X-22).
			if state.neutralSide( spot ) >= 0 { continue }
			if value := state.threat( p , spot ) * 10 + state.Players[ spot ].Hand.Total(); value > best { best , rival = value , spot }
		}
		return
	}
	switch play.Card {
	case Crane:
		// Only with the improvement it then pays for.
		if state.Cities.Cranes > 0 { return }
		for track := range TrackNames {
			if !state.improvable( seat , track ) { continue }
			cost := state.level( seat , track )
			if state.Players[ seat ].Hand[ trackCard[ track ] ] == cost { ok = true }
		}
	case Engineering:
		action.Vertex , ok = play.Spots[ 0 ] , true
	case Invention:
		action.Hex , action.Hex2 , ok = state.botSwap( seat , play.Spots )
	case Medicine:
		scarce , have , best := state.scarcity( p ) , state.production( seat ) , -1
		if len( play.Spots ) == 0 {
			action.Vertex , action.Answer , ok = play.Ports[ 0 ] , AnswerPort , true
			break
		}
		for _ , spot := range play.Spots {
			if value := state.spotValue( p , seat , spot , scarce , have ); value > best { best , action.Vertex = value , spot }
		}
		ok = true
	case RoadBuilding:
		way := state.botRoute( p , seat , -1 )
		ok = state.cracked( seat ) || ( way.edge >= 0 && state.fits( seat , way , -1 ) )
	case Merchant:
		best := -1
		for _ , hex := range play.Spots {
			resource , produces := terrainResource[ state.Board.Hexes[ hex ].Terrain ]
			if !produces { continue }
			if value := state.production( seat )[ resource ]; value > best { best , action.Hex = value , hex }
		}
		ok = best >= 0 && state.Cities.Trader != seat
	case MerchantFleet:
		hand , most := state.Players[ seat ].Hand , 3
		rates := state.Rates( seat )
		for card := range hand {
			if hand[ card ] > most && rates[ card ] > 2 { most , action.Resource , ok = hand[ card ] , CardNames[ card ] , true }
		}
	case ResourceMonopoly:
		action.Resource , ok = CardNames[ state.botWish( p , seat , 0 , NumResources ) ] , true
	case TradeMonopoly:
		action.Resource , ok = CardNames[ state.botWish( p , seat , NumResources , NumCards ) ] , true
	case Diplomacy:
		// A rival's road, the leader's first, and only where it cuts the longest.
		for _ , edge := range play.Spots {
			owner , side := state.Board.Edges[ edge ].Owner , state.Board.Edges[ edge ].Side
			if side > 0 {
				if state.Duel.Route == side - 1 { action.Edge , ok = edge , true }
				continue
			}
			if owner != seat && owner == state.LongestRoad { action.Edge , ok = edge , true }
		}
	case Encouragement:
		ok = state.botAlarm( seat )
	case GuildDues , Espionage , Treason:
		action.Target , ok = leader() , true
	case Intrigue:
		ok = true
		if state.siege() { action.Hex = state.botCapture( seat , play.Spots ) } else { action.Vertex = play.Spots[ 0 ] }
	case Taxation:
		if state.commerce() {
			ok = state.botCommerceKnight( seat )
			break
		}
		ok = true
		if state.pirates() {
			state.botExplorersChoice( p , Choice{ Kind: ChoicePirateShip , Seat: seat , Spots: play.Spots } , &action )
			break
		}
		if state.unpoliced() {
			// Where the most players pay.
			most := 0
			for _ , hex := range play.Spots {
				if count := len( state.victims( hex ) ); count > most { most , action.Hex = count , hex }
			}
			break
		}
		action.Hex , _ = state.botRobberHex( p , seat )
	default:
		// Irrigation, Mining, Smithing, Commercial Harbor, Sabotage, Wedding.
		ok = true
	}
	return
}

// botSwap is the pair of hexes whose numbers seat gains most by exchanging.
func ( state *State ) botSwap( seat int , spots []int ) ( a int , b int , ok bool ) {
	weight := map[ int ]int{}
	for _ , hex := range spots {
		for _ , index := range state.Board.Hexes[ hex ].Vertices {
			vertex := state.Board.Vertices[ index ]
			if vertex.Owner < 0 { continue }
			got := state.hexYield( state.Board.Hexes[ hex ].Terrain , vertex.City ).Total()
			if state.Board.Hexes[ hex ].Terrain == GoldField { got = state.hexYield( Fields , vertex.City ).Total() }
			if vertex.Owner == seat { weight[ hex ] += got } else { weight[ hex ] -= got }
		}
	}
	best := botSwapGain
	for i , one := range spots {
		for _ , two := range spots[ i + 1: ] {
			more := pips( state.Board.Hexes[ two ].Number ) - pips( state.Board.Hexes[ one ].Number )
			if value := more * ( weight[ one ] - weight[ two ] ); value > best { best , a , b , ok = value , one , two , true }
		}
	}
	return
}

// ---- choices -------------------------------------------------------------------

// anyCities fills in an answer that is always allowed.
func ( state *State ) anyCities( choice Choice , action *Action ) {
	some := func( hand Res , count int ) ( cards Res ) {
		for r := 0; r < NumCards && count > 0; r++ {
			cards[ r ] = min( hand[ r ] , count )
			count -= cards[ r ]
		}
		return
	}
	switch choice.Kind {
	case ChoiceScience:
		action.Want = state.botGold( Res{} , choice.Count )
	case ChoiceDesert:
		action.Hex = first( choice.Spots )
	case ChoiceDraw:
		action.Track = state.decksLeft()[ 0 ]
	case ChoiceProgress:
		action.Card = state.Players[ choice.Seat ].Progress[ 0 ]
	case ChoiceDues:
		action.Want = some( state.Players[ choice.Other ].Hand , choice.Count )
	case ChoiceGift:
		action.Give = some( state.Players[ choice.Seat ].Hand , choice.Count )
	case ChoiceHarbor:
		for _ , card := range trackCard {
			if state.Players[ choice.Seat ].Hand[ card ] > 0 { action.Resource = CardNames[ card ] }
		}
	case ChoiceSpy , ChoiceTurncoat:
		action.Answer = "decline"
	default:
		action.Vertex = first( choice.Spots )
		// A knight's spot may be a side (X-18).
		if state.lances() { action.Edge = action.Vertex }
	}
}

// botCitiesChoice betters anyCities where it matters to a computer player.
func ( state *State ) botCitiesChoice( p *BotProfile , choice Choice , action *Action ) {
	seat := choice.Seat
	switch choice.Kind {
	case ChoiceScience:
		action.Want = state.botGold( state.botNeed( p , seat ) , choice.Count )
	case ChoicePillage , ChoiceMetropolis:
		// A city is worth a point and its cards: paying is better unless the
		// wealth tiles it would cost are worth more (X-21).
		if choice.Gold > 0 {
			player := &state.Players[ seat ]
			before := state.wealthPoints( seat )
			player.Gold -= choice.Gold
			if before - state.wealthPoints( seat ) <= 1 { action.Answer = AnswerPay }
			player.Gold += choice.Gold
		}
		// The poorest city is the one to lose, the best the one to keep safe.
		scarce , have , best := state.scarcity( p ) , state.production( seat ) , -1 << 30
		for _ , spot := range choice.Spots {
			value := state.spotValue( p , seat , spot , scarce , have )
			if state.Board.Vertices[ spot ].Wall { value += 20 }
			if choice.Kind == ChoicePillage { value = -value }
			if value > best { best , action.Vertex = value , spot }
		}
	case ChoiceDraw:
		most := -1
		for track , deck := range state.Cities.Decks {
			if len( deck ) > most { most , action.Track = len( deck ) , TrackNames[ track ] }
		}
	case ChoiceProgress:
		least := 1 << 30
		for _ , kind := range state.Players[ seat ].Progress {
			if worth := progressWorth( kind ); worth < least { least , action.Card = worth , kind }
		}
	case ChoiceDues:
		need , hand := state.botNeed( p , seat ) , state.Players[ choice.Other ].Hand
		want := Res{}
		for n := choice.Count; n > 0; n-- {
			pick := -1
			for r := range hand {
				if hand[ r ] > want[ r ] && ( pick < 0 || need[ r ] > need[ pick ] ) { pick = r }
			}
			want[ pick ]++
			need[ pick ] -= 4
		}
		action.Want = want
	case ChoiceGift:
		action.Give = state.botSpare( p , seat , choice.Count )
	case ChoiceHarbor:
		need , pick := state.botNeed( p , seat ) , -1
		for _ , card := range trackCard {
			if state.Players[ seat ].Hand[ card ] > 0 && ( pick < 0 || need[ card ] < need[ pick ] ) { pick = card }
		}
		action.Resource = CardNames[ pick ]
	case ChoiceSpy:
		best := -1
		for _ , kind := range state.Players[ choice.Other ].Progress {
			if worth := progressWorth( kind ); worth > best { best , action.Card , action.Answer = worth , kind , "" }
		}
	case ChoiceDesertion:
		weakest := 1 << 30
		for _ , spot := range choice.Spots {
			value := state.knightOn( spot ).Level * 2
			if state.knightOn( spot ).Active { value++ }
			if value < weakest { weakest , action.Vertex , action.Edge = value , spot , spot }
		}
	case ChoiceTurncoat:
		action.Answer , action.Vertex = "" , choice.Spots[ 0 ]
		for _ , spot := range choice.Spots {
			if !state.Board.clearSpot( spot ) {
				action.Vertex = spot
				break
			}
		}
	}
}
