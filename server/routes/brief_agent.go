package routes

import (
	strings "strings"
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
	narrator "settlers/server/narrator"
	security "settlers/server/security"
)

// The game as an agent hears it while others play at their own pace (brief.go
// has the rest): every move as it happens and once, so that a voice on a call
// can talk along, and never ahead of the player's screen. While the bots
// hurry (bots.go) a wait answers with the whole round instead, as it does for
// a script.

const (
	// soon is how near something must be to count as on the screen: it is
	// shown before an agent could have said it.
	soon       = 600 * time.Millisecond
	// heardKeeps is how many agents are kept. Past it they start over.
	heardKeeps = 10_000
)

// briefShowing is news the player's page shows only later.
type briefShowing struct {
	InMS int    `json:"in_ms" jsonschema_description:"About how long from this answer until the player can see it, in milliseconds."`
	Text string `json:"text"`
}

// listener is one API key at one game.
type listener struct {
	scope   string
	game_id string
	key_id  string
}

type heardUpTo struct {
	is_told bool
	version int
	// answers is what was last told of the answers to the player's own offer.
	answers string
	// waiting is the newest request of this agent's.
	waiting uint64
}

// hearing is what each agent has been told, in memory: after a restart it
// hears again what happened since the player's last turn.
type hearing struct {
	mu     sync.Mutex
	agents map[ listener ]heardUpTo
	calls  uint64
}

// agentAt is the agent a request comes from: an MCP tool call with an API
// key. ok is false for everyone else, and the HTTP routes answer a script
// with a key as they always did.
func agentAt( c fiber.Ctx , at *place , game_id string ) ( agent listener , ok bool ) {
	actor := security.ActorFrom( c )
	if actor == nil || actor.APIKey == nil || c.Path() != "/mcp" { return }
	// Copied: what a request holds is written over by the next one.
	agent , ok = listener{ scope: strings.Clone( at.scope ) , game_id: strings.Clone( game_id ) , key_id: strings.Clone( actor.APIKey.ID ) } , true
	return
}

// wait makes this request the one that is told the news. An earlier one still
// waiting was given up on by its client, and must not use the news up.
func ( heard *hearing ) wait( agent listener ) ( call uint64 , before heardUpTo ) {
	heard.mu.Lock()
	defer heard.mu.Unlock()
	if heard.agents == nil || len( heard.agents ) >= heardKeeps { heard.agents = map[ listener ]heardUpTo{} }
	heard.calls++
	call , before = heard.calls , heard.agents[ agent ]
	now := before
	now.waiting = call
	heard.agents[ agent ] = now
	return
}

// tell notes what call is answered with. It is false for a request that a
// later one replaced: that one tells it.
func ( heard *hearing ) tell( agent listener , call uint64 , version int , answers string ) ( ok bool ) {
	heard.mu.Lock()
	defer heard.mu.Unlock()
	if heard.agents[ agent ].waiting != call { return }
	ok = true
	heard.agents[ agent ] = heardUpTo{ is_told: true , version: version , answers: answers , waiting: call }
	return
}

// answersTo is what has been said to the player's own open offer.
func answersTo( seen *told ) ( result string ) {
	if seen.talk == nil || seen.view.Trade == nil || seen.view.Trade.From != seen.view.You { return }
	result = strings.Join( seen.talk.Answers() , " " )
	return
}

// briefAgent waits up to limit for something the agent has not been told.
// What the player's page shows only later comes with the time until then, and
// the next decision waits until the page has shown everything. from is the
// version the news starts after for an agent told nothing yet, and again the
// one the caller asked to hear it from; -1 is the player's last turn, and -1
// for again is no such wish. While the bots hurry reply is nil, and last is
// what an ordinary wait ends with.
func ( handlers *Handlers ) briefAgent( c fiber.Ctx , at *place , seen *told , limit time.Duration , agent listener , from int , again int , board bool ) ( reply *gameBrief , last *told , err error ) {
	last = seen
	if limit > 0 { defer handlers.bots.watch( at.scope , seen.game.ID , at.me )() }
	call , heard := handlers.heard.wait( agent )
	ready , until := due( seen.game.Status ) , time.Now().Add( limit )
	for {
		now := time.Now()
		is_over , answers := !now.Before( until ) , answersTo( last )
		version := last.view.Version
		if handlers.bots.hurry( at.scope , last.game , at.me ) {
			if is_over || ready( last ) {
				handlers.heard.tell( agent , call , version , answers )
				return
			}
		} else {
			start := from
			if heard.is_told { start = heard.version }
			page , is_open := handlers.screens.pageOf( at.scope , last.game.ID , at.me , &last.view , now )
			if !is_open { page = openPage{} }
			news , showing := last.news( start , page , now )
			has_news := len( news ) + len( showing ) > 0 || ( answers != "" && answers != heard.answers )
			// The bots are still answering the player's offer.
			asking := !answered( last ) && !is_over
			left := page.shows( version ).Sub( now )
			// News on the screen soon may bring the question along.
			early := time.Duration( 0 )
			if len( news ) > 0 { early = soon }
			held := limit > 0 && left > early && ready( last )
			if is_over || has_news || ( ready( last ) && !asking && !held ) {
				if !handlers.heard.tell( agent , call , version , answers ) {
					news , showing = []string{} , nil
				} else if again >= 0 {
					news , showing = last.news( again , page , now )
				}
				reply = handlers.brief( last , version , board )
				reply.News , reply.Showing = news , showing
				switch {
				case limit > 0 && ( held || len( showing ) > 0 ):
					reply.onlyNews( handlers.words( "talk.showing" ) )
				case asking:
					reply.YourMove , reply.Say , reply.Moves = false , reply.Offer , []narrator.Group{}
				}
				return
			}
		}
		time.Sleep( lookEvery )
		if last , err = handlers.look( c , at , seen.game.ID ); err != nil { return }
	}
}

// news is what happened after start: what the player can see by now, and what
// their page shows later.
func ( seen *told ) news( start int , page openPage , now time.Time ) ( news []string , showing []briefShowing ) {
	news = []string{}
	if seen.talk == nil { return }
	if start < 0 { start = seen.talk.MyLastTurn() }
	for _ , line := range seen.talk.After( start , newsLines ) {
		if left := page.shows( line.Version ).Sub( now ); left > soon {
			showing = append( showing , briefShowing{ InMS: int( left.Milliseconds() ) , Text: line.Text } )
		} else {
			news = append( news , line.Text )
		}
	}
	return
}

// onlyNews takes out of a brief whatever tells how the game stands: the page
// is still showing how it came to that.
func ( reply *gameBrief ) onlyNews( say string ) {
	*reply = gameBrief{
		GameID: reply.GameID , Name: reply.Name , Status: models.GamePlaying , Version: reply.Version , You: reply.You ,
		Say: say , News: reply.News , Showing: reply.Showing , Moves: []narrator.Group{} ,
	}
}
