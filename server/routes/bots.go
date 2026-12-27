package routes

import (
	fmt "fmt"
	log "log"
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "settlers/server/db"
	instances "settlers/server/instances"
	logs "settlers/server/logs"
	models "settlers/server/models"
)

// Computer players: the host seats and unseats them in a lobby, and once a
// game is being played a runner makes their moves one at a time, a short
// pause apart, so the table can watch. The thinking is in server/engine
// (bot.go); this file only drives it.

// The wait before each computer move is the table's pace: the slowest the
// people seated chose (models.BotPause, pace.go), never under 150 ms, so a
// page watching bots stays inside the request limit. While everyone seated is
// waiting in a request for something to do (waitFor), the bots hurry instead,
// so one request sees a whole round.

const (
	// hurryPause is the wait between moves then, and hurryNews how often the
	// open pages are told meanwhile.
	hurryPause = 20 * time.Millisecond
	hurryNews  = 150 * time.Millisecond
	// botStall is how long a runner may go without a sign of life before the
	// next one takes its game over: well past the longest pause and the time a
	// bot has to think.
	botStall   = 30 * time.Second
	// botRetry is how long a game no move could be made in is left alone.
	botRetry   = 5 * time.Second
)

// botRunners is which games have a runner going, at most one each. Game ids
// repeat across instances, so a runner is keyed by its instance's scope and
// the game's id together.
type botRunners struct {
	mu       sync.Mutex
	running  map[ botRunnerKey ]*botRun
	// waits is the games with a timer set for when a bot's offer runs out.
	waits    map[ botRunnerKey ]bool
	// watchers is who waits in a request for their move, by user id.
	watchers map[ botRunnerKey ]map[ uint64 ]int
}

type botRunnerKey struct {
	scope   string
	game_id string
}

// botRun is one runner; beat is its last sign of life.
type botRun struct { beat time.Time }

// claim makes a runner the game's own, unless it has one that is alive: run
// is then nil.
func ( runners *botRunners ) claim( scope string , game_id string ) ( run *botRun ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	if runners.running == nil { runners.running = map[ botRunnerKey ]*botRun{} }
	key := botRunnerKey{ scope: scope , game_id: game_id }
	if going := runners.running[ key ]; going != nil && time.Since( going.beat ) < botStall { return }
	run = &botRun{ beat: time.Now() }
	runners.running[ key ] = run
	return
}

// alive notes a sign of life. It is false for a runner whose game another one
// has taken over: it stops.
func ( runners *botRunners ) alive( scope string , game_id string , run *botRun ) ( still bool ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	still = runners.running[ botRunnerKey{ scope: scope , game_id: game_id } ] == run
	if still { run.beat = time.Now() }
	return
}

// release is a runner stopping.
func ( runners *botRunners ) release( scope string , game_id string , run *botRun ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	key := botRunnerKey{ scope: scope , game_id: game_id }
	if runners.running[ key ] == run { delete( runners.running , key ) }
}

// drop takes the game from whatever runner it has, so that a new one starts.
func ( runners *botRunners ) drop( scope string , game_id string ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	delete( runners.running , botRunnerKey{ scope: scope , game_id: game_id } )
}

// watch notes that user_id waits in a request for something to do, until done
// is called.
func ( runners *botRunners ) watch( scope string , game_id string , user_id uint64 ) ( done func() ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	if runners.watchers == nil { runners.watchers = map[ botRunnerKey ]map[ uint64 ]int{} }
	key := botRunnerKey{ scope: scope , game_id: game_id }
	if runners.watchers[ key ] == nil { runners.watchers[ key ] = map[ uint64 ]int{} }
	runners.watchers[ key ][ user_id ]++
	done = func() {
		runners.mu.Lock()
		defer runners.mu.Unlock()
		waiting := runners.watchers[ key ]
		if waiting[ user_id ]--; waiting[ user_id ] <= 0 { delete( waiting , user_id ) }
		if len( waiting ) == 0 { delete( runners.watchers , key ) }
	}
	return
}

// hurry is whether every person seated waits in a request, counting besides
// as one who does. Someone who chose a pace for this table keeps it.
func ( runners *botRunners ) hurry( scope string , game *models.Game , besides uint64 ) ( result bool ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	waiting := runners.watchers[ botRunnerKey{ scope: scope , game_id: game.ID } ]
	for _ , seat := range game.Seats {
		if seat.Bot { continue }
		if ( waiting[ seat.UserID ] == 0 && seat.UserID != besides ) || seat.PaceMs != nil { return false }
		result = true
	}
	return
}

// later runs work once after left, unless the game already has a timer set.
func ( runners *botRunners ) later( scope string , game_id string , left time.Duration , work func() ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	if runners.waits == nil { runners.waits = map[ botRunnerKey ]bool{} }
	key := botRunnerKey{ scope: scope , game_id: game_id }
	if runners.waits[ key ] { return }
	runners.waits[ key ] = true
	time.AfterFunc( left , func() {
		runners.mu.Lock()
		delete( runners.waits , key )
		runners.mu.Unlock()
		work()
	} )
}

// kickBotsIn starts the game's runner if a bot has a move and none is going.
// Every move, start and look at a table calls it, so a server restart or a
// lost runner is picked up by the next page that opens the game. The runner
// works in the instance the game is in, scope.
func ( handlers *Handlers ) kickBotsIn( scope string , game *models.Game ) {
	if scope == "" || scope == instances.ControlScope { return }
	if game == nil { return }
	if !game.BotDue() {
		// A bot whose offer waits for people goes on when they have answered,
		// or when the time is up. A timer already set may be for an earlier
		// offer: it looks again when it fires, and sets the next one.
		if left , waiting := game.OfferLeft(); waiting {
			handlers.bots.later( scope , game.ID , left + offerGrace , func() { handlers.rekickBots( scope , game.ID ) } )
		}
		return
	}
	if run := handlers.bots.claim( scope , game.ID ); run != nil { go handlers.runBots( scope , game.ID , run ) }
}

// runBots outlives the request that started it, so it never keeps that
// request's store: it borrows the instance's database for each move and
// gives it back, so an instance being archived or restored stops it.
func ( handlers *Handlers ) runBots( scope string , game_id string , run *botRun ) {
	var told time.Time
	failed , untold := false , false
	func() {
		defer func() {
			if broke := recover(); broke != nil {
				handlers.botFault( scope , game_id , fmt.Errorf( "the runner panicked: %v" , broke ) )
				failed = true
			}
		}()
		for handlers.bots.alive( scope , game_id , run ) {
			pause , hurry := handlers.botPause( scope , game_id )
			time.Sleep( pause )
			if !handlers.bots.alive( scope , game_id , run ) { return }
			moved , fault , err := handlers.botStep( scope , game_id )
			if fault != nil { handlers.botFault( scope , game_id , fault ) }
			if err != nil {
				handlers.botFault( scope , game_id , err )
				failed = true
				return
			}
			if !moved { return }
			if untold = hurry && time.Since( told ) < hurryNews; !untold {
				handlers.gameChangedIn( scope , game_id )
				told = time.Now()
			}
		}
	}()
	if untold { handlers.gameChangedIn( scope , game_id ) }
	handlers.bots.release( scope , game_id , run )
	if failed {
		// Not at once: it would only fail again. Anyone who looks at the
		// table meanwhile tries too.
		handlers.bots.later( scope , game_id , botRetry , func() { handlers.rekickBots( scope , game_id ) } )
		return
	}
	// A move that landed between the last step and the release is caught here.
	handlers.rekickBots( scope , game_id )
}

// offerGrace keeps a timer from firing just before the offer's time is up.
const offerGrace = 50 * time.Millisecond

// rekickBots looks at the game as it is now and starts its runner if needed.
func ( handlers *Handlers ) rekickBots( scope string , game_id string ) {
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	game , err := models.GetGame( store , game_id )
	give_back()
	if err == nil { handlers.kickBotsIn( scope , game ) }
}

// botPause is how long to wait before the game's next computer move, and
// whether the bots hurry.
func ( handlers *Handlers ) botPause( scope string , game_id string ) ( pause time.Duration , hurry bool ) {
	pause = time.Duration( models.DefaultPaceMs ) * time.Millisecond
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	defer give_back()
	game , err := models.GetGame( store , game_id )
	if err != nil { return }
	if hurry = handlers.bots.hurry( scope , game , 0 ); hurry {
		pause = hurryPause
		return
	}
	pause = models.BotPause( game , handlers.accounts( scope , store ) )
	return
}

// accounts finds the account behind a seat's user id in scope, nil when there
// is none.
func ( handlers *Handlers ) accounts( scope string , store *db.Store ) ( person func( user_id uint64 ) *models.User ) {
	person = func( user_id uint64 ) ( user *models.User ) {
		user , _ = handlers.accountIn( scope , store , user_id )
		return
	}
	return
}

// botStep makes one bot move in scope's database. fault is what went wrong
// with a bot whose move was replaced by a simple one.
func ( handlers *Handlers ) botStep( scope string , game_id string ) ( moved bool , fault error , err error ) {
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	defer give_back()
	game , err := models.GetGame( store , game_id )
	if err != nil { return }
	_ , moved , fault , err = models.BotMove( store , game_id , models.AskAnyway( game , handlers.accounts( scope , store ) ) )
	return
}

// botFault logs a bot that failed, to the console too.
func ( handlers *Handlers ) botFault( scope string , game_id string , err error ) {
	log.Printf( "[bots] game %s: %v" , game_id , err )
	if handlers.Logs.Enabled() == false { return }
	handlers.Logs.Log( logs.Entry{
		Kind: logs.KindSystem , Level: logs.LevelError , Msg: "bot move failed" ,
		Detail: map[ string ]any{ "game_id": game_id , "error": err.Error() } ,
		Scope: scope ,
	} )
}

type botRequest struct {
	gameIDPath
	UserID uint64 `json:"user_id" jsonschema:"minimum=1" jsonschema_description:"The bot's user_id, from the game's seats (seats with bot true)." error:"user_id must name a bot seat"`
}

// @route("POST /api/games/{game_id}/bots/add", summary="Add a bot",
//     tag="Games", errors=(403, 404, 409),
//     description="The host seats a computer player in a game that has not started. It plays its own turns, makes and answers trade offers and discards on a 7.",
//     mcp="add_bot",
// )
func ( handlers *Handlers ) addBot( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.AddBot( at.store , in.GameID , at.me )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "bot added" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

// @route("POST /api/games/{game_id}/bots/remove", summary="Remove a bot",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="The host takes a computer player's seat away in a game that has not started.",
//     mcp="remove_bot",
// )
func ( handlers *Handlers ) removeBot( c fiber.Ctx , in *botRequest ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.RemoveBot( at.store , in.GameID , at.me , in.UserID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "bot removed" , fiber.Map{ "game_id": game.ID , "bot": in.UserID } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}
