package narrator

import (
	json "encoding/json"
	slices "slices"
	sort "sort"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

// The open moves in words, and back again (resolve.go): a move is its type and
// the words that pick one of its options.

// Words is a move's fields said the way a person would. An option in the brief
// has them filled in, and a move sent back repeats as many as it takes to tell
// the option from the others.
type Words struct {
	At        string `json:"at,omitempty" jsonschema_description:"Where, by the tiles it touches: mountains 8 + hills 5. Or as the option says it (north, toward forest 3), or a board index, as in corner 16, side 40 or hex 7."`
	From      string `json:"from,omitempty" jsonschema_description:"Where the piece moved stands now, named as at is."`
	Other     string `json:"other,omitempty" jsonschema_description:"The second place, for a card that takes two."`
	Ship      string `json:"ship,omitempty" jsonschema_description:"Which ship, as in ship 3."`
	Player    string `json:"player,omitempty" jsonschema_description:"The other player, by name, or a neutral color."`
	Card      string `json:"card,omitempty" jsonschema_description:"A development or progress card, by name."`
	Resource  string `json:"resource,omitempty" jsonschema_description:"A resource or commodity, by name."`
	Resource2 string `json:"resource2,omitempty" jsonschema_description:"The second resource, for a card that takes two."`
	Give      string `json:"give,omitempty" jsonschema_description:"Cards you give, as in 2 brick, 1 wool. Gold counts too, in a game that has it."`
	Want      string `json:"want,omitempty" jsonschema_description:"Cards you get, as give."`
	Answer    string `json:"answer,omitempty" jsonschema_description:"accept, decline, counter, pay or harbor."`
	Take      string `json:"take,omitempty" jsonschema_description:"What is taken, where the option says."`
	Work      string `json:"work,omitempty" jsonschema_description:"A great work, by name."`
	Track     string `json:"track,omitempty" jsonschema_description:"science, trade or politics."`
	Cargo     string `json:"cargo,omitempty" jsonschema_description:"What is loaded or unloaded."`
	Fish      string `json:"fish,omitempty" jsonschema_description:"What the fish buy."`
	Dice      string `json:"dice,omitempty" jsonschema_description:"Two dice, 1 to 6, the red one first: 3 and 5."`
}

// Option is one way to make a move. Note is what to know about it, never sent.
type Option struct {
	Words
	Note string `json:"note,omitempty" jsonschema_description:"What it is worth or costs. Not sent back."`
}

// Group is one type of move and its options: none when the type alone is the
// whole move.
type Group struct {
	Type    string   `json:"type" jsonschema_description:"The type to send."`
	Say     string   `json:"say" jsonschema_description:"What it does."`
	Needs   string   `json:"needs,omitempty" jsonschema_description:"What to fill in yourself."`
	Options []Option `json:"options,omitempty" jsonschema_description:"Send the type with one option's fields."`
	More    int      `json:"more,omitempty" jsonschema_description:"How many options were left out."`
}

// maxOptions is the most options listed for one type of move.
const maxOptions = 80

func ( words Words ) empty() ( result bool ) { result = words == Words{}; return }

// Moves is every open move, by type.
func ( narrator *Narrator ) Moves() ( groups []Group ) {
	groups = []Group{}
	places := map[ string ]int{}
	order := map[ string ][]int{}
	for _ , move := range narrator.view.Moves() {
		kind := move.Args[ "type" ].( string )
		place , found := places[ kind ]
		if !found {
			place = len( groups )
			places[ kind ] = place
			groups = append( groups , Group{ Type: kind , Say: narrator.saying( kind ) } )
		}
		group := &groups[ place ]
		if len( move.Needs ) > 0 {
			if needs := narrator.needs( kind , move ); !strings.Contains( group.Needs , needs ) { group.Needs = strings.TrimSpace( group.Needs + " " + needs ) }
		}
		words := narrator.words( move )
		if words.empty() { continue }
		option := Option{ Words: words , Note: narrator.note( kind , move ) }
		if kind == engine.ActBankTrade {
			// One option for each card given, with all it could bring.
			want := option.Want
			option.Want = ""
			if last := len( group.Options ) - 1; last >= 0 && group.Options[ last ].Give == option.Give {
				group.Options[ last ].Note += ", " + want
				continue
			}
			option.Note = narrator.fill( "talk.bank_for" , values{ "want": want } )
		}
		group.Options = append( group.Options , option )
		order[ kind ] = append( order[ kind ] , narrator.value( kind , move ) )
	}
	for index := range groups {
		group := &groups[ index ]
		best( group.Options , order[ group.Type ] )
		if len( group.Options ) > maxOptions { group.More , group.Options = len( group.Options ) - maxOptions , group.Options[ :maxOptions ] }
	}
	return
}

// best puts the options worth most first.
func best( options []Option , worth []int ) {
	at := make( []int , len( options ) )
	for index := range at { at[ index ] = index }
	sort.SliceStable( at , func( a int , b int ) bool { return worth[ at[ a ] ] > worth[ at[ b ] ] } )
	sorted := make( []Option , len( options ) )
	for index , from := range at { sorted[ index ] = options[ from ] }
	copy( options , sorted )
}

func ( narrator *Narrator ) value( kind string , move engine.Move ) ( worth int ) {
	vertex , found := move.Args[ "vertex" ].( int )
	if !found || kind != engine.ActBuildSettlement && kind != engine.ActBuildCity { return }
	for _ , hex := range narrator.view.Board.Vertices[ vertex ].Hexes { worth += pips( narrator.view.Board.Hexes[ hex ] ) }
	return
}

func ( narrator *Narrator ) saying( kind string ) ( result string ) {
	if kind == engine.ActChoose { result = narrator.Status(); return }
	result = narrator.text( "talk.move." + kind )
	if answer := narrator.MyAnswer(); kind == engine.ActRespondTrade && answer != "" { result = narrator.fill( "talk.move.change_answer" , values{ "answer": answer } ) }
	return
}

func ( narrator *Narrator ) needs( kind string , move engine.Move ) ( result string ) {
	key := "talk.needs." + kind
	if kind == engine.ActChoose { key += "_" + strings.Join( move.Needs , "_" ) }
	result = narrator.fill( key , values{ "count": strconv.Itoa( move.Count ) } )
	return
}

func spaced( id string ) ( result string ) { result = strings.ReplaceAll( id , "_" , " " ); return }

// words is a move's args as a person would say them.
func ( narrator *Narrator ) words( move engine.Move ) ( words Words ) {
	view , args := narrator.view , move.Args
	kind := args[ "type" ].( string )
	whole := func( name string ) ( n int , found bool ) { n , found = args[ name ].( int ); return }
	text := func( name string ) ( result string ) { result , _ = args[ name ].( string ); return }
	if hex , found := whole( "hex" ); found { words.At = narrator.outside( hex ) }
	if hex , found := whole( "hex2" ); found { words.Other = narrator.Hex( hex ) }
	if ground , found := whole( "ground" ); found { words.At = narrator.fill( "game.board.fishing_ground" , values{ "n": strconv.Itoa( view.Board.Grounds[ ground - 1 ].Number ) } ) }
	if corner , found := whole( "vertex" ); found { words.At = narrator.Corner( corner ) }
	if side , found := whole( "edge" ); found {
		// A knight at a corner that drives a raider off a side beside it.
		if kind == engine.ActChaseRaider { words.From = words.At }
		words.At = narrator.side( kind , side )
	}
	if from , found := whole( "from" ); found {
		words.From = narrator.Side( from )
		if kind == engine.ActMoveKnight && view.Siege == nil { words.From = narrator.Corner( from ) }
	}
	if ship , found := whole( "ship" ); found { words.Ship = narrator.fill( "talk.ship" , values{ "n": strconv.Itoa( ship ) } ) }
	if target , found := whole( "target" ); found {
		words.Player = narrator.Seat( target )
		if view.Legal.Choice != nil && len( view.Legal.Choice.Sides ) > 0 { words.Player = narrator.neutral( target ) }
	}
	if card := text( "card" ); card != "" { words.Card = narrator.card( card ) }
	if name := text( "resource" ); name != "" { words.Resource = narrator.resource( name ) }
	if text( "resource" ) == "any" { words.Resource = narrator.Harbor( -1 ) }
	if name := text( "resource2" ); name != "" { words.Resource2 = narrator.resource( name ) }
	if work := text( "work" ); work != "" { words.Work = narrator.text( "game.sea.works." + work ) }
	words.Track , words.Take , words.Answer , words.Fish , words.Cargo = text( "track" ) , text( "take" ) , text( "answer" ) , text( "fish" ) , spaced( text( "cargo" ) )
	if cards , found := args[ "give" ].( engine.Res ); found { words.Give = narrator.Cards( cards , 0 ) }
	if dice , found := args[ "dice" ].( [ 2 ]int ); found { words.Dice = strconv.Itoa( dice[ 0 ] ) + ", " + strconv.Itoa( dice[ 1 ] ) }
	gold , _ := whole( "want_gold" )
	if cards , found := args[ "want" ].( engine.Res ); found || gold > 0 { words.Want = narrator.Cards( cards , gold ) }
	return
}

// outside is a hex, or -1: nowhere on the board.
func ( narrator *Narrator ) outside( hex int ) ( name string ) {
	name = narrator.Hex( hex )
	if hex < 0 { name = narrator.text( "talk.off_board" ) }
	return
}

func ( narrator *Narrator ) side( kind string , side int ) ( name string ) {
	switch {
	case side < 0: name = narrator.text( "talk.the_bandit" )
	case kind == engine.ActBuildRoad || kind == engine.ActBuildShip && narrator.view.Explorers == nil: name = narrator.Road( side )
	default: name = narrator.Side( side )
	}
	return
}

// note is what a move's words leave out.
func ( narrator *Narrator ) note( kind string , move engine.Move ) ( note string ) {
	view := narrator.view
	parts := []string{}
	if move.MP > 0 { parts = append( parts , narrator.count( "talk.steps" , move.MP , nil ) ) }
	if move.Gold > 0 { parts = append( parts , narrator.fill( "talk.toll" , values{ "n": strconv.Itoa( move.Gold ) } ) ) }
	if move.Trade != nil {
		parts = append( parts , narrator.fill( "talk.terms" , values{ "give": narrator.Cards( move.Trade.Give , move.Trade.GiveGold ) , "want": narrator.Cards( move.Trade.Want , move.Trade.WantGold ) } ) )
	}
	corner , at_corner := move.Args[ "vertex" ].( int )
	if at_corner && ( kind == engine.ActBuildSettlement || kind == engine.ActBuildCity || kind == engine.ActLandSettler ) { parts = append( parts , narrator.worth( corner ) ) }
	if hex , found := move.Args[ "hex" ].( int ); found && hex >= 0 && kind != engine.ActLandCrew {
		// Whom the bandit would sit beside.
		seats := []int{}
		for _ , vertex := range view.Board.Hexes[ hex ].Vertices {
			if vertex < 0 || vertex >= len( view.Board.Vertices ) { continue }
			if owner := view.Board.Vertices[ vertex ].Owner; owner >= 0 && !slices.Contains( seats , owner ) { seats = append( seats , owner ) }
		}
		if len( seats ) > 0 { parts = append( parts , narrator.fill( "talk.beside" , values{ "names": narrator.seats( seats ) } ) ) }
	}
	if ship , found := move.Args[ "ship" ].( int ); found && view.Explorers != nil {
		for _ , vessel := range view.Explorers.Ships {
			if vessel.ID != ship { continue }
			parts = append( parts , narrator.fill( "talk.ship_at" , values{ "place": narrator.Side( vessel.Edge ) } ) )
			for _ , cargo := range vessel.Cargo { parts = append( parts , narrator.fill( "talk.aboard" , values{ "cargo": spaced( cargo ) } ) ) }
		}
	}
	if fish := move.Args[ "fish" ]; fish != nil {
		if price , found := view.Legal.FishPrices[ fish.( string ) ]; found { parts = append( parts , narrator.fill( "talk.fish_price" , values{ "n": strconv.Itoa( price ) } ) ) }
	}
	note = strings.Join( parts , ", " )
	return
}

// plain is a move's args as a request sends them.
func plain( args map[ string ]any ) ( result map[ string ]any ) {
	raw , _ := json.Marshal( args )
	json.Unmarshal( raw , &result )
	return
}
