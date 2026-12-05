package routes

import (
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
)

// Computer players: the host seats and unseats them in a lobby, and once a
// game is being played a runner makes their moves one at a time, a short
// pause apart, so the table can watch. The thinking is in server/engine
// (bot.go); this file only drives it.

// BotPause is the wait before each bot move: slow enough to follow, and
// with play.js loading at most every 1.5 s, a page watching bots stays far
// inside the request limit.
const BotPause = 800 * time.Millisecond

// botRunners is which games have a runner going, at most one each.
type botRunners struct {
	mu      sync.Mutex
	running map[ string ]bool
}

func ( runners *botRunners ) claim( game_id string ) ( claimed bool ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	if runners.running == nil { runners.running = map[ string ]bool{} }
	if runners.running[ game_id ] { return }
	runners.running[ game_id ] = true
	claimed = true
	return
}

func ( runners *botRunners ) release( game_id string ) {
	runners.mu.Lock()
	defer runners.mu.Unlock()
	delete( runners.running , game_id )
}

// kickBots starts the game's runner if a bot has a move and none is going.
// Every move, start and look at a table calls it, so a server restart or a
// lost runner is picked up by the next page that opens the game.
func ( handlers *Handlers ) kickBots( game *models.Game ) {
	if game == nil || !game.BotDue() || !handlers.bots.claim( game.ID ) { return }
	go handlers.runBots( game.ID )
}

func ( handlers *Handlers ) runBots( game_id string ) {
	for {
		time.Sleep( BotPause )
		_ , moved , err := models.BotStep( handlers.Store , game_id )
		if err != nil {
			handlers.botFault( game_id , err )
			break
		}
		if !moved { break }
		handlers.gameChanged( game_id )
	}
	handlers.bots.release( game_id )
	// A move that landed between the last step and the release is caught here.
	if game , err := models.GetGame( handlers.Store , game_id ); err == nil { handlers.kickBots( game ) }
}

func ( handlers *Handlers ) botFault( game_id string , err error ) {
	if handlers.Logs.Enabled() == false { return }
	handlers.Logs.Log( logs.Entry{
		Kind: logs.KindSystem , Level: logs.LevelError , Msg: "bot move failed" ,
		Detail: map[ string ]any{ "game_id": game_id , "error": err.Error() } ,
	} )
}

type botRequest struct {
	gameIDPath
	UserID uint64 `json:"user_id" jsonschema:"minimum=1" jsonschema_description:"The bot's user_id, from the game's seats (seats with bot true)." error:"user_id must name a bot seat"`
}

// @route("POST /api/games/{game_id}/bots/add", summary="Add a bot",
//     tag="Games", errors=(403, 404, 409),
//     description="The host seats a computer player in a game that has not started. It plays its own turns, answers trade offers and discards on a 7.",
//     mcp="add_bot",
// )
func ( handlers *Handlers ) addBot( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.AddBot( handlers.Store , in.GameID , user.ID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "bot added" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChanged( game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

// @route("POST /api/games/{game_id}/bots/remove", summary="Remove a bot",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="The host takes a computer player's seat away in a game that has not started.",
//     mcp="remove_bot",
// )
func ( handlers *Handlers ) removeBot( c fiber.Ctx , in *botRequest ) ( reply *gameReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.RemoveBot( handlers.Store , in.GameID , user.ID , in.UserID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "bot removed" , fiber.Map{ "game_id": game.ID , "bot": in.UserID } )
	handlers.gameChanged( game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}
