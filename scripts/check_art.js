#!/usr/bin/env node
// Checks the art in static/js/art.js without a browser: no sprite touches the
// number token, a city on any corner, a road on any side or the tile's edge;
// the bandit fits between the token and a city; the numerals fit their disc;
// and a road clears whatever stands at its ends. Run on its own:
// node scripts/check_art.js
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const source = fs.readFileSync( path.join( __dirname , ".." , "static" , "js" , "art.js" ) , "utf8" );
const page = {};
vm.createContext( page );
vm.runInContext( source + "\nglobalThis.Art = Art;" , page );
const Art = page.Art;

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

const half = 30 * Math.sqrt( 3 );
const corners = [ [ 0 , -60 ] , [ half , -30 ] , [ half , 30 ] , [ 0 , 60 ] , [ -half , 30 ] , [ -half , -30 ] ];
const box = ( x , y , halfX , halfY ) => [ [ x - halfX , y - halfY ] , [ x + halfX , y - halfY ] , [ x + halfX , y + halfY ] , [ x - halfX , y + halfY ] ];

// How far apart two convex shapes are, at least; 0 or less when they touch.
function apart( a , b ) {
  let best = -Infinity;
  [ a , b ].forEach( ( shape ) => shape.forEach( ( from , i ) => {
    const to = shape[ ( i + 1 ) % shape.length ];
    const length = Math.hypot( to[ 0 ] - from[ 0 ] , to[ 1 ] - from[ 1 ] );
    const normal = [ ( to[ 1 ] - from[ 1 ] ) / length , ( from[ 0 ] - to[ 0 ] ) / length ];
    const along = ( points ) => points.map( ( [ x , y ] ) => x * normal[ 0 ] + y * normal[ 1 ] );
    const [ pa , pb ] = [ along( a ) , along( b ) ];
    best = Math.max( best , Math.min( ...pa ) - Math.max( ...pb ) , Math.min( ...pb ) - Math.max( ...pa ) );
  } ) );
  return best;
}
const disc = Array.from( { length: 48 } , ( _ , i ) => [ Math.cos( i * Math.PI / 24 ) * Art.tokenRadius , Math.sin( i * Math.PI / 24 ) * Art.tokenRadius ] );
// How far a point is inside the hex's nearest side.
const inside = ( [ x , y ] ) => half - Math.max( Math.abs( x ) , Math.abs( x ) / 2 + Math.abs( y ) * Math.sqrt( 3 ) / 2 );

Object.entries( Art.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
  check( terrain + " scene " + scene + " keeps clear of the pieces" , () => {
    const wrong = [];
    items.forEach( ( item ) => {
      const hull = Art.hull( item );
      const say = `${item[ 0 ]} at ${item[ 1 ]},${item[ 2 ]}`;
      const token = apart( hull , disc );
      if ( terrain !== "desert" && token < 0.8 ) wrong.push( `${say} is ${token.toFixed( 1 )} from the token` );
      corners.forEach( ( [ x , y ] ) => {
        const city = apart( hull , box( x , y , Art.cityHalf , Art.cityHalf ) );
        if ( city < 0.3 ) wrong.push( `${say} is ${city.toFixed( 1 )} from the corner ${x.toFixed( 0 )},${y}` );
      } );
      const side = Math.min( ...hull.map( inside ) ) - Art.roadHalf;
      if ( side < 0.8 ) wrong.push( `${say} is ${side.toFixed( 1 )} from a road` );
    } );
    assert.deepStrictEqual( wrong , [] );
  } );
} ) );

check( "the bandit fits between the token and a city" , () => {
  const { x , y , halfX , halfY } = Art.robberBox;
  const spot = box( x , y , halfX , halfY );
  assert.ok( apart( spot , disc ) > 0.8 , "token" );
  corners.forEach( ( corner ) => assert.ok( apart( spot , box( corner[ 0 ] , corner[ 1 ] , Art.cityHalf , Art.cityHalf ) ) > 0.3 , "corner " + corner ) );
  assert.strictEqual( x , 0 );
} );

check( "every number fits its token" , () => {
  [ 2 , 3 , 4 , 5 , 6 , 8 , 9 , 10 , 11 , 12 ].forEach( ( number ) => {
    const reach = Math.hypot( Art.numberWidth( number , 12.2 ) / 2 , 8.85 );
    assert.ok( reach < Art.tokenRadius - 2 , number + " reaches " + reach.toFixed( 1 ) );
  } );
} );

check( "a road runs the same way into a piece on every side and ends under it" , () => {
  [ Art.settlementHalf , Art.cityHalf ].forEach( ( size ) => {
    const starts = [ [ 0 , 1 ] , [ Math.sqrt( 3 ) / 2 , 0.5 ] , [ Math.sqrt( 3 ) / 2 , -0.5 ] ].map( ( along ) => Art.roadStart( along , size ) );
    assert.ok( starts.every( ( start ) => start === starts[ 0 ] ) , "slanted and upright roads differ: " + starts.join( " " ) );
    // Its end is inside the piece's square, so the piece covers it.
    assert.ok( starts[ 0 ] < size , "stops at " + starts[ 0 ] + ", outside the square of " + size );
    const length = 60 - 2 * starts[ 0 ];
    assert.ok( length > 24 , "only " + length.toFixed( 1 ) + " long between two pieces" );
  } );
} );

check( "a road is centered on its side whatever stands at either end" , () => {
  const along = [ Math.sqrt( 3 ) / 2 , 0.5 ];
  const starts = [ 0 , Art.settlementHalf , Art.cityHalf ].map( ( size ) => Art.roadStart( along , size ) );
  assert.ok( starts.every( ( start ) => start === starts[ 0 ] ) , "starts differ by piece: " + starts.join( " " ) );
} );

check( "a ship clears the whole square of a piece at its end" , () => {
  [ [ 0 , 1 ] , [ Math.sqrt( 3 ) / 2 , 0.5 ] ].forEach( ( along ) => [ Art.settlementHalf , Art.cityHalf ].forEach( ( size ) => {
    const start = Art.clearStart( along , size );
    const across = [ -along[ 1 ] * Art.roadHalf , along[ 0 ] * Art.roadHalf ];
    const road = [ [ start , 1 ] , [ start + 10 , 1 ] , [ start + 10 , -1 ] , [ start , -1 ] ].map( ( [ d , side ] ) => [ along[ 0 ] * d + across[ 0 ] * side , along[ 1 ] * d + across[ 1 ] * side ] );
    assert.ok( apart( road , box( 0 , 0 , size , size ) ) > 1 , "touches" );
  } ) );
} );

check( "three roads meeting at an empty corner do not touch" , () => {
  const roads = [ [ 0 , 1 ] , [ half / 60 , -0.5 ] , [ -half / 60 , -0.5 ] ].map( ( [ x , y ] ) =>
    [ [ 7 , 1 ] , [ 53 , 1 ] , [ 53 , -1 ] , [ 7 , -1 ] ].map( ( [ d , side ] ) => [ x * d - y * Art.roadHalf * side , y * d + x * Art.roadHalf * side ] ) );
  assert.ok( apart( roads[ 0 ] , roads[ 1 ] ) > 1 && apart( roads[ 1 ] , roads[ 2 ] ) > 1 );
} );

check( "a harbor ship clears a city on either of its corners" , () => {
  // server/engine/board.go puts a harbor 0.8 of the way past its side.
  for ( let i = 0; i < 6; i++ ) {
    const [ a , b ] = [ corners[ i ] , corners[ ( i + 1 ) % 6 ] ];
    const ship = box( ( a[ 0 ] + b[ 0 ] ) / 2 * 1.8 , ( a[ 1 ] + b[ 1 ] ) / 2 * 1.8 , Art.harborHalf.x , Art.harborHalf.y );
    [ a , b ].forEach( ( [ x , y ] ) => {
      const space = apart( ship , box( x , y , Art.cityHalf , Art.cityHalf ) );
      assert.ok( space > 1 , "side " + i + ": " + space.toFixed( 1 ) );
    } );
  }
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
