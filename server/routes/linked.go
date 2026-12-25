package routes

import (
	errors "errors"
	log "log"
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	db "settlers/server/db"
	engine "settlers/server/engine"
	instances "settlers/server/instances"
	models "settlers/server/models"
	security "settlers/server/security"
)

// Playing with linked instances: the owner may let several instances see and
// play with each other (instances/play_groups.go). To their players it is one
// set of tables, chats and people; underneath, every instance still keeps
// only its own database.
//
//   - A table, its history and its chat live in the instance of whoever
//     opened it. A route about a table asks tableOf where it is, works
//     there as the person that instance knows, and answers with ids turned
//     back into the caller's own (place).
//   - The global room and dms are copied: each instance keeps its own copy
//     of what was said while linked, and nothing from before.
//   - An admin is one in their own instance only. At a linked instance's
//     table only the owner keeps an admin's powers.
//   - Unlinking takes the players who are strangers again out of each
//     other's tables (models.RemoveStrangers). Copies of chats stay.
//
// The same person has a different id in each instance: see models/linked.go.
// Nothing here says which instance anyone is in.

// place is the instance something is in, and the caller as it knows them.
type place struct {
	scope string
	store *db.Store
	// here is the number of the instance, home that of the caller's own.
	here uint32
	home uint32
	// me is the caller's id here, and admin whether they are one here.
	me    uint64
	admin bool
}

// ours is the caller's own instance.
func ( handlers *Handlers ) ours( c fiber.Ctx ) ( at *place ) {
	actor := security.ActorFrom( c )
	at = &place{ scope: security.ScopeFrom( c ) , store: handlers.store( c ) , me: actor.User.ID , admin: actor.IsAdmin() }
	if instance , ok := handlers.Instances.Get( at.scope ); ok { at.here , at.home = instance.Number , instance.Number }
	return
}

// theirs is a linked instance, its database held until the request is done.
func ( handlers *Handlers ) theirs( c fiber.Ctx , home uint32 , there instances.Instance ) ( at *place , err error ) {
	store , give_back , err := handlers.Instances.Acquire( there.IID )
	if err != nil { return }
	security.Hold( c , give_back )
	actor := security.ActorFrom( c )
	at = &place{
		scope: there.IID , store: store , here: there.Number , home: home ,
		me: models.Toward( home , there.Number , actor.User.ID ) , admin: actor.IsAdmin() && actor.User.IsSeat() ,
	}
	return
}

// linkedTo is the active instances scope plays with, none when it is not
// active itself.
func ( handlers *Handlers ) linkedTo( scope string ) ( linked []instances.Instance ) {
	own , ok := handlers.Instances.Get( scope )
	if ok == false || own.Active() == false { return }
	for _ , there := range handlers.Instances.PlaysWith( scope ) {
		if there.Active() { linked = append( linked , there ) }
	}
	return
}

// everywhere is the caller's own instance and every one it plays with. One
// that will not open is left out: the others still answer.
func ( handlers *Handlers ) everywhere( c fiber.Ctx ) ( places []*place ) {
	ours := handlers.ours( c )
	places = []*place{ ours }
	for _ , there := range handlers.linkedTo( ours.scope ) {
		at , err := handlers.theirs( c , ours.home , there )
		if err != nil {
			log.Printf( "[linked] %s: %v" , there.IID , err )
			continue
		}
		places = append( places , at )
	}
	return
}

// tableOf is where a game is, one just deleted included. A game that is
// nowhere is looked for in the caller's own instance, which then says so.
func ( handlers *Handlers ) tableOf( c fiber.Ctx , game_id string ) ( at *place , err error ) {
	ours := handlers.ours( c )
	found , err := models.HasGame( ours.store , game_id )
	if err != nil || found {
		at = ours
		return
	}
	for _ , there := range handlers.linkedTo( ours.scope ) {
		held , there_err := handlers.holds( there.IID , game_id )
		if there_err != nil {
			log.Printf( "[linked] %s: %v" , there.IID , there_err )
			continue
		}
		if held {
			at , err = handlers.theirs( c , ours.home , there )
			return
		}
	}
	at = ours
	return
}

func ( handlers *Handlers ) holds( scope string , game_id string ) ( held bool , err error ) {
	store , give_back , err := handlers.Instances.Acquire( scope )
	if err != nil { return }
	defer give_back()
	held , err = models.HasGame( store , game_id )
	return
}

// adminTableOf is tableOf for a route only an admin may use: at a linked
// instance's table that is the owner alone.
func ( handlers *Handlers ) adminTableOf( c fiber.Ctx , game_id string ) ( at *place , err error ) {
	at , err = handlers.tableOf( c , game_id )
	if err == nil && at.admin == false { err = refuse( fiber.StatusForbidden , "you are not an admin at this table" ) }
	return
}

// seen is a person of this place as the caller knows them.
func ( at *place ) seen( user_id uint64 ) ( result uint64 ) {
	result = models.Toward( at.here , at.home , user_id )
	return
}

// row is a game here as the caller sees it.
func ( at *place ) row( game *models.Game ) ( row gameRow ) {
	row = newGameRow( game )
	row.MayAdmin = at.admin
	row.HostID = at.seen( row.HostID )
	seats := make( []models.Seat , len( row.Seats ) )
	for index , seat := range row.Seats {
		seat.UserID , seat.Human = at.seen( seat.UserID ) , at.seen( seat.Human )
		seats[ index ] = seat
	}
	row.Seats = seats
	if row.Takeback != nil && row.Takeback.Request != nil { row.Takeback.Request.UserID = at.seen( row.Takeback.Request.UserID ) }
	return
}

// view is what the caller may see of a game's state here. ViewFor makes the
// players for each view, so their ids are changed in place.
func ( at *place ) view( state *engine.State ) ( view engine.View ) {
	view = state.ViewFor( state.SeatOf( at.me ) )
	for index := range view.Players { view.Players[ index ].UserID = at.seen( view.Players[ index ].UserID ) }
	return
}

// message is a message here as the caller sees it.
func ( at *place ) message( message *models.Message ) ( row messageRow ) {
	row = newMessageRow( message )
	row.AuthorID = at.seen( row.AuthorID )
	return
}

// accountIn finds the account behind an id scope's instance knows, there or
// in a linked instance, or db.ErrNotFound. Its ID is the one asked for.
func ( handlers *Handlers ) accountIn( scope string , store *db.Store , user_id uint64 ) ( user *models.User , err error ) {
	number := models.LinkedNumber( user_id )
	if number == 0 {
		user , err = models.GetUser( store , user_id )
		return
	}
	err = db.ErrNotFound
	for _ , there := range handlers.linkedTo( scope ) {
		if there.Number != number { continue }
		their_store , give_back , acquire_err := handlers.Instances.Acquire( there.IID )
		if acquire_err != nil { return }
		defer give_back()
		user , err = models.GetUser( their_store , models.LinkedAccount( user_id ) )
		if err != nil { return }
		user.ID = user_id
		return
	}
	return
}

// linkedPeople is everyone with an enabled account of their own in the
// instances the caller's plays with: not their owner seats (the owner has one
// here too), nor service accounts.
func ( handlers *Handlers ) linkedPeople( c fiber.Ctx ) ( people []personRow , err error ) {
	for _ , at := range handlers.everywhere( c )[ 1: ] {
		users , list_err := models.ListUsers( at.store )
		if list_err != nil {
			err = list_err
			return
		}
		for _ , user := range users {
			if user.Disabled() || user.IsSeat() || user.IsService() { continue }
			row := newPersonRow( user )
			row.ID = at.seen( user.ID )
			people = append( people , row )
		}
	}
	return
}

// eachCopy visits every linked instance that has its own copy of a channel
// of the caller's: all of them for the global room, the other person's for a
// dm, and none for a table's chat, which is in one place. visit gets the
// channel as it is named there. The open pages there are then told. A copy
// that fails is logged: what the caller did in their own instance stands.
func ( handlers *Handlers ) eachCopy( c fiber.Ctx , channel models.Channel , visit func( at *place , theirs models.Channel ) error ) {
	if channel.Kind == models.ChannelKindGame { return }
	ours := handlers.ours( c )
	for _ , there := range handlers.linkedTo( ours.scope ) {
		if channel.Kind == models.ChannelKindDM && models.LinkedNumber( channel.Other( ours.me ) ) != there.Number { continue }
		at , err := handlers.theirs( c , ours.home , there )
		if err == nil {
			theirs := models.TowardChannel( ours.home , there.Number , channel )
			if err = visit( at , theirs ); err == nil { handlers.chatChangedIn( there.IID , theirs ) }
		}
		if err != nil { log.Printf( "[linked] chat copy in %s: %v" , there.IID , err ) }
	}
}

// towards is a message of the caller's instance with its people as at knows
// them.
func ( at *place ) towards( message *models.Message ) ( result models.Message ) {
	result = *message
	result.AuthorID = models.Toward( at.home , at.here , message.AuthorID )
	result.DeletedBy = models.Toward( at.home , at.here , message.DeletedBy )
	return
}

// watchLinks keeps the tables right when an instance is archived or comes
// back: the players of one that is gone leave the others' tables.
func ( handlers *Handlers ) watchLinks() {
	handlers.Instances.OnInactive( func( string ) { handlers.relink() } )
	handlers.Instances.OnActive( func( string ) { handlers.relink() } )
	handlers.Instances.OnRelinked( handlers.relink )
}

// relink goes over every instance's tables after a change to who plays with
// whom, takes out players who are strangers there now, and has every open
// page look again. An instance only taken offline for a restore keeps its
// players' seats.
func ( handlers *Handlers ) relink() {
	// Nobody joins a table while this looks (joinGame).
	handlers.linking.Lock()
	defer handlers.linking.Unlock()
	for _ , instance := range handlers.Instances.Active() {
		if err := handlers.removeStrangers( instance ); err != nil { log.Printf( "[linked] strangers in %s: %v" , instance.IID , err ) }
		if handlers.GameStreams != nil { handlers.GameStreams.Publish( instance.IID , "game" , "" ) }
		if handlers.ChatStreams != nil { handlers.ChatStreams.Publish( instance.IID , "person" , "0" ) }
	}
}

func ( handlers *Handlers ) removeStrangers( instance instances.Instance ) ( err error ) {
	store , give_back , err := handlers.Instances.Acquire( instance.IID )
	if err != nil { return }
	defer give_back()
	friends := map[ uint32 ]bool{ 0: true , instance.Number: true }
	for _ , there := range handlers.Instances.PlaysWith( instance.IID ) {
		friends[ there.Number ] = there.Active() || there.Status == instances.StatusOffline
	}
	stranger := func( user_id uint64 ) bool { return friends[ models.LinkedNumber( user_id ) ] == false }
	games , err := models.ListGames( store )
	if err != nil { return }
	for _ , listed := range games {
		// Most tables have none: only those that do are written.
		found := stranger( listed.HostID )
		for _ , seat := range listed.Seats { found = found || stranger( seat.UserID ) }
		if found == false { continue }
		game , changed , remove_err := models.RemoveStrangers( store , listed.ID , stranger )
		if remove_err != nil {
			err = errors.Join( err , remove_err )
			continue
		}
		if changed == false { continue }
		handlers.gameChangedIn( instance.IID , listed.ID )
		handlers.kickBotsIn( instance.IID , game )
	}
	return
}

// publishPerson tells the open pages of scope to draw someone again.
func ( handlers *Handlers ) publishPerson( scope string , user_id uint64 ) {
	id := strconv.FormatUint( user_id , 10 )
	if handlers.ChatStreams != nil { handlers.ChatStreams.Publish( scope , "person" , id ) }
	if handlers.GameStreams != nil { handlers.GameStreams.Publish( scope , "person" , id ) }
}
