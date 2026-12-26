#!/usr/bin/env node
// Checks the table layout rules in static/js/layout.js without a browser:
// every preset cleans to itself with each panel and piece in exactly one
// zone, the placement rules hold, an older layout starts over, and item
// settings keep only known, non-default values. Run on its own:
// node scripts/check_layout.js
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const source = fs.readFileSync( path.join( __dirname , ".." , "static" , "js" , "layout.js" ) , "utf8" );
const page = { I18n: { get: ( key ) => key } , Nav: { current: () => "games" , wide: { matches: true } } };
vm.createContext( page );
vm.runInContext( source + "\nglobalThis.Layout = Layout;" , page );
const Layout = page.Layout;
const plain = ( value ) => JSON.parse( JSON.stringify( value ) );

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

const everyKey = Layout.panelNames.slice().sort();
const placed = ( layout ) => Layout.zoneNames.flatMap( ( zone ) => layout.zones[ zone ].panels ).sort();

Layout.presetNames.forEach( ( name ) => {
  check( "preset " + name + " places everything once" , () => {
    const layout = Layout.normalize( Layout.preset( name ) );
    assert.deepStrictEqual( placed( layout ) , everyKey );
    assert.strictEqual( layout.v , 4 );
    assert.strictEqual( layout.preset , name );
  } );
  check( "preset " + name + " is already clean" , () => {
    const once = Layout.normalize( Layout.preset( name ) );
    assert.deepStrictEqual( plain( Layout.normalize( once ) ) , plain( once ) );
    Layout.zoneNames.forEach( ( zone ) => once.zones[ zone ].panels.forEach( ( key ) => {
      assert.ok( Layout.allowed( key , zone ) , key + " may not be in " + zone );
    } ) );
  } );
} );

check( "there are eighteen board slots: three along the top and bottom, two columns of three down each side" , () => {
  const slots = Layout.zoneNames.filter( ( zone ) => Layout.isBoard( zone ) );
  assert.strictEqual( slots.length , 18 );
  assert.strictEqual( Object.keys( Layout.slots ).length , 18 );
  [ "top" , "bottom" ].forEach( ( edge ) => assert.strictEqual( Layout.slotsOn( edge ).length , 3 ) );
  [ "left" , "right" ].forEach( ( edge ) => {
    assert.strictEqual( Layout.slotsOn( edge ).length , 6 );
    assert.strictEqual( Layout.slotsOn( edge ).filter( ( slot ) => slot.includes( "_inner_" ) ).length , 3 );
  } );
} );

check( "autoplay is hidden unless a layout places it" , () => {
  Layout.presetNames.forEach( ( name ) => assert.ok( Layout.normalize( Layout.preset( name ) ).zones.hidden.panels.includes( "autoplay" ) , name ) );
  // Saved before the piece existed.
  const old = plain( Layout.preset( "standard" ) );
  old.custom = true;
  old.zones.hidden.panels = [];
  assert.ok( Layout.normalize( old ).zones.hidden.panels.includes( "autoplay" ) );
  // Added back by the person: it stays.
  old.zones.board_left_top.panels.push( "autoplay" );
  const layout = Layout.normalize( old );
  assert.ok( layout.zones.board_left_top.panels.includes( "autoplay" ) );
  assert.ok( !layout.zones.hidden.panels.includes( "autoplay" ) );
} );

check( "every piece's usual slot is a board slot" , () => {
  Layout.panelNames.filter( ( key ) => Layout.isPiece( key ) ).forEach( ( key ) => {
    assert.ok( Layout.isBoard( Layout.panels[ key ].slot ) , key );
  } );
} );

check( "panels never go in the navbar, options is never hidden" , () => {
  Layout.panelNames.filter( ( key ) => !Layout.isPiece( key ) ).forEach( ( key ) => {
    Layout.barZones.forEach( ( zone ) => assert.ok( !Layout.allowed( key , zone ) , key + " in " + zone ) );
  } );
  assert.ok( !Layout.allowed( "options" , "hidden" ) );
  assert.ok( Layout.allowed( "chat" , "hidden" ) );
  assert.ok( Layout.allowed( "roll" , "bar_left" ) );
} );

check( "a layout from before v4 starts over from the default preset" , () => {
  const old = { v: 3 , preset: "overlay" , zones: { board_left: { panels: [ "options" ] } } , resizable: true };
  const layout = Layout.normalize( old );
  assert.strictEqual( layout.preset , "standard" );
  assert.strictEqual( layout.resizable , false );
  assert.deepStrictEqual( placed( layout ) , everyKey );
} );

check( "a bad flow falls back to the slot's own" , () => {
  const raw = Layout.preset( "classic" );
  raw.zones.board_left_top.flow = "diagonal";
  raw.zones.board_top_left.flow = "column-reverse";
  const layout = Layout.normalize( raw );
  assert.strictEqual( layout.zones.board_left_top.flow , "column" );
  assert.strictEqual( layout.zones.board_top_left.flow , "column-reverse" );
  assert.strictEqual( layout.zones.left.flow , undefined );
} );

check( "item settings keep only known, non-default values" , () => {
  const raw = Layout.preset( "classic" );
  raw.items = {
    chat: { open: "drawer" , side: "left" , dir: "auto" , orient: "row" , color: "red" },
    log: { open: "sideways" },
    hand: { orient: "column" , open: "modal" , align: "end" },
    cards: { align: "sideways" },
    guide: { open: "card" , side: "top" },
    nobody: { open: "modal" },
  };
  const layout = Layout.normalize( raw );
  assert.deepStrictEqual( plain( layout.items ) , {
    chat: { open: "drawer" , side: "left" },
    hand: { orient: "column" , align: "end" },
    guide: { side: "top" },
  } );
  Layout.state = layout;
  assert.deepStrictEqual( plain( Layout.item( "chat" ) ) , { open: "drawer" , side: "left" , dir: "auto" , orient: "auto" , align: "auto" } );
  assert.strictEqual( Layout.item( "guide" ).open , "drawer" );
  assert.strictEqual( Layout.item( "players" ).open , "card" );
} );

check( "auto align pulls toward the zone's edge, a set one wins" , () => {
  const layout = Layout.normalize( Layout.preset( "classic" ) );
  Layout.state = layout;
  const at = ( zone ) => {
    Object.keys( layout.zones ).forEach( ( each ) => {
      layout.zones[ each ].panels = layout.zones[ each ].panels.filter( ( key ) => key !== "builds" );
    } );
    layout.zones[ zone ].panels.push( "builds" );
    return Layout.alignOf( "builds" );
  };
  assert.strictEqual( at( "board_right_middle" ) , "end" );
  assert.strictEqual( at( "board_left_top" ) , "start" );
  assert.strictEqual( at( "board_left_inner_top" ) , "start" );
  assert.strictEqual( at( "board_right_inner_bottom" ) , "end" );
  assert.strictEqual( at( "board_bottom_center" ) , "center" );
  assert.strictEqual( at( "board_top_right" ) , "end" );
  assert.strictEqual( at( "bar_right" ) , "end" );
  assert.strictEqual( at( "bar_center" ) , "center" );
  assert.strictEqual( at( "left" ) , "start" );
  assert.strictEqual( at( "right" ) , "end" );
  layout.items = { builds: { align: "start" } };
  assert.strictEqual( Layout.alignOf( "builds" ) , "start" );
} );

check( "tooltips default on and stay off once turned off" , () => {
  assert.strictEqual( Layout.normalize( Layout.preset( "classic" ) ).tooltips , true );
  const raw = Object.assign( Layout.preset( "classic" ) , { tooltips: false } );
  assert.strictEqual( Layout.normalize( raw ).tooltips , false );
} );

check( "a saved layout and a share keep their items and flows" , () => {
  const raw = Layout.preset( "two_sided" );
  raw.items = { players: { open: "modal" } };
  raw.zones.board_bottom_center.flow = "column";
  const core = Layout.core( Layout.clean( raw ) );
  assert.deepStrictEqual( plain( core.items ) , { players: { open: "modal" } } );
  assert.strictEqual( core.zones.board_bottom_center.flow , "column" );
  assert.strictEqual( core.v , 4 );
} );

check( "no layout yet is the standard preset, its flows and sticks kept" , () => {
  const layout = Layout.normalize( null );
  assert.strictEqual( layout.preset , "standard" );
  assert.strictEqual( JSON.stringify( layout.zones.board_left_top.panels ) , JSON.stringify( [ "actions" , "roll" , "end_turn" , "hand" ] ) );
  assert.strictEqual( JSON.stringify( layout.zones.board_left_inner_top.panels ) , JSON.stringify( [ "dice" ] ) );
  assert.strictEqual( layout.zones.board_left_middle.flow , "column-reverse" );
  assert.strictEqual( layout.zones.board_left_middle.stick , "top" );
  assert.strictEqual( JSON.stringify( layout.zones.right.panels ) , JSON.stringify( [ "players" , "chat" , "log" , "options" ] ) );
  assert.deepStrictEqual( placed( layout ) , everyKey );
} );

if ( failures > 0 ) {
  console.log( failures + " failed" );
  process.exit( 1 );
}
console.log( "all passed" );
