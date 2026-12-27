// Package narrator puts a game into words: places by the tiles they touch,
// cards by name, the log, the status line and every open move. It is what the
// brief (server/routes/brief.go) is made of, for an agent that plays by voice.
//
// It works from one seat's view and nothing else, so it can say only what that
// seat may know. The words are in config/language.yaml: the page's own under
// game, and what only a voice needs under talk.
package narrator

import (
	fmt "fmt"
	slices "slices"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

type Narrator struct {
	view    *engine.View
	text    func( key string ) string
	// hexes, corners and sides are each place's name, no two the same.
	hexes   []string
	corners []string
	sides   []string
}

// New is a narrator for one view. text finds a key of language.yaml.
func New( view *engine.View , text func( key string ) string ) ( narrator *Narrator ) {
	narrator = &Narrator{ view: view , text: text }
	narrator.nameHexes()
	narrator.nameCorners()
	narrator.nameSides()
	return
}

// values fills a text's {placeholders}.
type values map[ string ]string

func ( narrator *Narrator ) fill( key string , with values ) ( result string ) {
	result = put( narrator.text( key ) , with )
	return
}

func put( text string , with values ) ( result string ) {
	pairs := make( []string , 0 , 2 * len( with ) )
	for name , value := range with { pairs = append( pairs , "{" + name + "}" , value ) }
	result = strings.NewReplacer( pairs... ).Replace( text )
	return
}

// count is fill for a number: key_one when it is 1 and there is such a text.
func ( narrator *Narrator ) count( key string , n int , with values ) ( result string ) {
	all := values{ "n": strconv.Itoa( n ) }
	for name , value := range with { all[ name ] = value }
	if n == 1 && narrator.text( key + "_one" ) != "" { key += "_one" }
	result = narrator.fill( key , all )
	return
}

// word is a short text of the game's, in lower case: it stands inside a
// sentence here.
func ( narrator *Narrator ) word( key string ) ( result string ) {
	result = strings.ToLower( narrator.text( key ) )
	return
}

func ( narrator *Narrator ) resource( name string ) ( result string ) {
	result = narrator.word( "game.resources." + name )
	return
}

func ( narrator *Narrator ) card( kind string ) ( result string ) {
	if result = narrator.text( "game.cards." + kind ); result == "" { result = narrator.text( "game.siege.cards." + kind ) }
	return
}

// Seat is a player's name, or past the players a neutral color's.
func ( narrator *Narrator ) Seat( seat int ) ( name string ) {
	view := narrator.view
	switch {
	case seat < 0:
	case seat < len( view.Players ):
		name = view.Players[ seat ].Name
	case view.Duel != nil && seat - len( view.Players ) < len( view.Duel.Neutrals ):
		name = narrator.neutral( seat - len( view.Players ) )
	}
	return
}

func ( narrator *Narrator ) neutral( side int ) ( name string ) {
	duel := narrator.view.Duel
	if duel == nil || side < 0 || side >= len( duel.Neutrals ) { return }
	name = narrator.fill( "game.duel.neutral" , values{ "color": narrator.text( "game.colors." + strconv.Itoa( duel.Neutrals[ side ].Color ) ) } )
	return
}

func ( narrator *Narrator ) seats( list []int ) ( names string ) {
	parts := []string{}
	for _ , seat := range list { parts = append( parts , narrator.Seat( seat ) ) }
	names = strings.Join( parts , ", " )
	return
}

// Cards is "2 brick, 3 wool", with any gold after it.
func ( narrator *Narrator ) Cards( cards engine.Res , gold int ) ( result string ) {
	parts := []string{}
	for card , n := range cards {
		if n > 0 { parts = append( parts , strconv.Itoa( n ) + " " + narrator.resource( engine.CardNames[ card ] ) ) }
	}
	if gold > 0 { parts = append( parts , narrator.fill( "game.traders.gold.amount" , values{ "n": strconv.Itoa( gold ) } ) ) }
	if len( parts ) == 0 { parts = append( parts , narrator.text( "game.trade.nothing" ) ) }
	result = strings.Join( parts , ", " )
	return
}

// Harbor is "wool 2:1" or "any 3:1".
func ( narrator *Narrator ) Harbor( resource int ) ( result string ) {
	result = narrator.text( "talk.harbor_any" )
	if resource >= 0 { result = narrator.fill( "talk.harbor" , values{ "resource": narrator.resource( engine.CardNames[ resource ] ) } ) }
	return
}

func ( narrator *Narrator ) harborNamed( name string ) ( result string ) {
	result = narrator.Harbor( slices.Index( engine.CardNames , name ) )
	return
}

// Trade is the open offer in words, "" without one.
func ( narrator *Narrator ) Trade() ( result string ) {
	trade := narrator.view.Trade
	if trade == nil { return }
	result = narrator.fill( "game.log.offer_trade" , values{ "name": narrator.Seat( trade.From ) ,
		"give": narrator.Cards( trade.Give , trade.GiveGold ) , "want": narrator.Cards( trade.Want , trade.WantGold ) } )
	return
}

// Offer is Trade for the player: what an offer made to them would cost.
func ( narrator *Narrator ) Offer() ( result string ) {
	result = narrator.Trade()
	trade := narrator.view.Trade
	if trade == nil || narrator.view.You < 0 || trade.From == narrator.view.You { return }
	result = narrator.fill( "talk.offer_to_you" , values{ "offer": result , "want": narrator.Cards( trade.Want , trade.WantGold ) , "give": narrator.Cards( trade.Give , trade.GiveGold ) } )
	return
}

// Answers is what each player has said to the open offer. A counter's terms
// are the offering player's, as the offer's are.
func ( narrator *Narrator ) Answers() ( result []string ) {
	trade := narrator.view.Trade
	if trade == nil { return }
	for seat , response := range trade.Responses {
		if seat == trade.From || seat == narrator.view.You && response == nil { continue }
		name := values{ "name": narrator.Seat( seat ) }
		if response == nil {
			result = append( result , narrator.fill( "talk.no_answer" , name ) )
			continue
		}
		if response.Answer == "counter" {
			name[ "give" ] , name[ "want" ] = narrator.Cards( response.Give , response.GiveGold ) , narrator.Cards( response.Want , response.WantGold )
			result = append( result , narrator.fill( "talk.counters" , name ) )
			continue
		}
		result = append( result , narrator.Seat( seat ) + " " + narrator.text( "game.trade.answer_" + response.Answer ) + "." )
	}
	return
}

// MyAnswer is what the seat has said to an offer made to it, "" for nothing.
func ( narrator *Narrator ) MyAnswer() ( result string ) {
	trade , you := narrator.view.Trade , narrator.view.You
	if trade == nil || you < 0 || trade.From == you || trade.Responses[ you ] == nil { return }
	key := "talk.answered." + trade.Responses[ you ].Answer
	if trade.Responses[ you ].Auto { key = "talk.answered.auto" }
	result = narrator.text( key )
	return
}

// Hand is the seat's cards in words, and its development or progress cards by
// name.
func ( narrator *Narrator ) Hand() ( hand string , cards []string ) {
	view := narrator.view
	if view.You < 0 || view.Players[ view.You ].Hand == nil { return }
	me := view.Players[ view.You ]
	hand = narrator.Cards( *me.Hand , me.Gold )
	for _ , card := range me.Dev {
		name := narrator.card( card.Kind )
		if card.Turn == view.TurnNo && card.Kind != engine.VictoryPoint { name = narrator.fill( "talk.new_card" , values{ "card": name } ) }
		cards = append( cards , name )
	}
	for _ , card := range me.Progress { cards = append( cards , narrator.card( card ) ) }
	return
}

// Player is what everyone may know of a seat, in one line.
func ( narrator *Narrator ) Player( seat int ) ( result string ) {
	view , player := narrator.view , narrator.view.Players[ seat ]
	parts := []string{ narrator.count( "talk.player.cards" , player.Cards , nil ) }
	add := func( key string , n int ) {
		if n > 0 { parts = append( parts , narrator.count( "talk.player." + key , n , nil ) ) }
	}
	add( "development" , player.DevCount )
	add( "progress" , player.ProgressCount )
	add( "knights" , player.Knights )
	add( "strength" , player.Strength )
	add( "road" , player.RoadLength )
	add( "gold" , player.Gold )
	add( "fish" , player.FishCount )
	add( "tokens" , player.TradeTokens )
	add( "cloth" , player.Cloth )
	add( "prisoners" , player.Prisoners )
	for track , level := range player.Levels {
		if level > 0 { parts = append( parts , narrator.text( "game.cities.tracks." + engine.TrackNames[ track ] ) + " " + strconv.Itoa( level ) ) }
	}
	if view.LongestRoad == seat { parts = append( parts , narrator.word( narrator.sea( "game.awards.longest_road" ) ) ) }
	if view.LargestArmy == seat { parts = append( parts , narrator.word( "game.awards.largest_army" ) ) }
	if view.PortsHolder == seat { parts = append( parts , narrator.word( "game.traders.award" ) ) }
	if player.Boot { parts = append( parts , narrator.text( "talk.player.boot" ) ) }
	if player.Closed { parts = append( parts , narrator.text( "talk.player.closed" ) ) }
	result = strings.Join( parts , ", " )
	return
}

// sea is a key's own version for a sea map.
func ( narrator *Narrator ) sea( key string ) ( result string ) {
	result = key
	if narrator.view.Map != nil && narrator.text( key + "_sea" ) != "" { result += "_sea" }
	return
}

// Table is what stands on the board that matters to every turn: the bandit,
// the pirate and the barbarians.
func ( narrator *Narrator ) Table() ( notes []string ) {
	view := narrator.view
	if robber := view.Board.Robber; robber >= 0 && robber < len( narrator.hexes ) { notes = append( notes , narrator.fill( "talk.bandit" , values{ "hex": narrator.hexes[ robber ] } ) ) }
	if view.Map != nil && view.Map.Pirate && view.Board.Pirate >= 0 { notes = append( notes , narrator.fill( "talk.pirate" , values{ "hex": narrator.hexes[ view.Board.Pirate ] } ) ) }
	if cities := view.Cities; cities != nil && view.Siege == nil && cities.ShipTrack > 0 {
		key := "game.cities.raid_held"
		if cities.Defense < cities.Strength { key = "game.cities.raid_lost" }
		notes = append( notes , narrator.count( "game.cities.raid_left" , cities.ShipTrack - cities.Ship , nil ) ,
			narrator.fill( key , values{ "strength": strconv.Itoa( cities.Strength ) , "defense": strconv.Itoa( cities.Defense ) } ) )
	}
	return
}

// Tiles is the whole map: each land hex, and what stands on its corners.
func ( narrator *Narrator ) Tiles() ( rows []string ) {
	view := narrator.view
	for index , hex := range view.Board.Hexes {
		if !land( hex ) { continue }
		row := narrator.hexes[ index ]
		held := []string{}
		for _ , corner := range hex.Vertices {
			if corner < 0 || corner >= len( view.Board.Vertices ) { continue }
			if piece := narrator.building( view.Board.Vertices[ corner ] ); piece != "" { held = append( held , piece ) }
		}
		if len( held ) > 0 { row += ": " + strings.Join( held , ", " ) }
		rows = append( rows , row )
	}
	return
}

func ( narrator *Narrator ) building( vertex engine.Vertex ) ( result string ) {
	if vertex.Owner < 0 { return }
	key := "talk.has_settlement"
	if vertex.City { key = "talk.has_city" }
	result = narrator.fill( key , values{ "name": narrator.Seat( vertex.Owner ) } )
	return
}

// Mine is where the seat's own buildings stand.
func ( narrator *Narrator ) Mine() ( rows []string ) {
	view := narrator.view
	if view.You < 0 { return }
	for index , vertex := range view.Board.Vertices {
		if vertex.Owner != view.You { continue }
		key := "talk.my_settlement"
		if vertex.City { key = "talk.my_city" }
		row := narrator.fill( key , values{ "place": narrator.corners[ index ] } )
		if vertex.Harbor >= 0 { row += " (" + narrator.Harbor( view.Board.Harbors[ vertex.Harbor ].Resource ) + ")" }
		rows = append( rows , row )
	}
	return
}

func number( value any ) ( n int ) {
	switch typed := value.( type ) {
	case float64: n = int( typed )
	case int: n = typed
	default: n , _ = strconv.Atoi( fmt.Sprint( value ) )
	}
	return
}
