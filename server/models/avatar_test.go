package models

import (
	bytes "bytes"
	errors "errors"
	image "image"
	color "image/color"
	gif "image/gif"
	jpeg "image/jpeg"
	png "image/png"
	testing "testing"

	db "settlers/server/db"
)

func TestAvatarEmojiAndIconChecks( t *testing.T ) {
	for _ , good := range []string{ "🐑" , "🧙‍♀️" , "👍🏽" , "🇨🇦" , "❤️" , "🌾" } {
		if ValidAvatarEmoji( good ) == false { t.Errorf( "%q refused" , good ) }
	}
	for _ , bad := range []string{ "" , "a" , "hi🐑" , "🐑 🐑" , "1" , "<b>" , "‮" , "ж" , "🐑🐑🐑🐑🐑🐑🐑🐑🐑" } {
		if ValidAvatarEmoji( bad ) { t.Errorf( "%q accepted" , bad ) }
	}
	if CheckAvatar( Avatar{ Kind: AvatarIcon , Icon: "star-fill" , Color: 3 } ) != nil { t.Error( "a listed icon" ) }
	for _ , bad := range []Avatar{
		{ Kind: AvatarIcon , Icon: "star-fill\" onerror=x" } ,
		{ Kind: AvatarIcon , Icon: "star-fill" , Color: AvatarColors } ,
		{ Kind: AvatarIcon , Icon: "star-fill" , Color: -1 } ,
		{ Kind: AvatarImage , Image: 3 } ,
		{ Kind: "html" } ,
	} {
		if CheckAvatar( bad ) == nil { t.Errorf( "accepted %+v" , bad ) }
	}
}

func picture( t *testing.T , format string , width int , height int ) ( raw []byte ) {
	t.Helper()
	source := image.NewNRGBA( image.Rect( 0 , 0 , width , height ) )
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ { source.Set( x , y , color.NRGBA{ uint8( x ) , uint8( y ) , 90 , 255 } ) }
	}
	var written bytes.Buffer
	switch format {
	case "png":
		png.Encode( &written , source )
	case "jpeg":
		jpeg.Encode( &written , source , nil )
	case "gif":
		gif.Encode( &written , source , nil )
	}
	raw = written.Bytes()
	return
}

func TestAvatarPicturesBecomeSmallSquarePNGs( t *testing.T ) {
	for _ , format := range []string{ "png" , "jpeg" , "gif" } {
		out , err := AvatarPNG( picture( t , format , 300 , 180 ) )
		if err != nil { t.Fatalf( "%s: %v" , format , err ) }
		decoded , err := png.Decode( bytes.NewReader( out ) )
		if err != nil { t.Fatalf( "%s: not a png: %v" , format , err ) }
		if bounds := decoded.Bounds(); bounds.Dx() != AvatarImageSize || bounds.Dy() != AvatarImageSize { t.Fatalf( "%s: %v" , format , bounds ) }
	}
	// Trailing bytes after a real image do not survive.
	sneaky := append( picture( t , "png" , 40 , 40 ) , []byte( "<script>alert(1)</script>" )... )
	out , err := AvatarPNG( sneaky )
	if err != nil || bytes.Contains( out , []byte( "script" ) ) { t.Fatalf( "%v" , err ) }

	for _ , bad := range [][]byte{ nil , []byte( "hello" ) , []byte( "<svg xmlns='http://www.w3.org/2000/svg'/>" ) , picture( t , "png" , 10 , 10 )[ :30 ] } {
		if _ , err = AvatarPNG( bad ); errors.Is( err , ErrBadAvatarImage ) == false { t.Errorf( "%d bytes: %v" , len( bad ) , err ) }
	}
	if _ , err = AvatarPNG( make( []byte , AvatarUploadMax + 1 ) ); errors.Is( err , ErrAvatarTooLarge ) == false { t.Errorf( "oversize: %v" , err ) }
}

// A tiny file whose header claims a huge picture is refused before decoding.
func TestAvatarRefusesADecompressionBomb( t *testing.T ) {
	raw := picture( t , "png" , 8 , 8 )
	// IHDR width and height are bytes 16-23.
	copy( raw[ 16:24 ] , []byte{ 0 , 0 , 0xea , 0x60 , 0 , 0 , 0xea , 0x60 } )
	if _ , err := AvatarPNG( raw ); errors.Is( err , ErrAvatarTooLarge ) == false && errors.Is( err , ErrBadAvatarImage ) == false {
		t.Fatalf( "%v" , err )
	}
}

func TestSettingAvatars( t *testing.T ) {
	store := testStore( t )
	user , _ := CreateUser( store , "Alice" , RoleUser )
	updated , err := SetAvatarImage( store , user.ID , picture( t , "png" , 64 , 64 ) )
	if err != nil || updated.Avatar.Kind != AvatarImage || updated.Avatar.Image != 1 { t.Fatalf( "%v %+v" , err , updated.Avatar ) }
	updated , _ = SetAvatarImage( store , user.ID , picture( t , "jpeg" , 64 , 64 ) )
	if updated.Avatar.Image != 2 { t.Fatal( "a new picture kept the old version" ) }
	if stored , err := GetAvatarImage( store , user.ID ); err != nil || len( stored ) == 0 { t.Fatal( err ) }

	updated , err = SetAvatar( store , user.ID , Avatar{ Kind: AvatarEmoji , Emoji: "🐑" , Color: 2 , Image: 9 } )
	if err != nil || updated.Avatar.Emoji != "🐑" || updated.Avatar.Image != 0 { t.Fatalf( "%v %+v" , err , updated.Avatar ) }
	if _ , err = GetAvatarImage( store , user.ID ); errors.Is( err , db.ErrNotFound ) == false { t.Fatal( "the picture outlived a new avatar" ) }
	reread , _ := GetUser( store , user.ID )
	if reread.Avatar == nil || reread.Avatar.Kind != AvatarEmoji { t.Fatal( "not stored" ) }
	cleared , _ := ClearAvatar( store , user.ID )
	if cleared.Avatar != nil { t.Fatal( "not cleared" ) }
}
