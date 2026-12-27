package routes

import (
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
	models "settlers/server/models"
	security "settlers/server/security"
)

// When a person's open page shows each move, worked out from the page's own
// loads and its rules (loadSoon in static/js/play.js, take and playBack in
// static/js/table.js), so that an agent talking to them does not say a move
// before they can see it. A change to those rules belongs here too.

const (
	// pageLoadGap is loadGap in play.js, and pageGone a little more than its
	// checkGap and a load: a page that has not looked for longer is closed.
	pageLoadGap = 1500 * time.Millisecond
	pageGone    = 8 * time.Second
	// pageLate is how long after its time a load may still come. A page in a
	// background tab loads nothing.
	pageLate    = time.Second
	// pageBehind and pageFetches are maxBehind and historyMax in table.js.
	pageBehind  = 4
	pageFetches = 30
	// pageReach is what a load takes to reach the screen.
	pageReach   = 120 * time.Millisecond
	// pagesKept is how many pages are kept. Past it they start over.
	pagesKept   = 10_000
)

type pageKey struct {
	scope   string
	game_id string
	user_id uint64
}

type pageStep struct {
	version int
	at      time.Time
}

// openPage is one person's page at one game.
type openPage struct {
	loaded  time.Time
	// moved is when something it has not loaded was first seen.
	moved   time.Time
	pace    time.Duration
	version int
	actor   int
	turn_no int
	// steps is the version showing, then the ones about to, with their times.
	steps   []pageStep
	// fetches is when the page read earlier moves, for its own limit.
	fetches []time.Time
}

type openPages struct {
	mu    sync.Mutex
	pages map[ pageKey ]openPage
}

// pageLoaded notes that the caller's page was given view: every load, and the
// answer to a move made on it (is_load false). Only a browser has a page.
func ( handlers *Handlers ) pageLoaded( c fiber.Ctx , at *place , game *models.Game , view *engine.View , is_load bool ) {
	actor := security.ActorFrom( c )
	if actor == nil || actor.Session == nil || actor.Role == models.RoleViewer { return }
	ms := models.AccountPace( actor.User )
	if seat := game.SeatOf( at.me ); seat >= 0 && game.Seats[ seat ].PaceMs != nil { ms = *game.Seats[ seat ].PaceMs }
	key , now := pageKey{ scope: at.scope , game_id: game.ID , user_id: at.me } , time.Now()
	open := &handlers.screens
	open.mu.Lock()
	defer open.mu.Unlock()
	if open.pages == nil || len( open.pages ) >= pagesKept { open.pages = map[ pageKey ]openPage{} }
	page := open.pages[ key ]
	if now.Sub( page.loaded ) > pageGone { page = openPage{ loaded: page.loaded } }
	page.pace , page.moved = time.Duration( ms ) * time.Millisecond , time.Time{}
	if is_load || page.loaded.IsZero() { page.loaded = now }
	open.pages[ key ] = page.take( view , now.Add( pageReach ) )
}

// pageOf is the page user_id has open at a game, as it will be once it has
// loaded view. ok is false when none is open: nothing waits for a screen.
func ( open *openPages ) pageOf( scope string , game_id string , user_id uint64 , view *engine.View , now time.Time ) ( page openPage , ok bool ) {
	open.mu.Lock()
	defer open.mu.Unlock()
	key := pageKey{ scope: scope , game_id: game_id , user_id: user_id }
	page = open.pages[ key ]
	if ok = !page.loaded.IsZero() && now.Sub( page.loaded ) <= pageGone; !ok { return }
	if view.Version <= page.version { return }
	if page.moved.IsZero() {
		page.moved = now
		open.pages[ key ] = page
	}
	next := page.loaded.Add( pageLoadGap )
	if next.Before( page.moved ) { next = page.moved }
	if ok = now.Sub( next ) <= pageLate; !ok { return }
	if next.Before( now ) { next = now }
	page = page.take( view , next.Add( pageReach ) )
	return
}

// take is the page after it was given view at a time: Table.take.
func ( page openPage ) take( view *engine.View , at time.Time ) ( after openPage ) {
	after = page
	if view.Version <= page.version { return }
	defer func() { after.version , after.actor , after.turn_no = view.Version , view.Actor , view.TurnNo }()
	shown , next := pageStep{} , at
	for _ , step := range page.steps {
		if step.at.After( at ) {
			next = step.at
			break
		}
		shown = step
	}
	behind := view.Version - shown.version
	if shown.version == 0 || behind <= 1 || behind > pageBehind || page.pace == 0 || page.mustBeLive( view ) {
		after.steps = []pageStep{ shown , { version: view.Version , at: at } }
		return
	}
	after.steps = []pageStep{ shown }
	after.fetches = nil
	for _ , fetch := range page.fetches {
		if at.Sub( fetch ) < time.Minute { after.fetches = append( after.fetches , fetch ) }
	}
	for version := shown.version + 1; version <= view.Version; version++ {
		if version < view.Version {
			if len( after.fetches ) >= pageFetches { version = view.Version } else { after.fetches = append( after.fetches , next ) }
		}
		after.steps = append( after.steps , pageStep{ version: version , at: next } )
		next = next.Add( page.pace / time.Duration( view.Version - version + 1 ) )
	}
	return
}

// mustBeLive is whether view waits on the person, so that the page goes
// straight to it: Table.mustBeLive.
func ( page openPage ) mustBeLive( view *engine.View ) ( result bool ) {
	if view.You < 0 || view.Legal == nil { return }
	for_you := page.actor == view.You && page.turn_no == view.TurnNo
	asked := view.Trade != nil && view.Legal.CanRespond && view.Trade.Responses[ view.You ] == nil
	result = ( view.Actor == view.You && !for_you ) || view.Legal.Discard > 0 || view.Legal.Choice != nil || asked
	return
}

// shows is when the page shows version: the first step at or past it.
func ( page openPage ) shows( version int ) ( at time.Time ) {
	for _ , step := range page.steps {
		if step.version >= version {
			at = step.at
			return
		}
	}
	return
}
