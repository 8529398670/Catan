#!/usr/bin/env node
// Checks the art in static/js/art_explorers.js without a browser, from the
// drawings themselves: every path, circle, ellipse and rectangle is read back
// out of the markup (curves sampled) and measured. It proves that no sprite of
// a shoal, spice farm or council hex touches what the board lays on it (the
// die, haul and pirate ship; the perk marker and crews; a city on any corner;
// a road on any side; two ships on any edge); that two ships fit on every edge
// direction clear of each other and of a city at each end; that a harbor
// settlement stays in its square; that every icon is centered with a longer
// side of 46; and that every function gives well-formed markup for any input.
// Run on its own, with the folder of art.js and art_explorers.js if it is not
// ../static/js:
// node scripts/check_art_explorers.js [art.js] [art_explorers.js]
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const artPath = process.argv[ 2 ] || path.join( __dirname , ".." , "static" , "js" , "art.js" );
const explorersPath = process.argv[ 3 ] || path.join( path.dirname( artPath ) , "art_explorers.js" );

// A stand-in for the page's document, enough for Art.svg and defs: an element
// is its tag, its attributes and the markup put into it.
const made = [];
const page = { document: { createElementNS( ns , tag ) {
  const element = { tag , attrs: {} , innerHTML: "" , setAttribute( name , value ) { this.attrs[ name ] = value; } };
  made.push( element );
  return element;
} } };
vm.createContext( page );
vm.runInContext( fs.readFileSync( artPath , "utf8" ) + "\n" + fs.readFileSync( explorersPath , "utf8" ) + "\nglobalThis.Art = Art; globalThis.E = ArtExplorers;" , page );
const { Art , E } = page;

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

// ---- reading a drawing back -------------------------------------------------

const numbers = ( text ) => ( text.match( /-?\d*\.?\d+(?:e[-+]?\d+)?/gi ) || [] ).map( Number );

// The points of an arc (SVG's endpoint form), 24 steps.
function arcPoints( x1 , y1 , rx , ry , phi , large , sweep , x2 , y2 ) {
  if ( !rx || !ry ) return [ [ x2 , y2 ] ];
  rx = Math.abs( rx );
  ry = Math.abs( ry );
  const p = phi * Math.PI / 180;
  const c = Math.cos( p );
  const s = Math.sin( p );
  const dx = ( x1 - x2 ) / 2;
  const dy = ( y1 - y2 ) / 2;
  const x1p = c * dx + s * dy;
  const y1p = -s * dx + c * dy;
  const lambda = x1p * x1p / ( rx * rx ) + y1p * y1p / ( ry * ry );
  if ( lambda > 1 ) { rx *= Math.sqrt( lambda ); ry *= Math.sqrt( lambda ); }
  const root = Math.sqrt( Math.max( 0 , ( rx * rx * ry * ry - rx * rx * y1p * y1p - ry * ry * x1p * x1p ) / ( rx * rx * y1p * y1p + ry * ry * x1p * x1p ) ) );
  const k = large === sweep ? -root : root;
  const cxp = k * rx * y1p / ry;
  const cyp = -k * ry * x1p / rx;
  const cx = c * cxp - s * cyp + ( x1 + x2 ) / 2;
  const cy = s * cxp + c * cyp + ( y1 + y2 ) / 2;
  const angle = ( ux , uy , vx , vy ) => Math.atan2( ux * vy - uy * vx , ux * vx + uy * vy );
  const start = angle( 1 , 0 , ( x1p - cxp ) / rx , ( y1p - cyp ) / ry );
  let sweepBy = angle( ( x1p - cxp ) / rx , ( y1p - cyp ) / ry , ( -x1p - cxp ) / rx , ( -y1p - cyp ) / ry );
  if ( !sweep && sweepBy > 0 ) sweepBy -= 2 * Math.PI;
  if ( sweep && sweepBy < 0 ) sweepBy += 2 * Math.PI;
  return Array.from( { length: 24 } , ( _ , i ) => {
    const t = start + sweepBy * ( i + 1 ) / 24;
    return [ c * rx * Math.cos( t ) - s * ry * Math.sin( t ) + cx , s * rx * Math.cos( t ) + c * ry * Math.sin( t ) + cy ];
  } );
}

// The points along a path's d: curves in 16 steps. Every command is read.
function pathPoints( d ) {
  const points = [];
  const tokens = d.match( /[a-zA-Z]|-?\d*\.?\d+(?:e[-+]?\d+)?/g ) || [];
  let i = 0;
  let command = "";
  let x = 0;
  let y = 0;
  let startX = 0;
  let startY = 0;
  let lastCubic = null;
  let lastQuad = null;
  const next = () => Number( tokens[ i++ ] );
  const add = ( px , py ) => { points.push( [ px , py ] ); x = px; y = py; };
  const curve = ( order , from , controls ) => {
    for ( let k = 1; k <= 16; k++ ) {
      const t = k / 16;
      const u = 1 - t;
      const w = order === 3 ? [ u * u * u , 3 * u * u * t , 3 * u * t * t , t * t * t ] : [ u * u , 2 * u * t , t * t ];
      const all = [ from ].concat( controls );
      points.push( [ 0 , 1 ].map( ( axis ) => all.reduce( ( sum , point , j ) => sum + w[ j ] * point[ axis ] , 0 ) ) );
    }
  };
  while ( i < tokens.length ) {
    if ( /[a-zA-Z]/.test( tokens[ i ] ) ) command = tokens[ i++ ];
    const relative = command === command.toLowerCase();
    const kind = command.toUpperCase();
    const ox = relative ? x : 0;
    const oy = relative ? y : 0;
    if ( kind === "Z" ) { x = startX; y = startY; lastCubic = lastQuad = null; continue; }
    if ( kind === "M" ) { add( next() + ox , next() + oy ); startX = x; startY = y; command = relative ? "l" : "L"; lastCubic = lastQuad = null; }
    else if ( kind === "L" ) { add( next() + ox , next() + oy ); lastCubic = lastQuad = null; }
    else if ( kind === "H" ) { add( next() + ox , y ); lastCubic = lastQuad = null; }
    else if ( kind === "V" ) { add( x , next() + oy ); lastCubic = lastQuad = null; }
    else if ( kind === "C" || kind === "S" ) {
      const first = kind === "C" ? [ next() + ox , next() + oy ] : ( lastCubic ? [ 2 * x - lastCubic[ 0 ] , 2 * y - lastCubic[ 1 ] ] : [ x , y ] );
      const second = [ next() + ox , next() + oy ];
      const end = [ next() + ox , next() + oy ];
      curve( 3 , [ x , y ] , [ first , second , end ] );
      x = end[ 0 ]; y = end[ 1 ]; lastCubic = second; lastQuad = null;
    } else if ( kind === "Q" || kind === "T" ) {
      const control = kind === "Q" ? [ next() + ox , next() + oy ] : ( lastQuad ? [ 2 * x - lastQuad[ 0 ] , 2 * y - lastQuad[ 1 ] ] : [ x , y ] );
      const end = [ next() + ox , next() + oy ];
      curve( 2 , [ x , y ] , [ control , end ] );
      x = end[ 0 ]; y = end[ 1 ]; lastQuad = control; lastCubic = null;
    } else if ( kind === "A" ) {
      const [ rx , ry , phi , large , sweep ] = [ next() , next() , next() , next() , next() ];
      const ex = next() + ox;
      const ey = next() + oy;
      arcPoints( x , y , rx , ry , phi , large , sweep , ex , ey ).forEach( ( point ) => points.push( point ) );
      x = ex; y = ey; lastCubic = lastQuad = null;
    } else throw new Error( "unknown path command " + command );
  }
  return points;
}

const multiply = ( a , b ) => [ a[ 0 ] * b[ 0 ] + a[ 2 ] * b[ 1 ] , a[ 1 ] * b[ 0 ] + a[ 3 ] * b[ 1 ] , a[ 0 ] * b[ 2 ] + a[ 2 ] * b[ 3 ] , a[ 1 ] * b[ 2 ] + a[ 3 ] * b[ 3 ] , a[ 0 ] * b[ 4 ] + a[ 2 ] * b[ 5 ] + a[ 4 ] , a[ 1 ] * b[ 4 ] + a[ 3 ] * b[ 5 ] + a[ 5 ] ];
function matrixOf( text ) {
  let matrix = [ 1 , 0 , 0 , 1 , 0 , 0 ];
  const pattern = /(translate|scale|rotate)\(([^)]*)\)/g;
  let hit;
  while ( ( hit = pattern.exec( text ) ) ) {
    const n = numbers( hit[ 2 ] );
    let step;
    if ( hit[ 1 ] === "translate" ) step = [ 1 , 0 , 0 , 1 , n[ 0 ] , n[ 1 ] || 0 ];
    else if ( hit[ 1 ] === "scale" ) step = [ n[ 0 ] , 0 , 0 , n.length > 1 ? n[ 1 ] : n[ 0 ] , 0 , 0 ];
    else { const a = n[ 0 ] * Math.PI / 180; step = [ Math.cos( a ) , Math.sin( a ) , -Math.sin( a ) , Math.cos( a ) , 0 , 0 ]; }
    matrix = multiply( matrix , step );
  }
  return matrix;
}
const move = ( m , [ x , y ] ) => [ m[ 0 ] * x + m[ 2 ] * y + m[ 4 ] , m[ 1 ] * x + m[ 3 ] * y + m[ 5 ] ];
const attribute = ( tag , name ) => { const hit = new RegExp( "(?:^|\\s)" + name + '="([^"]*)"' ).exec( tag ); return hit ? hit[ 1 ] : null; };

// Every drawn element of some markup: { points , stroke , fill , opacity }, in
// the coordinates the markup is drawn in, group transforms applied. stroke is
// the line width the element is drawn with, 0 for none.
function shapes( markup ) {
  const out = [];
  const stack = [ [ 1 , 0 , 0 , 1 , 0 , 0 ] ];
  const pattern = /<(\/?)(g|path|circle|ellipse|rect|svg)\b([^>]*?)(\/?)>/g;
  let hit;
  while ( ( hit = pattern.exec( markup ) ) ) {
    const [ , closing , name , rest , selfClosing ] = hit;
    const top = stack[ stack.length - 1 ];
    if ( name === "g" || name === "svg" ) {
      if ( closing ) stack.pop();
      else if ( !selfClosing ) stack.push( multiply( top , matrixOf( attribute( rest , "transform" ) || "" ) ) );
      continue;
    }
    const m = multiply( top , matrixOf( attribute( rest , "transform" ) || "" ) );
    let points;
    if ( name === "path" ) points = pathPoints( attribute( rest , "d" ) );
    else if ( name === "circle" || name === "ellipse" ) {
      const [ cx , cy ] = [ "cx" , "cy" ].map( ( k ) => Number( attribute( rest , k ) ) );
      const rx = Number( attribute( rest , name === "circle" ? "r" : "rx" ) );
      const ry = Number( attribute( rest , name === "circle" ? "r" : "ry" ) );
      points = Array.from( { length: 48 } , ( _ , k ) => [ cx + rx * Math.cos( k * Math.PI / 24 ) , cy + ry * Math.sin( k * Math.PI / 24 ) ] );
    } else {
      const [ x , y , w , h ] = [ "x" , "y" , "width" , "height" ].map( ( k ) => Number( attribute( rest , k ) || 0 ) );
      points = [ [ x , y ] , [ x + w , y ] , [ x + w , y + h ] , [ x , y + h ] ];
    }
    const drawsLine = attribute( rest , "stroke" ) && attribute( rest , "stroke" ) !== "none";
    out.push( { tag: name , points: points.map( ( p ) => move( m , p ) ) , stroke: drawsLine ? Number( attribute( rest , "stroke-width" ) || 1 ) * Math.sqrt( Math.abs( m[ 0 ] * m[ 3 ] - m[ 1 ] * m[ 2 ] ) ) : 0 ,
      fill: attribute( rest , "fill" ) , opacity: attribute( rest , "opacity" ) === null ? 1 : Number( attribute( rest , "opacity" ) ) , text: rest } );
  }
  return out;
}

// The outline of some shapes with their lines widened: convex hull of every
// point and its 8 neighbors half a line away.
function outline( list , skip ) {
  const points = [];
  list.filter( ( s ) => !( skip && skip( s ) ) ).forEach( ( s ) => s.points.forEach( ( [ x , y ] ) => {
    const k = s.stroke / 2;
    for ( let a = 0; a < 8; a++ ) points.push( [ x + k * Math.cos( a * Math.PI / 4 ) , y + k * Math.sin( a * Math.PI / 4 ) ] );
  } ) );
  return hull( points );
}
function hull( input ) {
  const points = input.slice().sort( ( a , b ) => a[ 0 ] - b[ 0 ] || a[ 1 ] - b[ 1 ] );
  const cross = ( o , a , b ) => ( a[ 0 ] - o[ 0 ] ) * ( b[ 1 ] - o[ 1 ] ) - ( a[ 1 ] - o[ 1 ] ) * ( b[ 0 ] - o[ 0 ] );
  const build = ( list ) => {
    const out = [];
    list.forEach( ( p ) => {
      while ( out.length >= 2 && cross( out[ out.length - 2 ] , out[ out.length - 1 ] , p ) <= 0 ) out.pop();
      out.push( p );
    } );
    out.pop();
    return out;
  };
  return build( points ).concat( build( points.slice().reverse() ) );
}
function bounds( list ) {
  const xs = [];
  const ys = [];
  list.forEach( ( s ) => s.points.forEach( ( [ x , y ] ) => { xs.push( x - s.stroke / 2 , x + s.stroke / 2 ); ys.push( y - s.stroke / 2 , y + s.stroke / 2 ); } ) );
  const [ x0 , x1 , y0 , y1 ] = [ Math.min( ...xs ) , Math.max( ...xs ) , Math.min( ...ys ) , Math.max( ...ys ) ];
  return { x0 , x1 , y0 , y1 , cx: ( x0 + x1 ) / 2 , cy: ( y0 + y1 ) / 2 , w: x1 - x0 , h: y1 - y0 };
}

// Markup is well formed: tags nest, attributes are name="value", and nothing
// printed a stray undefined or NaN or an inline style (the page's
// Content-Security-Policy refuses those).
function wellFormed( markup , label ) {
  assert.strictEqual( typeof markup , "string" , label + " is not a string" );
  assert.ok( markup.length > 0 , label + " is empty" );
  assert.ok( !/undefined|NaN|Infinity|\[object|null/.test( markup.replace( /fill="none"/g , "" ).replace( /class="[^"]*"/g , "" ) ) , label + " prints undefined, NaN or null" );
  assert.ok( !/\sstyle\s*=|<style/i.test( markup ) , label + " has an inline style" );
  const stack = [];
  const pattern = /<([^>]*)>/g;
  let hit;
  let last = 0;
  while ( ( hit = pattern.exec( markup ) ) ) {
    assert.ok( !markup.slice( last , hit.index ).trim() || /^\s*$/.test( markup.slice( last , hit.index ) ) , label + " has loose text" );
    last = pattern.lastIndex;
    const inside = hit[ 1 ];
    if ( inside[ 0 ] === "/" ) { assert.strictEqual( stack.pop() , inside.slice( 1 ).trim() , label + " closes the wrong tag" ); continue; }
    const name = /^[a-zA-Z]+/.exec( inside );
    assert.ok( name , label + " has a tag with no name: " + inside );
    const rest = inside.slice( name[ 0 ].length ).replace( /\/$/ , "" );
    const left = rest.replace( /\s+[a-zA-Z-]+="[^"<>]*"/g , "" );
    assert.ok( !left.trim() , label + " has a bad attribute in <" + inside.slice( 0 , 60 ) + ">" );
    if ( !inside.endsWith( "/" ) ) stack.push( name[ 0 ] );
  }
  assert.deepStrictEqual( stack , [] , label + " leaves tags open" );
  assert.strictEqual( markup.slice( last ).trim() , "" , label + " ends in loose text" );
}

// ---- the board's geometry, as check_art.js has it ---------------------------

const half = 30 * Math.sqrt( 3 );
const corners = [ [ 0 , -60 ] , [ half , -30 ] , [ half , 30 ] , [ 0 , 60 ] , [ -half , 30 ] , [ -half , -30 ] ];
const box = ( x , y , halfX , halfY ) => [ [ x - halfX , y - halfY ] , [ x + halfX , y - halfY ] , [ x + halfX , y + halfY ] , [ x - halfX , y + halfY ] ];
const city = ( [ x , y ] ) => box( x , y , Art.cityHalf , Art.cityHalf );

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
const disc = ( r ) => Array.from( { length: 48 } , ( _ , i ) => [ Math.cos( i * Math.PI / 24 ) * r , Math.sin( i * Math.PI / 24 ) * r ] );
// How far a point is inside the hex's nearest side.
const inside = ( [ x , y ] ) => half - Math.max( Math.abs( x ) , Math.abs( x ) / 2 + Math.abs( y ) * Math.sqrt( 3 ) / 2 );

// The six sides, as a ship lies on them: where, and the turn the board gives.
const sides = corners.map( ( a , i ) => {
  const b = corners[ ( i + 1 ) % 6 ];
  return { a , b , mid: [ ( a[ 0 ] + b[ 0 ] ) / 2 , ( a[ 1 ] + b[ 1 ] ) / 2 ] , dx: b[ 0 ] - a[ 0 ] , dy: b[ 1 ] - a[ 1 ] };
} );
const turn = ( points , degrees , [ mx , my ] , lane ) => {
  const a = degrees * Math.PI / 180;
  return points.map( ( [ x , y ] ) => { const v = y + lane; return [ mx + x * Math.cos( a ) - v * Math.sin( a ) , my + x * Math.sin( a ) + v * Math.cos( a ) ]; } );
};

const cargoMixes = [ [] , [ "settler" ] , [ "crew" ] , [ "fish_haul" ] , [ "spice_sack" ] , [ "crew" , "crew" ] , [ "crew" , "spice_sack" ] , [ "spice_sack" , "crew" ] , [ "spice_sack" , "spice_sack" ] ];
// A ship's outline, whatever it carries, in its own frame.
const shipOutline = ( color ) => hull( [].concat( ...cargoMixes.map( ( mix ) => outline( shapes( E.vessel( color , mix ) ) ) ) ) );
// The footprint of every ship on every side of a hex, for each ship count and each way round.
function shipsOn( side , count , flip ) {
  const own = shipOutline( 0 );
  const degrees = E.angle( flip ? -side.dx : side.dx , flip ? -side.dy : side.dy );
  return Array.from( { length: count } , ( _ , i ) => turn( own , degrees , side.mid , E.lane( count , i ) ) );
}
const allShips = () => [].concat( ...sides.map( ( side ) => [].concat( shipsOn( side , 1 , false ) , shipsOn( side , 2 , false ) , shipsOn( side , 2 , true ) ) ) );

// ---- scenery ----------------------------------------------------------------

// What each terrain keeps clear in the middle: shapes the board lays there.
const markers = {
  shoal: () => [ [ "the die face" , box( E.shoalSpots.die.x , E.shoalSpots.die.y , E.shoalSpots.die.half , E.shoalSpots.die.half ) ] ,
    [ "the fish haul" , box( E.shoalSpots.haul.x , E.shoalSpots.haul.y , E.shoalSpots.haul.halfX , E.shoalSpots.haul.halfY ) ] ,
    [ "the pirate ship" , box( E.shoalSpots.pirate.x , E.shoalSpots.pirate.y , E.shoalSpots.pirate.halfX , E.shoalSpots.pirate.halfY ) ] ],
  spice_farm: () => [ [ "the perk marker" , disc( Art.tokenRadius + 1.4 ) ] ]
    .concat( [ [ "the crews" , outline( [].concat( ...E.crewSpots( 6 ).map( ( [ x , y ] ) => shapes( Art.at( x , y , 1 , E.crew( 0 ) ) ) ) ) , ( s ) => s.opacity < 1 ) ] ] ),
  council: () => [],
};

Object.entries( E.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
  if ( !items.length ) return;
  check( terrain + " scene " + scene + " keeps clear of what the board lays on it" , () => {
    const wrong = [];
    const spots = markers[ terrain ]();
    const ships = allShips();
    items.forEach( ( item ) => {
      const shape = E.hull( item );
      const say = `${item[ 0 ]} at ${item[ 1 ]},${item[ 2 ]}`;
      spots.forEach( ( [ what , spot ] ) => {
        const space = apart( shape , spot );
        if ( space < 0.8 ) wrong.push( `${say} is ${space.toFixed( 1 )} from ${what}` );
      } );
      corners.forEach( ( [ x , y ] ) => {
        const space = apart( shape , box( x , y , Art.cityHalf , Art.cityHalf ) );
        if ( space < 0.3 ) wrong.push( `${say} is ${space.toFixed( 1 )} from the corner ${x.toFixed( 0 )},${y}` );
      } );
      const side = Math.min( ...shape.map( inside ) ) - Art.roadHalf;
      if ( side < 0.8 ) wrong.push( `${say} is ${side.toFixed( 1 )} from a road` );
      ships.forEach( ( ship ) => {
        const space = apart( shape , ship );
        if ( space < 0.5 ) wrong.push( `${say} is ${space.toFixed( 1 )} from a ship on an edge` );
      } );
    } );
    assert.deepStrictEqual( [ ...new Set( wrong ) ] , [] );
  } );
} ) );

check( "every sprite's hull holds its drawing" , () => {
  const wrong = [];
  Object.entries( E.sprites ).forEach( ( [ name , sprite ] ) => {
    assert.ok( sprite.hull.length >= 3 , name + " hull" );
    const outer = hull( sprite.hull );
    // A drawn point may sit a little outside the hull (a rounded edge), not far.
    const away = ( p ) => Math.min( ...outer.map( ( from , i ) => {
      const to = outer[ ( i + 1 ) % outer.length ];
      const length = Math.hypot( to[ 0 ] - from[ 0 ] , to[ 1 ] - from[ 1 ] );
      return ( ( to[ 0 ] - from[ 0 ] ) * ( p[ 1 ] - from[ 1 ] ) - ( to[ 1 ] - from[ 1 ] ) * ( p[ 0 ] - from[ 0 ] ) ) / length;
    } ) );
    shapes( sprite.draw( E.view , 0 ) ).filter( ( s ) => s.opacity === 1 ).forEach( ( s ) => s.points.forEach( ( p ) => {
      if ( away( p ) < -1.5 ) wrong.push( `${name} draws ${p.map( ( v ) => v.toFixed( 1 ) )} outside its hull` );
    } ) );
  } );
  assert.deepStrictEqual( [ ...new Set( wrong ) ].slice( 0 , 6 ) , [] );
} );

check( "every scene names sprites that exist and has a ground" , () => {
  Object.entries( E.terrain ).forEach( ( [ name , kind ] ) => {
    assert.strictEqual( typeof kind.ground , "function" , name + " ground" );
    assert.ok( kind.scenes.length >= 1 , name + " scenes" );
    kind.scenes.forEach( ( items ) => items.forEach( ( [ sprite , x , y , scale ] ) => {
      assert.ok( E.view.sprites[ sprite ] , name + " uses the unknown sprite " + sprite );
      assert.ok( [ x , y , scale ].every( Number.isFinite ) , name + " has a bad number" );
    } ) );
  } );
  [ "shoal" , "spice_farm" , "council" , "hidden_north" , "hidden_south" ].forEach( ( name ) => assert.ok( E.terrain[ name ] , "missing terrain " + name ) );
  [ "sea" , "gold_field" ].forEach( ( name ) => assert.ok( !E.terrain[ name ] , name + " is not drawn here" ) );
} );

check( "the council's two docks sit on opposite sides, neither the land side" , () => {
  assert.strictEqual( E.dockSides.length , 2 );
  assert.strictEqual( ( E.dockSides[ 1 ] - E.dockSides[ 0 ] + 6 ) % 6 , 3 , "not opposite" );
  assert.ok( !E.dockSides.includes( 4 ) , "the west side faces the island" );
  const docks = E.terrain.council.scenes[ 0 ].filter( ( item ) => item[ 0 ] === "dock" );
  assert.strictEqual( docks.length , 2 );
  const found = docks.map( ( [ , x , y ] ) => {
    const direction = Math.atan2( y , x );
    const best = sides.map( ( side , i ) => [ i , Math.cos( direction - Math.atan2( side.mid[ 1 ] , side.mid[ 0 ] ) ) ] ).sort( ( p , q ) => q[ 1 ] - p[ 1 ] )[ 0 ];
    assert.ok( best[ 1 ] > 0.99 , "a dock is not on a side's middle line" );
    return best[ 0 ];
  } ).sort();
  assert.deepStrictEqual( found , E.dockSides.slice().sort() );
} );

check( "the two hidden backs differ in pattern as well as color" , () => {
  const [ north , south ] = [ "hidden_north" , "hidden_south" ].map( ( name ) => E.terrain[ name ].ground( E.view ) );
  const count = ( text , tag ) => ( text.match( new RegExp( "<" + tag + "\\b" , "g" ) ) || [] ).length;
  assert.ok( count( south , "circle" ) > 40 && count( north , "circle" ) < 5 , "south is dots, north is not" );
  assert.ok( /stroke-width="8"/.test( north ) && !/stroke-width="8"/.test( south ) , "north is stripes, south is not" );
  const base = ( markup ) => /fill="(#[0-9a-f]{6})"/i.exec( markup )[ 1 ];
  const light = ( hex ) => [ 1 , 3 , 5 ].map( ( i ) => parseInt( hex.slice( i , i + 2 ) , 16 ) ).reduce( ( s , v , j ) => s + v * [ 0.3 , 0.59 , 0.11 ][ j ] , 0 );
  assert.ok( Math.abs( light( base( north ) ) - light( base( south ) ) ) > 15 , "alike in gray" );
  assert.notStrictEqual( base( north ) , base( south ) );
} );

// ---- ships ------------------------------------------------------------------

check( "a ship stays inside the declared size, bow to +x" , () => {
  cargoMixes.forEach( ( mix ) => {
    const b = bounds( shapes( E.vessel( 0 , mix ) ) );
    assert.ok( b.x1 <= E.vesselHalf.x + 0.01 && b.x0 >= -E.vesselHalf.x - 0.01 , "length " + [ b.x0 , b.x1 ] );
    assert.ok( b.y1 <= E.vesselHalf.y + 0.01 && b.y0 >= -E.vesselHalf.y - 0.01 , "beam " + [ b.y0 , b.y1 ] );
    assert.ok( b.w > E.vesselHalf.x * 2 - 0.3 && b.h > E.vesselHalf.y * 2 - 0.3 , "smaller than declared: the room is wasted" );
  } );
} );

check( "two ships on any edge, either way round, clear each other and a city at both ends" , () => {
  const wrong = [];
  sides.forEach( ( side , i ) => [ false , true ].forEach( ( flip ) => {
    const [ one ] = shipsOn( side , 1 , flip );
    const [ left , right ] = shipsOn( side , 2 , flip );
    const between = apart( left , right );
    if ( between < 1 ) wrong.push( `side ${i}: the two ships are ${between.toFixed( 2 )} apart` );
    [ [ "one" , one ] , [ "left" , left ] , [ "right" , right ] ].forEach( ( [ who , ship ] ) => [ side.a , side.b ].forEach( ( corner ) => {
      const space = apart( ship , city( corner ) );
      if ( space < 1 ) wrong.push( `side ${i}${flip ? " reversed" : ""}: the ${who} ship is ${space.toFixed( 2 )} from the city at ${corner.map( ( v ) => v.toFixed( 0 ) )}` );
    } ) );
  } ) );
  assert.deepStrictEqual( wrong , [] );
} );

check( "the ship's turn is a road's: always within -90 to 90, and the same both ways round" , () => {
  sides.forEach( ( side ) => {
    const forward = E.angle( side.dx , side.dy );
    const back = E.angle( -side.dx , -side.dy );
    assert.ok( forward > -90 && forward <= 90 , "range" );
    assert.ok( Math.abs( forward - back ) < 1e-9 , "differs" );
  } );
  assert.deepStrictEqual( [ 1 , 2 ].map( ( n ) => E.lane( n , 0 ) ) , [ 0 , E.vesselLanes[ 2 ][ 0 ] ] );
} );

check( "a ship's two carrying spaces lie on its deck, and its cargo in them" , () => {
  const body = shapes( E.vessel( 0 , [] ) );
  const deck = hull( body.find( ( s ) => s.fill === "#000000" ).points );
  const bays = body.filter( ( s ) => s.fill === "#efe0bd" );
  assert.strictEqual( bays.length , 2 , "two bays" );
  bays.forEach( ( bay ) => bay.points.forEach( ( p ) => {
    const ok = deck.every( ( from , i ) => { const to = deck[ ( i + 1 ) % deck.length ]; return ( to[ 0 ] - from[ 0 ] ) * ( p[ 1 ] - from[ 1 ] ) - ( to[ 1 ] - from[ 1 ] ) * ( p[ 0 ] - from[ 0 ] ) >= -0.01; } );
    assert.ok( ok , "a bay corner " + p.map( ( v ) => v.toFixed( 2 ) ) + " is off the deck" );
  } ) );
  assert.ok( bays[ 1 ].points[ 0 ][ 0 ] - bays[ 0 ].points[ 1 ][ 0 ] > 0.3 , "the bays touch" );
  const span = [ bays[ 0 ].points[ 0 ][ 0 ] , bays[ 1 ].points[ 1 ][ 0 ] , bays[ 0 ].points[ 0 ][ 1 ] , bays[ 0 ].points[ 2 ][ 1 ] ];
  cargoMixes.slice( 1 ).forEach( ( mix ) => {
    const extra = shapes( E.vessel( 0 , mix ) ).slice( body.length );
    assert.ok( extra.length > 0 , mix + " shows nothing" );
    const b = bounds( extra );
    assert.ok( b.x0 >= span[ 0 ] - 0.01 && b.x1 <= span[ 1 ] + 0.01 && b.y0 >= span[ 2 ] - 0.01 && b.y1 <= span[ 3 ] + 0.01 , mix + " leaves the bays" );
    if ( mix.length === 2 ) {
      const first = bounds( shapes( E.vessel( 0 , [ mix[ 0 ] ] ) ).slice( body.length ) );
      assert.ok( first.x1 < bays[ 1 ].points[ 0 ][ 0 ] + 0.01 , "the first piece of " + mix + " is not in the first bay" );
      assert.ok( b.x1 > bays[ 1 ].points[ 0 ][ 0 ] , "the second piece of " + mix + " is not in the second bay" );
    }
    if ( mix[ 0 ] === "settler" || mix[ 0 ] === "fish_haul" ) assert.ok( b.x0 < bays[ 0 ].points[ 1 ][ 0 ] && b.x1 > bays[ 1 ].points[ 0 ][ 0 ] , mix + " does not take both" );
  } );
} );

check( "cargo that cannot be carried is left out, large pieces take both spaces" , () => {
  const sizeOf = ( cargo ) => shapes( E.vessel( 0 , cargo ) ).length;
  const empty = sizeOf( [] );
  assert.strictEqual( sizeOf( [ "bogus" ] ) , empty );
  assert.strictEqual( sizeOf( null ) , empty );
  assert.strictEqual( sizeOf( [ "settler" , "crew" ] ) , sizeOf( [ "settler" ] ) , "a settler leaves no room" );
  assert.strictEqual( sizeOf( [ "crew" , "crew" , "crew" ] ) , sizeOf( [ "crew" , "crew" ] ) , "a third crew" );
  assert.strictEqual( sizeOf( [ "crew" , "fish_haul" ] ) , sizeOf( [ "crew" ] ) , "a haul after a crew" );
} );

check( "a ship is not Art.harbor: smaller, long where it is square, the owner's hull" , () => {
  const ship = bounds( shapes( E.vessel( 0 , [] ) ) );
  const harbor = bounds( shapes( Art.harbor( "wool" ) ) );
  assert.ok( ship.w * ship.h < harbor.w * harbor.h / 4 , "too big" );
  assert.ok( ship.w / ship.h > 1.4 && harbor.w / harbor.h < 1.2 , "shape" );
  assert.ok( /seat-fill-0/.test( E.vessel( 0 , [] ) ) && !/seat-fill/.test( Art.harbor( "wool" ) ) , "color" );
  assert.notStrictEqual( E.vessel( 0 , [] ) , E.vessel( 1 , [] ) );
} );

// ---- pieces -----------------------------------------------------------------

check( "each loose piece stays inside its declared reach and fills most of it" , () => {
  const draw = { settler: E.settler( 0 ) , crew: E.crew( 0 ) , fish_haul: E.fishHaul() , spice_sack: E.spiceSack() };
  Object.entries( draw ).forEach( ( [ name , markup ] ) => {
    const b = bounds( shapes( markup ).filter( ( s ) => s.opacity === 1 ) );
    const reach = E.pieceHalf[ name ];
    assert.ok( Math.max( -b.x0 , b.x1 ) <= reach.x + 0.01 && Math.max( -b.y0 , b.y1 ) <= reach.y + 0.01 , name + " is " + [ b.x0 , b.x1 , b.y0 , b.y1 ].map( ( v ) => v.toFixed( 1 ) ) );
    assert.ok( b.w >= reach.x * 2 * 0.8 && b.h >= reach.y * 2 * 0.8 , name + " fills only " + b.w.toFixed( 1 ) + " by " + b.h.toFixed( 1 ) );
    assert.ok( Math.abs( b.cx ) < 1.1 && Math.abs( b.cy ) < 1.1 , name + " is off center " + b.cx.toFixed( 1 ) + "," + b.cy.toFixed( 1 ) );
  } );
} );

check( "the pirate ship fits its room in the middle of a sea hex and clears ships on the edges" , () => {
  const b = bounds( shapes( E.pirateShip( 0 ) ) );
  assert.ok( Math.max( -b.x0 , b.x1 ) <= E.pirateHalf.x + 0.01 && Math.max( -b.y0 , b.y1 ) <= E.pirateHalf.y + 0.01 , "reaches " + [ b.x0 , b.x1 , b.y0 , b.y1 ].map( ( v ) => v.toFixed( 1 ) ) );
  const mine = outline( shapes( E.pirateShip( 0 ) ) );
  allShips().forEach( ( ship ) => assert.ok( apart( mine , ship ) > 1 , "touches a ship on an edge" ) );
  corners.forEach( ( corner ) => assert.ok( apart( mine , city( corner ) ) > 1 , "touches a city" ) );
  const spots = E.shoalSpots;
  assert.ok( E.pirateHalf.x <= spots.pirate.halfX && E.pirateHalf.y <= spots.pirate.halfY , "bigger than the shoal's room for it" );
  assert.ok( apart( mine , box( spots.die.x , spots.die.y , spots.die.half , spots.die.half ) ) > 1 , "touches the die" );
  assert.ok( apart( mine , box( spots.haul.x , spots.haul.y , spots.haul.halfX , spots.haul.halfY ) ) > 0.5 , "touches the haul" );
} );

check( "the perk marker keeps its icon and its number apart, inside a token's room" , () => {
  Object.keys( E.icons ).filter( ( name ) => name.startsWith( "perk_" ) ).forEach( ( perk ) => [ undefined , 4 , 5 ].forEach( ( number ) => {
    const markup = E.perkMarker( perk , number );
    wellFormed( markup , "perkMarker" );
    const list = shapes( markup );
    const reach = Math.max( ...list.flatMap( ( s ) => s.points.map( ( [ x , y ] ) => Math.hypot( x , y ) + s.stroke / 2 ) ) );
    assert.ok( reach <= Art.tokenRadius + 1.4 + 0.01 , perk + " reaches " + reach.toFixed( 1 ) );
    if ( !number ) return;
    // the icon is what the first group holds, the numeral the rest
    const icon = bounds( shapes( markup.slice( markup.indexOf( "<g" ) , markup.indexOf( "</g>" ) + 4 ) ) );
    const numeral = bounds( shapes( Art.number( number , 0 , 9.800 , 8 , Art.ink ) ) );
    assert.ok( numeral.y0 - icon.y1 > 1 , perk + ": the number is " + ( numeral.y0 - icon.y1 ).toFixed( 1 ) + " from the icon" );
    assert.ok( Math.hypot( numeral.x1 , numeral.y1 ) < Art.tokenRadius - 1 , "the number leaves the disc" );
  } ) );
} );

check( "the harbor settlement stays inside a city's square and is neither a settlement nor a city" , () => {
  for ( let color = 0; color < 6; color++ ) {
    const b = bounds( shapes( E.harborSettlement( color ) ) );
    assert.ok( Math.max( -b.x0 , b.x1 , -b.y0 , b.y1 ) <= Art.cityHalf + 0.01 , "reaches " + [ b.x0 , b.x1 , b.y0 , b.y1 ].map( ( v ) => v.toFixed( 1 ) ) );
  }
  const mine = bounds( shapes( E.harborSettlement( 0 ) ) );
  const settlement = bounds( shapes( Art.settlement( 0 ) ) );
  const big = bounds( shapes( Art.city( 0 ) ) );
  assert.ok( mine.w > settlement.w + 3 , "no wider than a settlement" );
  assert.ok( mine.h < big.h - 2 , "as tall as a city: " + mine.h.toFixed( 1 ) + " against " + big.h.toFixed( 1 ) );
  assert.ok( E.harborSettlementHalf === Art.cityHalf , "declared size is the city's" );
  assert.notStrictEqual( E.harborSettlement( 0 ) , E.harborSettlement( 1 ) );
} );

check( "a road clears a harbor settlement at its end, as it does a city" , () => {
  const b = bounds( shapes( E.harborSettlement( 0 ) ) );
  [ [ 0 , 1 ] , [ Math.sqrt( 3 ) / 2 , 0.5 ] ].forEach( ( along ) => {
    const start = Art.roadStart( along , Art.cityHalf );
    const across = [ -along[ 1 ] * Art.roadHalf , along[ 0 ] * Art.roadHalf ];
    const road = [ [ start , 1 ] , [ start + 25 , 1 ] , [ start + 25 , -1 ] , [ start , -1 ] ].map( ( [ d , side ] ) => [ along[ 0 ] * d + across[ 0 ] * side , along[ 1 ] * d + across[ 1 ] * side ] );
    assert.ok( apart( road , box( b.cx , b.cy , b.w / 2 , b.h / 2 ) ) > 1 , "touches" );
  } );
} );

check( "the lair marker is as wide as a number token and shows its state" , () => {
  [ null , 2 , 3 , 4 , 5 , 6 , 8 , 9 , 10 , 11 , 12 ].forEach( ( number ) => {
    const b = bounds( shapes( E.lairMarker( number ) ) );
    const reach = Math.max( ...shapes( E.lairMarker( number ) ).flatMap( ( s ) => s.points.map( ( [ x , y ] ) => Math.hypot( x , y ) + s.stroke / 2 ) ) );
    assert.ok( reach <= Art.tokenRadius + 1.4 + 0.01 , number + " reaches " + reach.toFixed( 1 ) );
    assert.ok( b.w >= Art.tokenRadius * 2 , "smaller than a token" );
  } );
  [ 2 , 6 , 8 , 10 , 12 ].forEach( ( number ) => {
    const numeral = shapes( E.lairMarker( number ) ).filter( ( s ) => s.points.length > 10 && s.fill && !/^#2f2438|^none$/.test( s.fill ) ).length;
    assert.ok( numeral > shapes( E.lairMarker( null ) ).filter( ( s ) => s.points.length > 10 && s.fill && !/^#2f2438|^none$/.test( s.fill ) ).length - 4 , "no numeral" );
  } );
  assert.notStrictEqual( E.lairMarker( null ) , E.lairMarker( 5 ) , "unknown looks like a number" );
  assert.notStrictEqual( E.lairMarker( 5 ) , E.lairMarker( 9 ) );
} );

check( "crews on a lair or farm are counted by what shows, stay apart and clear everything" , () => {
  const one = shapes( E.crew( 0 ) ).length;
  const lairShapes = ( crews ) => shapes( E.lair( 5 , crews ) ).length;
  [ 0 , 1 , 2 , 3 ].forEach( ( n ) => assert.strictEqual( lairShapes( [ 0 , 1 , 2 ].slice( 0 , n ) ) - lairShapes( [] ) , n * one , n + " crews" ) );
  assert.strictEqual( lairShapes( [ 0 , 1 , 2 , 3 , 4 ] ) , lairShapes( [ 0 , 1 , 2 ] ) , "room for only 3" );
  assert.strictEqual( shapes( E.crewRowOf( [ 0 , 1 , 2 , 3 , 4 , 5 , 0 ] ) ).length , 6 * one , "room for only 6" );
  assert.strictEqual( E.crewRowOf( [] ).length , 0 );
  [ 3 , 6 ].forEach( ( n ) => {
    const crews = E.crewSpots( n ).map( ( [ x , y ] ) => outline( shapes( Art.at( x , y , 1 , E.crew( 0 ) ) ) , ( s ) => s.opacity < 1 ) );
    crews.forEach( ( crew , i ) => {
      crews.slice( i + 1 ).forEach( ( other ) => assert.ok( apart( crew , other ) > 0.4 , "two crews touch" ) );
      assert.ok( apart( crew , disc( Art.tokenRadius + 1.4 ) ) > 0.8 , "a crew touches the marker" );
      corners.forEach( ( corner ) => assert.ok( apart( crew , city( corner ) ) > 0.3 , "a crew touches a city" ) );
      crew.forEach( ( p ) => assert.ok( inside( p ) - Art.roadHalf > 0.8 , "a crew stands on a road" ) );
      allShips().forEach( ( ship ) => assert.ok( apart( crew , ship ) > 0.5 , `a crew of ${n} at ${i} touches a ship on an edge: ${apart( crew , ship ).toFixed( 2 )}` ) );
    } );
  } );
  assert.strictEqual( E.crewSpots( 0 ).length , 0 );
  assert.strictEqual( E.crewSpots( 9 ).length , 6 );
  assert.strictEqual( E.crewSpots( 3 ).reduce( ( sum , [ x ] ) => sum + x , 0 ) , 0 , "not centered" );
} );

// ---- icons ------------------------------------------------------------------

const wanted = [ "harbor_settlement" , "vessel" , "settler" , "crew" , "fish_haul" , "spice_sack" , "pirate_ship" , "mission_lairs" , "mission_fish" , "mission_spices" ,
  "bonus_lairs" , "bonus_fish" , "bonus_spices" , "perk_swift" , "perk_pirate" , "perk_fast_gold" ];
check( "every icon the spec needs is there, and gold is not drawn here" , () => {
  assert.deepStrictEqual( Object.keys( E.icons ).sort() , wanted.slice().sort() );
  assert.ok( !Object.keys( E.icons ).some( ( name ) => /gold$|coin/.test( name.replace( "perk_fast_gold" , "" ) ) ) );
} );

Object.keys( E.icons ).forEach( ( name ) => check( "icon " + name + " is centered and its longer side is 46" , () => {
  const painted = E.paint( E.icons[ name ] );
  wellFormed( painted , name );
  const b = bounds( shapes( painted ) );
  assert.ok( Math.abs( b.cx ) < 0.5 && Math.abs( b.cy ) < 0.5 , "middle at " + b.cx.toFixed( 2 ) + "," + b.cy.toFixed( 2 ) );
  assert.ok( Math.abs( Math.max( b.w , b.h ) - 46 ) < 0.5 , "longer side " + Math.max( b.w , b.h ).toFixed( 2 ) );
  assert.ok( Math.abs( b.x0 ) <= 25 && Math.abs( b.x1 ) <= 25 && Math.abs( b.y0 ) <= 25 && Math.abs( b.y1 ) <= 25 , "outside the 50 square" );
  E.icons[ name ].shapes.forEach( ( [ , color , part ] ) => {
    if ( color ) assert.ok( E.view.palette[ color ] , "no color " + color );
    assert.ok( [ undefined , "shade" , "light" , "line" , "edge" , "shine" ].includes( part ) , "part " + part );
  } );
} ) );

check( "the colors Art lacks are added without changing Art" , () => {
  const own = Object.keys( E.palette );
  assert.ok( own.length > 0 );
  own.forEach( ( color ) => assert.ok( !( color in Art.palette ) , color + " is already Art's" ) );
  assert.strictEqual( E.view.palette.wood , Art.palette.wood );
  assert.ok( !( "vessel" in Art.icons ) && !( "shoal" in Art.terrain ) && !( "fish" in Art.sprites ) , "Art was touched" );
} );

// ---- every function, every input --------------------------------------------

check( "every function gives well-formed markup for all inputs" , () => {
  const colors = [ 0 , 1 , 2 , 3 , 4 , 5 , 9 ];
  const cargos = cargoMixes.concat( [ null , undefined , "crew" , [ "bogus" ] , [ "crew" , "bogus" ] , [ "settler" , "crew" , "spice_sack" ] , [ "fish_haul" , "fish_haul" ] , [ undefined , null ] , {} ] );
  const crewLists = [ undefined , null , [] , [ 0 ] , [ 0 , 1 , 2 ] , [ 0 , 1 , 2 , 3 , 4 , 5 , 5 ] , [ null , 1 ] , "no" ];
  colors.forEach( ( color ) => {
    cargos.forEach( ( cargo ) => wellFormed( E.vessel( color , cargo ) , "vessel" ) );
    wellFormed( E.pirateShip( color ) , "pirateShip" );
    wellFormed( E.harborSettlement( color ) , "harborSettlement" );
    wellFormed( E.settler( color ) , "settler" );
    wellFormed( E.crew( color ) , "crew" );
  } );
  wellFormed( E.fishHaul() , "fishHaul" );
  wellFormed( E.spiceSack() , "spiceSack" );
  [ null , undefined , 2 , 3 , 4 , 5 , 6 , 8 , 9 , 10 , 11 , 12 ].forEach( ( number ) => {
    wellFormed( E.lairMarker( number ) , "lairMarker" );
    crewLists.forEach( ( crews ) => wellFormed( E.lair( number , crews ) , "lair" ) );
  } );
  crewLists.forEach( ( crews ) => { if ( Array.isArray( crews ) && crews.filter( ( c ) => c !== null ).length ) wellFormed( E.crewRowOf( crews ) , "crewRowOf" ); } );
  Object.entries( E.terrain ).forEach( ( [ name , kind ] ) => {
    wellFormed( kind.ground( E.view ) , name + " ground" );
    for ( let scene = 0; scene < kind.scenes.length + 2; scene++ ) [ false , true ].forEach( ( robbed ) => wellFormed( E.tile( name , scene , robbed ) , name + " tile" ) );
    assert.strictEqual( E.scenes( name ) , kind.scenes.length );
  } );
  Object.entries( E.sprites ).forEach( ( [ name , sprite ] ) => [ 0 , 1 , undefined ].forEach( ( tone ) => wellFormed( sprite.draw( E.view , tone ) , "sprite " + name ) ) );
  Object.keys( E.icons ).forEach( ( name ) => {
    made.length = 0;
    const element = E.icon( name );
    wellFormed( element.innerHTML , "icon " + name );
    assert.strictEqual( element.attrs.viewBox , "-26 -26 52 52" );
  } );
  [ "harbor_settlement" , "vessel" , "pirate_ship" , "settler" , "crew" , "fish_haul" , "spice_sack" ].forEach( ( name ) => [ 0 , 1 , 5 ].forEach( ( color ) => {
    wellFormed( E.piece( name , color ).innerHTML , "piece " + name );
  } ) );
  made.length = 0;
  const defs = E.defs();
  wellFormed( defs.innerHTML , "defs" );
  assert.ok( [ "shoal" , "spice_farm" , "council" , "hidden_north" , "hidden_south" ].every( ( name ) => defs.innerHTML.includes( `id="art-${name}-0"` ) ) , "defs lacks a tile" );
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
