#!/usr/bin/env node
// Checks the Traders & Barbarians card pictures in art_traders_cards.js
// without a browser: every expected key has an icon and there are no extras,
// every color name exists, every part name is one paint() knows, and each
// drawing, once moved and scaled, is centered in the 50 square and has its
// longer side at 46 like the icons in art.js. Each drawing is measured from
// its path data, sampling curves and arcs. Run on its own:
// node scripts/check_art_traders_cards.js [ art.js [ art_traders_cards.js ] ]
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const folder = path.join( __dirname , ".." , "static" , "js" );
const artFile = process.argv[ 2 ] || path.join( folder , "art.js" );
const cardsFile = process.argv[ 3 ] || path.join( folder , "art_traders_cards.js" );

const expected = [
  // Event cards (T-4.3) and their back.
  "robber_attacks" , "epidemic" , "earthquake" , "good_neighbors" , "tournament" , "trade_advantage" , "calm_seas" ,
  "robber_flees" , "helpful_neighbor" , "conflict" , "plentiful_year" , "a_beautiful_day" , "new_year" , "event_back" ,
  // Raider scenario cards (T-10.4) and their back.
  "capture" , "knighthood" , "swift_knight" , "treason_attack" , "raider_back" ,
  // Wagon scenario cards (T-11.8) and their back.
  "wagon_knight" , "wagon_road_building" , "swift_journey" , "wagon_victory_point" , "wagon_back" ,
  // Tokens and tiles.
  "gold" , "trade_token" , "harbor_award" , "richest" , "poorest" , "boot" , "prisoner" ,
  "fish_1" , "fish_2" , "fish_3" , "fish_back" ,
  // Wagon commodities (T-11.2).
  "cargo_tools" , "cargo_sand" , "cargo_marble" , "cargo_glass" ,
];

const page = {};
vm.createContext( page );
vm.runInContext( fs.readFileSync( artFile , "utf8" ) + "\nglobalThis.Art = Art;" , page );
// Only needed to load the pictures, which may name Art.icons to reuse one.
vm.runInContext( fs.readFileSync( cardsFile , "utf8" ) + "\nglobalThis.ArtTradersCards = ArtTradersCards;" , page );
const { Art , ArtTradersCards } = page;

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

// ---- measuring a drawing from its path data --------------------------------

const arity = { M: 2 , L: 2 , H: 1 , V: 1 , C: 6 , S: 4 , Q: 4 , T: 2 , A: 7 , Z: 0 };

// Points along a path: its corners, and many along each curve and arc.
function points( d ) {
  const out = [];
  const tokens = d.match( /[a-zA-Z]|-?\d*\.?\d+(?:e-?\d+)?/g ) || [];
  let [ x , y , startX , startY ] = [ 0 , 0 , 0 , 0 ];
  let [ lastX , lastY ] = [ null , null ];
  let [ command , i ] = [ "" , 0 ];
  const take = ( n ) => { const values = tokens.slice( i , i + n ).map( Number ); assert.ok( values.length === n && values.every( Number.isFinite ) , "bad path " + d ); i += n; return values; };
  const push = ( px , py ) => out.push( [ px , py ] );
  const steps = 24;
  while ( i < tokens.length ) {
    if ( /[a-zA-Z]/.test( tokens[ i ] ) ) command = tokens[ i++ ];
    else if ( command === "M" ) command = "L";
    else if ( command === "m" ) command = "l";
    const kind = command.toUpperCase();
    assert.ok( kind in arity , "unknown command " + command + " in " + d );
    const rel = command !== kind;
    const [ ox , oy ] = rel ? [ x , y ] : [ 0 , 0 ];
    const bezier = ( ...p ) => {
      const n = p.length / 2;
      for ( let s = 1; s <= steps; s++ ) {
        const t = s / steps;
        let q = p.map( ( v , k ) => v );
        const pts = [ [ x , y ] ];
        for ( let k = 0; k < n; k++ ) pts.push( [ p[ 2 * k ] , p[ 2 * k + 1 ] ] );
        let level = pts;
        while ( level.length > 1 ) level = level.slice( 1 ).map( ( b , k ) => [ level[ k ][ 0 ] * ( 1 - t ) + b[ 0 ] * t , level[ k ][ 1 ] * ( 1 - t ) + b[ 1 ] * t ] );
        push( level[ 0 ][ 0 ] , level[ 0 ][ 1 ] );
      }
      [ x , y ] = [ p[ p.length - 2 ] , p[ p.length - 1 ] ];
    };
    switch ( kind ) {
      case "M": { const [ a , b ] = take( 2 ); [ x , y ] = [ a + ox , b + oy ]; [ startX , startY ] = [ x , y ]; push( x , y ); lastX = null; break; }
      case "L": { const [ a , b ] = take( 2 ); [ x , y ] = [ a + ox , b + oy ]; push( x , y ); lastX = null; break; }
      case "H": { const [ a ] = take( 1 ); x = a + ox; push( x , y ); lastX = null; break; }
      case "V": { const [ b ] = take( 1 ); y = b + oy; push( x , y ); lastX = null; break; }
      case "Z": [ x , y ] = [ startX , startY ]; lastX = null; break;
      case "Q": { const [ a , b , c , e ] = take( 4 ); bezier( a + ox , b + oy , c + ox , e + oy ); [ lastX , lastY ] = [ a + ox , b + oy ]; break; }
      case "T": { const [ c , e ] = take( 2 ); const cx = lastX === null ? x : 2 * x - lastX; const cy = lastX === null ? y : 2 * y - lastY; bezier( cx , cy , c + ox , e + oy ); [ lastX , lastY ] = [ cx , cy ]; break; }
      case "C": { const [ a , b , c , e , f , g ] = take( 6 ); bezier( a + ox , b + oy , c + ox , e + oy , f + ox , g + oy ); lastX = null; break; }
      case "S": { const [ c , e , f , g ] = take( 4 ); bezier( x , y , c + ox , e + oy , f + ox , g + oy ); lastX = null; break; }
      case "A": {
        const [ rx0 , ry0 , rot , large , sweep , a , b ] = take( 7 );
        const [ x2 , y2 ] = [ a + ox , b + oy ];
        arc( x , y , rx0 , ry0 , rot , large , sweep , x2 , y2 ).forEach( ( [ px , py ] ) => push( px , py ) );
        [ x , y ] = [ x2 , y2 ]; lastX = null;
        break;
      }
    }
  }
  return out;
}

// SVG endpoint arc to points (the standard center parameterization).
function arc( x1 , y1 , rx , ry , degrees , large , sweep , x2 , y2 ) {
  if ( rx === 0 || ry === 0 || ( x1 === x2 && y1 === y2 ) ) return [ [ x2 , y2 ] ];
  rx = Math.abs( rx ); ry = Math.abs( ry );
  const phi = degrees * Math.PI / 180;
  const [ c , s ] = [ Math.cos( phi ) , Math.sin( phi ) ];
  const [ dx , dy ] = [ ( x1 - x2 ) / 2 , ( y1 - y2 ) / 2 ];
  const [ px , py ] = [ c * dx + s * dy , -s * dx + c * dy ];
  const grow = px * px / ( rx * rx ) + py * py / ( ry * ry );
  if ( grow > 1 ) { rx *= Math.sqrt( grow ); ry *= Math.sqrt( grow ); }
  const numerator = rx * rx * ry * ry - rx * rx * py * py - ry * ry * px * px;
  const denominator = rx * rx * py * py + ry * ry * px * px;
  const factor = ( large === sweep ? -1 : 1 ) * Math.sqrt( Math.max( 0 , numerator / denominator ) );
  const [ cxp , cyp ] = [ factor * rx * py / ry , -factor * ry * px / rx ];
  const [ cx , cy ] = [ c * cxp - s * cyp + ( x1 + x2 ) / 2 , s * cxp + c * cyp + ( y1 + y2 ) / 2 ];
  const angle = ( ux , uy , vx , vy ) => Math.atan2( ux * vy - uy * vx , ux * vx + uy * vy );
  const start = angle( 1 , 0 , ( px - cxp ) / rx , ( py - cyp ) / ry );
  let delta = angle( ( px - cxp ) / rx , ( py - cyp ) / ry , ( -px - cxp ) / rx , ( -py - cyp ) / ry );
  if ( !sweep && delta > 0 ) delta -= 2 * Math.PI;
  if ( sweep && delta < 0 ) delta += 2 * Math.PI;
  const out = [];
  for ( let k = 1; k <= 48; k++ ) {
    const t = start + delta * k / 48;
    out.push( [ c * rx * Math.cos( t ) - s * ry * Math.sin( t ) + cx , s * rx * Math.cos( t ) + c * ry * Math.sin( t ) + cy ] );
  }
  return out;
}

// What a picture covers in the 50 square after its move and scale.
function measure( icon ) {
  const all = icon.shapes.flatMap( ( [ d ] ) => points( d ) );
  const [ xs , ys ] = [ all.map( ( p ) => p[ 0 ] ) , all.map( ( p ) => p[ 1 ] ) ];
  const [ x0 , x1 , y0 , y1 ] = [ Math.min( ...xs ) , Math.max( ...xs ) , Math.min( ...ys ) , Math.max( ...ys ) ];
  const [ mx , my ] = icon.move;
  return { centerX: icon.scale * ( ( x0 + x1 ) / 2 + mx ) , centerY: icon.scale * ( ( y0 + y1 ) / 2 + my ) , longer: icon.scale * Math.max( x1 - x0 , y1 - y0 ) };
}

// ---- the checks -----------------------------------------------------------------

const palette = Object.assign( {} , Art.palette , ArtTradersCards.palette );
// The parts Art.paint( ) has a case for; a part it does not know falls to a plain fill.
const parts = [ "" , ...( Art.paint.toString().match( /case "[a-z]+"/g ) || [] ).map( ( c ) => c.slice( 6 , -1 ) ) ];
const painted = ( ArtTradersCards.paint || Art.paint ).bind( ArtTradersCards.paint ? ArtTradersCards : Art );

function fits( name , icon , tolerance ) {
  const m = measure( icon );
  const wrong = [];
  if ( Math.abs( m.centerX ) > tolerance ) wrong.push( "centered " + m.centerX.toFixed( 2 ) + " off across" );
  if ( Math.abs( m.centerY ) > tolerance ) wrong.push( "centered " + m.centerY.toFixed( 2 ) + " off down" );
  if ( Math.abs( m.longer - 46 ) > tolerance ) wrong.push( "longer side " + m.longer.toFixed( 2 ) );
  return wrong;
}

check( "the measuring agrees with the icons in art.js" , () => {
  // Strokes and shading are not part of the path data, so allow what they add.
  const wrong = Object.entries( Art.icons ).flatMap( ( [ name , icon ] ) => fits( name , icon , 1.5 ).map( ( w ) => name + " " + w ) );
  assert.deepStrictEqual( wrong , [] );
} );

const icons = ArtTradersCards.icons;
check( "every expected key has an icon and there are no extras" , () => {
  const have = Object.keys( icons );
  assert.deepStrictEqual( expected.filter( ( k ) => !have.includes( k ) ) , [] , "missing" );
  assert.deepStrictEqual( have.filter( ( k ) => !expected.includes( k ) ) , [] , "extra" );
} );

check( "every icon has a move, a scale and shapes" , () => {
  const wrong = Object.entries( icons ).filter( ( [ , icon ] ) => !( Array.isArray( icon.move ) && icon.move.length === 2 && icon.move.every( Number.isFinite ) && icon.scale > 0 && Array.isArray( icon.shapes ) && icon.shapes.length > 0 ) );
  assert.deepStrictEqual( wrong.map( ( [ k ] ) => k ) , [] );
} );

check( "every color name exists" , () => {
  const wrong = [];
  Object.entries( icons ).forEach( ( [ name , icon ] ) => icon.shapes.forEach( ( [ , color , part ] , i ) => {
    // shade, light and shine ignore the color; the other parts need one.
    if ( [ "shade" , "light" , "shine" ].includes( part || "" ) ) return;
    if ( !( color in palette ) ) wrong.push( name + " shape " + i + ": " + color );
  } ) );
  assert.deepStrictEqual( wrong , [] );
} );

check( "every part name is one paint() knows" , () => {
  const wrong = [];
  Object.entries( icons ).forEach( ( [ name , icon ] ) => icon.shapes.forEach( ( [ , , part ] , i ) => {
    if ( !parts.includes( part || "" ) ) wrong.push( name + " shape " + i + ": " + part );
  } ) );
  assert.deepStrictEqual( wrong , [] );
} );

check( "every icon paints, with attributes only" , () => {
  const wrong = Object.entries( icons ).filter( ( [ , icon ] ) => { const svg = painted( icon ); return /style=|undefined|NaN/.test( svg ) || !svg.includes( "<path" ); } );
  assert.deepStrictEqual( wrong.map( ( [ k ] ) => k ) , [] );
} );

check( "every drawing is centered within 1 and has a longer side of 46 within 1" , () => {
  const wrong = Object.entries( icons ).flatMap( ( [ name , icon ] ) => fits( name , icon , 1 ).map( ( w ) => name + " " + w ) );
  assert.deepStrictEqual( wrong , [] );
} );

if ( process.env.MEASURE ) Object.entries( icons ).forEach( ( [ name , icon ] ) => console.log( name , JSON.stringify( measure( icon ) ) ) );
module.exports = { measure , points };
process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
