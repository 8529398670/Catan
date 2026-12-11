package routes

import (
	bytes "bytes"
	fmt "fmt"
	image "image"
	png "image/png"
	io "io"
	http "net/http"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
)

func ( client *browser ) get( t *testing.T , path string ) ( status int , reply map[ string ]any ) {
	t.Helper()
	status , reply = client.do( t , http.MethodGet , path , nil )
	return
}

func messageBodies( reply map[ string ]any ) ( bodies []string ) {
	list , _ := reply[ "messages" ].( []any )
	for _ , item := range list { bodies = append( bodies , item.( map[ string ]any )[ "body" ].( string ) ) }
	return
}

func TestGlobalChatSendEditDelete( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )

	status , reply := send( t , alice , "/api/chat/global/messages" , fiber.Map{ "body": "hello all" } )
	if status != 201 { t.Fatalf( "%d %v" , status , reply ) }
	seq := uint64( reply[ "message" ].( map[ string ]any )[ "seq" ].( float64 ) )

	status , reply = owner.get( t , "/api/chat/global/messages" )
	if status != 200 || fmt.Sprint( messageBodies( reply ) ) != "[hello all]" || reply[ "may_post" ] != true { t.Fatalf( "%d %v" , status , reply ) }

	path := fmt.Sprintf( "/api/chat/global/messages/%d" , seq )
	if status , _ = send( t , owner , path + "/edit" , fiber.Map{ "body": "admin words" } ); status != 403 { t.Fatalf( "an admin edited: %d" , status ) }
	if status , reply = send( t , alice , path + "/edit" , fiber.Map{ "body": "hello everyone" } ); status != 200 || reply[ "message" ].( map[ string ]any )[ "edited_at" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = send( t , owner , path + "/delete" , fiber.Map{} ); status != 200 || reply[ "message" ].( map[ string ]any )[ "body" ] != "" { t.Fatalf( "admin delete: %d %v" , status , reply ) }
	if status , _ = send( t , alice , path + "/edit" , fiber.Map{ "body": "again" } ); status != 409 { t.Fatalf( "edited a deleted message: %d" , status ) }
	if status , _ = send( t , alice , "/api/chat/global/messages" , fiber.Map{ "body": "   " } ); status != 400 { t.Fatalf( "blank: %d" , status ) }
	if status , _ = send( t , alice , "/api/chat/lobby/messages" , fiber.Map{ "body": "x" } ); status != 404 { t.Fatalf( "made-up channel: %d" , status ) }
}

func TestDMsAreOnlyForTheirTwoPeople( t *testing.T ) {
	fixture := newAuthFixture( t )
	bob_user , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice := fixture.signIn( t , fixture.alice.ID )
	bob := fixture.signIn( t , bob_user.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	channel := models.DMChannel( fixture.alice.ID , bob_user.ID )

	status , reply := send( t , alice , "/api/chat/" + channel + "/messages" , fiber.Map{ "body": "hi bob" } )
	if status != 201 { t.Fatalf( "%d %v" , status , reply ) }
	seq := uint64( reply[ "message" ].( map[ string ]any )[ "seq" ].( float64 ) )

	_ , reply = bob.get( t , "/api/chat/conversations" )
	conversations := reply[ "conversations" ].( []any )
	if len( conversations ) != 1 { t.Fatalf( "bob: %v" , reply ) }
	row := conversations[ 0 ].( map[ string ]any )
	if row[ "channel" ] != channel || row[ "unread" ].( float64 ) != 1 || row[ "with" ].( map[ string ]any )[ "display_name" ] != "Alice" { t.Fatalf( "%v" , row ) }
	send( t , bob , "/api/chat/" + channel + "/read" , fiber.Map{ "seq": seq } )
	_ , reply = bob.get( t , "/api/chat/conversations" )
	if reply[ "conversations" ].( []any )[ 0 ].( map[ string ]any )[ "unread" ].( float64 ) != 0 { t.Fatal( "still unread" ) }

	// The owner, an admin, is not part of it: it does not exist for them.
	if status , _ = owner.get( t , "/api/chat/" + channel + "/messages" ); status != 404 { t.Fatalf( "an outsider read a dm: %d" , status ) }
	if status , _ = send( t , owner , "/api/chat/" + channel + "/messages" , fiber.Map{ "body": "hi" } ); status != 404 { t.Fatalf( "an outsider posted: %d" , status ) }
	if status , _ = send( t , owner , fmt.Sprintf( "/api/chat/%s/messages/%d/delete" , channel , seq ) , fiber.Map{} ); status != 404 { t.Fatalf( "an admin deleted a dm: %d" , status ) }
	_ , reply = owner.get( t , "/api/chat/conversations" )
	if len( reply[ "conversations" ].( []any ) ) != 0 { t.Fatal( "the owner sees someone else's conversation" ) }
	// The reversed spelling is not a second channel.
	reversed := fmt.Sprintf( "dm:%d-%d" , bob_user.ID , fixture.alice.ID )
	if status , _ = alice.get( t , "/api/chat/" + reversed + "/messages" ); status != 404 { t.Fatalf( "reversed: %d" , status ) }

	models.SetUserDisabled( fixture.store , bob_user.ID , true )
	if status , _ = send( t , alice , "/api/chat/" + channel + "/messages" , fiber.Map{ "body": "still there?" } ); status != 403 { t.Fatalf( "to a disabled account: %d" , status ) }
}

func TestTableChatIsForSeatedPlayers( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Table" } )
	game_id := reply[ "game" ].( map[ string ]any )[ "id" ].( string )
	channel := "/api/chat/game:" + game_id + "/messages"

	if status , reply := send( t , alice , channel , fiber.Map{ "body": "gl hf" } ); status != 201 { t.Fatalf( "%d %v" , status , reply ) }
	status , reply := owner.get( t , channel )
	if status != 200 || reply[ "may_post" ] != false || len( messageBodies( reply ) ) != 1 { t.Fatalf( "spectator: %d %v" , status , reply ) }
	if status , _ = send( t , owner , channel , fiber.Map{ "body": "hi" } ); status != 403 { t.Fatalf( "spectator posted: %d" , status ) }
	send( t , owner , "/api/games/" + game_id + "/join" , fiber.Map{} )
	if status , _ = send( t , owner , channel , fiber.Map{ "body": "hi" } ); status != 201 { t.Fatalf( "seated: %d" , status ) }
	if status , _ = owner.get( t , "/api/chat/game:nosuchgame/messages" ); status != 404 { t.Fatalf( "no such table: %d" , status ) }
}

func TestChatPostingIsRateLimited( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	token := alice.csrf( t )
	limited := false
	for index := 0; index < chatBurst + 2; index++ {
		status , _ := alice.post( t , "/api/chat/global/messages" , fiber.Map{ "body": "spam" , "csrf_token": token } )
		if status == 429 { limited = true }
	}
	if limited == false { t.Fatal( "never slowed down" ) }
}

func TestChatBudget( t *testing.T ) {
	budget := chatBudget{}
	one := models.ScopedID{ Scope: "a" , ID: 1 }
	for index := 0; index < chatBurst; index++ {
		if budget.spend( one ) == false { t.Fatalf( "post %d refused" , index ) }
	}
	if budget.spend( one ) { t.Fatal( "past the burst" ) }
	if budget.spend( models.ScopedID{ Scope: "a" , ID: 2 } ) == false { t.Fatal( "someone else's budget" ) }
	// The same id in another instance is another person.
	if budget.spend( models.ScopedID{ Scope: "b" , ID: 1 } ) == false { t.Fatal( "another instance's budget" ) }
	budget.posts[ one ] = []time.Time{ time.Now().Add( -chatWindow * 2 ) }
	if budget.spend( one ) == false { t.Fatal( "the window never passed" ) }
}

func TestAvatarsShowInPeopleAndMe( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	owner := fixture.signIn( t , fixture.owner.ID )
	if status , reply := send( t , alice , "/api/account/avatar" , fiber.Map{ "kind": "emoji" , "emoji": "🐑" , "color": 4 } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := send( t , alice , "/api/account/avatar" , fiber.Map{ "kind": "icon" , "icon": "nope" , "color": 1 } ); status != 400 { t.Fatalf( "bad icon: %d" , status ) }
	_ , reply := owner.get( t , "/api/people" )
	found := false
	for _ , item := range reply[ "people" ].( []any ) {
		person := item.( map[ string ]any )
		if person[ "display_name" ] == "Alice" {
			avatar := person[ "avatar" ].( map[ string ]any )
			found = avatar[ "emoji" ] == "🐑" && avatar[ "color" ].( float64 ) == 4
		}
	}
	if found == false { t.Fatalf( "%v" , reply ) }
	_ , me := alice.get( t , "/api/me" )
	if me[ "avatar" ].( map[ string ]any )[ "kind" ] != "emoji" { t.Fatalf( "%v" , me[ "avatar" ] ) }

	// A picture: raw bytes, csrf in the header.
	source := image.NewNRGBA( image.Rect( 0 , 0 , 50 , 30 ) )
	var raw bytes.Buffer
	png.Encode( &raw , source )
	request , _ := http.NewRequest( http.MethodPost , "/api/account/avatar/image" , bytes.NewReader( raw.Bytes() ) )
	request.Header.Set( "Content-Type" , "application/octet-stream" )
	request.Header.Set( "X-CSRF-Token" , alice.csrf( t ) )
	request.Header.Set( "Cookie" , alice.cookie )
	response , err := fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil || response.StatusCode != 200 {
		text , _ := io.ReadAll( response.Body )
		t.Fatalf( "%v %d %s" , err , response.StatusCode , text )
	}
	picture , _ := http.NewRequest( http.MethodGet , fmt.Sprintf( "/api/people/%d/avatar.png?v=1" , fixture.alice.ID ) , nil )
	picture.Header.Set( "Cookie" , owner.cookie )
	response , _ = fixture.app.Test( picture )
	body , _ := io.ReadAll( response.Body )
	if response.StatusCode != 200 || response.Header.Get( "Content-Type" ) != "image/png" || response.Header.Get( "X-Content-Type-Options" ) != "nosniff" {
		t.Fatalf( "%d %v" , response.StatusCode , response.Header )
	}
	if decoded , err := png.Decode( bytes.NewReader( body ) ); err != nil || decoded.Bounds().Dx() != models.AvatarImageSize { t.Fatalf( "%v" , err ) }

	// Signed out, nothing.
	anonymous , _ := http.NewRequest( http.MethodGet , fmt.Sprintf( "/api/people/%d/avatar.png" , fixture.alice.ID ) , nil )
	response , _ = fixture.app.Test( anonymous )
	if response.StatusCode != 401 { t.Fatalf( "signed out: %d" , response.StatusCode ) }
}
