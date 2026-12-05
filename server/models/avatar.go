package models

import (
	bytes "bytes"
	errors "errors"
	image "image"
	gif "image/gif"
	jpeg "image/jpeg"
	png "image/png"
	unicode "unicode"
	utf8 "unicode/utf8"

	draw "golang.org/x/image/draw"
	webp "golang.org/x/image/webp"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// A player's avatar: a Bootstrap icon or an emoji on one of the palette's
// colors, or a picture. The same shape is meant for a table's bots, which
// are never stored: they get an emoji and a color at random.
//
// A picture is never kept as it was sent. It is decoded, cropped to a square,
// scaled to AvatarImageSize and written out as a fresh PNG, so nothing the
// sender put in the file (metadata, a second payload, a crafted header)
// survives, and what is served is always a small, plain image. The PNG lives
// in its own bucket under the user id, not in the user record that every
// request reads.

const (
	AvatarIcon  = "icon"
	AvatarEmoji = "emoji"
	AvatarImage = "image"

	// AvatarColors is how many colors the page's palette has (avatar.js).
	AvatarColors = 12
	// AvatarImageSize is the side of a stored picture, in pixels.
	AvatarImageSize = 128
	// AvatarUploadMax is the most bytes a picture may arrive as: server.body_limit_bytes by default. The page scales a picture down before sending it.
	AvatarUploadMax = 1 << 20
	// avatarPixelsMax refuses a picture whose header claims more pixels than
	// this before it is decoded, so a small file cannot ask for gigabytes.
	avatarPixelsMax = 40_000_000
	avatarSideMax   = 12_000
	avatarEmojiMax  = 32
)

var (
	ErrBadAvatar      = errors.New( "avatar must be an icon from the list, a single emoji, or a picture" )
	ErrBadAvatarImage = errors.New( "avatar_bad_image" )
	ErrAvatarTooLarge = errors.New( "avatar_too_large" )
)

// AvatarIcons are the Bootstrap icons an avatar may be, without "bi-".
var AvatarIcons = []string{
	"person-fill" , "emoji-smile-fill" , "star-fill" , "heart-fill" , "lightning-fill" , "fire" ,
	"tree-fill" , "flower1" , "flower2" , "sun-fill" , "moon-stars-fill" , "cloud-fill" ,
	"droplet-fill" , "snow" , "gem" , "trophy-fill" , "shield-fill" , "rocket-takeoff-fill" ,
	"compass-fill" , "hexagon-fill" , "house-fill" , "bank2" , "balloon-fill" , "bug-fill" ,
	"cup-hot-fill" , "feather" , "egg-fried" , "music-note-beamed" , "palette-fill" , "puzzle-fill" ,
	"robot" , "flag-fill" , "key-fill" , "hammer" , "tools" , "bicycle" ,
	"airplane-fill" , "car-front-fill" , "globe-americas" , "award-fill" , "dice-5-fill" , "controller" ,
	"suit-spade-fill" , "suit-heart-fill" , "suit-club-fill" , "suit-diamond-fill" ,
}

type Avatar struct {
	Kind  string `json:"kind" jsonschema:"enum=icon,enum=emoji,enum=image"`
	Icon  string `json:"icon,omitempty" jsonschema_description:"A Bootstrap icon name without bi-, for kind icon."`
	Emoji string `json:"emoji,omitempty" jsonschema_description:"One emoji, for kind emoji."`
	Color int    `json:"color" jsonschema_description:"Background color: an index into the page's palette of 12."`
	// Image is the picture's version, for kind image: it changes with every
	// new picture, so its address does too and a cached old one is not shown.
	Image int `json:"image,omitempty" jsonschema_description:"For kind image: the picture's version, part of its address."`
}

type avatarPicture struct {
	PNG []byte `json:"png"`
}

func validAvatarIcon( icon string ) ( result bool ) {
	for _ , allowed := range AvatarIcons {
		if icon == allowed {
			result = true
			return
		}
	}
	return
}

// ValidAvatarEmoji is a short run of pictographic characters: no letters,
// digits, spaces or controls, which is what keeps it from being a word.
func ValidAvatarEmoji( emoji string ) ( result bool ) {
	if emoji == "" || len( emoji ) > avatarEmojiMax || utf8.ValidString( emoji ) == false { return }
	pictures := 0
	for _ , character := range emoji {
		switch {
		case character < 0x80:
			// ASCII belongs only inside a keycap (#, *, 0-9 before U+20E3),
			// which is not worth the exception.
			return
		case character == 0x200D , character == 0xFE0F , character == 0xFE0E , character == 0x20E3:
			// zero-width joiner and variation selectors join or style.
		case unicode.IsControl( character ) , unicode.IsSpace( character ) , unicode.IsLetter( character ) ,
			unicode.IsDigit( character ) , unicode.Is( unicode.Cf , character ):
			// Cf: invisible formatting, such as a right-to-left override.
			return
		case character >= 0x1F3FB && character <= 0x1F3FF:
			// skin tones modify the picture before them.
		default:
			pictures++
		}
	}
	result = pictures >= 1 && pictures <= 8
	return
}

// CheckAvatar checks an icon or emoji avatar. A picture is set only with
// SetAvatarImage.
func CheckAvatar( avatar Avatar ) ( err error ) {
	if avatar.Color < 0 || avatar.Color >= AvatarColors {
		err = ErrBadAvatar
		return
	}
	switch avatar.Kind {
	case AvatarIcon:
		if validAvatarIcon( avatar.Icon ) == false { err = ErrBadAvatar }
	case AvatarEmoji:
		if ValidAvatarEmoji( avatar.Emoji ) == false { err = ErrBadAvatar }
	default:
		err = ErrBadAvatar
	}
	return
}

func updateUser( store *db.Store , user_id uint64 , mutate func( user *User ) error ) ( user *User , err error ) {
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			found := item.( *User )
			if mutate_err = mutate( found ); mutate_err != nil { return }
			user = found
			return
		} )
	if err != nil { user = nil }
	return
}

// SetAvatar sets an icon or emoji avatar, dropping any picture.
func SetAvatar( store *db.Store , user_id uint64 , avatar Avatar ) ( user *User , err error ) {
	if err = CheckAvatar( avatar ); err != nil { return }
	clean := Avatar{ Kind: avatar.Kind , Color: avatar.Color }
	if avatar.Kind == AvatarIcon { clean.Icon = avatar.Icon } else { clean.Emoji = avatar.Emoji }
	user , err = updateUser( store , user_id , func( found *User ) ( mutate_err error ) {
		found.Avatar = &clean
		return
	} )
	if err == nil { err = store.Delete( db.BucketAvatars , encryption.Uint64ToBytes( user_id ) ) }
	return
}

// ClearAvatar goes back to no avatar (the page shows initials).
func ClearAvatar( store *db.Store , user_id uint64 ) ( user *User , err error ) {
	user , err = updateUser( store , user_id , func( found *User ) ( mutate_err error ) {
		found.Avatar = nil
		return
	} )
	if err == nil { err = store.Delete( db.BucketAvatars , encryption.Uint64ToBytes( user_id ) ) }
	return
}

// SetAvatarImage makes raw, a png, jpeg, gif or webp of at most
// AvatarUploadMax bytes, into the account's avatar.
func SetAvatarImage( store *db.Store , user_id uint64 , raw []byte ) ( user *User , err error ) {
	picture , err := AvatarPNG( raw )
	if err != nil { return }
	if err = store.Put( db.BucketAvatars , encryption.Uint64ToBytes( user_id ) , avatarPicture{ PNG: picture } ); err != nil { return }
	user , err = updateUser( store , user_id , func( found *User ) ( mutate_err error ) {
		version := 1
		color := 0
		if found.Avatar != nil {
			version = found.Avatar.Image + 1
			color = found.Avatar.Color
		}
		found.Avatar = &Avatar{ Kind: AvatarImage , Color: color , Image: version }
		return
	} )
	return
}

// GetAvatarImage is the stored picture, db.ErrNotFound when there is none.
func GetAvatarImage( store *db.Store , user_id uint64 ) ( picture []byte , err error ) {
	found := avatarPicture{}
	if err = store.Get( db.BucketAvatars , encryption.Uint64ToBytes( user_id ) , &found ); err != nil { return }
	picture = found.PNG
	return
}

// AvatarPNG decodes a picture and writes it out again as a square PNG of
// AvatarImageSize, cropped from the middle.
func AvatarPNG( raw []byte ) ( picture []byte , err error ) {
	if len( raw ) > AvatarUploadMax {
		err = ErrAvatarTooLarge
		return
	}
	decoders := map[ string ]func( []byte ) ( image.Image , error ){
		"png":  func( data []byte ) ( image.Image , error ) { return png.Decode( bytes.NewReader( data ) ) },
		"jpeg": func( data []byte ) ( image.Image , error ) { return jpeg.Decode( bytes.NewReader( data ) ) },
		"gif":  func( data []byte ) ( image.Image , error ) { return gif.Decode( bytes.NewReader( data ) ) },
		"webp": func( data []byte ) ( image.Image , error ) { return webp.Decode( bytes.NewReader( data ) ) },
	}
	configs := map[ string ]func( []byte ) ( image.Config , error ){
		"png":  func( data []byte ) ( image.Config , error ) { return png.DecodeConfig( bytes.NewReader( data ) ) },
		"jpeg": func( data []byte ) ( image.Config , error ) { return jpeg.DecodeConfig( bytes.NewReader( data ) ) },
		"gif":  func( data []byte ) ( image.Config , error ) { return gif.DecodeConfig( bytes.NewReader( data ) ) },
		"webp": func( data []byte ) ( image.Config , error ) { return webp.DecodeConfig( bytes.NewReader( data ) ) },
	}
	format := sniffImage( raw )
	if format == "" {
		err = ErrBadAvatarImage
		return
	}
	header , config_err := configs[ format ]( raw )
	if config_err != nil || header.Width < 1 || header.Height < 1 {
		err = ErrBadAvatarImage
		return
	}
	if header.Width > avatarSideMax || header.Height > avatarSideMax || header.Width * header.Height > avatarPixelsMax {
		err = ErrAvatarTooLarge
		return
	}
	source , decode_err := decoders[ format ]( raw )
	if decode_err != nil {
		err = ErrBadAvatarImage
		return
	}
	bounds := source.Bounds()
	side := min( bounds.Dx() , bounds.Dy() )
	left := bounds.Min.X + ( bounds.Dx() - side ) / 2
	top := bounds.Min.Y + ( bounds.Dy() - side ) / 2
	crop := image.Rect( left , top , left + side , top + side )
	target := image.NewNRGBA( image.Rect( 0 , 0 , AvatarImageSize , AvatarImageSize ) )
	draw.CatmullRom.Scale( target , target.Bounds() , source , crop , draw.Src , nil )
	var written bytes.Buffer
	if err = png.Encode( &written , target ); err != nil { return }
	picture = written.Bytes()
	return
}

// sniffImage names a picture's format from its first bytes, "" for none
// this accepts. What the sender says the type is does not count.
func sniffImage( raw []byte ) ( format string ) {
	switch {
	case bytes.HasPrefix( raw , []byte( "\x89PNG\r\n\x1a\n" ) ):
		format = "png"
	case bytes.HasPrefix( raw , []byte( "\xff\xd8\xff" ) ):
		format = "jpeg"
	case bytes.HasPrefix( raw , []byte( "GIF87a" ) ) , bytes.HasPrefix( raw , []byte( "GIF89a" ) ):
		format = "gif"
	case len( raw ) >= 12 && bytes.Equal( raw[ 0:4 ] , []byte( "RIFF" ) ) && bytes.Equal( raw[ 8:12 ] , []byte( "WEBP" ) ):
		format = "webp"
	}
	return
}
