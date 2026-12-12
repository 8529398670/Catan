package stream

import (
	testing "testing"
)

// PublishTo reaches the named people's streams and nobody else's, while
// Publish still reaches everyone.
func TestPublishToReachesOnlyThoseNamed( t *testing.T ) {
	hub := NewHub( 10 )
	alice , _ := hub.subscribe( 1 , nil )
	bob , _ := hub.subscribe( 2 , nil )
	carol , _ := hub.subscribe( 3 , nil )
	anyone , _ := hub.subscribe( 0 , nil )

	hub.PublishTo( []uint64{ 1 , 2 , 0 } , "chat" , "dm:1-2" )
	if len( alice.queue ) != 1 || len( bob.queue ) != 1 { t.Fatalf( "the two in the conversation: %d %d" , len( alice.queue ) , len( bob.queue ) ) }
	if len( carol.queue ) != 0 || len( anyone.queue ) != 0 { t.Fatalf( "someone else heard it: %d %d" , len( carol.queue ) , len( anyone.queue ) ) }

	hub.Publish( "chat" , "global" )
	for index , joined := range []*client{ alice , bob , carol , anyone } {
		if len( joined.queue ) == 0 { t.Fatalf( "client %d missed a broadcast" , index ) }
	}
}
