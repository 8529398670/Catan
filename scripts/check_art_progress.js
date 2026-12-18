#!/usr/bin/env node
// Checks the progress card pictures in static/js/art_progress.js without a
// browser: one icon for every progress card kind and none extra, every color
// and part name known, and every drawing centered, with a longer side of 46,
// once its move and scale are applied. The size is worked out from the path
// data itself, sampling curves and arcs, and run over the existing Art.icons
// first so the measuring is proved before it judges anything new. Run on its
// own, optionally with the folder holding art.js and art_progress.js, or the
// two file paths:
// node scripts/check_art_progress.js [ art.js [ art_progress.js ] ]
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const folder = path.join( __dirname , ".." , "static" , "js" );
const artPath = process.argv[ 2 ] || path.join( folder , "art.js" );
const progressPath = process.argv[ 3 ] || path.join( folder , "art_progress.js" );
const page = {};
vm.createContext( page );
vm.runInContext( fs.readFileSync( artPath , "utf8" ) + "\nglobalThis.Art = Art;" , page );
vm.runInContext( fs.readFileSync( progressPath , "utf8" ) + "\nglobalThis.ArtProgress = ArtProgress;" , page );
const Art = page.Art;
const ArtProgress = page.ArtProgress;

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

// Every progress card kind of docs/spec/03-cities-and-knights.md C-11. Road
// Building is the base game's picture, so it is drawn in Art.icons.
const kinds = [
  "alchemy" , "crane" , "engineering" , "invention" , "irrigation" , "medicine" , "mining" , "road_building" , "smithing" , "printing" ,
  "commercial_harbor" , "guild_dues" , "merchant" , "merchant_fleet" , "resource_monopoly" , "trade_monopoly" ,
  "constitution" , "diplomacy" , "encouragement" , "espionage" , "intrigue" , "sabotage" , "taxation" , "treason_progress" , "wedding" ,
];
const shared = [ "road_building" ];
// The parts Art.paint knows: nothing for a filled shape, then these.
const parts = [ "" , "shade" , "light" , "shine" , "line" , "edge" ];
// A line is drawn this wide in Art.paint, round capped.
const lineWidth = 1.8;

// ---- measuring ---------------------------------------------------------------

const counts = { M: 2 , L: 2 , H: 1 , V: 1 , C: 6 , S: 4 , Q: 4 , T: 2 , A: 7 , Z: 0 };

function tokens( d ) {
  const out = [];
  const pattern = /([a-zA-Z])|(-?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?)/g;
  let match;
  while ( ( match = pattern.exec( d ) ) ) out.push( match[ 1 ] || Number( match[ 2 ] ) );
  return out;
}

// The arc flags may be written with no space after them ( "0 1 0 -5 -15" is
// fine, "01" is not used here), so plain numbers are enough.
function arcPoints( [ x0 , y0 ] , rx , ry , turn , large , sweep , x1 , y1 ) {
  if ( rx === 0 || ry === 0 ) return [ [ x1 , y1 ] ];
  rx = Math.abs( rx );
  ry = Math.abs( ry );
  const phi = turn * Math.PI / 180;
  const [ c , s ] = [ Math.cos( phi ) , Math.sin( phi ) ];
  const dx = ( x0 - x1 ) / 2;
  const dy = ( y0 - y1 ) / 2;
  const xp = c * dx + s * dy;
  const yp = -s * dx + c * dy;
  const grow = xp * xp / ( rx * rx ) + yp * yp / ( ry * ry );
  if ( grow > 1 ) {
    rx *= Math.sqrt( grow );
    ry *= Math.sqrt( grow );
  }
  const top = rx * rx * ry * ry - rx * rx * yp * yp - ry * ry * xp * xp;
  const bottom = rx * rx * yp * yp + ry * ry * xp * xp;
  const factor = ( large === sweep ? -1 : 1 ) * Math.sqrt( Math.max( 0 , top / bottom ) );
  const cxp = factor * rx * yp / ry;
  const cyp = -factor * ry * xp / rx;
  const cx = c * cxp - s * cyp + ( x0 + x1 ) / 2;
  const cy = s * cxp + c * cyp + ( y0 + y1 ) / 2;
  const angle = ( ux , uy , vx , vy ) => Math.atan2( ux * vy - uy * vx , ux * vx + uy * vy );
  const start = angle( 1 , 0 , ( xp - cxp ) / rx , ( yp - cyp ) / ry );
  let sweepBy = angle( ( xp - cxp ) / rx , ( yp - cyp ) / ry , ( -xp - cxp ) / rx , ( -yp - cyp ) / ry );
  if ( !sweep && sweepBy > 0 ) sweepBy -= 2 * Math.PI;
  if ( sweep && sweepBy < 0 ) sweepBy += 2 * Math.PI;
  const points = [];
  for ( let i = 1 ; i <= 64 ; i++ ) {
    const t = start + sweepBy * i / 64;
    points.push( [ cx + rx * Math.cos( t ) * c - ry * Math.sin( t ) * s , cy + rx * Math.cos( t ) * s + ry * Math.sin( t ) * c ] );
  }
  return points;
}

// Every point along a path: corners, and 64 steps along each curve and arc.
function samples( d ) {
  const list = tokens( d );
  const points = [];
  let [ x , y ] = [ 0 , 0 ];
  let [ startX , startY ] = [ 0 , 0 ];
  let control = null;
  let command = null;
  let i = 0;
  const take = ( n ) => list.slice( i , i += n );
  const curve = ( from , ...rest ) => {
    const all = [ from , ...rest ];
    const n = all.length - 1;
    for ( let k = 1 ; k <= 64 ; k++ ) {
      const t = k / 64;
      // de Casteljau
      let level = all.slice();
      while ( level.length > 1 ) level = level.slice( 1 ).map( ( p , j ) => [ level[ j ][ 0 ] + ( p[ 0 ] - level[ j ][ 0 ] ) * t , level[ j ][ 1 ] + ( p[ 1 ] - level[ j ][ 1 ] ) * t ] );
      points.push( level[ 0 ] );
    }
    return n;
  };
  while ( i < list.length ) {
    if ( typeof list[ i ] === "string" ) command = list[ i++ ];
    else if ( command === "M" ) command = "L";
    else if ( command === "m" ) command = "l";
    const upper = command.toUpperCase();
    const relative = command !== upper;
    if ( !( upper in counts ) ) throw new Error( "unknown path command " + command );
    const args = take( counts[ upper ] );
    if ( args.length !== counts[ upper ] || args.some( ( a ) => typeof a !== "number" ) ) throw new Error( "bad arguments for " + command + " in " + d );
    const [ ox , oy ] = relative ? [ x , y ] : [ 0 , 0 ];
    let next = control;
    switch ( upper ) {
      case "M": [ x , y ] = [ ox + args[ 0 ] , oy + args[ 1 ] ]; [ startX , startY ] = [ x , y ]; points.push( [ x , y ] ); next = null; break;
      case "L": [ x , y ] = [ ox + args[ 0 ] , oy + args[ 1 ] ]; points.push( [ x , y ] ); next = null; break;
      case "H": x = ( relative ? x : 0 ) + args[ 0 ]; points.push( [ x , y ] ); next = null; break;
      case "V": y = ( relative ? y : 0 ) + args[ 0 ]; points.push( [ x , y ] ); next = null; break;
      case "Q": { const c1 = [ ox + args[ 0 ] , oy + args[ 1 ] ]; const e = [ ox + args[ 2 ] , oy + args[ 3 ] ]; curve( [ x , y ] , c1 , e ); [ x , y ] = e; next = c1; break; }
      case "T": { const c1 = control ? [ 2 * x - control[ 0 ] , 2 * y - control[ 1 ] ] : [ x , y ]; const e = [ ox + args[ 0 ] , oy + args[ 1 ] ]; curve( [ x , y ] , c1 , e ); [ x , y ] = e; next = c1; break; }
      case "C": { const c1 = [ ox + args[ 0 ] , oy + args[ 1 ] ]; const c2 = [ ox + args[ 2 ] , oy + args[ 3 ] ]; const e = [ ox + args[ 4 ] , oy + args[ 5 ] ]; curve( [ x , y ] , c1 , c2 , e ); [ x , y ] = e; next = c2; break; }
      case "S": { const c1 = control ? [ 2 * x - control[ 0 ] , 2 * y - control[ 1 ] ] : [ x , y ]; const c2 = [ ox + args[ 0 ] , oy + args[ 1 ] ]; const e = [ ox + args[ 2 ] , oy + args[ 3 ] ]; curve( [ x , y ] , c1 , c2 , e ); [ x , y ] = e; next = c2; break; }
      case "A": { const e = [ ox + args[ 5 ] , oy + args[ 6 ] ]; points.push( ...arcPoints( [ x , y ] , args[ 0 ] , args[ 1 ] , args[ 2 ] , args[ 3 ] , args[ 4 ] , e[ 0 ] , e[ 1 ] ) ); [ x , y ] = e; next = null; break; }
      case "Z": [ x , y ] = [ startX , startY ]; next = null; break;
    }
    control = next;
    if ( upper === "Z" && i < list.length && typeof list[ i ] === "number" ) throw new Error( "numbers after Z in " + d );
  }
  return points;
}

// The box a drawing fills once Art.paint has moved and scaled it, with the
// line strokes counted at their drawn width.
function measure( icon ) {
  let [ minX , minY , maxX , maxY ] = [ Infinity , Infinity , -Infinity , -Infinity ];
  icon.shapes.forEach( ( [ d , , part ] ) => {
    const reach = part === "line" || part === "shine" ? ( part === "line" ? lineWidth : 1.6 ) / 2 : 0;
    samples( d ).forEach( ( [ x , y ] ) => {
      minX = Math.min( minX , x - reach );
      maxX = Math.max( maxX , x + reach );
      minY = Math.min( minY , y - reach );
      maxY = Math.max( maxY , y + reach );
    } );
  } );
  const [ mx , my ] = icon.move;
  const s = icon.scale;
  return { centerX: ( ( minX + maxX ) / 2 + mx ) * s , centerY: ( ( minY + maxY ) / 2 + my ) * s , width: ( maxX - minX ) * s , height: ( maxY - minY ) * s };
}

function fits( name , icon ) {
  const box = measure( icon );
  const longer = Math.max( box.width , box.height );
  const off = `centered at ${box.centerX.toFixed( 2 )},${box.centerY.toFixed( 2 )}, longer side ${longer.toFixed( 2 )}`;
  assert.ok( Math.abs( box.centerX ) <= 1 && Math.abs( box.centerY ) <= 1 , name + " is " + off );
  assert.ok( Math.abs( longer - 46 ) <= 1 , name + " is " + off );
}

// ---- checks ------------------------------------------------------------------

const known = Object.assign( {} , Art.palette , ArtProgress.palette || {} );
const icons = ArtProgress.icons;

check( "the measuring agrees with the existing icons in Art.icons" , () => {
  const wrong = [];
  Object.entries( Art.icons ).forEach( ( [ name , icon ] ) => {
    try { fits( name , icon ); } catch ( error ) { wrong.push( error.message ); }
  } );
  assert.deepStrictEqual( wrong , [] );
} );

check( "there is a picture for every progress card and no extra" , () => {
  const have = Object.keys( icons ).concat( shared.filter( ( name ) => Art.icons[ name ] ) );
  assert.deepStrictEqual( kinds.filter( ( name ) => !have.includes( name ) ) , [] , "missing" );
  assert.deepStrictEqual( have.filter( ( name ) => !kinds.includes( name ) ) , [] , "extra" );
  assert.deepStrictEqual( shared.filter( ( name ) => icons[ name ] ) , [] , "drawn twice" );
  assert.deepStrictEqual( Object.keys( icons ).filter( ( name ) => Art.icons[ name ] ) , [] , "clashes with Art.icons" );
} );

check( "every shape is a path, a known color and a known part" , () => {
  const wrong = [];
  Object.entries( icons ).forEach( ( [ name , icon ] ) => {
    assert.ok( Array.isArray( icon.move ) && icon.move.length === 2 && typeof icon.scale === "number" , name + " needs move and scale" );
    icon.shapes.forEach( ( [ d , color , part ] , i ) => {
      const where = `${name} shape ${i}`;
      if ( typeof d !== "string" ) wrong.push( where + " has no path" );
      if ( !parts.includes( part || "" ) ) wrong.push( `${where} has the unknown part "${part}"` );
      if ( [ "shade" , "light" , "shine" ].includes( part ) ) { if ( color ) wrong.push( where + " names a color it does not use" ); }
      else if ( !known[ color ] ) wrong.push( `${where} has the unknown color "${color}"` );
      else if ( !/^#[0-9a-f]{6}$/i.test( known[ color ] ) ) wrong.push( `${where}: ${color} is not a six digit color` );
    } );
  } );
  assert.deepStrictEqual( wrong , [] );
} );

check( "paths parse and use only attributes, no inline style" , () => {
  Object.entries( icons ).forEach( ( [ name , icon ] ) => {
    icon.shapes.forEach( ( [ d ] ) => samples( d ) );
    const markup = ArtProgress.paint ? ArtProgress.paint( icon ) : Art.paint( icon );
    assert.ok( !/style=/.test( markup ) , name + " has an inline style" );
  } );
} );

check( "every picture is centered and its longer side is 46" , () => {
  const wrong = [];
  Object.entries( icons ).forEach( ( [ name , icon ] ) => {
    try { fits( name , icon ); } catch ( error ) { wrong.push( error.message ); }
  } );
  assert.deepStrictEqual( wrong , [] );
} );

process.exitCode = failures ? 1 : 0;
console.log( failures ? failures + " failed" : "all good" );
