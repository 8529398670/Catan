package routes

import (
	errors "errors"
	sort "sort"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "settlers/server/apidoc"
	db "settlers/server/db"
	engine "settlers/server/engine"
	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
	stream "settlers/server/stream"
)

// The game tables: a lobby anyone signed in can open, join and leave, the
// host starting play, each seat's view of the game and its moves, and a
// stream that tells open pages a table changed. The rules are in
// server/engine; the state lives in Game.State and never leaves the server
// whole, only as one seat's view.

type gameIDPath struct {
	GameID string `json:"game_id" path:"game_id" jsonschema_description:"The game's id, from GET /api/games."`
}

type gameRow struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	HostID     uint64        `json:"host_id"`
	MaxPlayers int           `json:"max_players"`
	Status     string        `json:"status" jsonschema:"enum=lobby,enum=playing,enum=finished"`
	Seats      []models.Seat `json:"seats"`
	Options    engine.Options `json:"options" jsonschema_description:"House settings: board size (standard, large or huge), sea (a sea map's id, empty for the base game), win_points, discard_limit, friendly_robber, paired, building (special building phase), fixed (beginner board), cities, ports (harbor masters award), events (event deck in place of dice), duel (Catan for Two, with neutral colors and trade tokens), scenario (fishing, rivers, trains, barbarians, commerce, land_ho, pirate_lairs, fish_for_catan, spices_for_catan, explorers_and_pirates, or empty), takebacks (what players other than the host may undo: off, request or free) and same_dice (a roll or draw made again after an undo comes out the same)."`
	Takeback   *takebackRow  `json:"takeback,omitempty" jsonschema_description:"Take-backs, once the game is dealt: whether a move can be undone or redone now, whether the bots wait after one, and a player's take-back waiting for the host."`
	MayAdmin   bool          `json:"may_admin" jsonschema_description:"Whether you have an admin's powers at this table."`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

func ( gameRow ) APIName() ( name string ) { name = "Game"; return }

func newGameRow( game *models.Game ) ( row gameRow ) {
	row = gameRow{
		ID: game.ID , Name: game.Name , HostID: game.HostID , MaxPlayers: game.MaxPlayers ,
		Status: game.Status , Seats: game.Seats , Options: game.Rules() , CreatedAt: game.CreatedAt , UpdatedAt: game.UpdatedAt ,
	}
	if row.Seats == nil { row.Seats = []models.Seat{} }
	if game.Status != models.GameLobby { row.Takeback = newTakebackRow( game ) }
	return
}

// gameRefusal maps a model error to what the caller is told.
func gameRefusal( err error ) ( result error ) {
	switch {
	case errors.Is( err , db.ErrNotFound ):
		result = refuse( fiber.StatusNotFound , "no such game" )
	case errors.Is( err , models.ErrGameFull ) , errors.Is( err , models.ErrGameStarted ) , errors.Is( err , models.ErrAlreadyInGame ):
		result = refuse( fiber.StatusConflict , err.Error() )
	case errors.Is( err , models.ErrNotInGame ) , errors.Is( err , models.ErrTooFewPlayers ) , errors.Is( err , models.ErrNoSuchBot ) , errors.Is( err , models.ErrNoSuchSeat ):
		result = refuse( fiber.StatusBadRequest , err.Error() )
	case errors.Is( err , models.ErrNotHost ) , errors.Is( err , models.ErrNotHostEnd ) , errors.Is( err , models.ErrNotHostBots ):
		result = refuse( fiber.StatusForbidden , err.Error() )
	case errors.Is( err , models.ErrNotPlaying ) , errors.Is( err , models.ErrSeatIsBot ) ,
		errors.Is( err , models.ErrSeatIsHuman ) , errors.Is( err , models.ErrNoHuman ) , errors.Is( err , models.ErrHumanGone ) , engine.IsRule( err ):
		result = refuse( fiber.StatusConflict , err.Error() )
	default:
		result = err
	}
	return
}

// gameChangedIn tells every open games page to look at a game of scope's
// instance again: that instance's pages and those of the ones it plays with.
// Pages of other instances never hear of it.
func ( handlers *Handlers ) gameChangedIn( scope string , game_id string ) {
	if handlers.GameStreams == nil || scope == "" { return }
	handlers.GameStreams.Publish( scope , "game" , game_id )
	for _ , there := range handlers.linkedTo( scope ) { handlers.GameStreams.Publish( there.IID , "game" , game_id ) }
}

// gamesSeen is every game the caller sees, newest first, with the place each
// is in. admin leaves out the places they are no admin in.
func ( handlers *Handlers ) gamesSeen( c fiber.Ctx , admin bool ) ( games []seenGame , err error ) {
	for _ , at := range handlers.everywhere( c ) {
		if admin && at.admin == false { continue }
		listed , list_err := models.ListGames( at.store )
		if list_err != nil {
			err = list_err
			return
		}
		for _ , game := range listed { games = append( games , seenGame{ at: at , game: game } ) }
	}
	sort.SliceStable( games , func( i int , j int ) bool { return games[ i ].game.CreatedAt.After( games[ j ].game.CreatedAt ) } )
	return
}

type seenGame struct {
	at   *place
	game *models.Game
}

type listGamesReply struct {
	Games []gameRow `json:"games"`
	Paged
}

// @route("GET /api/games", summary="List games",
//     tag="Games",
//     description="Every game table, newest first, a page at a time.",
//     mcp="list_games", read_only=True,
// )
func ( handlers *Handlers ) listGames( c fiber.Ctx , in *Page ) ( reply *listGamesReply , err error ) {
	games , err := handlers.gamesSeen( c , false )
	if err != nil { return }
	rows := make( []gameRow , 0 , len( games ) )
	for _ , seen := range games { rows = append( rows , seen.at.row( seen.game ) ) }
	reply = &listGamesReply{}
	reply.Games , reply.Paged = cutPage( rows , *in )
	return
}

type gameSetupReply struct {
	engine.SetupRules
}

// @route("GET /api/games/setup", summary="See what a game can be made of",
//     tag="Games",
//     description="The sea maps and scenarios with their usual points, the scenarios that can be played together, and the options that do not go together.",
//     mcp="get_game_setup", read_only=True,
// )
func ( handlers *Handlers ) gameSetup( c fiber.Ctx , in *apidoc.None ) ( reply *gameSetupReply , err error ) {
	reply = &gameSetupReply{ SetupRules: engine.SetupRulesNow() }
	return
}

type createGameRequest struct {
	Name       string `json:"name" jsonschema:"minLength=1,maxLength=80" jsonschema_description:"1-80 characters." error:"name must be 1-80 characters"`
	MaxPlayers int    `json:"max_players,omitempty" jsonschema:"minimum=2,maximum=6,default=4" jsonschema_description:"Seats at the table, 2-6. Default 4." error:"max_players must be 2-6"`
	Board          string `json:"board,omitempty" jsonschema:"enum=standard,enum=large,enum=huge" jsonschema_description:"Island size: standard (19 hexes), large (30) or huge (37). Default standard, or large for 5-6 seats. A sea map sizes itself and ignores this." error:"board must be standard, large or huge"`
	Sea            string `json:"sea,omitempty" jsonschema:"enum=islets,enum=archipelago,enum=mist,enum=divide,enum=castaways,enum=weavers,enum=corsairs,enum=works,enum=open" jsonschema_description:"Play on a sea map, with ships, gold fields and usually a pirate; leave out for the base game. islets: a main island and small ones worth 2 points each. archipelago: several islands, 2 points for each new one. mist: the middle is hidden until a route reaches it. divide: a desert wall with good land behind it. castaways: ships pick up points, cards and harbors. weavers: ships open trade for cloth, two a point. corsairs: a roaming fleet, and a stronghold to win back. works: great buildings in four levels. open: land scattered anywhere. The scenario fishing can be played on all but corsairs, and commerce on islets, divide and open: wagons then cross the sea too, 2 points a side or 1 along a ship (and a gold to its owner when it is another player's), barbarians also stand on sea sides and rob ships, there is no bandit or pirate, and it is played to 3 points more than the map. trains goes with islets, archipelago, divide, castaways and open: a watering hole (two with 5-6 seated) takes the place of a land hex, wagons are laid along roads, ships, coasts and open sea alike, the pirate does not stop them, a ship under a wagon counts double for the longest route, and it is played to 2 points more than the map; in castaways the bandit starts on the watering hole and may return to it. rivers goes with islets, mist, divide, castaways and open, to the map's own points: a ship on a side of a river hex pays 1 gold as a road does, move_ship away from the river costs 1 gold and onto it pays 1, no ship goes where a river meets the sea (a bridge site), and gold fields still give resources; in mist, castaways and, with up to 4 seats, islets a hex may have a second number (second). barbarians goes with islets, mist, divide, castaways, corsairs and works: the castle is on the home island (one on each in mist, two with 5-6 seated), barbarians land on its coast only and knights never leave it; there is no bandit or pirate; ships may go beside conquered hexes, but a ship is built or moved only if ships join it to an unconquered building of yours, and a conquered one breaks the longest route. In mist, corsairs and works no barbarian is there at first and an attack goes on until three have landed on three hexes: a number goes to its hex with the fewest, the builder choosing between equals (choice landing). In castaways a 2 or 12 lands on both its hexes, and a card found is played at once. In corsairs nobody starts with a city, a muster card also arms a ship, and a conquered home neither builds nor arms ships. In works the deserts count as conquered, and a work is built only while its condition holds. It is played to the map's points, 2 more in corsairs and works." error:"unknown sea map"`
	Cities         bool   `json:"cities,omitempty" jsonschema_description:"Play with Cities & Knights, on a base board, any sea map, or any one scenario: cities also make paper, cloth and coin, which pay for improvements on three tracks; knights hold off barbarians; progress cards take the place of development cards. On a sea map knights also travel along ships and can chase the pirate, which stays off the board until the barbarians first land (in open, until it is first moved after that). In castaways a card found is a progress card of the track the finder chooses (choose with track). In corsairs each level of your active knights arms one ship of your line, the fleet arrives and a 7 robs only once the barbarians have landed, and taxation only draws cards. With a scenario the bandit lands with the barbarians' first attack: on the swamp in rivers, and in fishing and trains not before the next 7. With fishing 7 fish buy any one progress card left in a deck (spend_fish with card; legal.fish_cards). With rivers a seat about to lose a city may pay 5 gold instead (choose with answer pay), and a Diplomacy card takes up no bridge and costs 1 gold for a road at the river. With trains the votes are brick and wood (view trains.cards). With commerce there is no bandit: a ready knight may drive a barbarian off a side beside it (chase_raider), and taxation moves one. With barbarians the knights are those of Cities & Knights but stand on edges: recruited on the castle's sides, they march as that scenario has it, 5 sides only if ready (which puts them to sleep, with no grain) or onto a weaker rival within 3 (legal.siege.marches foes); the strength of the active ones must exceed a hex's barbarians to free it; there is no fleet and no scenario deck, a barbarian also lands on a ship face and after every improvement, a metropolis is never conquered, and 3 prisoners are a point. In the Explorers & Pirates scenarios it is played to 5 points more; the first settlement is a city, cities are built inland and harbor settlements on the coast, a forest of the home island is a fields hex, no bandit ever lands, medicine may make a harbor settlement instead of a city (play_card with answer harbor), taxation puts your pirate ship to sea, and commodities are sold for gold like resources. With duel the neutrals have knights too: see duel."`
	WinPoints      int    `json:"win_points,omitempty" jsonschema:"minimum=8,maximum=22" jsonschema_description:"Points that win, 8-22. Default 10, 13 with cities (15 with cities and trains), or the map's or scenario's own (8-17), 5 more in an Explorers & Pirates scenario with cities, 2 more on a sea map with cities or the scenario trains, or on corsairs and works with barbarians, and 3 more on one with the scenario commerce." error:"win_points must be 8-22"`
	DiscardLimit   int    `json:"discard_limit,omitempty" jsonschema:"minimum=7,maximum=12,default=7" jsonschema_description:"Most cards a player may hold when a 7 is rolled without discarding half, 7-12. Default 7." error:"discard_limit must be 7-12"`
	FriendlyRobber bool   `json:"friendly_robber,omitempty" jsonschema_description:"When true the bandit cannot be put next to, or rob, a player with 2 points or fewer."`
	Paired         *bool  `json:"paired,omitempty" jsonschema_description:"5-6 player games: give the player three seats on an action phase after each turn. Default true; ignored when building is true."`
	Building       bool   `json:"building,omitempty" jsonschema_description:"5-6 player games: the special building phase of the older rules in place of paired turns. After each turn every other player in turn order may build and buy development cards, but not trade or play cards. Not with cities, a sea map or a scenario."`
	Fixed          bool   `json:"fixed,omitempty" jsonschema_description:"The beginner board: hexes, numbers and harbors in set places and every player's two settlements and roads already placed, so the game starts on the first roll. The 3-4 player board, or the 5-6 one for 5-6 seats; it sets the board size. With 5 seats one color is left out and its settlements stay on the board as neutral ones. Base game only: not with sea or cities."`
	Ports          bool   `json:"ports,omitempty" jsonschema_description:"Harbor masters: 2 points for whoever has the most points on harbor corners, 3 or more. Adds 1 to the default win_points."`
	Events         bool   `json:"events,omitempty" jsonschema_description:"Event deck: a card is drawn in place of rolling the dice; it names the number that produces and may carry an event first. Base boards and Explorers & Pirates scenarios, which use only the numbers: not with sea or cities."`
	Duel           bool   `json:"duel,omitempty" jsonschema_description:"Catan for Two: max_players must be 2, on the standard island, alone or with the scenario fishing, rivers, trains, barbarians or commerce. Two neutral colors start with a settlement each; building a road or settlement (not in setup) asks you to build one for a neutral too, and a neutral can hold the longest road, which then pays nobody. Every turn has two rolls with different totals. Players start with 5 trade tokens (view duel and legal.duel), earn more for settlements by the desert (2) or on the coast (1) and for a played knight handed in (2), and spend 1, or 2 when ahead, once a turn on forced_trade or send_robber. In fishing fish take the place of tokens, and the player behind pays a fish less. In trains a vote places two wagons. In barbarians there is a neutral knight, and in both it and commerce the tokens move a barbarian. With cities, on the standard island only, the neutrals have knights: each knight you recruit or promote asks you to do the same for a neutral (choose neutral_post, neutral_promotion), a neutral knight can be driven off, forced_trade takes resources only, or for twice the tokens any cards (take all), and cash_knight takes a knight of yours off the board for its level in tokens. Not with sea or fixed."`
	Scenarios      []string `json:"scenarios,omitempty" jsonschema:"enum=fishing,enum=rivers,enum=trains,enum=barbarians,enum=commerce,enum=land_ho,enum=pirate_lairs,enum=fish_for_catan,enum=spices_for_catan,enum=explorers_and_pirates" jsonschema_description:"The scenarios played, each with its own board and rules; leave out for none. Usually one; two of the first five, or all five, can be played together (last below; GET /api/games/setup lists what goes together). fishing: a lake and six fishing grounds pay hidden fish tokens, spent on taking the bandit off the island (2), a card from a player (3), a resource (4), a free road (5) or a development card (7); one token is the old boot, whose holder needs a point more and may pass it to a player with as many points. rivers: two rivers cross the island; roads and settlements on a river hex pay 1 gold, bridges over it 3; 2 gold buys a resource; the player with the most gold gets 1 point and those with the least lose 2. trains: a watering hole fills the middle of the island; a turn in which you build a settlement or city earns a wagon, and at its end every player may bid wool and grain on where it goes (a seat with more than half the votes picks, else the place with most votes, else the top bidder picks, else the player on turn); wagons form trains running out from the hole; a road under a wagon counts double for the longest route and a building where two wagons meet is worth 1 more point; played to 12. barbarians: a fixed island with a castle; every settlement or city built after setup lands up to three barbarians on the coastal hexes rolled (never a 7, never the same number twice); a hex with 3 is conquered: it stops producing, nothing is built on its corners or sides, and a building touching only conquered hexes is worth nothing and loses its harbor; the second setup building is a city; no robber, a 7 lets the roller rob anybody; the development cards are the scenario's own (capture, muster, rider, bribe), played the moment they are bought; knights stand on sides and march at the end of the turn, 3 sides or 5 for a grain, and a coastal hex with more knights round it than barbarians is freed at the end of the turn, its barbarians becoming prisoners worth a point a pair; gold buys resources; played to 12. commerce: three commodity hexes in the island's corners (quarry, glassworks, palace), each with a plaza in its middle reached by four paths roads may use, and three closed sides on the coast; every player has a wagon, parked on their starting city (the second setup building is a city), which may move at the end of the turn corner to corner on movement points (4 to 7 by level): 2 a side with no road, 1 on your own road, 1 and a gold to the owner on another player's road, 2 more past a barbarian; a grain adds 2 once a turn; entering a plaza ends the move, delivers the commodity carried if the hex takes it (a point, and gold by level) and picks up the hex's next one; upgrading the wagon (in the action phase) raises its movement, its gold a delivery and its chance of driving barbarians off, and the top level is worth a point; three barbarians stand on sides: a 7 or a knight card moves one, robbing the owner of a road it lands on; no robber, no longest route, a 2 or 12 is rolled again; development cards are 16 knights, 3 road building, 3 journey (the wagon moves once more this turn) and 3 victory points; players start with 5 gold, which buys resources; played to 13. land_ho (Explorers & Pirates, Land Ho!): a home island and sea, with face-down hexes to the east (north and south stacks); each player starts with a settlement and road, a harbor settlement, a ship carrying a settler, and 2 gold (with 2 players two neutral starts stand in the way); harbor settlements (2 grain and 2 ore, from a coastal settlement) are worth a point more and launch ships (a wood and a wool) and settlers (a settlement's cost); after building, ships sail along sea sides, 4 movement points a turn or 6 for a wool, one ship at a time, at most 2 on a side; a ship beside a face-down hex turns it over and stops: land takes a number disc and pays its resource, sea pays 2 gold; a ship carrying a settler founds a settlement on a face-up corner it touches; no robber or development cards, a 7 only makes players discard; 3:1 for a card or gold at best, 2 gold buys a resource twice a turn, and a roll that pays you nothing pays a gold; played to 8. pirate_lairs (Explorers & Pirates, Pirate Lairs): the land_ho board and rules on a different map, with these changes: the setup is three rounds, a harbor settlement on one of explorers.starts in turn order, a settlement anywhere on the home island in reverse order (paying its resources), then a road beside it and a ship carrying a settler beside the harbor settlement (with 2 players each also places a neutral harbor settlement and a neutral settlement); gold fields turned over hold pirate lairs (explorers.lairs), whose number stays hidden and whose corners and sides take no building until captured; crews (a wool and an ore, 9 each) are built on harbor settlements or ships beside one and take one carrying space (a settler takes both); three crews on a lair take it, and at the end of that turn everyone with a crew there takes 2 gold and moves a space on the pirate hunt track (explorers.track), the one with the best die plus crews (the hero) a space more and takes a crew home; the field then pays 2 gold to each building beside it on its number; the track pays 1, 1, 2, 2, 2, 3, 3 points by space and its leader (explorers.scourge) 1 more; a 7 asks the roller pirate_ship (hex, a sea hex away from the home island) and robs a rival with a ship on one of its sides (a card, or a gold from a player with none); ships pay 1 gold to the supply once a turn to sail along another player's pirate; played to 12. fish_for_catan (Explorers & Pirates, Fish for Catan): pirate_lairs with these changes: the home island's land hexes are shuffled (numbers stay), the face-down hexes hold no sea, the south one gold field fewer, and five fish shoals (board hex shoal, its die face, 2 of 1-3 in the north and 4-6 in the south) that pay 2 gold when found; the council hex (board hex council) east of the island has two docks (explorers.docks, its top and bottom corners); nothing is built on its sides away from land, ships included; once a turn, in the movement phase, cast_net rolls a die and puts a fish haul (explorers.hauls; 6 in all, explorers.haul_supply beside the board) on the shoal found with that face, unless one is there or the pirate is; a ship with both spaces empty takes a haul from a shoal it touches (it fills both) and delivers it from a side with an end at a dock, a space on the fish track (explorers.fish), whose leader (explorers.fisher) has 1 point more; a pirate ship put on a shoal sends its haul back; played to 15. spices_for_catan (Explorers & Pirates, Spices for Catan): fish_for_catan on a wider map with these changes: no gold fields, lairs or pirate hunt track; three shoals and a sea hex in each region; and three spice farms in each (terrain spice_farm, in explorers.farms once found, with their perk, sacks and crews), which pay 2 gold when found and hold a sack for each player; a ship touching a farm puts a crew on it (land_crew), once a player and for good, and takes a sack aboard in its place; only players with a crew there build on its corners and sides; each also has its perk: swift (a movement point more for every ship), pirate (the farm's face, 5 or 4, chases a pirate away as a 6 does) or fast_gold (sell_card: a card for a gold, once a turn in the action phase), one farm of each in each region, and two of a kind add up; a ship at a dock delivers its sacks (deliver_spice), a space each on the spice track (explorers.spice), whose leader (explorers.merchant) has 1 point more; played to 15. explorers_and_pirates (Explorers & Pirates, the scenario of that name): spices_for_catan on a map a hex wider again, with the gold fields, lairs and pirate hunt track of pirate_lairs as well: each region hides three gold fields, three shoals, three spice farms and a sea hex, land_crew puts a crew on a lair or a farm, and all three tracks count; played to 17. Each scenario has its own board and seats: land_ho 2-4, pirate_lairs, fish_for_catan, spices_for_catan and explorers_and_pirates 2-6, the others 3-6; not with fixed or building, with sea only fishing, rivers, trains and commerce, each on the maps sea names, and with cities any one of them. With 5-6 seated every one but land_ho uses a bigger map, with paired turns. fishing: 30 hexes, two lakes (board hex lake: the numbers it pays on, 2, 3, 11 and 12 or 4 and 10), eight grounds, 43 tokens and the boot. rivers: 30 hexes, three rivers, ten bridge sites. trains: 30 hexes, two watering holes with three starting sides each, 33 wagons; each part of a paired turn can earn one. barbarians: 30 hexes, two castles, 48 barbarians; the 5 and the 9 are each on two coastal hexes, and a roll lands a barbarian on both. commerce: 37 hexes, three quarries, three glassworks and one palace in the middle, all but two of them open (six paths and no closed side); the hexes of a kind share one stack; 2 and 12 are not rolled again; 37 development cards (22 knights, 6 road building, 6 journey, 3 victory points). The four Explorers & Pirates ones: a home island of 22 hexes, shuffled in all four, with 18 starting corners, 14, 16, 16 and 20 face-down hexes in each region, four gold fields a region where there are any, all six shoals, 8 lairs, 8 fish hauls and 36 sacks; with paired turns the paired player has an action and a movement phase (fish, gold, knights, the wagon or ships, as the scenario has them), without trading with players. On a sea map (not corsairs) fishing keeps the map's points and seats, 2-6: six grounds, or eight with 5-6 seated, lie in sea hexes off the islands, where ships pass freely; islets, divide and castaways have a lake on the main island in place of the desert or of the hex with the 2 or 12, and mist hides it among the face-down hexes, paying a token to whoever finds it; 5 fish also buy a ship (spend_fish ship; legal.fish_ships) and 2 send the pirate off the board (pirate), in weavers only for a player who may move it. With cities the five Explorers & Pirates ones are played to 13, 17, 20, 20 and 22. Fishing goes with any one of the five, for at most 4 seats and to its points: a lake and six grounds on and off the home island, and ships do what the bandit did not: 2 fish let your ships pass the pirate free for the turn (spend_fish pass), 7 send a ship that has moved on a second voyage (sail). Two others together: any two of fishing, rivers, trains, barbarians and commerce, in either order, for at most 4 seats; both sets of rules hold, but for these changes. Not with cities, duel, sea or fixed. Played to 10: fishing and rivers; 12: fishing and trains, fishing and barbarians, rivers and trains, rivers and barbarians, trains and barbarians; 13: fishing and commerce, rivers and commerce; 14: barbarians and commerce; 15: trains and commerce. With fishing there is no lake but with trains; with barbarians 2 fish move a knight up to 5 sides in place of sending the bandit away (spend_fish march; legal.fish_marches), with commerce they give the wagon what a grain does (boost), and with rivers 6 fish buy a bridge (bridge; legal.fish_bridges). With rivers a hex may have a second number; wagons of trains may go on bridge sites; with barbarians or commerce nobody loses points for the least gold; with commerce players start with 3 gold, a bridge pays 2, and a wagon pays 3 movement points to cross a river, or 1 over a bridge and 2 gold to another owner. Beside commerce the commodity hexes also make a resource (board hex yields), and 2 and 12 are not rolled again but with fishing. barbarians and commerce: every barbarian on a hex stands beside one of its paths (commerce.raiders, its hex in commerce.homes; -1 in the middle), chosen by the player on turn (choice post: edge); one driven off by a wagon goes to a hex the player picks (choice push: hex); a 7 moves none; the cards are those of barbarians." error:"unknown scenario"`
	Takebacks      string `json:"takebacks,omitempty" jsonschema:"enum=off,enum=request,enum=free" jsonschema_description:"What players other than the host may do about taking back moves: off (the default), request (ask the host each time) or free. The host, and a person playing alone against bots, always may. The host can change it later with POST /api/games/{game_id}/takebacks." error:"takebacks must be off, request or free"`
	SameDice       bool   `json:"same_dice,omitempty" jsonschema_description:"When true, a roll or a card drawn again after an undo comes out as it did the first time; by default it is new."`
}

type gameReply struct {
	Game gameRow `json:"game"`
}

// @route("POST /api/games", summary="Create a game",
//     tag="Games", status=201,
//     description="Opens a lobby with you in the first seat.",
//     mcp="create_game",
// )
func ( handlers *Handlers ) createGame( c fiber.Ctx , in *createGameRequest ) ( reply *gameReply , err error ) {
	max_players := in.MaxPlayers
	if max_players == 0 { max_players = 4 }
	if max_players < models.GameMinPlayers || max_players > models.GameMaxPlayers {
		err = refuse( fiber.StatusBadRequest , "max_players must be 2-6" )
		return
	}
	user := security.UserFrom( c )
	if in.Sea != "" && !engine.ValidSea( in.Sea ) {
		err = refuse( fiber.StatusBadRequest , "unknown sea map" )
		return
	}
	for _ , id := range in.Scenarios {
		if !engine.ValidScenario( id ) {
			err = refuse( fiber.StatusBadRequest , "unknown scenario" )
			return
		}
	}
	options := engine.DefaultOptions( max_players )
	options.Sea , options.Cities , options.Scenarios = in.Sea , in.Cities , in.Scenarios
	options.Ports , options.Events , options.Duel = in.Ports , in.Events , in.Duel
	options.Building , options.Fixed = in.Building , in.Fixed
	if reason := engine.Clash( options , max_players ); reason != "" {
		err = refuse( fiber.StatusBadRequest , reason )
		return
	}
	if in.Board != "" {
		if !engine.ValidBoard( in.Board ) {
			err = refuse( fiber.StatusBadRequest , "board must be standard, large or huge" )
			return
		}
		options.Board = in.Board
	}
	if len( in.Scenarios ) > 0 { options.Board = engine.BoardStandard }
	options.WinPoints = engine.UsualPoints( options )
	// A scenario that leaves the award out has no point for it either.
	if options.Normalize( max_players ).Ports && !engine.PortsCounted( options ) { options.WinPoints = min( options.WinPoints + engine.PortsPoints , engine.WinMax ) }
	if in.WinPoints != 0 {
		if in.WinPoints < engine.WinMin || in.WinPoints > engine.WinMax {
			err = refuse( fiber.StatusBadRequest , "win_points must be 8-22" )
			return
		}
		options.WinPoints = in.WinPoints
	}
	if in.DiscardLimit != 0 {
		if in.DiscardLimit < engine.HandLimit || in.DiscardLimit > engine.HandLimitMax {
			err = refuse( fiber.StatusBadRequest , "discard_limit must be 7-12" )
			return
		}
		options.DiscardLimit = in.DiscardLimit
	}
	options.FriendlyRobber = in.FriendlyRobber
	if in.Takebacks != "" && !engine.ValidTakebacks( in.Takebacks ) {
		err = refuse( fiber.StatusBadRequest , "takebacks must be off, request or free" )
		return
	}
	options.Takebacks , options.SameDice = in.Takebacks , in.SameDice
	if in.Paired != nil { options.Paired = *in.Paired }
	if in.Building { options.Paired = false }
	if in.Duel { options.Board = engine.BoardStandard }
	game , err := models.CreateGame( handlers.store( c ) , in.Name , max_players , options , user.ID , user.DisplayName )
	if errors.Is( err , models.ErrBadGameName ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil { return }
	handlers.audit( c , logs.KindAdmin , "game created" , fiber.Map{ "game_id": game.ID , "name": game.Name } )
	handlers.gameChangedIn( security.ScopeFrom( c ) , game.ID )
	reply = &gameReply{ Game: handlers.ours( c ).row( game ) }
	return
}

// @route("GET /api/games/{game_id}", summary="Get a game",
//     tag="Games", errors=(404,),
//     description="One table: its seats, status and host.",
//     mcp="get_game", read_only=True,
// )
func ( handlers *Handlers ) getGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.GetGame( at.store , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	reply = &gameReply{ Game: at.row( game ) }
	return
}

// @route("POST /api/games/{game_id}/join", summary="Join a game",
//     tag="Games", errors=(404, 409),
//     description="Takes a free seat in a game that has not started.",
//     mcp="join_game",
// )
func ( handlers *Handlers ) joinGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	// Not while who plays with whom is changing (relink).
	handlers.linking.RLock()
	defer handlers.linking.RUnlock()
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	user := security.UserFrom( c )
	game , err := models.JoinGame( at.store , in.GameID , at.me , user.DisplayName )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game joined" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

type leaveGameReply struct {
	Ok      bool `json:"ok"`
	Deleted bool `json:"deleted" jsonschema_description:"True when you were the last player, which removes the game."`
}

// @route("POST /api/games/{game_id}/leave", summary="Leave a game",
//     tag="Games", errors=(404, 409),
//     description="Gives up your seat in a game that has not started. The last player leaving removes it.",
//     mcp="leave_game",
// )
func ( handlers *Handlers ) leaveGame( c fiber.Ctx , in *gameIDPath ) ( reply *leaveGameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	_ , deleted , err := models.LeaveGame( at.store , in.GameID , at.me )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game left" , fiber.Map{ "game_id": in.GameID , "deleted": deleted } )
	handlers.gameChangedIn( at.scope , in.GameID )
	reply = &leaveGameReply{ Ok: true , Deleted: deleted }
	return
}

// @route("POST /api/games/{game_id}/start", summary="Start a game",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="The host deals a random board for the players seated now (2-6) with the options chosen when it was made. Seats close.",
//     mcp="start_game",
// )
func ( handlers *Handlers ) startGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	lobby , err := models.GetGame( at.store , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	game , err := models.StartGame( at.store , in.GameID , at.me , models.ClosedToTrades( lobby , handlers.accounts( at.scope , at.store ) )... )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game started" , fiber.Map{ "game_id": game.ID , "players": len( game.Seats ) } )
	handlers.gameChangedIn( at.scope , game.ID )
	handlers.kickBotsIn( at.scope , game )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

type gameStateReply struct {
	Game gameRow     `json:"game"`
	View engine.View `json:"view" jsonschema_description:"The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources."`
}

// @route("POST /api/games/{game_id}/end", summary="End a game",
//     tag="Games", errors=(403, 404, 409),
//     description="The host stops a game being played. It is kept as finished with no winner.",
//     mcp="end_game",
// )
func ( handlers *Handlers ) endGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.EndGame( at.store , in.GameID , at.me )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game ended" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

type deleteGameReply struct {
	Ok bool `json:"ok"`
}

// @route("POST /api/games/{game_id}/delete", summary="Delete a game",
//     tag="Games", errors=(403, 404),
//     description="The host, or an admin, removes a game and its chat for everyone, in any status. restore_game puts it back within 10 minutes.",
//     mcp="delete_game", destructive=True,
// )
func ( handlers *Handlers ) deleteGame( c fiber.Ctx , in *gameIDPath ) ( reply *deleteGameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	if err = models.DeleteGame( at.store , in.GameID , at.me , at.admin ); err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game deleted" , fiber.Map{ "game_id": in.GameID } )
	handlers.gameChangedIn( at.scope , in.GameID )
	reply = &deleteGameReply{ Ok: true }
	return
}

// @route("POST /api/games/{game_id}/restore", summary="Undo deleting a game",
//     tag="Games", errors=(403, 404, 409),
//     description="Puts back a game deleted in the last 10 minutes, as it was, with its history and chat. "
//         "Whoever deleted it, or an admin, may restore it.",
//     mcp="restore_game",
// )
func ( handlers *Handlers ) restoreGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.RestoreGame( at.store , in.GameID , at.me , at.admin )
	if err != nil {
		err = restoreRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game restored" , fiber.Map{ "game_id": game.ID } )
	// Someone at it may have become a stranger while it was gone.
	if instance , ok := handlers.Instances.Get( at.scope ); ok {
		if err = handlers.removeStrangers( instance ); err != nil { return }
		if game , err = models.GetGame( at.store , in.GameID ); err != nil {
			err = gameRefusal( err )
			return
		}
	}
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

type renameGameRequest struct {
	gameIDPath
	Name string `json:"name" jsonschema:"minLength=1,maxLength=80" jsonschema_description:"The table's new name, 1-80 characters." error:"name must be 1-80 characters"`
}

// @route("POST /api/games/{game_id}/rename", summary="Rename a game",
//     tag="Games", errors=(400, 403, 404),
//     description="The host, or an admin, gives a table a new name.",
//     mcp="rename_game",
// )
func ( handlers *Handlers ) renameGame( c fiber.Ctx , in *renameGameRequest ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.RenameGame( at.store , in.GameID , at.me , at.admin , in.Name )
	if errors.Is( err , models.ErrBadGameName ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game renamed" , fiber.Map{ "game_id": game.ID , "name": game.Name } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

// @route("GET /api/games/{game_id}/state", summary="See a game being played",
//     tag="Games", errors=(404, 409),
//     description="Your view of a started game. A spectator sees everything public; a player also sees their own cards and legal moves.",
//     mcp="get_game_state", read_only=True,
// )
func ( handlers *Handlers ) gameState( c fiber.Ctx , in *gameIDPath ) ( reply *gameStateReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.GetGame( at.store , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	state , err := game.Engine()
	if err != nil {
		err = gameRefusal( err )
		return
	}
	view := at.view( state )
	if security.ActorFrom( c ).Role == models.RoleViewer {
		// A viewer (a viewer account, or a view link to a player) sees the
		// seat's cards but has no moves: the table shows none to make. Bots
		// due a move are started by whoever looks next, but a viewer only
		// looks and never sets anything running.
		view.Legal = nil
	} else {
		handlers.kickBotsIn( at.scope , game )
	}
	handlers.pageLoaded( c , at , game , &view , true )
	reply = &gameStateReply{ Game: at.row( game ) , View: view }
	return
}

type gameActionRequest struct {
	gameIDPath
	Type      string     `json:"type" jsonschema:"enum=roll,enum=build_road,enum=build_settlement,enum=build_city,enum=buy_card,enum=play_card,enum=discard,enum=move_robber,enum=steal,enum=bank_trade,enum=offer_trade,enum=respond_trade,enum=accept_trade,enum=cancel_trade,enum=end_turn,enum=build_ship,enum=move_ship,enum=move_pirate,enum=choose,enum=place_harbor,enum=claim_work,enum=build_work,enum=build_wall,enum=improve,enum=recruit_knight,enum=promote_knight,enum=activate_knight,enum=move_knight,enum=chase_robber,enum=chase_raider,enum=offer_harbor,enum=repair_road,enum=buy_resource,enum=build_bridge,enum=spend_fish,enum=pass_boot,enum=upgrade_wagon,enum=move_wagon,enum=boost_wagon,enum=drive_off,enum=build_harbor,enum=build_settler,enum=sail,enum=boost_ship,enum=load,enum=unload,enum=land_settler,enum=build_crew,enum=land_crew,enum=board_crew,enum=chase_pirate,enum=cast_net,enum=catch_fish,enum=deliver_fish,enum=deliver_spice,enum=sell_card,enum=forced_trade,enum=send_robber,enum=cash_knight" jsonschema_description:"The move. choose answers legal.choice, which play waits for; its kind says which field answers. capture, bribe_from and bribe_to (Barbarian Attack cards): hex, one of the choice's spots (bribe moves count barbarians, from hexes first, then to others); landing (Barbarian Attack on a sea map): hex, one of its spots, where the barbarian rolled with the total count lands; muster and rider: edge, one of its spots, where your knight goes. With Traders & Barbarians as well, post: edge, one of its spots, the path of hex choice.other a barbarian stands beside, and push: hex, one of its spots, where a barbarian your wagon drove off goes. With all five scenarios, drive_bandit: hex, one of its spots, where the bandit your wagon drove off goes. bid (Merchant Trains voting round): give, only the two resources in view trains.cards (none passes; wool and grain, or with cities brick and wood), and edge, one of the choice's spots, the place the votes go to; wagon: edge, one of its spots, where the wagon goes. want, count cards: gold, science and bounty (from the bank), dues (from the hand in legal.knights.seen_hand). give, count cards: gift. give, one card: pass (to choice.other), help (with target, one of the choice's spots). target, one of its spots: rob (taken at random). edge, one of its spots: quake (your road that is damaged). vertex, one of the choice's spots: metropolis (the city that gets it), pillage (the city lost; or answer pay when the choice has gold, its price), retreat (where a knight driven off goes), desertion (the knight that leaves), turncoat (where one joins you, or answer decline), and in a duel neutral_retreat (where the neutral knight you drove off goes) and neutral_desertion (the neutral knight that leaves). hex, one of its spots: desert (where the bandit lands). track: draw (a deck to draw from). card: progress (one over the hand limit, asked once for each), spy (one of legal.knights.seen_cards, or answer decline). resource: harbor (the commodity you give). On sea maps also build_ship, move_ship (once a turn), move_pirate (in place of move_robber); place_harbor on the castaways map; claim_work and build_work (one level of your work) on the works map. With Cities & Knights also build_wall, improve (the next level of track), recruit_knight, promote_knight, activate_knight, move_knight (to an empty corner, or one with a weaker rival knight, which it drives off), chase_robber (a knight beside the bandit; then move_robber), in Traders & Barbarians chase_raider (vertex and edge: a knight and a barbarian beside it, from legal.knights.chase_raiders; then choose raid_to), on a sea map chase_pirate (vertex: one of legal.knights.chase_pirate, a knight beside the pirate; then move_pirate) and offer_harbor (after a commercial_harbor card, once to each player); legal.knights has the spots. With the event deck also repair_road (edge: one of legal.repairs; in place of a free road too). In a game with gold (gold_on) also buy_resource (resource: one resource for 2 gold, twice a turn at most; legal.can_buy_resource). In Rivers of Catan also build_bridge (edge: one of legal.bridges; 2 brick and a wood, pays 3 gold). In Fishing on Catan also spend_fish (fish: one of legal.fish_buys, paid with your tokens that waste the fewest fish; steal takes target from legal.fish_steal, resource takes resource, road takes edge from legal.fish_roads, bridge from legal.fish_bridges, march takes from and edge from legal.fish_marches, sail takes ship from legal.fish_sails) and pass_boot (target: one of legal.boot_to), on your own turn before or after the roll. In Barbarian Attack buy_card plays the card at once (any number a turn), and move_knight marches a knight (from: its edge; edge: one of legal.siege.marches near, or far for a grain); the first march ends building and trading for the turn, and end_turn is refused while legal.siege.bound has a knight on the castle. In Traders & Barbarians (scenario commerce; legal.commerce has the spots) also upgrade_wagon (in the action phase, legal.commerce.can_upgrade), move_wagon (vertex: the to of one of legal.commerce.steps), boost_wagon (a grain for 2 movement points, once a move) and drive_off (edge: one of legal.commerce.drives, a barbarian beside your wagon, tried once a turn); the first of the last three ends building and trading for the turn. A 7 and a knight card ask raid_from then raid_to, and a successful drive_off asks drive: edge, one of the choice's spots (raid_from: the barbarian moved; raid_to and drive: where it goes; raid_to robs the owner of a road there). In Land Ho! (scenario land_ho; legal.explorers has the spots) build_ship takes edge (one of legal.explorers.ships; with none in stock, ship names the empty one taken off the board), and there are also build_harbor (vertex: one of legal.explorers.ports), build_settler (vertex: one of legal.explorers.settler_ports, or ship: one of legal.explorers.settler_ships), and the ship moves, each with ship, the id of one in legal.explorers.fleet: sail (edge: one of its reach), boost_ship (a wool for 2 movement points, once a ship a turn), load and unload (vertex and cargo: one of its loads or unloads, a settler or a crew moved between the ship and a harbor settlement) and land_settler (vertex: one of its landings). In Pirate Lairs (scenario pirate_lairs) also build_crew (vertex: one of legal.explorers.crew_ports, or ship: one of legal.explorers.crew_ships), and with ship from legal.explorers.fleet: land_crew (hex: one of its raids, a lair it touches), board_crew (hex: one of its boards, a captured lair with your crew on it) and chase_pirate (when can_chase: a die, 6 sends the pirate home and asks you pirate_ship); choose pirate_ship takes hex, one of the choice's spots; the first ship move ends building for the turn, and moving another ship ends the one before. In Fish for Catan (scenario fish_for_catan) also cast_net (when legal.explorers.can_net: a die once a turn that puts a fish haul on the shoal with that face; it ends building and the move of the ship under way), and with ship from legal.explorers.fleet: catch_fish (hex: one of its catches) and deliver_fish (when deliver: the haul aboard goes to the council for a space on the fish track); load and unload also move a fish_haul. In Spices for Catan (scenario spices_for_catan) all of these but board_crew, and also land_crew on a spice farm (hex: one of its raids; the ship takes a sack of spice), deliver_spice (with ship, when deliver_spice: every sack aboard, a space on the spice track each) and sell_card (resource: a card for a gold, when legal.explorers.can_sell); load and unload also move a spice_sack. In explorers_and_pirates all of these, board_crew included. In Catan for Two (duel; legal.duel has what is open and what an action costs) also, before the first roll or in the action phase: forced_trade (once a turn with send_robber: two random cards from the other player, then choose hand_over gives count cards back), send_robber (the bandit to hex, one of legal.duel.send_to, left out when there is one; in Barbarian Attack and Traders & Barbarians it asks for a barbarian and its new place, as bribe and raid choices) and cash_knight (a played knight for 2 tokens, once a turn; with cities vertex, one of legal.duel.cash, your knight taken off the board for its level in tokens). With cities forced_trade takes resources only, and with take all, when legal.duel.can_trade_all, any cards for twice the cost. choose neutral_road and neutral_bridge take edge and neutral_settlement, neutral_post (a basic knight) and neutral_promotion vertex, each with target, the neutral color (0 or 1), from that color's list in the choice's sides; neutral_knight takes edge; hand_over takes give, count cards, resources only when the choice is plain. A bid there needs no edge." error:"unknown move"`
	Vertex    int        `json:"vertex,omitempty" jsonschema:"minimum=0" jsonschema_description:"build_settlement, build_city, build_wall, the knight moves, choose, cash_knight with cities, and play_card engineering, medicine and intrigue: a board.vertices index. move_knight: where it goes. move_wagon: the corner the wagon goes to. build_harbor, build_settler, transfer and land_settler: the corner."`
	Edge      int        `json:"edge,omitempty" jsonschema:"minimum=-1" jsonschema_description:"build_road, build_ship, build_bridge, place_harbor, repair_road, spend_fish road, bridge and march (where the knight goes), drive_off (-1 for the bandit, when legal.commerce.drive_bandit), chase_raider, choose quake, bid, wagon, muster, rider, raid_from, raid_to, drive and post, neutral_road, neutral_bridge and neutral_knight: a board.edges index. move_ship and sail: the edge the ship goes to. In Barbarian Attack with cities also recruit_knight, promote_knight, activate_knight, and choose retreat and desertion, whose knights stand on edges. move_knight in Barbarian Attack: the edge the knight goes to. play_card diplomacy: the road removed."`
	Hex       int        `json:"hex,omitempty" jsonschema:"minimum=0" jsonschema_description:"move_robber, move_pirate, choose, send_robber, land_crew, board_crew, catch_fish, and play_card invention, merchant and taxation: a board.hexes index."`
	Ground    int        `json:"ground,omitempty" jsonschema:"minimum=1" jsonschema_description:"move_robber with all five Traders & Barbarians scenarios: the fishing ground the bandit goes to in place of a hex, one of legal.berths, counted from 1."`
	Target    int        `json:"target,omitempty" jsonschema:"minimum=0" jsonschema_description:"steal, choose rob: the seat to rob. choose neutral_road, neutral_bridge, neutral_settlement, neutral_post and neutral_promotion: the neutral color, 0 or 1. choose help: the seat given to. accept_trade: the seat whose answer you take. offer_harbor, spend_fish steal, pass_boot, and play_card guild_dues, espionage and treason: the other player; treason in a duel also takes 2 or 3, the neutral colors."`
	Card      string     `json:"card,omitempty" jsonschema:"enum=knight,enum=road_building,enum=journey,enum=year_of_plenty,enum=monopoly,enum=alchemy,enum=crane,enum=engineering,enum=invention,enum=irrigation,enum=medicine,enum=mining,enum=smithing,enum=commercial_harbor,enum=guild_dues,enum=merchant,enum=merchant_fleet,enum=resource_monopoly,enum=trade_monopoly,enum=diplomacy,enum=encouragement,enum=espionage,enum=intrigue,enum=sabotage,enum=taxation,enum=treason,enum=wedding,enum=printing,enum=constitution" jsonschema_description:"spend_fish card with cities: the progress card taken, one of legal.fish_cards. play_card: which card; legal.knights.cards has what each progress card needs and may be aimed at. choose: the progress card dropped or taken."`
	Resource  string     `json:"resource,omitempty" jsonschema:"enum=wood,enum=brick,enum=wool,enum=grain,enum=ore,enum=paper,enum=cloth,enum=coin,enum=any" jsonschema_description:"play_card monopoly, year_of_plenty or resource_monopoly: a resource; trade_monopoly: paper, cloth or coin; merchant_fleet: either. offer_harbor: the resource you offer. choose harbor: the commodity you give. place_harbor: which of your harbors, any for a 3:1. buy_resource and spend_fish resource: the resource bought. sell_card: the resource sold."`
	Resource2 string     `json:"resource2,omitempty" jsonschema:"enum=wood,enum=brick,enum=wool,enum=grain,enum=ore" jsonschema_description:"play_card year_of_plenty: the second resource."`
	Give      engine.Res `json:"give,omitempty" jsonschema_description:"discard, bank_trade, offer_trade, respond_trade counter, choose pass, gift and hand_over: cards given, five counts in resources order (wood, brick, wool, grain, ore); three more may follow, for paper, cloth and coin, and are 0 in a game without them. For a counter, what the offering player would give."`
	Want      engine.Res `json:"want,omitempty" jsonschema_description:"bank_trade, offer_trade, respond_trade counter, choose: cards wanted, same order. For a counter, what the offering player would get."`
	GiveGold  int        `json:"give_gold,omitempty" jsonschema:"minimum=0" jsonschema_description:"offer_trade, respond_trade counter, in a game with gold (gold_on): gold given beside the cards. For a counter, what the offering player would give."`
	WantGold  int        `json:"want_gold,omitempty" jsonschema:"minimum=0" jsonschema_description:"bank_trade, offer_trade, respond_trade counter, in a game with gold (gold_on): gold wanted. The bank pays a coin for a set of cards at your rate, as for a card. Gold cannot go both ways in one trade."`
	Answer    string     `json:"answer,omitempty" jsonschema:"enum=accept,enum=decline,enum=counter,enum=pay,enum=harbor" jsonschema_description:"play_card medicine in Explorers & Pirates: harbor makes the settlement a harbor settlement instead of a city, on a corner in the card's ports. respond_trade: your answer to the open offer. choose spy or turncoat: decline to take nothing. choose pillage: pay, when the choice has a gold price, to keep the city."`
	From      int        `json:"from,omitempty" jsonschema:"minimum=0" jsonschema_description:"move_ship: the board.edges index the ship leaves. spend_fish march: the board.edges index the knight leaves. move_knight: the board.vertices index the knight leaves, or in Barbarian Attack the board.edges index."`
	Take      string     `json:"take,omitempty" jsonschema:"enum=cloth,enum=all" jsonschema_description:"steal with the pirate: cloth takes a cloth instead of a card. forced_trade with cities: all takes from the whole hand, for twice the tokens."`
	Work      string     `json:"work,omitempty" jsonschema:"enum=rampart,enum=strait,enum=column,enum=stage,enum=keep,enum=beacon,enum=archive" jsonschema_description:"claim_work: an id from legal.works."`
	Track     string     `json:"track,omitempty" jsonschema:"enum=science,enum=trade,enum=politics" jsonschema_description:"improve: the track. choose draw: the deck."`
	Hex2      int        `json:"hex2,omitempty" jsonschema:"minimum=0" jsonschema_description:"play_card invention: the second hex whose number is swapped."`
	Dice      [ 2 ]int   `json:"dice,omitempty" jsonschema_description:"play_card alchemy: the two dice you want, 1-6 each, the red one (which draws progress cards) first."`
	Choice    int        `json:"choice,omitempty" jsonschema:"minimum=0" jsonschema_description:"choose: the id of the choice answered, from legal.choice. Left out, your next one."`
	Ship      int        `json:"ship,omitempty" jsonschema:"minimum=0" jsonschema_description:"Explorers & Pirates: sail, boost_ship, load, unload, land_settler, land_crew, board_crew, chase_pirate, catch_fish, deliver_fish and deliver_spice, the ship moved; build_settler and build_crew, the ship the piece goes aboard; build_ship, with none in stock, the ship taken off the board. spend_fish sail, the ship that sails again. An id from legal.explorers.fleet or board ships, not an edge."`
	Cargo     string     `json:"cargo,omitempty" jsonschema:"enum=settler,enum=crew,enum=fish_haul,enum=spice_sack" jsonschema_description:"Explorers & Pirates load and unload: the piece moved."`
	Fish      string     `json:"fish,omitempty" jsonschema:"enum=robber,enum=pirate,enum=march,enum=boost,enum=pass,enum=sail,enum=steal,enum=resource,enum=road,enum=ship,enum=bridge,enum=card" jsonschema_description:"spend_fish: what the fish buy. robber (2 fish): the bandit leaves the island. On a sea map also pirate (2): the pirate leaves the board; and ship (5): a ship on edge, free. With a second scenario, in its place: march (2, with barbarians): your knight on from moves to edge, up to 5 sides; boost (2, with commerce): 2 more movement points for your wagon, in place of the grain; and with rivers bridge (6): a bridge on edge. steal (3): a random card from target. resource (4): one resource from the bank. road (5): a road on edge, free. card (7): a development card, free, or with cities the progress card named in card. With an Explorers & Pirates scenario there is no robber, pirate, ship or card, but pass (2): your ships sail past the pirate free this turn; and sail (7): a second voyage for ship, one that has moved, once a turn."`
}

// @route("POST /api/games/{game_id}/act", summary="Make a move",
//     tag="Games", errors=(400, 404, 409),
//     description="One move in a game you are playing, by board indexes. A move the rules do not allow now answers 409 with the reason. Replies with your new view.",
//     mcp_http="The page's own form of a move, by board indexes; game_move makes the same moves from words.",
// )
func ( handlers *Handlers ) gameAction( c fiber.Ctx , in *gameActionRequest ) ( reply *gameStateReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	action := engine.Action{
		Type: in.Type , Vertex: in.Vertex , Edge: in.Edge , Hex: in.Hex , Ground: in.Ground , Target: in.Target , Card: in.Card ,
		Resource: in.Resource , Resource2: in.Resource2 , Give: in.Give , Want: in.Want , Answer: in.Answer ,
		From: in.From , Take: in.Take , Work: in.Work , Choice: in.Choice ,
		Track: in.Track , Hex2: in.Hex2 , Dice: in.Dice , GiveGold: in.GiveGold , WantGold: in.WantGold , Fish: in.Fish , Ship: in.Ship , Cargo: in.Cargo ,
	}
	game , state , err := handlers.playAt( c , at , in.GameID , action )
	if err != nil { return }
	view := at.view( state )
	handlers.pageLoaded( c , at , game , &view , false )
	reply = &gameStateReply{ Game: at.row( game ) , View: view }
	return
}

// playAt makes the caller's move at a table: the pages that show it hear of
// it, and the bots go on.
func ( handlers *Handlers ) playAt( c fiber.Ctx , at *place , game_id string , action engine.Action ) ( game *models.Game , state *engine.State , err error ) {
	game , state , err = models.PlayGame( at.store , game_id , at.me , action )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	if game.Status == models.GameFinished {
		handlers.audit( c , logs.KindAdmin , "game finished" , fiber.Map{ "game_id": game.ID , "winner": state.Winner } )
	}
	handlers.gameChangedIn( at.scope , game.ID )
	handlers.kickBotsIn( at.scope , game )
	return
}

// streamGames nudges open pages when any table changes: event "game", data
// the game's id. The page then reads that game the usual way.
//
// @route("GET /api/games/stream", summary="Game changes as they happen",
//     tag="Games", access=SESSION_ONLY, reply_type="text/event-stream",
// )
func ( handlers *Handlers ) streamGames( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	credential , cookie_err := handlers.Guard.DecryptCookie( c.Cookies( handlers.cfg().SessionCookieName() ) )
	scope := security.ScopeFrom( c )
	if cookie_err != nil || handlers.GameStreams == nil || scope == "" {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	err = stream.Serve( c , handlers.GameStreams.For( scope ) , func() bool {
		return handlers.Guard.StillSignedInAs( credential )
	} )
	return
}
