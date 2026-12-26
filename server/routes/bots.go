package routes

import (
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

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
// page watching bots stays inside the request limit.

// botRunners is which games have a runner going, at most one each. Game ids
// repeat across instances, so a runner is keyed by its instance's scope and
// the game's id together.
type botRunners struct {
	mu      sync.Mutex
	running map[ botRunnerKey ]bool
	// waits is the games with a timer set for when a bot's offer runs out.
	waits   map[ botRunnerKey ]bool
}

type botRunnerKey struct {
	scope   string
	game_id string
}

func ( runners *botRunners ) claim( scope string , game_id string ) ( claimed bool ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	if runners.running == nil { runners.running = map[ botRunnerKey ]bool{} }
	key := botRunnerKey{ scope: scope , game_id: game_id }
	if runners.running[ key ] { return }
	runners.running[ key ] = true
	claimed = true
	return
}

func ( runners *botRunners ) release( scope string , game_id string ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	delete( runners.running , botRunnerKey{ scope: scope , game_id: game_id } )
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
	if !handlers.bots.claim( scope , game.ID ) { return }
	go handlers.runBots( scope , game.ID )
}

// runBots outlives the request that started it, so it never keeps that
// request's store: it borrows the instance's database for each move and
// gives it back, so an instance being archived or restored stops it.
func ( handlers *Handlers ) runBots( scope string , game_id string ) {
	for {
		time.Sleep( handlers.botPause( scope , game_id ) )
		moved , err := handlers.botStep( scope , game_id )
		if err != nil {
			handlers.botFault( scope , game_id , err )
			break
		}
		if !moved { break }
		handlers.gameChangedIn( scope , game_id )
	}
	handlers.bots.release( scope , game_id )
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

// botPause is how long to wait before the game's next computer move.
func ( handlers *Handlers ) botPause( scope string , game_id string ) ( pause time.Duration ) {
	pause = time.Duration( models.DefaultPaceMs ) * time.Millisecond
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	defer give_back()
	game , err := models.GetGame( store , game_id )
	if err != nil { return }
	pause = models.BotPause( game , func( user_id uint64 ) ( user *models.User ) {
		user , _ = handlers.accountIn( scope , store , user_id )
		return
	} )
	return
}

// botStep makes one bot move in scope's database.
func ( handlers *Handlers ) botStep( scope string , game_id string ) ( moved bool , err error ) {
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	defer give_back()
	game , err := models.GetGame( store , game_id )
	if err != nil { return }
	ask_anyway := models.AskAnyway( game , func( user_id uint64 ) ( user *models.User ) {
		user , _ = handlers.accountIn( scope , store , user_id )
		return
	} )
	_ , moved , err = models.BotStep( store , game_id , ask_anyway... )
	return
}

func ( handlers *Handlers ) botFault( scope string , game_id string , err error ) {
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
