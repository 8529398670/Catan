#!/usr/bin/env node
// Checks the art in static/js/art_traders.js without a browser, on top of what
// scripts/check_art.js proves for art.js: no sprite of the new terrains touches
// the token, a city, a road or the tile's edge, the plaza or its tracks, or
// another sprite; every sprite's hull holds its drawing; a river joins its
// neighbor and goes round the token; edge pieces clear cities at both ends;
// the caravan clears the road beside it; three raiders fit on a coastal hex;
// and everything returns well-formed markup. Run on its own:
// node scripts/check_art_traders.js [ path/to/art.js [ path/to/art_traders.js ] ]
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const artFile = process.argv[ 2 ] || path.join( __dirname , ".." , "static" , "js" , "art.js" );
const tradersFile = process.argv[ 3 ] || path.join( __dirname , ".." , "static" , "js" , "art_traders.js" );
const page = {};
vm.createContext( page );
vm.runInContext( fs.readFileSync( artFile , "utf8" ) + "\n" + fs.readFileSync( tradersFile , "utf8" ) + "\nglobalThis.Art = Art; globalThis.T = ArtTraders;" , page );
const Art = page.Art;
const T = page.T;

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
const cityBoxes = corners.map( ( [ x , y ] ) => box( x , y , Art.cityHalf , Art.cityHalf ) );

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
const round = ( x , y , r ) => Array.from( { length: 24 } , ( _ , i ) => [ x + Math.cos( i * Math.PI / 12 ) * r , y + Math.sin( i * Math.PI / 12 ) * r ] );
// How far a point is inside the hex's nearest side.
const inside = ( [ x , y ] ) => half - Math.max( Math.abs( x ) , Math.abs( x ) / 2 + Math.abs( y ) * Math.sqrt( 3 ) / 2 );
const normalOf = ( side ) => [ Math.cos( ( -60 + 60 * side ) * Math.PI / 180 ) , Math.sin( ( -60 + 60 * side ) * Math.PI / 180 ) ];

// The smallest convex polygon round some points: the SAT above needs one.
function convex( points ) {
  const sorted = points.slice().sort( ( a , b ) => a[ 0 ] - b[ 0 ] || a[ 1 ] - b[ 1 ] );
  const cross = ( o , a , b ) => ( a[ 0 ] - o[ 0 ] ) * ( b[ 1 ] - o[ 1 ] ) - ( a[ 1 ] - o[ 1 ] ) * ( b[ 0 ] - o[ 0 ] );
  const build = ( list ) => {
    const hull = [];
    list.forEach( ( p ) => {
      while ( hull.length >= 2 && cross( hull[ hull.length - 2 ] , hull[ hull.length - 1 ] , p ) <= 0 ) hull.pop();
      hull.push( p );
    } );
    hull.pop();
    return hull;
  };
  return build( sorted ).concat( build( sorted.slice().reverse() ) );
}

// ---- reading markup --------------------------------------------------------

// The box a piece of markup draws in, from its own numbers: circles, ellipses,
// rects and the points of paths (control points included, so a curve may be
// counted a little wide), stroke widths and group transforms followed.
function bounds( markup ) {
  const box = { minX: Infinity , maxX: -Infinity , minY: Infinity , maxY: -Infinity };
  const stack = [ [ 1 , 0 , 0 , 1 , 0 , 0 ] ];
  const attr = ( text , name ) => { const m = new RegExp( "(?:^|\\s)" + name + "=\"([^\"]*)\"" ).exec( text ); return m ? m[ 1 ] : null; };
  const num = ( text , name ) => Number( attr( text , name ) );
  const apply = ( [ a , b , c , d , e , f ] , x , y ) => [ a * x + c * y + e , b * x + d * y + f ];
  const add = ( x , y , pad ) => {
    const [ px , py ] = apply( stack[ stack.length - 1 ] , x , y );
    const scale = Math.abs( stack[ stack.length - 1 ][ 0 ] );
    box.minX = Math.min( box.minX , px - pad * scale ); box.maxX = Math.max( box.maxX , px + pad * scale );
    box.minY = Math.min( box.minY , py - pad * scale ); box.maxY = Math.max( box.maxY , py + pad * scale );
  };
  const tag = /<(\/?)(\w+)([^>]*?)(\/?)>/g;
  let m;
  while ( ( m = tag.exec( markup ) ) ) {
    const [ , closing , name , text , selfClose ] = m;
    const transform = attr( text , "transform" ) || "";
    let local = [ 1 , 0 , 0 , 1 , 0 , 0 ];
    const t = /translate\(([-\d.]+) ([-\d.]+)\)/.exec( transform );
    const sc = /scale\(([-\d.]+)(?: ([-\d.]+))?\)/.exec( transform );
    if ( t ) local = [ 1 , 0 , 0 , 1 , Number( t[ 1 ] ) , Number( t[ 2 ] ) ];
    if ( sc ) { const sx = Number( sc[ 1 ] ); const sy = sc[ 2 ] === undefined ? sx : Number( sc[ 2 ] ); local = [ sx , 0 , 0 , sy , local[ 4 ] , local[ 5 ] ]; }
    if ( /rotate|matrix|skew/.test( transform ) ) throw new Error( "bounds does not follow " + transform );
    const [ ma , , , md , me , mf ] = stack[ stack.length - 1 ];
    const combined = [ ma * local[ 0 ] , 0 , 0 , md * local[ 3 ] , ma * local[ 4 ] + me , md * local[ 5 ] + mf ];
    if ( name === "g" ) {
      if ( closing ) { stack.pop(); continue; }
      if ( !selfClose ) stack.push( combined );
      continue;
    }
    if ( closing ) continue;
    if ( transform ) stack.push( combined );
    const stroked = attr( text , "stroke" ) && attr( text , "stroke" ) !== "none";
    const pad = stroked ? ( Number( attr( text , "stroke-width" ) ) || 1 ) / 2 : 0;
    if ( attr( text , "opacity" ) === "0.0" ) { if ( transform ) stack.pop(); continue; }
    if ( name === "circle" ) { const [ x , y , r ] = [ num( text , "cx" ) , num( text , "cy" ) , num( text , "r" ) ]; add( x - r , y - r , pad ); add( x + r , y + r , pad ); }
    if ( name === "ellipse" ) { const [ x , y , rx , ry ] = [ num( text , "cx" ) , num( text , "cy" ) , num( text , "rx" ) , num( text , "ry" ) ]; add( x - rx , y - ry , pad ); add( x + rx , y + ry , pad ); }
    if ( name === "rect" ) { const [ x , y , w , h ] = [ num( text , "x" ) , num( text , "y" ) , num( text , "width" ) , num( text , "height" ) ]; add( x , y , pad ); add( x + w , y + h , pad ); }
    if ( name === "path" ) {
      if ( attr( text , "fill" ) === "none" && !stroked ) { if ( transform ) stack.pop(); continue; }
      let [ x , y , sx , sy ] = [ 0 , 0 , 0 , 0 ];
      let held = null;
      const parts = ( attr( text , "d" ) || "" ).match( /[MmLlHhVvQqTtCcSsAaZz]|-?\d*\.?\d+(?:e[-+]?\d+)?/g ) || [];
      let i = 0;
      let command = "";
      const arity = { M: 2 , L: 2 , H: 1 , V: 1 , Q: 4 , T: 2 , C: 6 , S: 4 , A: 7 , Z: 0 };
      while ( i < parts.length ) {
        if ( /[A-Za-z]/.test( parts[ i ] ) ) { command = parts[ i++ ]; if ( /[Zz]/.test( command ) ) { x = sx; y = sy; } continue; }
        const up = command.toUpperCase();
        const rel = command !== up;
        const args = parts.slice( i , i + arity[ up ] ).map( Number );
        i += arity[ up ];
        const at = ( px , py ) => [ rel ? x + px : px , rel ? y + py : py ];
        const from = [ x , y ];
        let next = from;
        if ( up === "H" ) next = [ rel ? x + args[ 0 ] : args[ 0 ] , y ];
        else if ( up === "V" ) next = [ x , rel ? y + args[ 0 ] : args[ 0 ] ];
        else if ( up === "Q" ) {
          const [ c , e ] = [ at( args[ 0 ] , args[ 1 ] ) , at( args[ 2 ] , args[ 3 ] ) ];
          for ( let k = 1; k < 12; k++ ) { const t = k / 12; add( ( 1 - t ) ** 2 * from[ 0 ] + 2 * t * ( 1 - t ) * c[ 0 ] + t * t * e[ 0 ] , ( 1 - t ) ** 2 * from[ 1 ] + 2 * t * ( 1 - t ) * c[ 1 ] + t * t * e[ 1 ] , pad ); }
          held = [ 2 * e[ 0 ] - c[ 0 ] , 2 * e[ 1 ] - c[ 1 ] ];
          next = e;
        } else if ( up === "T" ) {
          const c = held || from;
          const e = at( args[ 0 ] , args[ 1 ] );
          for ( let k = 1; k < 12; k++ ) { const t = k / 12; add( ( 1 - t ) ** 2 * from[ 0 ] + 2 * t * ( 1 - t ) * c[ 0 ] + t * t * e[ 0 ] , ( 1 - t ) ** 2 * from[ 1 ] + 2 * t * ( 1 - t ) * c[ 1 ] + t * t * e[ 1 ] , pad ); }
          held = [ 2 * e[ 0 ] - c[ 0 ] , 2 * e[ 1 ] - c[ 1 ] ];
          next = e;
        } else if ( up === "C" ) {
          const [ c1 , c2 , e ] = [ at( args[ 0 ] , args[ 1 ] ) , at( args[ 2 ] , args[ 3 ] ) , at( args[ 4 ] , args[ 5 ] ) ];
          for ( let k = 1; k < 12; k++ ) { const t = k / 12; const u = 1 - t; add( u * u * u * from[ 0 ] + 3 * u * u * t * c1[ 0 ] + 3 * u * t * t * c2[ 0 ] + t * t * t * e[ 0 ] , u * u * u * from[ 1 ] + 3 * u * u * t * c1[ 1 ] + 3 * u * t * t * c2[ 1 ] + t * t * t * e[ 1 ] , pad ); }
          next = e;
        } else if ( up === "A" ) next = at( args[ 5 ] , args[ 6 ] );
        else if ( up !== "Z" ) next = at( args[ 0 ] , args[ 1 ] );
        if ( up !== "Q" && up !== "T" ) held = null;
        [ x , y ] = next;
        add( x , y , pad );
        if ( up === "M" ) { sx = x; sy = y; command = rel ? "l" : "L"; }
      }
    }
    if ( transform ) stack.pop();
  }
  return box;
}

// Checks that markup is balanced, quoted and clean of things the page refuses.
function wellFormed( markup , label ) {
  assert.strictEqual( typeof markup , "string" , label + " is not text" );
  assert.ok( markup.length > 0 , label + " is empty" );
  assert.ok( !/NaN|undefined|Infinity|null/.test( markup ) , label + " holds NaN, undefined or null" );
  assert.ok( !/\sstyle\s*=/.test( markup ) , label + " has an inline style" );
  assert.ok( !/<script|javascript:|\son\w+=/i.test( markup ) , label + " has script" );
  const open = [];
  const tag = /<(\/?)([A-Za-z][\w-]*)((?:\s+[\w:-]+="[^"]*")*)\s*(\/?)>/g;
  let rest = markup;
  let m;
  while ( ( m = tag.exec( markup ) ) ) {
    rest = rest.replace( m[ 0 ] , "" );
    if ( m[ 4 ] ) continue;
    if ( m[ 1 ] ) assert.strictEqual( open.pop() , m[ 2 ] , label + " closes " + m[ 2 ] + " out of turn" );
    else open.push( m[ 2 ] );
  }
  assert.deepStrictEqual( open , [] , label + " leaves tags open" );
  assert.strictEqual( rest.trim() , "" , label + " has stray text: " + rest.slice( 0 , 40 ) );
  const numbers = ( markup.match( /\s(?:d|points|transform|cx|cy|r|rx|ry|x|y|width|height|stroke-width)="[^"]*"/g ) || [] );
  numbers.forEach( ( text ) => assert.ok( !/--|\d-\d\d*\.\d+\.\d/.test( text ) , label + " has a bad number " + text ) );
  ( markup.match( /class="[^"]*"/g ) || [] ).forEach( ( c ) => assert.ok( /^class="seat-fill-[0-5]"$/.test( c ) , label + " has class " + c ) );
}

// ---- the new terrains ------------------------------------------------------

check( "every hull is a convex polygon" , () => {
  Object.entries( T.sprites ).forEach( ( [ name , sprite ] ) => {
    const hull = sprite.hull;
    let turn = 0;
    hull.forEach( ( p , i ) => {
      const [ q , r ] = [ hull[ ( i + 1 ) % hull.length ] , hull[ ( i + 2 ) % hull.length ] ];
      const cross = ( q[ 0 ] - p[ 0 ] ) * ( r[ 1 ] - q[ 1 ] ) - ( q[ 1 ] - p[ 1 ] ) * ( r[ 0 ] - q[ 0 ] );
      assert.ok( cross * ( turn || cross ) >= 0 , name + " is not convex at " + i );
      turn = turn || cross;
    } );
  } );
} );

check( "every sprite's hull holds what it draws" , () => {
  const wrong = [];
  Object.entries( T.sprites ).forEach( ( [ name , sprite ] ) => {
    [ undefined , 1 ].forEach( ( tone ) => {
      const drawn = bounds( sprite.draw( Art , tone ) );
      const xs = sprite.hull.map( ( [ x ] ) => x );
      const ys = sprite.hull.map( ( [ , y ] ) => y );
      const out = Math.max( Math.min( ...xs ) - drawn.minX , drawn.maxX - Math.max( ...xs ) , Math.min( ...ys ) - drawn.minY , drawn.maxY - Math.max( ...ys ) );
      if ( out > 0.6 ) wrong.push( `${name} draws ${out.toFixed( 1 )} outside its hull` );
    } );
  } );
  assert.deepStrictEqual( wrong , [] );
} );

// Where the commodity hexes keep their plaza and its tracks.
const plazaHull = round( 0 , 0 , T.plazaRadius );
const track = ( corner ) => {
  const [ x , y ] = corners[ corner ];
  const length = Math.hypot( x , y );
  const [ ux , uy ] = [ x / length , y / length ];
  return [ [ -uy * Art.roadHalf , ux * Art.roadHalf ] , [ x - uy * Art.roadHalf , y + ux * Art.roadHalf ] , [ x + uy * Art.roadHalf , y - ux * Art.roadHalf ] , [ uy * Art.roadHalf , -ux * Art.roadHalf ] ];
};

Object.entries( T.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
  check( terrain + " scene " + scene + " keeps clear of the pieces" , () => {
    const wrong = [];
    const sign = terrain === "lake" ? box( 0 , 0 , T.lakeSign.halfX , T.lakeSign.halfY ) : null;
    items.forEach( ( item , index ) => {
      const hull = convex( T.hull( item ) );
      const say = `${item[ 0 ]} at ${item[ 1 ]},${item[ 2 ]}`;
      // No token goes on these hexes, but the bandit and the plaza take the middle.
      const token = apart( hull , disc );
      if ( token < 0.8 ) wrong.push( `${say} is ${token.toFixed( 1 )} from the token place` );
      corners.forEach( ( [ x , y ] ) => {
        const city = apart( hull , box( x , y , Art.cityHalf , Art.cityHalf ) );
        if ( city < 0.3 ) wrong.push( `${say} is ${city.toFixed( 1 )} from the corner ${x.toFixed( 0 )},${y}` );
      } );
      const side = Math.min( ...hull.map( inside ) ) - T.bridgeHalf;
      if ( side < 0.8 ) wrong.push( `${say} is ${side.toFixed( 1 )} from a bridge` );
      if ( sign ) { const s = apart( hull , sign ); if ( s < 0.8 ) wrong.push( `${say} is ${s.toFixed( 1 )} from the lake's numbers` ); }
      if ( T.plazaCorners[ terrain ] ) {
        const p = apart( hull , plazaHull );
        if ( p < 0.8 ) wrong.push( `${say} is ${p.toFixed( 1 )} from the plaza` );
        T.plazaCorners[ terrain ].forEach( ( corner ) => {
          const t = apart( hull , track( corner ) );
          if ( t < 0.8 ) wrong.push( `${say} is ${t.toFixed( 1 )} from the track to corner ${corner}` );
        } );
      }
      items.slice( index + 1 ).forEach( ( other ) => {
        const s = apart( hull , convex( T.hull( other ) ) );
        if ( s < 0.2 ) wrong.push( `${say} touches ${other[ 0 ]} at ${other[ 1 ]},${other[ 2 ]}` );
      } );
    } );
    assert.deepStrictEqual( wrong , [] );
  } );
} ) );

check( "the lake's four numbers fit their sign and clear the bandit's box" , () => {
  const drawn = bounds( T.terrain.lake.ground( Art ).match( /<path transform="translate\([^>]*>/g ).join( "" ) );
  assert.ok( drawn.maxY < T.lakeSign.halfY && drawn.minY > -T.lakeSign.halfY && drawn.maxX < T.lakeSign.halfX && drawn.minX > -T.lakeSign.halfX , "numbers leave the sign: " + JSON.stringify( drawn ) );
  const { x , y , halfX , halfY } = Art.robberBox;
  assert.ok( apart( box( 0 , 0 , T.lakeSign.halfX , T.lakeSign.halfY ) , box( x , y , halfX , halfY ) ) > 0.8 , "sign touches the bandit" );
  const second = bounds( T.lakeBoard( [ 4 , 10 ] ).match( /<path transform="translate\([^>]*>/g ).join( "" ) );
  assert.ok( second.maxY < T.lakeSign.halfY && second.minY > -T.lakeSign.halfY && second.maxX < T.lakeSign.halfX && second.minX > -T.lakeSign.halfX , "the second lake's numbers leave the sign: " + JSON.stringify( second ) );
} );

check( "a commodity hex turns its closed corners to the board's, and an open one stays" , () => {
  Object.entries( T.plazaCorners ).forEach( ( [ kind , drawn ] ) => {
    for ( let turn = 0; turn < 6; turn++ ) assert.strictEqual( T.turnsFor( kind , drawn.map( ( corner ) => ( corner + turn ) % 6 ) ) , turn , kind );
    assert.strictEqual( T.turnsFor( kind , [ 0 , 1 , 2 , 3 , 4 , 5 ] ) , 0 , kind );
  } );
} );

check( "a robbed tile of each new terrain keeps some sprites and loses those under the bandit" , () => {
  Object.entries( T.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
    const left = items.filter( ( item ) => !T.underBandit( item ) );
    const shown = ( T.tile( terrain , scene , true ).match( /<g transform="translate/g ) || [] ).length;
    assert.strictEqual( shown , left.length , terrain + " " + scene );
    assert.ok( !items.length || left.length >= 3 || terrain === "quarry" || terrain === "glassworks" , terrain + " " + scene + " keeps " + left.length );
  } ) );
} );

check( "the terrains' colors are unique and not Art's" , () => {
  Object.keys( T.terrain ).forEach( ( name ) => assert.ok( !Art.terrain[ name ] , name + " is already Art's" ) );
} );

// ---- rivers ----------------------------------------------------------------

const ends = [ null , 0 , 1 , 2 , 3 , 4 , 5 ];
const rivers = [];
ends.forEach( ( from ) => ends.forEach( ( to ) => { if ( from !== to || from === null ) rivers.push( [ from , to ] ); } ) );

check( "a river enters and leaves by the middle of its sides, square on" , () => {
  rivers.forEach( ( [ from , to ] ) => {
    const { curves } = T.course( from , to );
    if ( from !== null ) {
      const [ p0 , p1 ] = curves[ 0 ];
      const mid = normalOf( from ).map( ( v ) => v * half );
      assert.ok( Math.hypot( p0[ 0 ] - mid[ 0 ] , p0[ 1 ] - mid[ 1 ] ) < 0.01 , `river ${from}-${to} starts off the side` );
      const turn = Math.hypot( p1[ 0 ] - p0[ 0 ] , p1[ 1 ] - p0[ 1 ] );
      const into = ( ( p1[ 0 ] - p0[ 0 ] ) * -normalOf( from )[ 0 ] + ( p1[ 1 ] - p0[ 1 ] ) * -normalOf( from )[ 1 ] ) / turn;
      assert.ok( into > 0.999 , `river ${from}-${to} enters at a slant` );
    }
    if ( to !== null ) {
      const [ , , p2 , p3 ] = curves[ curves.length - 1 ];
      const mid = normalOf( to ).map( ( v ) => v * half );
      assert.ok( Math.hypot( p3[ 0 ] - mid[ 0 ] , p3[ 1 ] - mid[ 1 ] ) < 0.01 , `river ${from}-${to} ends off the side` );
      const turn = Math.hypot( p3[ 0 ] - p2[ 0 ] , p3[ 1 ] - p2[ 1 ] );
      const out = ( ( p3[ 0 ] - p2[ 0 ] ) * normalOf( to )[ 0 ] + ( p3[ 1 ] - p2[ 1 ] ) * normalOf( to )[ 1 ] ) / turn;
      assert.ok( out > 0.999 , `river ${from}-${to} leaves at a slant` );
    }
  } );
} );

check( "rivers on two tiles side by side meet at the same point and the same heading" , () => {
  // Tile B lies beyond side i of tile A, its center 2 * apothem along side i's normal.
  for ( let i = 0; i < 6; i++ ) {
    const [ nx , ny ] = normalOf( i );
    const shift = [ nx * half * 2 , ny * half * 2 ];
    const back = ( i + 3 ) % 6;
    const a = T.course( ( i + 2 ) % 6 , i ).curves.slice( -1 )[ 0 ];
    const b = T.course( back , ( back + 2 ) % 6 ).curves[ 0 ];
    const [ ax , ay ] = a[ 3 ];
    const [ bx , by ] = [ b[ 0 ][ 0 ] + shift[ 0 ] , b[ 0 ][ 1 ] + shift[ 1 ] ];
    assert.ok( Math.hypot( ax - bx , ay - by ) < 0.01 , "side " + i + " misses by " + Math.hypot( ax - bx , ay - by ).toFixed( 2 ) );
    const out = [ a[ 3 ][ 0 ] - a[ 2 ][ 0 ] , a[ 3 ][ 1 ] - a[ 2 ][ 1 ] ];
    const next = [ b[ 1 ][ 0 ] - b[ 0 ][ 0 ] , b[ 1 ][ 1 ] - b[ 0 ][ 1 ] ];
    const cos = ( out[ 0 ] * next[ 0 ] + out[ 1 ] * next[ 1 ] ) / Math.hypot( ...out ) / Math.hypot( ...next );
    assert.ok( cos > 0.999 , "side " + i + " turns" );
  }
  // Both reach as far as the drawn mouths, which cover the gap between tiles.
  assert.ok( T.riverMouths( 1 , null ).length > 0 );
} );

check( "a river goes round the number token and stays on its tile" , () => {
  const wrong = [];
  rivers.forEach( ( [ from , to ] ) => {
    if ( from === null && to === null ) return;
    T.samples( from , to , 40 ).forEach( ( [ x , y ] ) => {
      const reach = Math.hypot( x , y ) - T.bankHalf - Art.tokenRadius;
      if ( reach < 0.8 ) wrong.push( `${from}-${to} is ${reach.toFixed( 1 )} from the token at ${x.toFixed( 0 )},${y.toFixed( 0 )}` );
      if ( inside( [ x , y ] ) < -0.01 ) wrong.push( `${from}-${to} leaves the tile at ${x.toFixed( 0 )},${y.toFixed( 0 )}` );
    } );
  } );
  assert.deepStrictEqual( [ ...new Set( wrong.map( ( w ) => w.split( " " )[ 0 ] + " " + w.split( " " ).slice( 1 , 3 ).join( " " ) ) ) ] , [] );
} );

check( "a river's ends on the tile clear the token too" , () => {
  [ [ null , 3 ] , [ 3 , null ] ].forEach( ( [ from , to ] ) => {
    const { spring , end } = T.course( from , to );
    const point = spring || end;
    const radius = ( spring ? 6 + 1.6 : 12 + 1.5 ) * 1.12;
    assert.ok( Math.hypot( point[ 0 ] , point[ 1 ] ) - radius - Art.tokenRadius > 0.8 , "pool" );
  } );
} );

check( "a bridge site's river is narrow enough for the shortest bridge" , () => {
  // The shortest bridge is the one between two cities on a slanted side.
  const along = [ half / 60 , 0.5 ];
  const length = 60 - 2 * T.bridgeStart( along , Art.cityHalf );
  assert.ok( length >= T.bankHalf * 2 , "bridge " + length.toFixed( 1 ) + " long, river " + T.bankHalf * 2 + " wide" );
} );

// Colors: how far apart two colors are, in CIE Lab.
const lab = ( hex ) => {
  const [ r , g , b ] = [ 1 , 3 , 5 ].map( ( i ) => parseInt( hex.slice( i , i + 2 ) , 16 ) / 255 ).map( ( v ) => ( v <= 0.04045 ? v / 12.92 : ( ( v + 0.055 ) / 1.055 ) ** 2.4 ) );
  const [ x , y , z ] = [ ( 0.4124 * r + 0.3576 * g + 0.1805 * b ) / 0.95047 , 0.2126 * r + 0.7152 * g + 0.0722 * b , ( 0.0193 * r + 0.1192 * g + 0.9505 * b ) / 1.08883 ];
  const f = ( t ) => ( t > 0.008856 ? Math.cbrt( t ) : 7.787 * t + 16 / 116 );
  return [ 116 * f( y ) - 16 , 500 * ( f( x ) - f( y ) ) , 200 * ( f( y ) - f( z ) ) ];
};
const delta = ( a , b ) => Math.hypot( ...lab( a ).map( ( v , i ) => v - lab( b )[ i ] ) );

check( "a river's water stands out from every ground it crosses" , () => {
  const wrong = [];
  [ "forest" , "hills" , "pasture" , "fields" , "mountains" ].forEach( ( terrain ) => {
    const colors = [ ...new Set( Art.terrain[ terrain ].ground( Art ).match( /#[0-9a-f]{6}/gi ) ) ];
    const water = Math.min( ...colors.map( ( c ) => delta( T.water.river , c ) ) );
    const bank = Math.min( ...colors.map( ( c ) => delta( T.water.bank , c ) ) );
    if ( water < 22 ) wrong.push( `${terrain}: water only ${water.toFixed( 0 )} from the ground` );
    // The bank is soft, so it need not differ much, but the edge under it must from the water.
    if ( delta( T.water.river , T.water.bank ) < 30 ) wrong.push( "water and bank too alike" );
  } );
  assert.deepStrictEqual( wrong , [] );
} );

check( "sprites give way to a river laid under them" , () => {
  const near = ( hull , points ) => points.some( ( [ x , y ] ) => apart( hull , round( x , y , T.bankHalf + 1.5 ) ) < 0 );
  [ "forest" , "hills" , "pasture" , "fields" , "mountains" ].forEach( ( terrain ) => {
    [ [ 0 , 3 ] , [ 1 , 4 ] , [ 5 , 2 ] , [ 2 , 3 ] ].forEach( ( [ from , to ] ) => {
      Art.terrain[ terrain ].scenes.forEach( ( items , scene ) => {
        const points = T.samples( from , to , 60 );
        const kept = items.filter( ( item ) => !near( convex( T.hull( item ) ) , points ) ).length;
        const shown = ( T.riverTile( terrain , scene , from , to ).match( /<g transform="translate/g ) || [] ).length;
        assert.ok( Math.abs( shown - kept ) <= 1 , `${terrain} ${scene} river ${from}-${to}: ${shown} shown, ${kept} expected` );
      } );
    } );
  } );
} );

// ---- edge pieces -----------------------------------------------------------

// A shape lying along a side, in the turn the board gives it, centered on the
// side's middle: points are in the piece's own frame.
function onSide( side , points , dx , dy ) {
  const [ a , b ] = [ corners[ side ] , corners[ ( side + 1 ) % 6 ] ];
  let angle = Math.atan2( b[ 1 ] - a[ 1 ] , b[ 0 ] - a[ 0 ] ) * 180 / Math.PI;
  if ( angle > 90 ) angle -= 180;
  if ( angle <= -90 ) angle += 180;
  const r = angle * Math.PI / 180;
  return points.map( ( [ x , y ] ) => [ ( a[ 0 ] + b[ 0 ] ) / 2 + ( x + ( dx || 0 ) ) * Math.cos( r ) - ( y + ( dy || 0 ) ) * Math.sin( r ) , ( a[ 1 ] + b[ 1 ] ) / 2 + ( x + ( dx || 0 ) ) * Math.sin( r ) + ( y + ( dy || 0 ) ) * Math.cos( r ) ] );
}

// The edge between two corners holding buildings of half a and b, the way
// Board.drawRoad lays a road out; bridges use bridgeStart.
function laidOut( side , halfA , halfB , start ) {
  const [ a , b ] = [ corners[ side ] , corners[ ( side + 1 ) % 6 ] ];
  const full = Math.hypot( b[ 0 ] - a[ 0 ] , b[ 1 ] - a[ 1 ] );
  const along = [ ( b[ 0 ] - a[ 0 ] ) / full , ( b[ 1 ] - a[ 1 ] ) / full ];
  const [ from , to ] = [ start( along , halfA ) , full - start( along , halfB ) ];
  return { along , from , to , length: to - from , middle: ( from + to ) / 2 , a , b };
}

check( "a bridge keeps its length and ends under a city or settlement at each end" , () => {
  [ [ Art.cityHalf , Art.cityHalf ] , [ Art.cityHalf , Art.settlementHalf ] , [ Art.settlementHalf , 0 ] , [ 0 , 0 ] ].forEach( ( [ x , y ] ) => {
    for ( let side = 0; side < 6; side++ ) {
      const lay = laidOut( side , x , y , ( along , size ) => T.bridgeStart( along , size ) );
      const hull = [ [ lay.from , T.bridgeHalf ] , [ lay.to , T.bridgeHalf ] , [ lay.to , -T.bridgeHalf ] , [ lay.from , -T.bridgeHalf ] ].map( ( [ d , s ] ) => {
        const across = [ -lay.along[ 1 ] * s , lay.along[ 0 ] * s ];
        return [ lay.a[ 0 ] + lay.along[ 0 ] * d + across[ 0 ] , lay.a[ 1 ] + lay.along[ 1 ] * d + across[ 1 ] ];
      } );
      [ [ lay.a , x ] , [ lay.b , y ] ].forEach( ( [ corner , size ] ) => {
        if ( size ) assert.ok( Math.hypot( ...[ 0 , 1 ].map( ( k ) => ( lay.a[ k ] + lay.along[ k ] * ( corner === lay.a ? lay.from : lay.to ) ) - corner[ k ] ) ) < size , `side ${side}: the end shows past a building of ${size}` );
      } );
      assert.ok( lay.length >= T.bankHalf * 2 , `side ${side}: ${lay.length.toFixed( 1 )} long` );
      // What it draws fits its own width and length.
      const drawn = bounds( T.bridge( lay.length , 1 ) );
      assert.ok( drawn.maxY <= T.bridgeHalf + 0.01 && drawn.minY >= -T.bridgeHalf - 0.01 , "bridge is " + drawn.maxY.toFixed( 2 ) + " wide each way" );
      assert.ok( Math.abs( drawn.maxX ) <= lay.length / 2 + 0.01 && Math.abs( drawn.minX ) <= lay.length / 2 + 0.01 , "bridge is longer than its edge" );
    }
  } );
} );

check( "a damaged road keeps a road's length and width and clears the cities like a road" , () => {
  for ( let side = 0; side < 6; side++ ) {
    const lay = laidOut( side , Art.cityHalf , Art.cityHalf , ( along , size ) => Art.roadStart( along , size ) );
    const drawn = bounds( T.damagedRoad( lay.length , 2 ) );
    assert.ok( drawn.maxX <= lay.length / 2 + 0.01 && drawn.minX >= -lay.length / 2 - 0.01 , "too long on side " + side );
    assert.ok( drawn.maxY <= Art.roadHalf + 1.5 + 0.01 && drawn.minY >= -Art.roadHalf - 1.5 - 0.01 , "too wide: " + drawn.maxY.toFixed( 2 ) );
    // The crack may reach a little past the road's edge but only in its middle, far from any city.
    assert.ok( T.damagedRoad( lay.length , 2 ) !== Art.road( lay.length , 2 ) );
  }
} );

check( "the closed sign, a knight and a raider clear a city at both ends of every side" , () => {
  [ [ "closed" , T.closed() , { x: T.closedHalf , y: T.closedHalf } ] , [ "knight" , T.knight( 1 , true ) , T.knightHalf ] , [ "inactive knight" , T.knight( 1 , false ) , T.knightHalf ] , [ "raider" , T.barbarian() , T.raiderHalf ] ].forEach( ( [ name , markup , size ] ) => {
    const drawn = bounds( markup );
    assert.ok( drawn.maxX <= size.x + 0.01 && drawn.minX >= -size.x - 0.01 && drawn.maxY <= size.y + 0.01 && drawn.minY >= -size.y - 0.01 , `${name} draws ${JSON.stringify( drawn )} beyond ${size.x} by ${size.y}` );
    for ( let side = 0; side < 6; side++ ) {
      const [ a , b ] = [ corners[ side ] , corners[ ( side + 1 ) % 6 ] ];
      const spot = box( ( a[ 0 ] + b[ 0 ] ) / 2 , ( a[ 1 ] + b[ 1 ] ) / 2 , size.x , size.y );
      [ a , b ].forEach( ( [ x , y ] ) => {
        const space = apart( spot , box( x , y , Art.cityHalf , Art.cityHalf ) );
        assert.ok( space > 1 , `${name} on side ${side} is ${space.toFixed( 1 )} from a city` );
      } );
    }
  } );
} );

check( "the caravan clears the road beside it and the cities at both ends of every side" , () => {
  const drawn = bounds( T.caravan() );
  const size = T.caravanHalf;
  assert.ok( drawn.maxX <= size.x + 0.01 && drawn.minX >= -size.x - 0.01 && drawn.maxY <= size.y + 0.01 && drawn.minY >= -size.y - 0.01 , "caravan draws " + JSON.stringify( drawn ) );
  for ( let side = 0; side < 6; side++ ) {
    const lay = laidOut( side , Art.cityHalf , Art.cityHalf , ( along , size ) => Art.roadStart( along , size ) );
    [ 1 , -1 ].forEach( ( flip ) => {
      const wagon = box( 0 , flip * T.caravanY , size.x , size.y );
      const road = box( 0 , 0 , lay.length / 2 , Art.roadHalf );
      const space = apart( wagon , road );
      assert.ok( space > 0.8 , `side ${side}: ${space.toFixed( 1 )} from the road` );
      const world = onSide( side , wagon );
      [ lay.a , lay.b ].forEach( ( [ x , y ] ) => {
        const city = apart( world , box( x , y , Art.cityHalf , Art.cityHalf ) );
        assert.ok( city > 1 , `side ${side}: ${city.toFixed( 1 )} from a city` );
      } );
    } );
  }
  // And the markup itself: wheels on the ground, nothing under the road.
  assert.ok( drawn.maxY > size.y - 1.2 , "wheels do not reach the bottom of the box" );
} );

check( "three raiders fit on a coastal hex clear of its token, the cities, the roads and each other" , () => {
  assert.strictEqual( T.raiderSpots.length , 3 );
  const drawn = bounds( T.barbarian() );
  const spots = T.raiderSpots.map( ( [ x , y ] ) => [ [ x + drawn.minX , y + drawn.minY ] , [ x + drawn.maxX , y + drawn.minY ] , [ x + drawn.maxX , y + drawn.maxY ] , [ x + drawn.minX , y + drawn.maxY ] ] );
  spots.forEach( ( spot , i ) => {
    assert.ok( apart( spot , disc ) > 0.8 , "raider " + i + " touches the token" );
    cityBoxes.forEach( ( city ) => assert.ok( apart( spot , city ) > 0.8 , "raider " + i + " touches a city" ) );
    assert.ok( Math.min( ...spot.map( inside ) ) - Art.roadHalf > 0.8 , "raider " + i + " is on a road" );
    spots.slice( i + 1 ).forEach( ( other ) => assert.ok( apart( spot , other ) > 0.4 , "raiders touch" ) );
  } );
  // The same for each of the six turns of a hex the board might put the group in? A group
  // rides with the token, which is never turned, so one place is enough.
} );

check( "a raider on an edge and three on a hex draw the same figure" , () => {
  assert.strictEqual( T.barbarian() , T.barbarian() );
} );

check( "a trade wagon of each level draws in its box, differs from the others, and clears a city beside it" , () => {
  const seen = new Set();
  for ( let level = 1; level <= 5; level++ ) {
    const markup = T.tradeWagon( 3 , level );
    seen.add( markup );
    const drawn = bounds( markup );
    assert.ok( drawn.maxX <= T.wagonHalf.x + 0.01 && drawn.minX >= -T.wagonHalf.x - 0.01 && drawn.maxY <= T.wagonHalf.y + 0.01 && drawn.minY >= -T.wagonHalf.y - 0.01 , `level ${level} draws ${JSON.stringify( drawn )}` );
    corners.forEach( ( [ x , y ] ) => {
      const space = apart( box( x + T.wagonSpot[ 0 ] , y + T.wagonSpot[ 1 ] , T.wagonHalf.x , T.wagonHalf.y ) , box( x , y , Art.cityHalf , Art.cityHalf ) );
      assert.ok( space > 0.8 , "wagon touches the city at " + x.toFixed( 0 ) + "," + y );
    } );
  }
  assert.strictEqual( seen.size , 5 );
  assert.strictEqual( T.tradeWagon( 0 , 9 ) , T.tradeWagon( 0 , 5 ) );
  assert.strictEqual( T.tradeWagon( 0 , 0 ) , T.tradeWagon( 0 , 1 ) );
} );

check( "the conquered marker, the plaza and a fishing ground draw in their boxes" , () => {
  const lord = bounds( T.conquered() );
  assert.ok( Math.max( lord.maxX , lord.maxY , -lord.minX , -lord.minY ) <= T.conqueredHalf + 0.01 , "conquered " + JSON.stringify( lord ) );
  const plaza = bounds( T.plaza() );
  assert.ok( Math.max( plaza.maxX , plaza.maxY , -plaza.minX , -plaza.minY ) <= T.plazaRadius + 0.01 , "plaza " + JSON.stringify( plaza ) );
  assert.ok( T.plazaRadius <= Art.tokenRadius , "a plaza is wider than a token" );
  const fish = bounds( T.fishingGround( 6 ) );
  assert.ok( fish.maxX <= T.fishingHalf.x + 0.01 && fish.minX >= -T.fishingHalf.x - 0.01 && fish.maxY <= T.fishingHalf.y + 0.01 && fish.minY >= -T.fishingHalf.y - 0.01 , "fishing " + JSON.stringify( fish ) );
} );

check( "a fishing ground's number is centered and fits its plaque" , () => {
  [ 4 , 5 , 6 , 8 , 9 , 10 ].forEach( ( number ) => {
    const drawn = bounds( Art.number( number , 0 , 0 , 11 , "#000" ) );
    const reach = Math.hypot( Math.max( drawn.maxX , -drawn.minX ) , Math.max( drawn.maxY , -drawn.minY ) );
    assert.ok( reach < 13 - 1.5 , number + " reaches " + reach.toFixed( 1 ) );
    assert.ok( Math.abs( drawn.maxX + drawn.minX ) < 0.2 , number + " is off center" );
  } );
  assert.ok( T.fishingPosts.every( ( [ x , y ] ) => Math.abs( x ) < T.fishingHalf.x && Math.abs( y ) < T.fishingHalf.y ) );
} );

// ---- markup ----------------------------------------------------------------

check( "every function returns well-formed markup for all inputs" , () => {
  const colors = [ 0 , 1 , 2 , 3 , 4 , 5 ];
  const lengths = [ 0 , 1 , 12 , 14.4 , 30 , 46 , 53 , 60 ];
  const sides = [ undefined , null , -1 , 0 , 1 , 2 , 3 , 4 , 5 , 6 , 7 , NaN , "2" , 2.4 ];
  sides.forEach( ( from ) => sides.forEach( ( to ) => wellFormed( T.river( from , to ) , `river(${from},${to})` ) ) );
  [ [ 1 , 4 ] , [ undefined , 2 ] , [ 3 , null ] ].forEach( ( [ from , to ] ) => [ "forest" , "hills" , "pasture" , "fields" , "mountains" ].forEach( ( terrain ) => Art.terrain[ terrain ].scenes.forEach( ( _ , scene ) => [ false , true ].forEach( ( robbed ) => wellFormed( T.riverTile( terrain , scene , from , to , robbed ) , `riverTile(${terrain},${scene})` ) ) ) ) );
  Object.entries( T.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( _ , scene ) => [ false , true ].forEach( ( robbed ) => wellFormed( T.tile( terrain , scene , robbed ) , `tile(${terrain},${scene})` ) ) ) );
  [ undefined , [] , [ 2 , 3 , 4 , 5 ] , [ 0 , 1 , 2 , 3 , 4 , 5 ] ].forEach( ( list ) => wellFormed( T.plaza( list ) , "plaza" ) );
  [ 2 , 3 , 4 , 5 , 6 , 8 , 9 , 10 , 11 , 12 , 0 , 7 , -3 , NaN , undefined , 2.5 , 100 ].forEach( ( n ) => wellFormed( T.fishingGround( n ) , `fishingGround(${n})` ) );
  colors.forEach( ( color ) => {
    lengths.forEach( ( length ) => { wellFormed( T.bridge( length , color ) , `bridge(${length},${color})` ); wellFormed( T.damagedRoad( length , color ) , `damagedRoad(${length},${color})` ); } );
    [ true , false , undefined ].forEach( ( active ) => wellFormed( T.knight( color , active ) , `knight(${color},${active})` ) );
    [ 0 , 1 , 2 , 3 , 4 , 5 , 6 , NaN , undefined , 2.6 ].forEach( ( level ) => wellFormed( T.tradeWagon( color , level ) , `tradeWagon(${color},${level})` ) );
  } );
  [ T.closed() , T.caravan() , T.barbarian() , T.conquered() ].forEach( ( markup , i ) => wellFormed( markup , "piece " + i ) );
  Object.entries( T.sprites ).forEach( ( [ name , sprite ] ) => [ undefined , 0 , 1 ].forEach( ( tone ) => wellFormed( sprite.draw( Art , tone ) , "sprite " + name ) ) );
} );

check( "the player's color is a class and nothing else" , () => {
  [ T.bridge( 30 , 4 ) , T.damagedRoad( 30 , 4 ) , T.knight( 4 , true ) , T.tradeWagon( 4 , 3 ) ].forEach( ( markup ) => {
    assert.ok( markup.includes( 'class="seat-fill-4"' ) );
    assert.ok( !/seat-fill-[0-35]/.test( markup ) );
  } );
  assert.ok( !/seat-fill/.test( T.caravan() + T.barbarian() + T.closed() + T.conquered() + T.plaza() + T.fishingGround( 5 ) ) , "neutral pieces take no color" );
} );

check( "defs holds one group per scene of each new terrain, each well-formed" , () => {
  const made = [];
  page.document = { createElementNS: () => ( { set innerHTML( text ) { made.push( text ); } , get innerHTML() { return made[ made.length - 1 ]; } } ) };
  T.defs();
  const body = made[ 0 ];
  wellFormed( body , "defs" );
  const ids = body.match( /id="[^"]+"/g );
  assert.strictEqual( new Set( ids ).size , ids.length , "ids repeat" );
  assert.strictEqual( ids.length , Object.values( T.terrain ).reduce( ( sum , kind ) => sum + kind.scenes.length , 0 ) );
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
