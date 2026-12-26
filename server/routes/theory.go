package routes

import (
	fs "io/fs"
	regexp "regexp"
	slices "slices"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
	models "settlers/server/models"
)

// The strategy notes in theory/, for an agent that teaches: the parts that fit
// the game being played, without the ones about our own bots.

// theoryFiles is each file and the games it is for. The files not here are for
// variations the game does not have yet.
var theoryFiles = []struct {
	file  string
	topic string
	fits  func( options engine.Options ) bool
}{
	{ "01-base.md" , "base game" , func( options engine.Options ) bool { return true } },
	{ "02-seafarers.md" , "sea maps" , func( options engine.Options ) bool { return options.Sea != "" } },
	{ "03-cities-and-knights.md" , "cities and knights" , func( options engine.Options ) bool { return options.Cities } },
	{ "04-traders-and-barbarians.md" , "traders and barbarians" , func( options engine.Options ) bool {
		return options.FriendlyRobber || options.Ports || options.Events || options.Duel || slices.ContainsFunc( options.Scenarios , func( id string ) bool { return !slices.Contains( voyages , id ) } )
	} },
	{ "05-explorers-and-pirates.md" , "explorers and pirates" , func( options engine.Options ) bool { return slices.ContainsFunc( options.Scenarios , func( id string ) bool { return slices.Contains( voyages , id ) } ) } },
	{ "06-combinations.md" , "combinations" , func( options engine.Options ) bool {
		parts := len( options.Scenarios )
		if options.Sea != "" { parts++ }
		if options.Cities { parts++ }
		return parts > 1
	} },
}

var voyages = []string{ engine.ScenarioLandHo , engine.ScenarioPirateLairs , engine.ScenarioFish , engine.ScenarioSpices , engine.ScenarioVoyage }

// sheets is the rule sheets a heading may name, and the games that use them.
var sheets = map[ string ]func( options engine.Options ) bool{
	"T-4.1": func( options engine.Options ) bool { return options.FriendlyRobber } ,
	"T-4.2": func( options engine.Options ) bool { return options.Ports } ,
	"T-4.3": func( options engine.Options ) bool { return options.Events } ,
	"T-4.4": func( options engine.Options ) bool { return options.Duel } ,
	"T-7": plays( engine.ScenarioFishing ) , "T-8": plays( engine.ScenarioRivers ) , "T-9": plays( engine.ScenarioTrains ) ,
	"T-10": plays( engine.ScenarioBarbarians ) , "T-11": plays( engine.ScenarioCommerce ) ,
}

func plays( scenario string ) ( fits func( options engine.Options ) bool ) {
	fits = func( options engine.Options ) bool { return slices.Contains( options.Scenarios , scenario ) }
	return
}

var (
	// aboutBots is the headings about our computer players: how they are
	// built, and what the arena measured.
	aboutBots = regexp.MustCompile( `(?i)\bour bots?\b|ideas to test|^results|^sources|, 20\d\d-` )
	inSheet   = regexp.MustCompile( ` \((T-[\d.]+)\)$` )
	ordinal   = regexp.MustCompile( `^\d+\. ` )
	mdLink    = regexp.MustCompile( `\[([^\]]+)\]\([^)]+\)` )
)

type theorySection struct {
	Name string
	Text string
}

// theorySections cuts one file at its headings.
func theorySections( raw string , topic string , options engine.Options ) ( sections []theorySection ) {
	skip := false
	for _ , line := range strings.Split( raw , "\n" ) {
		marks := len( line ) - len( strings.TrimLeft( line , "#" ) )
		if marks == 0 || marks > 3 || !strings.HasPrefix( line[ marks: ] , " " ) {
			if !skip && len( sections ) > 0 { sections[ len( sections ) - 1 ].Text += line + "\n" }
			continue
		}
		title := ordinal.ReplaceAllString( strings.TrimSpace( line[ marks: ] ) , "" )
		skip = aboutBots.MatchString( title )
		if sheet := inSheet.FindStringSubmatch( title ); sheet != nil {
			if fits := sheets[ sheet[ 1 ] ]; fits != nil && !fits( options ) { skip = true }
			title = strings.TrimSuffix( title , sheet[ 0 ] )
		}
		if marks == 1 { title = "overview" }
		if !skip { sections = append( sections , theorySection{ Name: topic + ": " + title } ) }
	}
	for index := range sections {
		text := mdLink.ReplaceAllString( sections[ index ].Text , "$1" )
		sections[ index ].Text = strings.TrimSpace( strings.ReplaceAll( text , "**[derived]**" , "(our own reasoning)" ) )
	}
	sections = slices.DeleteFunc( sections , func( section theorySection ) bool { return section.Text == "" } )
	return
}

type gameTheoryRequest struct {
	gameIDPath
	Section string `json:"section,omitempty" query:"section" jsonschema_description:"The section to read, by its name in sections. Left out, only the names come back."`
}

type gameTheoryReply struct {
	Sections []string `json:"sections" jsonschema_description:"What there is to read for this game."`
	Section  string   `json:"section,omitempty"`
	Text     string   `json:"text,omitempty" jsonschema_description:"The section, as Markdown."`
}

// @route("GET /api/games/{game_id}/theory", summary="Read strategy for a game",
//     tag="Games", errors=(404,),
//     description="The strategy notes that fit this game's map and expansions, to teach the player or to answer why: without section the list of sections, with one its text. Use it when the player asks to learn, not on every move.",
//     mcp="game_theory", read_only=True,
// )
func ( handlers *Handlers ) gameTheory( c fiber.Ctx , in *gameTheoryRequest ) ( reply *gameTheoryReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.GetGame( at.store , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	reply = &gameTheoryReply{ Sections: []string{} }
	wanted := strings.ToLower( strings.TrimSpace( in.Section ) )
	for _ , source := range theoryFiles {
		if handlers.Theory == nil || !source.fits( game.Rules() ) { continue }
		raw , read_err := fs.ReadFile( handlers.Theory , source.file )
		if read_err != nil { err = read_err; return }
		for _ , section := range theorySections( string( raw ) , source.topic , game.Rules() ) {
			reply.Sections = append( reply.Sections , section.Name )
			name := strings.ToLower( section.Name )
			if wanted != "" && ( name == wanted || reply.Text == "" && strings.Contains( name , wanted ) ) { reply.Section , reply.Text = section.Name , section.Text }
		}
	}
	if wanted != "" && reply.Text == "" { err = refuse( fiber.StatusNotFound , "no such section; there are: " + strings.Join( reply.Sections , "; " ) ) }
	return
}
