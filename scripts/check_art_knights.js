#!/usr/bin/env node
// Checks the pictures in static/js/art_knights.js without a browser: a knight, a
// wall on a city and a metropolis on a city stay inside cityHalf; the merchant
// fits its box and the box clears the number token, all six cities, all six
// road strips and the bandit's box; the icons sit centered in their 50 square;
// and every function gives well-formed markup, with no inline styles, for every
// input it takes. Sizes come from the drawings' own path data (every control
// point, and the stroke width on top), not from constants typed here.
// Run on its own: node scripts/check_art_knights.js [art.js] [art_knights.js]
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const artFile = process.argv[ 2 ] || path.join( __dirname , ".." , "static" , "js" , "art.js" );
const knightsFile = process.argv[ 3 ] || path.join( __dirname , ".." , "static" , "js" , "art_knights.js" );

// Art.svg and Art.group make elements; this only needs them to hold attributes.
const page = {
  document: { createElementNS: () => ( { attributes: {} , setAttribute( name , value ) { this.attributes[ name ] = value; } , innerHTML: "" } ) },
};
vm.createContext( page );
vm.runInContext( fs.readFileSync( artFile , "utf8" ) + "\nglobalThis.Art = Art;" , page );
vm.runInContext( fs.readFileSync( knightsFile , "utf8" ) + "\nglobalThis.ArtKnights = ArtKnights;" , page );
const { Art , ArtKnights } = page;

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

// ---- reading a drawing's geometry -------------------------------------------

// The points a path's data reaches: every end point and control point (a
// curve stays inside the hull of those), and samples round each arc.
function pathPoints( d ) {
  const points = [];
  const tokens = d.match( /[a-zA-Z]|-?\d*\.?\d+(?:e-?\d+)?/g ) || [];
  let i = 0;
  let x = 0;
  let y = 0;
  let startX = 0;
  let startY = 0;
  let command = "";
  const num = () => {
    const value = Number( tokens[ i++ ] );
    if ( Number.isNaN( value ) ) throw new Error( "bad path data: " + d );
    return value;
  };
  const add = ( px , py ) => { points.push( [ px , py ] ); };
  while ( i < tokens.length ) {
    if ( /[a-zA-Z]/.test( tokens[ i ] ) ) command = tokens[ i++ ];
    const rel = command === command.toLowerCase();
    const [ ox , oy ] = rel ? [ x , y ] : [ 0 , 0 ];
    switch ( command.toUpperCase() ) {
      case "M": x = ox + num(); y = oy + num(); startX = x; startY = y; add( x , y ); command = rel ? "l" : "L"; break;
      case "L": case "T": x = ox + num(); y = oy + num(); add( x , y ); break;
      case "H": x = ox + num(); add( x , y ); break;
      case "V": y = oy + num(); add( x , y ); break;
      case "Q": case "S": { const a = ox + num(); const b = oy + num(); add( a , b ); x = ox + num(); y = oy + num(); add( x , y ); break; }
      case "C": { for ( let k = 0; k < 2; k++ ) add( ox + num() , oy + num() ); x = ox + num(); y = oy + num(); add( x , y ); break; }
      case "A": {
        const [ rx , ry , turn , large , sweep ] = [ num() , num() , num() , num() , num() ];
        const nx = ox + num();
        const ny = oy + num();
        arcPoints( x , y , rx , ry , turn , large , sweep , nx , ny ).forEach( ( [ a , b ] ) => add( a , b ) );
        x = nx; y = ny; add( x , y );
        break;
      }
      case "Z": x = startX; y = startY; command = "M"; break;
      default: throw new Error( "path command " + command );
    }
  }
  return points;
}

// Points along an SVG elliptical arc (the spec's center parameterization).
function arcPoints( x1 , y1 , rx , ry , turn , large , sweep , x2 , y2 ) {
  if ( rx === 0 || ry === 0 ) return [];
  rx = Math.abs( rx ); ry = Math.abs( ry );
  const phi = turn * Math.PI / 180;
  const [ c , s ] = [ Math.cos( phi ) , Math.sin( phi ) ];
  const dx = ( x1 - x2 ) / 2;
  const dy = ( y1 - y2 ) / 2;
  const x1p = c * dx + s * dy;
  const y1p = -s * dx + c * dy;
  const scale = x1p * x1p / ( rx * rx ) + y1p * y1p / ( ry * ry );
  if ( scale > 1 ) { rx *= Math.sqrt( scale ); ry *= Math.sqrt( scale ); }
  const top = rx * rx * ry * ry - rx * rx * y1p * y1p - ry * ry * x1p * x1p;
  const bottom = rx * rx * y1p * y1p + ry * ry * x1p * x1p;
  const factor = ( large === sweep ? -1 : 1 ) * Math.sqrt( Math.max( 0 , top / bottom ) );
  const cxp = factor * rx * y1p / ry;
  const cyp = -factor * ry * x1p / rx;
  const cx = c * cxp - s * cyp + ( x1 + x2 ) / 2;
  const cy = s * cxp + c * cyp + ( y1 + y2 ) / 2;
  const angle = ( ux , uy , vx , vy ) => Math.atan2( ux * vy - uy * vx , ux * vx + uy * vy );
  const start = angle( 1 , 0 , ( x1p - cxp ) / rx , ( y1p - cyp ) / ry );
  let sweepBy = angle( ( x1p - cxp ) / rx , ( y1p - cyp ) / ry , ( -x1p - cxp ) / rx , ( -y1p - cyp ) / ry );
  if ( !sweep && sweepBy > 0 ) sweepBy -= 2 * Math.PI;
  if ( sweep && sweepBy < 0 ) sweepBy += 2 * Math.PI;
  return Array.from( { length: 33 } , ( _ , k ) => {
    const t = start + sweepBy * k / 32;
    return [ c * rx * Math.cos( t ) - s * ry * Math.sin( t ) + cx , s * rx * Math.cos( t ) + c * ry * Math.sin( t ) + cy ];
  } );
}

// Every shape in some markup, its points moved by the groups' translate and
// scale, and how far its stroke reaches beyond them.
function shapes( markup ) {
  const found = [];
  const stack = [ [ 1 , 0 , 0 ] ];
  const attr = ( tag , name ) => { const m = tag.match( new RegExp( "(?:^|\\s)" + name + '="([^"]*)"' ) ); return m ? m[ 1 ] : null; };
  for ( const match of markup.matchAll( /<(\/?)(\w+)([^>]*?)(\/?)>/g ) ) {
    const [ , closing , name , rest , selfClosing ] = match;
    if ( closing ) { stack.pop(); continue; }
    const [ k , tx , ty ] = stack[ stack.length - 1 ];
    if ( name === "g" ) {
      const t = attr( rest , "transform" );
      let next = [ k , tx , ty ];
      // transforms apply right to left, so read them left to right and move
      // the origin and the scale on as each comes
      for ( const part of ( t || "" ).matchAll( /(translate|scale)\(\s*(-?[\d.]+)(?:[ ,]+(-?[\d.]+))?\s*\)/g ) ) {
        if ( part[ 1 ] === "translate" ) next = [ next[ 0 ] , next[ 1 ] + next[ 0 ] * Number( part[ 2 ] ) , next[ 2 ] + next[ 0 ] * Number( part[ 3 ] ) ];
        else next = [ next[ 0 ] * Number( part[ 2 ] ) , next[ 1 ] , next[ 2 ] ];
      }
      assert.ok( !t || !/(rotate|matrix|skew)/.test( t ) , "unsupported transform " + t );
      stack.push( next );
      continue;
    }
    if ( !selfClosing ) stack.push( stack[ stack.length - 1 ] );
    const n = ( v ) => Number( attr( rest , v ) );
    let points;
    if ( name === "path" ) points = pathPoints( attr( rest , "d" ) );
    else if ( name === "circle" ) points = box( n( "cx" ) , n( "cy" ) , n( "r" ) , n( "r" ) );
    else if ( name === "ellipse" ) points = box( n( "cx" ) , n( "cy" ) , n( "rx" ) , n( "ry" ) );
    else if ( name === "rect" ) points = box( n( "x" ) + n( "width" ) / 2 , n( "y" ) + n( "height" ) / 2 , n( "width" ) / 2 , n( "height" ) / 2 );
    else continue;
    const stroke = attr( rest , "stroke" );
    const width = stroke && stroke !== "none" ? Number( attr( rest , "stroke-width" ) || 1 ) : 0;
    found.push( { name , points: points.map( ( [ px , py ] ) => [ tx + k * px , ty + k * py ] ) , reach: width / 2 * Math.abs( k ) , d: attr( rest , "d" ) , fill: attr( rest , "fill" ) , cls: attr( rest , "class" ) } );
  }
  return found;
}

// The box round a drawing, strokes included.
function extent( markup ) {
  const list = shapes( markup );
  assert.ok( list.length , "nothing drawn" );
  const edges = { left: Infinity , right: -Infinity , top: Infinity , bottom: -Infinity };
  list.forEach( ( { points , reach } ) => points.forEach( ( [ x , y ] ) => {
    edges.left = Math.min( edges.left , x - reach ); edges.right = Math.max( edges.right , x + reach );
    edges.top = Math.min( edges.top , y - reach ); edges.bottom = Math.max( edges.bottom , y + reach );
  } ) );
  return edges;
}

// Markup that is well formed: tags open and close in order, attributes are
// quoted, no number is NaN, and nothing the page's Content-Security-Policy
// would refuse (a style attribute or a style or script element).
function wellFormed( markup ) {
  assert.strictEqual( typeof markup , "string" );
  assert.ok( markup.length > 0 , "empty" );
  assert.ok( !/NaN|undefined|null|\[object|Infinity/.test( markup ) , "a bad value in the markup" );
  assert.ok( !/\sstyle\s*=|<style|<script|\son\w+\s*=/i.test( markup ) , "an inline style or script" );
  const open = [];
  for ( const match of markup.matchAll( /<(\/?)([A-Za-z][\w-]*)((?:\s+[\w:-]+="[^"<>]*")*)\s*(\/?)>/g ) ) {
    const [ , closing , name , , selfClosing ] = match;
    if ( selfClosing ) continue;
    if ( closing ) assert.strictEqual( open.pop() , name , "unbalanced </" + name + ">" );
    else open.push( name );
  }
  assert.deepStrictEqual( open , [] , "unclosed tags" );
  assert.strictEqual( markup.replace( /<(\/?)([A-Za-z][\w-]*)((?:\s+[\w:-]+="[^"<>]*")*)\s*(\/?)>/g , "" ).trim() , "" , "stray text or a broken tag" );
}

const inside = ( edges , halfX , halfY , slack ) => [ edges.left >= -halfX - slack , edges.right <= halfX + slack , edges.top >= -halfY - slack , edges.bottom <= halfY + slack ].every( Boolean );
const say = ( e ) => `${e.left.toFixed( 2 )}..${e.right.toFixed( 2 )} x ${e.top.toFixed( 2 )}..${e.bottom.toFixed( 2 )}`;
const seats = [ 0 , 1 , 2 , 3 , 4 , 5 ];
const tracks = [ "science" , "trade" , "politics" ];
const shapeKey = ( markup ) => shapes( markup ).map( ( s ) => s.name + ( s.d || s.points.join( "," ) ) ).sort().join( "|" );

// ---- the merchant -------------------------------------------------------------

check( "the merchant's box clears the token, six cities, six road strips and the bandit's box" , () => {
  const { x , y , halfX , halfY } = ArtKnights.merchantBox;
  const spot = box( x , y , halfX , halfY );
  assert.strictEqual( x , 0 );
  assert.ok( apart( spot , disc ) > 0.8 , "token " + apart( spot , disc ).toFixed( 2 ) );
  corners.forEach( ( corner ) => {
    const space = apart( spot , box( corner[ 0 ] , corner[ 1 ] , Art.cityHalf , Art.cityHalf ) );
    assert.ok( space > 0.3 , "corner " + corner.map( ( v ) => v.toFixed( 0 ) ) + ": " + space.toFixed( 2 ) );
  } );
  corners.forEach( ( a , i ) => {
    const b = corners[ ( i + 1 ) % 6 ];
    const length = Math.hypot( b[ 0 ] - a[ 0 ] , b[ 1 ] - a[ 1 ] );
    const across = [ -( b[ 1 ] - a[ 1 ] ) / length * Art.roadHalf , ( b[ 0 ] - a[ 0 ] ) / length * Art.roadHalf ];
    const strip = [ [ a[ 0 ] + across[ 0 ] , a[ 1 ] + across[ 1 ] ] , [ b[ 0 ] + across[ 0 ] , b[ 1 ] + across[ 1 ] ] , [ b[ 0 ] - across[ 0 ] , b[ 1 ] - across[ 1 ] ] , [ a[ 0 ] - across[ 0 ] , a[ 1 ] - across[ 1 ] ] ];
    const space = apart( spot , strip );
    assert.ok( space > 0.8 , "side " + i + ": " + space.toFixed( 2 ) );
  } );
  const rb = Art.robberBox;
  const bandit = apart( spot , box( rb.x , rb.y , rb.halfX , rb.halfY ) );
  assert.ok( bandit > 0.8 , "bandit " + bandit.toFixed( 2 ) );
  // the same size as the bandit's box
  assert.strictEqual( halfX , rb.halfX );
  assert.ok( Math.abs( halfY - rb.halfY ) <= 1 );
} );

check( "the merchant is drawn inside its box" , () => {
  const { halfX , halfY } = ArtKnights.merchantBox;
  const edges = extent( ArtKnights.merchant() );
  assert.ok( inside( edges , halfX , halfY , 0 ) , say( edges ) + " is outside " + halfX + " x " + halfY );
  assert.ok( edges.right - edges.left > halfX * 2 - 4 && edges.bottom - edges.top > halfY * 2 - 4 , "too small to read: " + say( edges ) );
} );

check( "every scene's sprites clear the merchant, once those under it are left out" , () => {
  Object.entries( Art.terrain ).forEach( ( [ terrain , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
    const left = ArtKnights.tileItems( terrain , scene , false , true );
    const spot = box( ArtKnights.merchantBox.x , ArtKnights.merchantBox.y , ArtKnights.merchantBox.halfX , ArtKnights.merchantBox.halfY );
    left.forEach( ( item ) => assert.ok( apart( Art.hull( item ) , spot ) > 0 , terrain + " " + scene + ": " + item[ 0 ] + " is under the merchant" ) );
    assert.ok( items.length - left.length <= 3 , terrain + " " + scene + " loses " + ( items.length - left.length ) + " sprites" );
  } ) );
} );

// ---- knights, walls, metropolises -----------------------------------------------

check( "a knight stays inside cityHalf, in every seat, level and state" , () => {
  seats.forEach( ( color ) => [ 1 , 2 , 3 ].forEach( ( level ) => [ true , false ].forEach( ( active ) => {
    const edges = extent( ArtKnights.knight( color , level , active ) );
    assert.ok( inside( edges , Art.cityHalf , Art.cityHalf , 0 ) , `seat ${color} level ${level} ${active ? "active" : "inactive"}: ${say( edges )}` );
  } ) ) );
} );

check( "knights differ by shape: level from level, and active from inactive" , () => {
  const key = ( level , active ) => shapeKey( ArtKnights.knight( 0 , level , active ) );
  const list = [ [ 1 , true ] , [ 2 , true ] , [ 3 , true ] , [ 1 , false ] , [ 2 , false ] , [ 3 , false ] ];
  list.forEach( ( a , i ) => list.slice( i + 1 ).forEach( ( b ) => {
    const [ ka , kb ] = [ key( ...a ) , key( ...b ) ].map( ( k ) => new Set( k.split( "|" ) ) );
    const only = [ ...ka ].filter( ( s ) => !kb.has( s ) ).length + [ ...kb ].filter( ( s ) => !ka.has( s ) ).length;
    assert.ok( only >= 4 , `${a} and ${b} share all but ${only} shapes` );
  } ) );
  // the extent grows with the level: a taller helm, a bigger shield
  const top = ( level ) => extent( ArtKnights.knight( 0 , level , true ) ).top;
  assert.ok( top( 3 ) < top( 2 ) && top( 2 ) < top( 1 ) + 0.01 , "level 3 is not taller than 2, and 2 than 1" );
} );

check( "an inactive knight's z is clear of everything else, at every level" , () => {
  seats.forEach( ( color ) => [ 1 , 2 , 3 ].forEach( ( level ) => {
    const list = shapes( ArtKnights.knight( color , level , false ) );
    const z = list[ list.length - 1 ];
    assert.ok( z.d && z.fill === "none" && z.points.length === 4 , "the last shape is not the z" );
    const [ zx , zy ] = [ 0 , 1 ].map( ( k ) => [ Math.min( ...z.points.map( ( p ) => p[ k ] ) ) - z.reach , Math.max( ...z.points.map( ( p ) => p[ k ] ) ) + z.reach ] );
    list.slice( 0 , -1 ).forEach( ( other ) => {
      const [ ox , oy ] = [ 0 , 1 ].map( ( k ) => [ Math.min( ...other.points.map( ( p ) => p[ k ] ) ) - other.reach , Math.max( ...other.points.map( ( p ) => p[ k ] ) ) + other.reach ] );
      const clear = ox[ 1 ] < zx[ 0 ] - 0.5 || ox[ 0 ] > zx[ 1 ] + 0.5 || oy[ 1 ] < zy[ 0 ] - 0.5 || oy[ 0 ] > zy[ 1 ] + 0.5;
      assert.ok( clear , `level ${level}: the z touches a ${other.name} at ${ox.map( ( v ) => v.toFixed( 1 ) )} x ${oy.map( ( v ) => v.toFixed( 1 ) )}` );
    } );
  } ) );
} );

check( "a knight is in the seat's color and only that" , () => {
  seats.forEach( ( color ) => [ 1 , 2 , 3 ].forEach( ( level ) => [ true , false ].forEach( ( active ) => {
    const markup = ArtKnights.knight( color , level , active );
    assert.ok( markup.includes( `seat-fill-${color}` ) , "no seat color" );
    assert.ok( !new RegExp( "seat-fill-(?!" + color + "\\b)" ).test( markup ) , "another seat's color" );
  } ) ) );
} );

check( "a wall, alone and on a city, stays inside cityHalf" , () => {
  seats.forEach( ( color ) => {
    const alone = extent( ArtKnights.wall( color ) );
    assert.ok( inside( alone , Art.cityHalf , Art.cityHalf , 0 ) , "alone " + say( alone ) );
    const both = extent( Art.city( color ) + ArtKnights.wall( color ) );
    assert.ok( inside( both , Art.cityHalf , Art.cityHalf , 0 ) , "with the city " + say( both ) );
    assert.ok( ArtKnights.wall( color ).includes( `seat-fill-${color}` ) );
    assert.strictEqual( ArtKnights.walled( color ) , Art.city( color ) + ArtKnights.wall( color ) );
  } );
} );

check( "a metropolis on a city stays inside cityHalf, and the three differ by shape and color" , () => {
  tracks.forEach( ( track ) => {
    const both = extent( Art.city( 0 ) + ArtKnights.metropolis( track ) );
    assert.ok( inside( both , Art.cityHalf , Art.cityHalf , 0 ) , track + " " + say( both ) );
    const walled = extent( Art.city( 0 ) + ArtKnights.metropolis( track ) + ArtKnights.wall( 0 ) );
    assert.ok( inside( walled , Art.cityHalf , Art.cityHalf , 0 ) , track + " with a wall " + say( walled ) );
    const plaque = extent( ArtKnights.metropolis( track ) );
    assert.ok( plaque.right - plaque.left >= 11 , track + " is only " + ( plaque.right - plaque.left ).toFixed( 1 ) + " wide" );
  } );
  tracks.forEach( ( a , i ) => tracks.slice( i + 1 ).forEach( ( b ) => {
    const [ ka , kb ] = [ a , b ].map( ( t ) => ArtKnights.metropolis( t ).match( /<path d="[^"]*"/g )[ 0 ] );
    assert.notStrictEqual( ka , kb , a + " and " + b + " have one outline" );
    assert.notStrictEqual( shapeKey( ArtKnights.metropolis( a ) ) , shapeKey( ArtKnights.metropolis( b ) ) );
  } ) );
} );

// ---- the barbarians and the event die ---------------------------------------------

check( "the ship stays inside raidShipHalf" , () => {
  const edges = extent( ArtKnights.raidShip() );
  const { x , y } = ArtKnights.raidShipHalf;
  assert.ok( inside( edges , x , y , 0 ) , say( edges ) + " is outside " + x + " x " + y );
  assert.ok( edges.right - edges.left > x * 2 - 8 , "too small: " + say( edges ) );
} );

check( "an event die face fits Art.die's 36 square, like it, and the gates differ by shape" , () => {
  const faces = [ "ship" , "science" , "trade" , "politics" ];
  faces.forEach( ( face ) => {
    const markup = ArtKnights.eventDieBody( face );
    const edges = extent( markup );
    assert.ok( inside( edges , 18 , 18 , 0 ) , face + " " + say( edges ) );
    assert.ok( edges.left <= -17 && edges.right >= 17 , face + " is not a whole die" );
    const element = ArtKnights.eventDie( face );
    assert.strictEqual( element.attributes.viewBox , "-18 -18 36 36" );
    assert.strictEqual( element.attributes.class , "die-face" );
    assert.strictEqual( element.innerHTML , markup );
  } );
  const gates = tracks.map( ( t ) => new Set( shapeKey( ArtKnights.eventDieBody( t ) ).split( "|" ) ) );
  gates.forEach( ( a , i ) => gates.slice( i + 1 ).forEach( ( b ) => {
    const only = [ ...a ].filter( ( s ) => !b.has( s ) ).length;
    assert.ok( only >= 4 , "two gates share all but " + only + " shapes" );
  } ) );
} );

// ---- icons ----------------------------------------------------------------------

check( "every icon is centered in its 50 square with its longer side near 46, and uses known colors" , () => {
  Object.entries( ArtKnights.icons ).forEach( ( [ name , icon ] ) => {
    const markup = ArtKnights.paint( icon );
    const edges = extent( markup );
    const [ cx , cy ] = [ ( edges.left + edges.right ) / 2 , ( edges.top + edges.bottom ) / 2 ];
    assert.ok( Math.abs( cx ) <= 1 && Math.abs( cy ) <= 1 , `${name} is centered at ${cx.toFixed( 2 )},${cy.toFixed( 2 )}` );
    const longer = Math.max( edges.right - edges.left , edges.bottom - edges.top );
    assert.ok( longer >= 44 && longer <= 47 , `${name}'s longer side is ${longer.toFixed( 1 )}` );
    assert.ok( inside( edges , 25 , 25 , 0 ) , `${name} leaves the 50 square: ${say( edges )}` );
    icon.shapes.forEach( ( [ , color , part ] ) => {
      if ( part === "shade" || part === "light" || part === "shine" ) return;
      assert.ok( ArtKnights.palette[ color ] || Art.palette[ color ] , `${name} uses the unknown color ${color}` );
    } );
  } );
} );

check( "ArtKnights.palette does not shadow a color of Art.palette" , () => {
  Object.keys( ArtKnights.palette ).forEach( ( color ) => assert.ok( !( color in Art.palette ) , color + " is in both" ) );
} );

// ---- well-formed markup for every input ---------------------------------------

check( "every function gives well-formed markup for every input" , () => {
  seats.forEach( ( color ) => {
    [ 1 , 2 , 3 ].forEach( ( level ) => [ true , false ].forEach( ( active ) => wellFormed( ArtKnights.knight( color , level , active ) ) ) );
    wellFormed( ArtKnights.wall( color ) );
    wellFormed( ArtKnights.walled( color ) );
  } );
  wellFormed( ArtKnights.knight( "red" , 2 , true ) );
  tracks.forEach( ( track ) => {
    wellFormed( ArtKnights.metropolis( track ) );
    wellFormed( ArtKnights.cardBack( track ) );
    wellFormed( ArtKnights.eventDieBody( track ) );
    wellFormed( ArtKnights.icon( track ).innerHTML );
  } );
  wellFormed( ArtKnights.eventDieBody( "ship" ) );
  wellFormed( ArtKnights.merchant() );
  wellFormed( ArtKnights.raidShip() );
  Object.keys( ArtKnights.icons ).forEach( ( name ) => wellFormed( ArtKnights.paint( ArtKnights.icons[ name ] ) ) );
  [ "paper" , "cloth" , "coin" ].forEach( ( name ) => wellFormed( ArtKnights.icon( name ).innerHTML ) );
  Object.keys( Art.terrain ).forEach( ( terrain ) => Art.terrain[ terrain ].scenes.forEach( ( items , scene ) => [ true , false ].forEach( ( robbed ) => wellFormed( ArtKnights.tile( terrain , scene , robbed , true ) ) ) ) );
} );

check( "a wrong argument is refused, not drawn" , () => {
  assert.throws( () => ArtKnights.knight( 0 , 4 , true ) );
  assert.throws( () => ArtKnights.knight( 0 , 0 , true ) );
  assert.throws( () => ArtKnights.knight( '0" onload="x' , 1 , true ) );
  assert.throws( () => ArtKnights.wall( "a b" ) );
  assert.throws( () => ArtKnights.metropolis( "wood" ) );
  assert.throws( () => ArtKnights.cardBack( "war" ) );
  assert.throws( () => ArtKnights.eventDie( "seven" ) );
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
