package control

import (
	os "os"
	filepath "path/filepath"
	strings "strings"
	testing "testing"

	config "settlers/server/config"
	instances "settlers/server/instances"
)

func TestPlaysWithOverTheSocket( t *testing.T ) {
	// t.TempDir can be too long for a socket path.
	dir , err := os.MkdirTemp( "" , "ctl" )
	if err != nil { t.Fatal( err ) }
	defer os.RemoveAll( dir )
	cfg := &config.Config{ AppDir: dir , SecretKey: strings.Repeat( "ab" , 32 ) , ControlSocketEnabled: true , ControlSocketPath: filepath.Join( dir , "s" ) }
	manager , err := instances.Open( cfg )
	if err != nil { t.Fatal( err ) }
	defer manager.Close()
	ids := []string{}
	for _ , name := range []string{ "A" , "B" , "C" , "D" } {
		instance , create_err := manager.Create( name )
		if create_err != nil { t.Fatal( create_err ) }
		ids = append( ids , instance.IID )
	}
	relinked := 0
	manager.OnRelinked( func() { relinked++ } )

	server , err := Listen( manager , config.NewHolder( cfg ) )
	if err != nil { t.Fatal( err ) }
	defer server.Close()
	client , err := Dial( cfg , ids[ 0 ] )
	if err != nil { t.Fatal( err ) }
	defer client.Close()

	list , err := client.SetPlaysWith( ids[ 0 ] , ids[ 1:3 ] )
	if err != nil { t.Fatal( err ) }
	group := list[ 0 ].PlayGroup
	if len( list ) != 4 || group == "" || list[ 1 ].PlayGroup != group || list[ 2 ].PlayGroup != group || list[ 3 ].PlayGroup != "" { t.Fatalf( "%+v" , list ) }
	if relinked != 1 { t.Fatalf( "relinked ran %d times" , relinked ) }

	if _ , err = client.SetPlaysWith( ids[ 0 ] , []string{ instances.NewIID() } ); err == nil { t.Fatal( "an unknown instance was taken" ) }
	if len( manager.PlaysWith( ids[ 0 ] ) ) != 2 { t.Fatal( "a refused change changed the group" ) }

	if _ , err = client.SetPlaysWith( ids[ 0 ] , nil ); err != nil { t.Fatal( err ) }
	if len( manager.PlaysWith( ids[ 0 ] ) ) != 0 || len( manager.PlaysWith( ids[ 1 ] ) ) != 1 { t.Fatal( "leaving did not leave the other two together" ) }
}
