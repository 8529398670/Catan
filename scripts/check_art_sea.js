#!/usr/bin/env node
// Checks the pictures in static/js/art_sea.js without a browser: the sizes it
// gives fit the map (a ship clears a city at one end of its side, two ships
// that meet at a corner and the number tokens; a mark clears the roads' own
// neighbors), and every function gives well-formed markup with no inline
// styles. Run on its own: node scripts/check_art_sea.js
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const page = {
  document: { createElementNS: () => ( { attributes: {} , setAttribute( name , value ) { this.attributes[ name ] = value; } , innerHTML: "" } ) },
};
vm.createContext( page );
[ [ "art.js" , "Art" ] , [ "art_sea.js" , "ArtSea" ] , [ "board.js" , "Board" ] ].forEach( ( [ file , name ] ) =>
  vm.runInContext( fs.readFileSync( path.join( __dirname , ".." , "static" , "js" , file ) , "utf8" ) + `\nglobalThis.${name} = ${name};` , page ) );
const { Art , ArtSea , Board } = page;

let failures = 0;
function check( name , work ) {
  try {
    work();
    console.log( "ok    " + name );
  } catch ( error ) {
    failures += 1;
    console.log( "FAIL  " + name + ": " + error.message );
  }
}

// One corner at 0,0 with a side going each of the three ways, in the units
// the server sends: 2 is half a hex's height, 1 half its width.
const ends = [ [ 0 , 2 ] , [ 1 , -1 ] , [ -1 , -1 ] ];
const board = ( city ) => ( {
  hexes: [],
  vertices: [ { x: 0 , y: 0 , owner: city ? 0 : -1 , city: city } ].concat( ends.map( ( [ x , y ] ) => ( { x: x , y: y , owner: -1 , city: false } ) ) ),
  edges: ends.map( ( _ , i ) => ( { a: 0 , b: i + 1 , hexes: [] } ) ),
} );
// How far apart two upright boxes are, at least; negative when they overlap.
const gap = ( a , halfA , b , halfB ) => Math.max( Math.abs( a[ 0 ] - b[ 0 ] ) - halfA.x - halfB.x , Math.abs( a[ 1 ] - b[ 1 ] ) - halfA.y - halfB.y );
const square = ( half ) => ( { x: half , y: half } );

check( "a ship clears a city at one end of its side" , () => {
  const map = board( true );
  map.edges.forEach( ( edge , i ) => {
    const space = gap( Board.shipPoint( map , edge ) , ArtSea.shipHalf , [ 0 , 0 ] , square( Art.cityHalf ) );
    assert.ok( space > 1 , "side " + i + ": " + space.toFixed( 1 ) );
  } );
} );

check( "ships that meet at a corner do not touch" , () => {
  [ false , true ].forEach( ( city ) => {
    const map = board( city );
    const spots = map.edges.map( ( edge ) => Board.shipPoint( map , edge ) );
    [ [ 0 , 1 ] , [ 1 , 2 ] , [ 0 , 2 ] ].forEach( ( [ a , b ] ) => {
      const space = gap( spots[ a ] , ArtSea.shipHalf , spots[ b ] , ArtSea.shipHalf );
      assert.ok( space > 1 , `${a} and ${b}: ${space.toFixed( 1 )}` );
    } );
  } );
} );

check( "a ship pushed to either side clears the number token" , () => {
  // The token is the hex's middle, 52 from the side.
  assert.ok( 30 * Math.sqrt( 3 ) - 4 - Math.hypot( ArtSea.shipHalf.x , ArtSea.shipHalf.y ) > Art.tokenRadius );
} );

check( "two finds on neighboring sides do not touch" , () => {
  const map = board( false );
  const middle = ends.map( ( [ x , y ] ) => [ Board.px( x ) / 2 , Board.py( y ) / 2 ] );
  assert.ok( gap( middle[ 0 ] , square( ArtSea.giftHalf ) , middle[ 1 ] , square( ArtSea.giftHalf ) ) > 1 && map );
} );

check( "every picture is well formed" , () => {
  const names = Object.keys( ArtSea.icons );
  const pictures = [ ArtSea.pirate() , ArtSea.bonus( 2 ) , ArtSea.mark( "barred" ) , ArtSea.gift( "point" , "" ) , ArtSea.gift( "card" , "" ) , ArtSea.gift( "harbor" , "" ) ]
    .concat( [ 0 , 5 ].flatMap( ( color ) => [ ArtSea.ship( color ) , ArtSea.warship( color ) , ArtSea.stronghold( color , 2 ) , ArtSea.landing( color ) ] ) )
    .concat( [ 2 , 6 , 12 ].map( ( number ) => ArtSea.village( number , 3 ) ) )
    .concat( [ "rampart" , "strait" , "beacon" ].map( ( name ) => ArtSea.mark( name ) ) )
    .concat( Object.keys( Art.icons ).filter( ( name ) => [ "wood" , "brick" , "wool" , "grain" , "ore" ].includes( name ) ).map( ( name ) => ArtSea.gift( "harbor" , name ) ) )
    .concat( names.map( ( name ) => Art.paint( ArtSea.icons[ name ] ) ) );
  pictures.forEach( ( markup , i ) => {
    assert.ok( !/undefined|NaN|style=/.test( markup ) , "picture " + i );
    const open = [];
    ( markup.match( /<[^>]+>/g ) || [] ).forEach( ( tag ) => {
      if ( tag.endsWith( "/>" ) ) return;
      if ( tag.startsWith( "</" ) ) assert.strictEqual( open.pop() , tag.slice( 2 , -1 ) );
      else open.push( tag.slice( 1 ).split( /[ >]/ )[ 0 ] );
    } );
    assert.strictEqual( open.length , 0 );
  } );
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
