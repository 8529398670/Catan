package routes

import (
	errors "errors"
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "settlers/server/apidoc"
	db "settlers/server/db"
	models "settlers/server/models"
	security "settlers/server/security"
)

// People and their avatars: who is on the server, as everyone sees them at
// tables and in chat, and the routes to set your own avatar.

// personRow is one person as others see them.
type personRow struct {
	ID          uint64         `json:"id"`
	DisplayName string         `json:"display_name"`
	Avatar      *models.Avatar `json:"avatar" jsonschema_description:"null: the page shows initials."`
}

func ( personRow ) APIName() ( name string ) { name = "Person"; return }

func newPersonRow( user *models.User ) ( row personRow ) {
	row = personRow{ ID: user.ID , DisplayName: user.DisplayName , Avatar: user.Avatar }
	return
}

// personChanged tells open pages of the request's instance to draw someone
// again. User ids repeat across instances, so no other instance hears it.
func ( handlers *Handlers ) personChanged( c fiber.Ctx , user_id uint64 ) {
	scope := security.ScopeFrom( c )
	if scope == "" { return }
	if handlers.ChatStreams != nil { handlers.ChatStreams.Publish( scope , "person" , strconv.FormatUint( user_id , 10 ) ) }
	if handlers.GameStreams != nil { handlers.GameStreams.Publish( scope , "person" , strconv.FormatUint( user_id , 10 ) ) }
}

type listPeopleReply struct {
	People []personRow `json:"people"`
	Paged
}

// @route("GET /api/people", summary="List people",
//     tag="Chat",
//     description="Everyone with an active account, a page at a time: id, display name and avatar. "
//         "Who you can message, and how to draw a seat or a message.",
//     mcp="list_people", read_only=True,
// )
func ( handlers *Handlers ) listPeople( c fiber.Ctx , in *Page ) ( reply *listPeopleReply , err error ) {
	users , err := models.ListUsers( handlers.store( c ) )
	if err != nil { return }
	people := []personRow{}
	for _ , user := range users {
		if user.Disabled() || user.IsService() { continue }
		people = append( people , newPersonRow( user ) )
	}
	reply = &listPeopleReply{}
	reply.People , reply.Paged = cutPage( people , *in )
	return
}

type setAvatarRequest struct {
	Kind  string `json:"kind" jsonschema:"enum=icon,enum=emoji" error:"kind must be icon or emoji"`
	Icon  string `json:"icon,omitempty" jsonschema_description:"For kind icon: a Bootstrap icon name without bi-, from the avatar list."`
	Emoji string `json:"emoji,omitempty" jsonschema_description:"For kind emoji: one emoji."`
	Color int    `json:"color" jsonschema:"minimum=0,maximum=11" jsonschema_description:"Background color, 0-11." error:"color must be 0-11"`
}

type avatarReply struct {
	Person personRow `json:"person"`
}

// @route("POST /api/account/avatar", summary="Set your avatar",
//     tag="Account",
//     description="An icon (from the list the account screen offers) or an emoji, on one of 12 colors. "
//         "Replaces any picture.",
//     mcp="set_avatar",
// )
func ( handlers *Handlers ) setAvatar( c fiber.Ctx , in *setAvatarRequest ) ( reply *avatarReply , err error ) {
	user := security.UserFrom( c )
	updated , err := models.SetAvatar( handlers.store( c ) , user.ID , models.Avatar{ Kind: in.Kind , Icon: in.Icon , Emoji: in.Emoji , Color: in.Color } )
	if errors.Is( err , models.ErrBadAvatar ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil { return }
	handlers.personChanged( c , user.ID )
	reply = &avatarReply{ Person: newPersonRow( updated ) }
	return
}

// @route("POST /api/account/avatar/clear", summary="Remove your avatar",
//     tag="Account",
//     description="Back to your initials.",
//     mcp="clear_avatar",
// )
func ( handlers *Handlers ) clearAvatar( c fiber.Ctx , in *apidoc.None ) ( reply *avatarReply , err error ) {
	user := security.UserFrom( c )
	updated , err := models.ClearAvatar( handlers.store( c ) , user.ID )
	if err != nil { return }
	handlers.personChanged( c , user.ID )
	reply = &avatarReply{ Person: newPersonRow( updated ) }
	return
}

// @route("POST /api/account/avatar/image", summary="Upload an avatar picture",
//     tag="Account", errors=(400,), body_type="application/octet-stream",
//     description="The body is a png, jpeg, gif or webp of at most 1 MiB. It is cropped to a square and stored "
//         "as a 128-pixel PNG; nothing else from the file is kept. A browser session sends its csrf token in "
//         "the X-CSRF-Token header.",
//     mcp_http="Picture bytes: MCP messages are JSON. Send the file to this address with the same key.",
// )
func ( handlers *Handlers ) uploadAvatar( c fiber.Ctx , in *apidoc.None ) ( reply *avatarReply , err error ) {
	user := security.UserFrom( c )
	updated , err := models.SetAvatarImage( handlers.store( c ) , user.ID , c.Body() )
	switch {
	case errors.Is( err , models.ErrAvatarTooLarge ) , errors.Is( err , models.ErrBadAvatarImage ):
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	case err != nil:
		return
	}
	handlers.personChanged( c , user.ID )
	reply = &avatarReply{ Person: newPersonRow( updated ) }
	return
}

type personIDPath struct {
	UserID uint64 `json:"user_id" path:"user_id" jsonschema:"minimum=1" jsonschema_description:"The person's id, from GET /api/people." error:"bad user id"`
}

// avatarPicture serves a stored picture. It was written by this server, as a
// PNG, so it is safe to show inline; nosniff and the fixed type keep it that
// way. The address carries the picture's version (?v=), so it can be cached
// for good and a new picture is a new address.
//
// @route("GET /api/people/{user_id}/avatar.png", summary="Someone's avatar picture",
//     tag="Chat", errors=(404,), reply_type="image/png",
//     reply_description="A 128-pixel square PNG",
//     mcp_http="An image: fetch it over HTTP with the same key.",
// )
func ( handlers *Handlers ) avatarPicture( c fiber.Ctx , in *personIDPath ) ( err error ) {
	picture , get_err := models.GetAvatarImage( handlers.store( c ) , in.UserID )
	if errors.Is( get_err , db.ErrNotFound ) {
		err = notFound( c , "no avatar picture" )
		return
	}
	if get_err != nil {
		err = get_err
		return
	}
	c.Set( fiber.HeaderContentType , "image/png" )
	c.Set( fiber.HeaderXContentTypeOptions , "nosniff" )
	c.Set( fiber.HeaderCacheControl , "private, max-age=31536000, immutable" )
	err = c.Send( picture )
	return
}
