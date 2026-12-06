// Where the table screen's panels and pieces sit, per person (js/play.js
// starts it).
//
// A panel is one of the big things: players, chat, log and options. A piece
// is one of the table's small controls, each movable on its own: status (the
// status line), dice, trade (an open offer), actions (discard and steal),
// roll, end_turn, hand, builds, trade_button and cards. Each lives in a zone:
//
//   left, right   asides beside the board (an offcanvas below lg)
//   bottom        a strip under the board
//   board_*       floating over the board, in one of its slots: top_left,
//                 top_center, top_right, left (the dock's main column),
//                 left_2 (the column beside it), left_foot (under both),
//                 right, bottom_left, bottom (bottom center) and
//                 bottom_right (see slotHosts)
//   bar_left, bar_center, bar_right
//                 the navbar's #play-tools, at its left, center or right
//   hidden        out of the way (options never goes here, so the way back to
//                 this screen's settings is always there)
//
// In a side or bottom zone the pieces flow in a row above the panels, which
// show as tabs or as a stack. Over the board a panel is a button that opens
// it as a floating card (see float), so a layout needs no side zone at all.
// Panels never go in the navbar.
// Each piece has a usual board slot (its slot below), where it goes in the
// presets and where a bulky piece in the navbar floats on a narrow screen.
//
// The layout is one JSON object, kept in the account (POST /api/account/layout,
// read back in /api/me as game_layout) and cached in localStorage:
//
//   { "v": 3, "preset": "classic", "custom": false,
//     "zones": { "left":       { "mode": "tabs", "width": 288, "panels": [] },
//                "right":      { "mode": "tabs", "width": 288, "panels": [ "players" , "chat" , "log" , "options" ] },
//                "bottom":     { "mode": "tabs", "height": 220, "panels": [] },
//                "board_top_left": { "panels": [ "status" ] }, ...one per board slot...
//                "bar_left":   { "panels": [] },
//                "bar_center": { "panels": [] },
//                "bar_right":  { "panels": [] },
//                "hidden":     { "panels": [] } },
//     "autohide": false, "side_hidden": false, "resizable": false,
//     "saved": [ { "id": "k3x9", "name": "My phone", "layout": { ...the same, without saved... } } ],
//     "from": "k3x9" }
//
// mode is "tabs" (one panel at a time) or "stack" (every panel at once, each
// folding). resizable lets the zone edges be dragged outside customizing.
// saved holds the person's named layouts; from names the one in use (null:
// a preset). A layout travels in a share link as #share=<id> (saved on the
// server, see shareParts) or #layout=<base64url JSON> (see shareLink), and
// LayoutPage opens both. normalize() cleans anything it is given.
//
// Every change the person makes goes through change(), which records it with
// Undo, so Ctrl+Z puts a moved panel back. save() caches each change at once
// (marked pending until the server has it, so a reload before then keeps it),
// and other tabs pick the change up from that cache. The elements are moved, never rebuilt, so table.js and play.js
// keep finding them by id.
//
// The Table layout screen (js/layout_page.js) edits this same layout away
// from any game, through the methods below.
//
// Events on window: "play-layout" (the layout was applied) and
// "play-panel-shown" ( detail.key: a panel became visible to the person).
const Layout = {
  me: null,
  state: null,
  customizing: false,
  active: {},
  collapsed: new Set(),
  floatOpen: new Set(),
  dots: {},
  nodes: {},
  saveTimer: null,
  dragging: null,
  cacheKey: "play-layout",
  oldKeys: [ "play-side-hidden" , "play-autohide" , "play-toolbar" ],
  saveDelay: 500,
  retryDelay: 10000,
  step: 16,
  savedMax: 20,
  nameMax: 60,
  pendingSize: null,

  zoneNames: [ "left" , "right" , "bottom" ,
               "board_top_left" , "board_top_center" , "board_top_right" ,
               "board_left" , "board_left_2" , "board_left_foot" , "board_right" ,
               "board_bottom_left" , "board_bottom" , "board_bottom_right" ,
               "bar_left" , "bar_center" , "bar_right" , "hidden" ],
  barZones: [ "bar_left" , "bar_center" , "bar_right" ],
  // The board's slots and the element over the board each one fills.
  slotHosts: {
    board_top_left: "table-top-start",
    board_top_center: "table-top-center",
    board_top_right: "table-top-end",
    board_left: "table-dock-main",
    board_left_2: "table-dock-side",
    board_left_foot: "table-dock-foot",
    board_right: "table-right",
    board_bottom_left: "table-foot-start",
    board_bottom: "table-foot-center",
    board_bottom_right: "table-foot-end",
  },
  topSlots: [ "board_top_left" , "board_top_center" , "board_top_right" ],
  dockSlots: [ "board_left" , "board_left_2" , "board_left_foot" ],
  sized: { left: { key: "width" , min: 200 , max: 520 , fallback: 288 } ,
           right: { key: "width" , min: 200 , max: 520 , fallback: 288 } ,
           bottom: { key: "height" , min: 120 , max: 480 , fallback: 220 } },
  panelNames: [ "players" , "chat" , "log" , "options" ,
                "status" , "dice" , "trade" , "actions" , "roll" , "end_turn" , "hand" , "builds" , "trade_button" , "cards" ],
  // slot: the piece's usual place over the board. bulky: too big for the
  // navbar on a narrow screen, so it floats in its slot there.
  panels: {
    players: { icon: "bi-people" , node: "panel-players" },
    chat: { icon: "bi-chat-dots" , node: "panel-chat" , dot: true },
    log: { icon: "bi-journal-text" , node: "panel-log" },
    options: { icon: "bi-sliders" , node: "panel-options" , keep: true },
    status: { icon: "bi-info-circle" , node: "table-status" , piece: true , slot: "board_top_left" },
    dice: { icon: "bi-dice-5" , node: "table-dice" , piece: true , slot: "board_top_right" },
    trade: { icon: "bi-card-text" , node: "table-trade" , piece: true , slot: "board_right" , bulky: true },
    actions: { icon: "bi-exclamation-triangle" , node: "table-actions" , piece: true , slot: "board_left" },
    roll: { icon: "bi-dice-3" , node: "table-roll" , piece: true , slot: "board_left" },
    end_turn: { icon: "bi-skip-end" , node: "table-end" , piece: true , slot: "board_left" },
    hand: { icon: "bi-hand-index" , node: "table-hand" , piece: true , slot: "board_left" , bulky: true },
    builds: { icon: "bi-hammer" , node: "table-builds" , piece: true , slot: "board_left_2" , bulky: true },
    trade_button: { icon: "bi-arrow-left-right" , node: "table-offer" , piece: true , slot: "board_left_2" },
    cards: { icon: "bi-postcard" , node: "table-cards" , piece: true , slot: "board_left_foot" , bulky: true },
  },
  // The pieces that make the old "dock" (everything but status, dice, trade).
  dockPieces: [ "actions" , "roll" , "end_turn" , "hand" , "builds" , "trade_button" , "cards" ],
  presetNames: [ "classic" , "compact" , "board_focus" , "two_sided" , "overlay" ],

  // A fresh copy of a preset: every zone, in the shape normalize() keeps.
  preset( name ) {
    const side = ( panels , mode ) => ( { mode: mode || "tabs" , width: 288 , panels: panels } );
    const zones = {
      left: side( [] ),
      right: side( [ "players" , "chat" , "log" , "options" ] ),
      bottom: { mode: "tabs" , height: 220 , panels: [] },
      bar_left: { panels: [] },
      bar_center: { panels: [] },
      bar_right: { panels: [] },
      hidden: { panels: [] },
    };
    Object.keys( this.slotHosts ).forEach( ( slot ) => { zones[ slot ] = { panels: [] }; } );
    const onBoard = ( keys ) => keys.forEach( ( key ) => zones[ this.panels[ key ].slot ].panels.push( key ) );
    let autohide = false;
    if ( name === "compact" ) {
      zones.bottom.panels = [ "hand" , "cards" , "builds" , "trade_button" , "actions" , "roll" , "end_turn" ];
      zones.bottom.height = 140;
      onBoard( [ "status" , "dice" , "trade" ] );
    } else if ( name === "board_focus" ) {
      autohide = true;
      onBoard( [ "trade" ] );
      zones.bar_left.panels = [ "status" , "dice" ];
      zones.bar_center.panels = [ "actions" , "roll" , "end_turn" ];
      zones.bar_right.panels = [ "hand" , "cards" , "builds" , "trade_button" ];
    } else if ( name === "overlay" ) {
      // Nothing beside or under the board: every panel floats over it.
      autohide = true;
      zones.right.panels = [];
      onBoard( [ "status" , "dice" , "trade" ].concat( this.dockPieces ) );
      zones.board_top_right.panels.push( "players" );
      zones.board_bottom_right.panels.push( "chat" , "log" , "options" );
    } else if ( name === "two_sided" ) {
      zones.left = side( [ "players" , "log" ] , "stack" );
      zones.right = side( [ "chat" , "options" ] );
      onBoard( [ "status" , "dice" , "trade" ].concat( this.dockPieces ) );
    } else {
      name = "classic";
      onBoard( [ "status" , "dice" , "trade" ].concat( this.dockPieces ) );
    }
    return { v: 3 , preset: name , custom: false , zones: zones , autohide: autohide , side_hidden: false };
  },

  isPiece( key ) {
    return Boolean( this.panels[ key ] && this.panels[ key ].piece );
  },

  isBar( zone ) {
    return this.barZones.includes( zone );
  },

  isBoard( zone ) {
    return Boolean( this.slotHosts[ zone ] );
  },

  // Pieces go anywhere; panels beside or under the board or floating over
  // it, never in the navbar (and options is never hidden).
  allowed( key , zone ) {
    const panel = this.panels[ key ];
    if ( !panel || !this.zoneNames.includes( zone ) ) return false;
    if ( panel.piece ) return true;
    if ( zone === "hidden" ) return !panel.keep;
    return Boolean( this.sized[ zone ] ) || this.isBoard( zone );
  },

  clamp( zone , value ) {
    const rule = this.sized[ zone ];
    const number = Number( value );
    if ( !Number.isFinite( number ) ) return rule.fallback;
    return Math.min( rule.max , Math.max( rule.min , Math.round( number ) ) );
  },

  // Whatever was loaded -- an old save, another version, a hand-edited one --
  // becomes a layout the screen can draw: unknown keys dropped, sizes clamped,
  // a panel nowhere (or somewhere it cannot go) put in its preset's zone.
  normalize( raw ) {
    const source = raw && typeof raw === "object" && !Array.isArray( raw ) ? raw : {};
    const out = this.clean( source );
    const ids = new Set();
    out.saved = [];
    ( Array.isArray( source.saved ) ? source.saved : [] ).forEach( ( entry ) => {
      if ( !entry || typeof entry !== "object" || out.saved.length >= this.savedMax ) return;
      const id = typeof entry.id === "string" && /^[a-z0-9]{1,16}$/.test( entry.id ) ? entry.id : this.newId();
      if ( ids.has( id ) ) return;
      ids.add( id );
      out.saved.push( { id: id , name: this.cleanName( entry.name ) , layout: this.core( this.clean( entry.layout ) ) } );
    } );
    out.from = typeof source.from === "string" && ids.has( source.from ) ? source.from : null;
    return out;
  },

  // A layout's own part, without the saved list or the person's switches:
  // what a named save and a share link hold.
  core( layout ) {
    return { v: 3 , preset: layout.preset , custom: layout.custom , zones: layout.zones , autohide: layout.autohide };
  },

  cleanName( name ) {
    const text = typeof name === "string" ? name.replace( /\s+/g , " " ).trim().slice( 0 , this.nameMax ) : "";
    return text || I18n.get( "play.layout.unnamed" );
  },

  newId() {
    return Math.random().toString( 36 ).slice( 2 , 10 ) || "x";
  },

  clean( raw ) {
    const source = raw && typeof raw === "object" && !Array.isArray( raw ) ? raw : {};
    const name = this.presetNames.includes( source.preset ) ? source.preset : "classic";
    const base = this.preset( name );
    const given = source.zones && typeof source.zones === "object" ? source.zones : {};
    const seen = new Set();
    const zones = {};
    this.zoneNames.forEach( ( zone ) => {
      const from = given[ zone ] && typeof given[ zone ] === "object" ? given[ zone ] : {};
      const out = { panels: [] };
      if ( this.sized[ zone ] ) {
        const rule = this.sized[ zone ];
        out.mode = from.mode === "stack" ? "stack" : "tabs";
        out[ rule.key ] = this.clamp( zone , from[ rule.key ] === undefined ? base.zones[ zone ][ rule.key ] : from[ rule.key ] );
      }
      ( Array.isArray( from.panels ) ? from.panels : [] ).forEach( ( key ) => {
        if ( !this.allowed( key , zone ) || seen.has( key ) ) return;
        seen.add( key );
        out.panels.push( key );
      } );
      zones[ zone ] = out;
    } );
    this.panelNames.filter( ( key ) => !seen.has( key ) ).forEach( ( key ) => {
      let zone = this.zoneNames.find( ( each ) => base.zones[ each ].panels.includes( key ) );
      if ( !this.allowed( key , zone ) ) zone = "right";
      zones[ zone ].panels.push( key );
    } );
    return {
      v: 3,
      preset: name,
      custom: source.custom === true,
      zones: zones,
      autohide: source.autohide === true,
      side_hidden: source.side_hidden === true,
      resizable: source.resizable === true,
    };
  },

  init( me ) {
    this.me = me;
    this.shell = {
      left: Dom.get( "play-left" ),
      right: Dom.get( "play-side" ),
      bottom: Dom.get( "play-bottom" ),
    };
    this.stage = Dom.get( "board-stage" );
    this.slots = {};
    Object.keys( this.slotHosts ).forEach( ( slot ) => {
      const host = Dom.get( this.slotHosts[ slot ] );
      host.setAttribute( "data-zone" , slot );
      host.classList.add( "play-slot" );
      this.slots[ slot ] = host;
    } );
    // On a phone the dock is a bar along the bottom, and the bottom slot
    // sits just above it; the right side starts under the top row.
    const dock = Dom.get( "table-dock" );
    const top = Dom.get( "table-top" );
    new ResizeObserver( () => {
      this.stage.style.setProperty( "--dock-height" , dock.offsetHeight + "px" );
      this.stage.style.setProperty( "--top-height" , top.offsetHeight + "px" );
    } ).observe( dock );
    new ResizeObserver( () => this.stage.style.setProperty( "--top-height" , top.offsetHeight + "px" ) ).observe( top );
    // The bottom corners: the left column and the right side stop above them.
    [ [ "table-foot-start" , "--foot-start-height" ] , [ "table-foot-end" , "--foot-end-height" ] ].forEach( ( [ id , name ] ) => {
      const cell = Dom.get( id );
      new ResizeObserver( () => this.stage.style.setProperty( name , cell.offsetHeight + "px" ) ).observe( cell );
    } );
    this.bars = {
      bar_left: Dom.get( "play-tools-left" ),
      bar_center: Dom.get( "play-tools-center" ),
      bar_right: Dom.get( "play-tools-right" ),
    };
    this.holder = Dom.get( "play-panels" );
    this.panelNames.forEach( ( key ) => {
      const node = this.node( key );
      if ( !this.isPiece( key ) ) return;
      node.setAttribute( "data-panel-key" , key );
      node.setAttribute( "data-piece-label" , this.label( key ) );
    } );
    this.dots.chat = Dom.el( "span" , { class: "chat-dot ms-1" , attrs: { id: "play-chat-dot" } } );
    this.dots.chat.hidden = true;

    // A change this device made that the server never confirmed (the page
    // closed or reloaded first) is newer than what the server has.
    let raw = me.game_layout;
    let upload = false;
    const cached = this.cachedEntry();
    if ( cached && ( cached.pending || !raw ) ) {
      raw = cached.layout;
      upload = true;
    } else if ( !raw ) {
      raw = this.migrate();
      upload = Boolean( raw );
    }
    this.dropOldKeys();
    this.state = this.normalize( raw );

    this.wire();
    this.apply();
    if ( upload ) this.save();
  },

  // The cached layout, { layout , pending }, when it is this account's.
  cachedEntry() {
    try {
      return this.readCache( window.localStorage.getItem( this.cacheKey ) );
    } catch ( error ) { /* storage blocked: no cache */ }
    return null;
  },

  readCache( text ) {
    try {
      const saved = JSON.parse( text );
      if ( saved && saved.u === this.me.id && saved.layout ) return { layout: saved.layout , pending: saved.pending === true };
    } catch ( error ) { /* not JSON: no cache */ }
    return null;
  },

  // pending: not on the server yet.
  cache( pending ) {
    try {
      window.localStorage.setItem( this.cacheKey , JSON.stringify( { u: this.me.id , layout: this.state , pending: pending } ) );
    } catch ( error ) { /* storage blocked: it just is not cached */ }
  },

  // Another tab changed the layout: follow it here, so this tab's older copy
  // never goes back to the server over it. That tab saves it.
  fromOtherTab( event ) {
    if ( event.key !== this.cacheKey || event.newValue === null ) return;
    const entry = this.readCache( event.newValue );
    if ( !entry ) return;
    const next = this.normalize( entry.layout );
    if ( JSON.stringify( next ) === JSON.stringify( this.state ) ) return;
    clearTimeout( this.saveTimer );
    this.saveTimer = null;
    this.state = next;
    this.apply();
  },

  // Before layouts there were three remembered switches; they become the
  // first layout, once.
  migrate() {
    const on = ( key ) => {
      try {
        return window.localStorage.getItem( key ) === "1";
      } catch ( error ) {
        return false;
      }
    };
    const hidden = on( "play-side-hidden" );
    const autohide = on( "play-autohide" );
    const toolbar = on( "play-toolbar" );
    if ( !hidden && !autohide && !toolbar ) return null;
    const layout = this.preset( toolbar ? "board_focus" : "classic" );
    layout.side_hidden = hidden;
    layout.autohide = autohide;
    if ( toolbar ) {
      layout.preset = "classic";
      layout.custom = true;
      layout.zones.bar_center.panels = [];
      layout.zones.bar_right.panels = this.dockPieces.slice();
    }
    return layout;
  },

  dropOldKeys() {
    try {
      this.oldKeys.forEach( ( key ) => window.localStorage.removeItem( key ) );
    } catch ( error ) { /* storage blocked */ }
  },

  // ---- Reading the layout ----

  zoneOf( key ) {
    return this.zoneNames.find( ( zone ) => this.state.zones[ zone ].panels.includes( key ) );
  },

  // The zone a panel is drawn in now: a bulky piece cannot sit in the navbar
  // on a narrow screen (it has no room), so it floats in its board slot there.
  placeOf( key ) {
    const zone = this.zoneOf( key );
    if ( this.isBar( zone ) && this.panels[ key ].bulky && !Nav.wide.matches ) return this.panels[ key ].slot;
    return zone;
  },

  // The panels drawn in a zone, in order (bulky pieces sent down from the
  // navbar on a narrow screen come last in their board slot).
  listOf( zone ) {
    const own = this.state.zones[ zone ].panels.filter( ( key ) => this.placeOf( key ) === zone );
    if ( !this.isBoard( zone ) ) return own;
    const sent = [];
    this.barZones.forEach( ( bar ) => this.state.zones[ bar ].panels.forEach( ( key ) => {
      if ( this.placeOf( key ) === zone ) sent.push( key );
    } ) );
    return own.concat( sent );
  },

  has( zone ) {
    return this.listOf( zone ).length > 0;
  },

  toolbarOn() {
    return this.isBar( this.zoneOf( "status" ) );
  },

  autohide() {
    return this.state.autohide;
  },

  sideHidden() {
    return this.state.side_hidden;
  },

  // Whether the person can see the panel now (the unread dot, marking chat read).
  isShown( key ) {
    const zone = this.placeOf( key );
    if ( this.isPiece( key ) ) return true;
    if ( this.isBoard( zone ) ) return this.floatOpen.has( key );
    if ( this.isBar( zone ) ) return true;
    if ( zone === "hidden" ) return false;
    if ( this.state.zones[ zone ].mode === "stack" ) return !this.collapsed.has( key );
    return this.active[ zone ] === key;
  },

  // The side zone the panel button opens on a narrow screen.
  sideId() {
    return this.has( "right" ) || !this.has( "left" ) ? "play-side" : "play-left";
  },

  // ---- Undo ----

  snapshot() {
    return JSON.parse( JSON.stringify( this.state ) );
  },

  // Runs a change the person made and records it, so Ctrl+Z puts the layout
  // back as it was. Quick repeats of the same merge key are one step.
  change( label , work , merge ) {
    const before = this.snapshot();
    work();
    this.remember( before , label , merge );
  },

  remember( before , label , merge ) {
    const after = this.snapshot();
    if ( JSON.stringify( before ) === JSON.stringify( after ) ) return;
    Undo.record( {
      label: I18n.get( label || "undo.layout" ),
      merge: merge,
      undo: () => this.restore( before ),
      redo: () => this.restore( after ),
    } );
  },

  restore( snapshot ) {
    this.state = this.normalize( snapshot );
    this.apply();
    this.save();
  },

  // ---- Changing it ----

  touch() {
    this.state.custom = true;
    this.apply();
    this.save();
  },

  // Puts a layout in place, keeping the person's own switches and saves.
  adopt( layout , from ) {
    const keep = this.state;
    this.state = this.normalize( Object.assign( {} , layout , {
      side_hidden: keep.side_hidden , resizable: keep.resizable , saved: keep.saved , from: from || null ,
    } ) );
    this.active = {};
    this.apply();
    this.save();
  },

  setPreset( name ) {
    if ( !this.presetNames.includes( name ) ) return;
    this.change( "undo.layout_preset" , () => this.adopt( this.preset( name ) , null ) );
  },

  // The value the preset menus use: a preset's name or "saved:<id>".
  choose( value ) {
    if ( value.startsWith( "saved:" ) ) this.useSaved( value.slice( 6 ) );
    else this.setPreset( value );
  },

  chosen() {
    return this.state.from ? "saved:" + this.state.from : this.state.preset;
  },

  // Back to the preset, or the named layout, it started from.
  reset() {
    const saved = this.savedOf( this.state.from );
    if ( saved ) this.useSaved( saved.id );
    else this.setPreset( this.state.preset );
  },

  move( key , zone , before ) {
    if ( !this.allowed( key , zone ) ) return;
    this.change( "undo.layout_move" , () => {
      this.relocate( key , zone , before );
      this.touch();
    } );
  },

  relocate( key , zone , before ) {
    this.zoneNames.forEach( ( each ) => {
      this.state.zones[ each ].panels = this.state.zones[ each ].panels.filter( ( other ) => other !== key );
    } );
    const list = this.state.zones[ zone ].panels;
    const at = before ? list.indexOf( before ) : -1;
    if ( at >= 0 ) list.splice( at , 0 , key );
    else list.push( key );
    if ( this.sized[ zone ] ) this.active[ zone ] = key;
  },

  setMode( zone , mode ) {
    this.change( "undo.layout" , () => {
      this.state.zones[ zone ].mode = mode === "stack" ? "stack" : "tabs";
      this.touch();
    } );
  },

  // "Tools in the top bar": the status line and dice at the bar's left, the
  // moves at its right (or all of them back to their usual board slots).
  setToolbar( on ) {
    this.change( "undo.layout" , () => {
      [ "status" , "dice" ].forEach( ( key ) => this.relocate( key , on ? "bar_left" : this.panels[ key ].slot ) );
      this.dockPieces.forEach( ( key ) => this.relocate( key , on ? "bar_right" : this.panels[ key ].slot ) );
      this.touch();
    } );
  },

  setResizable( on ) {
    this.change( "undo.layout" , () => {
      this.state.resizable = Boolean( on );
      this.classes();
      this.drawEditor();
      this.announceLayout();
      this.save();
    } );
  },

  // Each sized zone (or just one) back to its preset's size.
  resetSizes( only ) {
    const base = this.preset( this.state.preset );
    this.change( "undo.layout_size" , () => {
      Object.keys( this.sized ).filter( ( zone ) => !only || zone === only ).forEach( ( zone ) => {
        const key = this.sized[ zone ].key;
        this.state.zones[ zone ][ key ] = base.zones[ zone ][ key ];
        this.sizeStyle( zone );
      } );
      this.state.custom = true;
      this.drawEditor();
      this.announceLayout();
      this.save();
    } );
  },

  setAutohide( on ) {
    this.state.autohide = on;
    this.classes();
    this.announceLayout();
    this.save();
  },

  setSideHidden( hidden ) {
    this.state.side_hidden = hidden;
    this.classes();
    this.announceLayout();
    this.save();
  },

  setCustomizing( on ) {
    this.customizing = on;
    this.apply();
  },

  // Follows a drag or a slider as it moves; sizeDone() records the whole
  // move as one step once it is let go.
  setSize( zone , value ) {
    if ( !this.pendingSize ) this.pendingSize = this.snapshot();
    const rule = this.sized[ zone ];
    this.state.zones[ zone ][ rule.key ] = this.clamp( zone , value );
    this.sizeStyle( zone );
  },

  sizeDone( merge ) {
    const before = this.pendingSize;
    this.pendingSize = null;
    this.state.custom = true;
    this.drawEditor();
    this.announceLayout();
    this.save();
    if ( before ) this.remember( before , "undo.layout_size" , merge );
  },

  // A size picked somewhere other than a zone's edge (the Table layout
  // screen): set, marked custom, and saved.
  resize( zone , value ) {
    this.setSize( zone , value );
    this.sizeDone();
  },

  // ---- Named layouts ----

  savedOf( id ) {
    return id ? this.state.saved.find( ( entry ) => entry.id === id ) || null : null;
  },

  useSaved( id ) {
    const saved = this.savedOf( id );
    if ( !saved ) return;
    this.change( "undo.layout_preset" , () => {
      this.adopt( Object.assign( {} , saved.layout , { custom: false } ) , saved.id );
    } );
  },

  // Saves the layout as it is now under a new name, and makes it the one in use.
  saveAs( name , layout ) {
    if ( this.state.saved.length >= this.savedMax ) throw new Error( I18n.get( "play.layout.saved_full" ).replace( "{n}" , String( this.savedMax ) ) );
    const entry = { id: this.newId() , name: this.freeName( this.cleanName( name ) ) , layout: this.core( this.clean( layout || this.state ) ) };
    entry.layout.custom = false;
    this.change( "undo.layout_saved" , () => {
      this.state.saved.push( entry );
      if ( layout ) this.adopt( entry.layout , entry.id );
      else {
        this.state.from = entry.id;
        this.state.custom = false;
        this.apply();
        this.save();
      }
    } );
    return entry;
  },

  // "Name", or "Name (2)" when that is taken already.
  freeName( name ) {
    const taken = new Set( this.state.saved.map( ( entry ) => entry.name ) );
    let candidate = name;
    for ( let n = 2 ; taken.has( candidate ) ; n++ ) candidate = name + " (" + n + ")";
    return candidate;
  },

  // Writes the changes made since the named layout was picked back into it.
  updateSaved() {
    const saved = this.savedOf( this.state.from );
    if ( !saved ) return;
    this.change( "undo.layout_saved" , () => {
      saved.layout = this.core( this.clean( this.state ) );
      saved.layout.custom = false;
      this.state.custom = false;
      this.apply();
      this.save();
    } );
  },

  renameSaved( id , name ) {
    const saved = this.savedOf( id );
    if ( !saved ) return;
    this.change( "undo.layout_saved" , () => {
      saved.name = this.cleanName( name );
      this.apply();
      this.save();
    } );
  },

  // The layout itself stays as it is; it just is not that named one any more.
  deleteSaved( id ) {
    if ( !this.savedOf( id ) ) return;
    this.change( "undo.layout_deleted" , () => {
      this.state.saved = this.state.saved.filter( ( entry ) => entry.id !== id );
      if ( this.state.from === id ) {
        this.state.from = null;
        this.state.custom = true;
      }
      this.apply();
      this.save();
    } );
  },

  // ---- Share links ----

  // What sharing one layout (the one in use, or a named one) sends:
  // { name , layout }.
  shareParts( id ) {
    const saved = this.savedOf( id );
    return { name: saved ? saved.name : this.currentName() , layout: saved ? saved.layout : this.core( this.state ) };
  },

  // A short link to the Table layout screen, to a layout saved on the server
  // under id (POST /api/layouts/shared).
  shortShareLink( id ) {
    return window.location.origin + "/table-layout#share=" + id;
  },

  // A link to the Table layout screen that carries one layout in its
  // #fragment, which never reaches the server.
  shareLink( id ) {
    const parts = this.shareParts( id );
    const json = JSON.stringify( { n: parts.name , l: parts.layout } );
    const bytes = new TextEncoder().encode( json );
    let binary = "";
    bytes.forEach( ( byte ) => { binary += String.fromCharCode( byte ); } );
    const code = btoa( binary ).replace( /\+/g , "-" ).replace( /\//g , "_" ).replace( /=+$/ , "" );
    return window.location.origin + "/table-layout#layout=" + code;
  },

  // A shared name and layout, cleaned: { name , layout }, or null.
  cleanShared( name , layout ) {
    if ( !layout || typeof layout !== "object" ) return null;
    return { name: this.cleanName( name ) , layout: this.core( this.clean( layout ) ) };
  },

  // What a #layout= link carries, cleaned: { name , layout }, or null.
  readShared( code ) {
    try {
      const binary = atob( code.replace( /-/g , "+" ).replace( /_/g , "/" ) );
      const bytes = Uint8Array.from( binary , ( char ) => char.charCodeAt( 0 ) );
      const data = JSON.parse( new TextDecoder().decode( bytes ) );
      if ( !data || typeof data !== "object" ) return null;
      return this.cleanShared( data.n , data.l );
    } catch ( error ) {
      return null;
    }
  },

  currentName() {
    const saved = this.savedOf( this.state.from );
    return saved ? saved.name : I18n.get( "play.layout.presets." + this.state.preset );
  },

  // The preset menus: the presets, then the person's named layouts.
  fillChooser( select ) {
    const changed = " (" + I18n.get( "play.layout.custom" ).toLowerCase() + ")";
    const chosen = this.chosen();
    const option = ( value , text ) => {
      const element = Dom.el( "option" , { text: text + ( value === chosen && this.state.custom ? changed : "" ) , attrs: { value: value } } );
      element.selected = value === chosen;
      return element;
    };
    const groups = [ Dom.el( "optgroup" , { attrs: { label: I18n.get( "play.layout.group_presets" ) } ,
      children: this.presetNames.map( ( name ) => option( name , I18n.get( "play.layout.presets." + name ) ) ) } ) ];
    if ( this.state.saved.length > 0 ) {
      groups.push( Dom.el( "optgroup" , { attrs: { label: I18n.get( "play.layout.group_saved" ) } ,
        children: this.state.saved.map( ( entry ) => option( "saved:" + entry.id , entry.name ) ) } ) );
    }
    select.replaceChildren( ...groups );
  },

  sizeStyle( zone ) {
    const rule = this.sized[ zone ];
    this.shell[ zone ].style.setProperty( "--zone-" + rule.key , this.state.zones[ zone ][ rule.key ] + "px" );
  },

  // ---- Saving ----

  save() {
    this.saveCount = ( this.saveCount || 0 ) + 1;
    this.cache( true );
    clearTimeout( this.saveTimer );
    this.saveTimer = setTimeout( () => this.flush() , this.saveDelay );
  },

  // leaving: the page is going away, so the request must outlive it.
  async flush( leaving ) {
    if ( this.saveTimer === null ) return;
    clearTimeout( this.saveTimer );
    this.saveTimer = null;
    const count = this.saveCount;
    try {
      await Api.setLayout( this.state , leaving === true );
      // Nothing changed while it was on its way: the server has it all.
      if ( count === this.saveCount ) this.cache( false );
    } catch ( error ) {
      if ( leaving === true ) return;
      App.showError( I18n.get( "play.layout.save_failed" ) + " " + error.message );
      // Busy or offline, not refused: try again shortly (it stays pending in
      // the cache meanwhile, so a reload sends it too).
      if ( error.status !== 400 && this.saveTimer === null ) this.saveTimer = setTimeout( () => this.flush() , this.retryDelay );
    }
  },

  // ---- Drawing it ----

  apply() {
    this.classes();
    this.place();
    this.drawEditor();
    this.announceLayout();
    this.announce();
  },

  // While customizing, every zone stays in view: auto-hide and folded side
  // zones would put the navbar's zones and the asides out of reach.
  classes() {
    const root = document.documentElement;
    root.classList.toggle( "play-side-hidden" , this.state.side_hidden && !this.customizing );
    root.classList.toggle( "play-autohide" , this.state.autohide && !this.customizing && root.classList.contains( "play-mode" ) );
    if ( this.customizing ) root.classList.remove( "play-bars-shown" );
    root.classList.toggle( "play-toolbar" , !this.topSlots.some( ( slot ) => this.has( slot ) ) );
    root.classList.toggle( "play-toolbar-dock" , !this.dockSlots.some( ( slot ) => this.has( slot ) ) );
    root.classList.toggle( "play-has-left" , this.has( "left" ) );
    root.classList.toggle( "play-customizing" , this.customizing );
    root.classList.toggle( "play-resizable" , this.state.resizable || this.customizing );
  },

  announceLayout() {
    window.dispatchEvent( new CustomEvent( "play-layout" ) );
  },

  // Tells the screen which panels the person can see now.
  announce() {
    // Away from a table (the Table layout screen changing it), nothing is
    // in front of the person, and an unread chat must stay unread.
    if ( Nav.current() !== "play" ) return;
    this.panelNames.filter( ( key ) => this.isShown( key ) ).forEach( ( key ) => {
      window.dispatchEvent( new CustomEvent( "play-panel-shown" , { detail: { key: key } } ) );
    } );
  },

  // Found once: a node between zones is in no document, so no id finds it.
  node( key ) {
    if ( !this.nodes[ key ] ) this.nodes[ key ] = Dom.get( this.panels[ key ].node );
    return this.nodes[ key ];
  },

  label( key ) {
    return I18n.get( "play.layout.panels." + key );
  },

  zoneLabel( zone ) {
    return I18n.get( "play.layout.zones." + zone );
  },

  setUnread( key , on ) {
    if ( this.dots[ key ] ) this.dots[ key ].hidden = !on;
  },

  place() {
    this.panelNames.filter( ( key ) => this.isPiece( key ) ).forEach( ( key ) => this.draggable( this.node( key ) , key , this.customizing ) );
    this.listOf( "hidden" ).forEach( ( key ) => this.holder.appendChild( this.node( key ) ) );
    // Customizing, each navbar zone and board slot says which one it is (an
    // empty dashed box tells nothing) and has its own Add.
    const fill = ( zone , element ) => {
      const nodes = this.listOf( zone ).map( ( key ) => this.isPiece( key ) ? this.node( key ) : this.float( key ) );
      if ( this.customizing ) {
        if ( nodes.length === 0 ) nodes.push( Dom.el( "span" , { class: "play-tools-hint small text-body-secondary" , text: this.zoneLabel( zone ) } ) );
        const add = this.addButton( zone );
        add.classList.add( "play-add-compact" );
        nodes.push( add );
      }
      element.replaceChildren( ...nodes );
    };
    this.barZones.forEach( ( zone ) => fill( zone , this.bars[ zone ] ) );
    Object.keys( this.slots ).forEach( ( zone ) => fill( zone , this.slots[ zone ] ) );
    [ "left" , "right" , "bottom" ].forEach( ( zone ) => this.drawZone( zone ) );
    const left = this.has( "left" );
    const right = this.has( "right" );
    Dom.show( Dom.get( "play-left-toggle" ) , left && right );
    Dom.show( Dom.get( "play-panel-toggle" ) , left || right );
    Dom.get( "play-panel-toggle" ).setAttribute( "aria-controls" , this.sideId() );
  },

  // A panel over the board: a button that opens and closes its card. Open
  // ones stay open across redraws (floatOpen).
  float( key ) {
    const open = this.floatOpen.has( key );
    const id = "play-float-" + key;
    const toggle = Dom.el( "button" , { class: "btn play-float-toggle" + ( open ? " active" : "" ) ,
      attrs: { type: "button" , title: this.label( key ) , "aria-label": this.label( key ) , "aria-expanded": String( open ) , "aria-controls": id } ,
      children: this.title( key ) } );
    const close = Dom.el( "button" , { class: "btn-close btn-sm" , attrs: { type: "button" , "aria-label": I18n.get( "nav.close" ) } } );
    const head = Dom.el( "div" , { class: "play-float-head" } );
    if ( this.customizing ) this.moveControls( key ).forEach( ( control ) => head.appendChild( control ) );
    else head.appendChild( Dom.el( "span" , { class: "me-auto fw-semibold" , children: [ this.icon( key ) , document.createTextNode( " " + this.label( key ) ) ] } ) );
    head.appendChild( close );
    const card = Dom.el( "div" , { class: "play-float-card" , attrs: { id: id , role: "region" , "aria-label": this.label( key ) } ,
      children: [ head , Dom.el( "div" , { class: "play-float-body" , children: [ this.node( key ) ] } ) ] } );
    card.hidden = !open;
    const wrapper = Dom.el( "div" , { class: "play-float" , attrs: { "data-panel-key": key } , children: [ toggle , card ] } );
    if ( this.customizing ) this.draggable( toggle , key );
    const set = ( now ) => {
      if ( now ) this.floatOpen.add( key );
      else this.floatOpen.delete( key );
      card.hidden = !now;
      toggle.classList.toggle( "active" , now );
      toggle.setAttribute( "aria-expanded" , String( now ) );
      if ( now ) window.dispatchEvent( new CustomEvent( "play-panel-shown" , { detail: { key: key } } ) );
    };
    toggle.addEventListener( "click" , () => set( !this.floatOpen.has( key ) ) );
    close.addEventListener( "click" , () => { set( false ); toggle.focus(); } );
    card.addEventListener( "keydown" , ( event ) => {
      if ( event.key !== "Escape" ) return;
      set( false );
      toggle.focus();
    } );
    return wrapper;
  },

  drawZone( zone ) {
    const all = this.listOf( zone );
    const pieces = all.filter( ( key ) => this.isPiece( key ) );
    const keys = all.filter( ( key ) => !this.isPiece( key ) );
    const shell = this.shell[ zone ];
    const config = this.state.zones[ zone ];
    shell.hidden = all.length === 0 && !this.customizing;
    shell.classList.toggle( "play-zone-empty" , all.length === 0 );
    this.sizeStyle( zone );
    const children = [];
    // The bottom strip is short, so it skips the labelled heading row and
    // puts its controls in a slim row under its panels instead.
    const bottom = zone === "bottom";
    if ( this.customizing && !bottom ) children.push( this.zoneHead( zone ) );
    if ( all.length === 0 ) children.push( Dom.el( "p" , { class: "play-zone-hint text-body-secondary small mb-0" , text: I18n.get( "play.layout.empty_zone" ) } ) );
    if ( pieces.length > 0 ) children.push( Dom.el( "div" , { class: "play-pieces" , children: pieces.map( ( key ) => this.node( key ) ) } ) );
    if ( keys.length > 0 ) children.push( config.mode === "stack" ? this.stack( zone , keys ) : this.tabs( zone , keys ) );
    if ( this.customizing && bottom ) children.push( this.zoneFoot( zone ) );
    shell.querySelector( ".play-zone-body" ).replaceChildren( ...children );
  },

  icon( key ) {
    return Dom.el( "i" , { class: "bi " + this.panels[ key ].icon , attrs: { "aria-hidden": "true" } } );
  },

  title( key ) {
    const children = [ this.icon( key ) , Dom.el( "span" , { class: "play-tab-label" , text: " " + this.label( key ) } ) ];
    if ( this.panels[ key ].dot ) children.push( this.dots[ key ] );
    return children;
  },

  tabs( zone , keys ) {
    if ( !keys.includes( this.active[ zone ] ) ) this.active[ zone ] = keys[ 0 ];
    const active = this.active[ zone ];
    // Three or more tabs: the ones not showing are icons only, so no label
    // is cut short in a narrow side panel.
    const nav = Dom.el( "ul" , { class: "nav nav-tabs nav-fill play-tabs" + ( keys.length > 2 ? " play-tabs-compact" : "" ) , attrs: { role: "tablist" } } );
    const content = Dom.el( "div" , { class: "tab-content" } );
    keys.forEach( ( key ) => {
      const on = key === active;
      const button = Dom.el( "button" , { class: "nav-link" + ( on ? " active" : "" ) ,
        attrs: { id: "play-tab-" + key , type: "button" , role: "tab" , title: this.label( key ) , "aria-label": this.label( key ) , "aria-selected": String( on ) , "aria-controls": "play-pane-" + key , "data-key": key } ,
        children: this.title( key ) } );
      button.addEventListener( "click" , () => this.show( zone , key ) );
      const item = Dom.el( "li" , { class: "nav-item" , attrs: { role: "presentation" , "data-panel-key": key } , children: [ button ] } );
      if ( this.customizing ) this.draggable( item , key );
      nav.appendChild( item );
      const pane = Dom.el( "div" , { class: "tab-pane play-pane show active" , attrs: { id: "play-pane-" + key , role: "tabpanel" , "aria-labelledby": "play-tab-" + key , "data-key": key } } );
      pane.hidden = !on;
      if ( this.customizing ) pane.appendChild( this.panelHead( key ) );
      pane.appendChild( this.node( key ) );
      content.appendChild( pane );
    } );
    const wrapper = Dom.el( "div" , { class: "play-tabbed" } );
    if ( keys.length > 1 || this.customizing ) wrapper.appendChild( nav );
    wrapper.appendChild( content );
    return wrapper;
  },

  // Switches tabs without redrawing, so the chat keeps its place.
  show( zone , key ) {
    this.active[ zone ] = key;
    const shell = this.shell[ zone ];
    Dom.all( ".play-tabs .nav-link" , shell ).forEach( ( button ) => {
      const on = button.getAttribute( "data-key" ) === key;
      button.classList.toggle( "active" , on );
      button.setAttribute( "aria-selected" , String( on ) );
    } );
    Dom.all( ".play-pane" , shell ).forEach( ( pane ) => { pane.hidden = pane.getAttribute( "data-key" ) !== key; } );
    window.dispatchEvent( new CustomEvent( "play-panel-shown" , { detail: { key: key } } ) );
  },

  stack( zone , keys ) {
    const wrapper = Dom.el( "div" , { class: "play-stack" } );
    keys.forEach( ( key ) => {
      const open = !this.collapsed.has( key );
      const toggle = Dom.el( "button" , { class: "play-section-toggle btn btn-sm text-start flex-fill" ,
        attrs: { type: "button" , "aria-expanded": String( open ) , "aria-controls": "play-section-" + key } ,
        children: [ Dom.el( "i" , { class: "bi " + ( open ? "bi-chevron-down" : "bi-chevron-right" ) + " me-1" , attrs: { "aria-hidden": "true" } } ) ].concat( this.title( key ) ) } );
      const head = Dom.el( "div" , { class: "play-section-head d-flex align-items-center gap-1" , children: [ toggle ] } );
      if ( this.customizing ) this.moveControls( key ).forEach( ( control ) => head.appendChild( control ) );
      const body = Dom.el( "div" , { class: "play-section-body" , attrs: { id: "play-section-" + key } , children: [ this.node( key ) ] } );
      body.hidden = !open;
      toggle.addEventListener( "click" , () => {
        if ( this.collapsed.has( key ) ) this.collapsed.delete( key );
        else this.collapsed.add( key );
        const now = !this.collapsed.has( key );
        body.hidden = !now;
        toggle.setAttribute( "aria-expanded" , String( now ) );
        const chevron = toggle.querySelector( ".bi" );
        chevron.classList.toggle( "bi-chevron-down" , now );
        chevron.classList.toggle( "bi-chevron-right" , !now );
        if ( now ) window.dispatchEvent( new CustomEvent( "play-panel-shown" , { detail: { key: key } } ) );
      } );
      wrapper.appendChild( Dom.el( "section" , { class: "play-section" , attrs: { "data-panel-key": key } , children: [ head , body ] } ) );
    } );
    return wrapper;
  },

  // ---- Customizing ----

  draggable( element , key , on ) {
    if ( on === false ) {
      element.removeAttribute( "draggable" );
      element.removeAttribute( "data-drag-panel" );
      return;
    }
    element.setAttribute( "draggable" , "true" );
    element.setAttribute( "data-drag-panel" , key );
  },

  grip( key ) {
    const grip = Dom.el( "span" , { class: "play-grip" , attrs: { title: I18n.get( "play.layout.drag" ) , "aria-hidden": "true" } ,
      children: [ Dom.el( "i" , { class: "bi bi-grip-vertical" } ) ] } );
    this.draggable( grip , key );
    return grip;
  },

  select( key ) {
    const label = I18n.get( "play.layout.move_to" ) + ": " + this.label( key );
    const select = Dom.el( "select" , { class: "form-select form-select-sm play-move" , attrs: { "aria-label": label , title: label } } );
    this.zoneNames.filter( ( zone ) => this.allowed( key , zone ) ).forEach( ( zone ) => {
      const option = Dom.el( "option" , { text: this.zoneLabel( zone ) , attrs: { value: zone } } );
      option.selected = zone === this.zoneOf( key );
      select.appendChild( option );
    } );
    select.addEventListener( "change" , () => this.move( key , select.value ) );
    return select;
  },

  moveControls( key ) {
    return [ this.grip( key ) , this.select( key ) ];
  },

  panelHead( key ) {
    const head = Dom.el( "div" , { class: "play-panel-head d-flex align-items-center gap-2 mb-2" } );
    head.appendChild( this.grip( key ) );
    head.appendChild( Dom.el( "span" , { class: "me-auto text-truncate small fw-semibold" , text: this.label( key ) } ) );
    head.appendChild( this.select( key ) );
    return head;
  },

  zoneHead( zone ) {
    const children = [ Dom.el( "span" , { class: "me-auto small fw-semibold text-uppercase" , text: this.zoneLabel( zone ) } ) ];
    const mode = this.modeChooser( zone , this.state );
    if ( mode ) children.push( mode );
    children.push( this.addButton( zone ) );
    return Dom.el( "div" , { class: "play-zone-head d-flex flex-wrap align-items-center gap-2" , children: children } );
  },

  // The bottom strip's controls without a label: its place says which it is.
  zoneFoot( zone ) {
    const children = [];
    const mode = this.modeChooser( zone , this.state );
    if ( mode ) children.push( mode );
    children.push( this.addButton( zone ) );
    return Dom.el( "div" , { class: "play-zone-foot d-flex flex-wrap align-items-center gap-2" , children: children } );
  },

  // How a zone with two or more panels shows them: a menu rather than a pair
  // of buttons that look like tabs themselves. Its label is for screen readers
  // only: the options say what they are, and a side column has no room for it. A zone with fewer
  // panels has nothing to choose, so it gets none. state may be one being
  // previewed (the Table layout screen), which is shown but not changed.
  modeChooser( zone , state , readOnly ) {
    const config = state.zones[ zone ];
    if ( config.panels.filter( ( key ) => !this.isPiece( key ) ).length < 2 ) return null;
    const id = "zone-mode-" + zone + "-" + Math.random().toString( 36 ).slice( 2 , 7 );
    const select = Dom.el( "select" , { class: "form-select form-select-sm play-zone-mode" , attrs: { id: id } ,
      children: [ "tabs" , "stack" ].map( ( mode ) => {
        const option = Dom.el( "option" , { text: I18n.get( "play.layout." + mode ) , attrs: { value: mode } } );
        option.selected = config.mode === mode;
        return option;
      } ) } );
    select.disabled = Boolean( readOnly );
    select.addEventListener( "change" , () => {
      select.blur();
      this.setMode( zone , select.value );
    } );
    return Dom.el( "div" , { class: "play-zone-mode-field" , children: [
      Dom.el( "label" , { class: "visually-hidden" , text: I18n.get( "play.layout.zone_mode" ) , attrs: { for: id } } ) ,
      select ,
    ] } );
  },

  // "+ Add": a menu of everything that may go in the zone and is not there
  // yet, hidden ones first. Picking one moves it here from wherever it was.
  addButton( zone , state , readOnly ) {
    const from = state || this.state;
    const here = from.zones[ zone ].panels;
    const candidates = this.panelNames.filter( ( key ) => !here.includes( key ) && this.allowed( key , zone ) );
    const zoneOf = ( key ) => this.zoneNames.find( ( each ) => from.zones[ each ].panels.includes( key ) );
    const hidden = candidates.filter( ( key ) => zoneOf( key ) === "hidden" );
    const placed = candidates.filter( ( key ) => zoneOf( key ) !== "hidden" );
    const label = I18n.get( "play.layout.add_to" ).replace( "{zone}" , () => this.zoneLabel( zone ) );
    const toggle = Dom.el( "button" , { class: "btn btn-sm btn-outline-primary play-add-toggle" ,
      attrs: { type: "button" , "data-bs-toggle": "dropdown" , "aria-expanded": "false" , "aria-label": label , title: label } ,
      children: [ Dom.el( "i" , { class: "bi bi-plus-lg" , attrs: { "aria-hidden": "true" } } ) , Dom.el( "span" , { text: " " + I18n.get( "play.layout.add" ) } ) ] } );
    toggle.disabled = Boolean( readOnly ) || candidates.length === 0;
    if ( candidates.length === 0 ) toggle.title = I18n.get( "play.layout.add_none" );
    const items = [];
    // At a table on a narrow screen a bulky piece put in the navbar is drawn
    // over the board instead (placeOf); the menu says so rather than seeming
    // to do nothing.
    const narrowBar = !state && this.isBar( zone ) && !Nav.wide.matches;
    const item = ( key ) => {
      const where = zoneOf( key );
      const label = Dom.el( "span" , { class: "me-auto" , text: this.label( key ) } );
      if ( narrowBar && this.panels[ key ].bulky ) {
        label.appendChild( Dom.el( "span" , { class: "d-block small text-body-secondary" , text: I18n.get( "play.layout.add_bulky" ) } ) );
      }
      const button = Dom.el( "button" , { class: "dropdown-item d-flex align-items-center gap-2" , attrs: { type: "button" } , children: [
        this.icon( key ) ,
        label ,
        where === "hidden" ? null : Dom.el( "span" , { class: "small text-body-secondary" , text: this.zoneLabel( where ) } ) ,
      ].filter( Boolean ) } );
      button.addEventListener( "click" , () => this.move( key , zone ) );
      return Dom.el( "li" , { children: [ button ] } );
    };
    const heading = ( key ) => Dom.el( "li" , { children: [ Dom.el( "h6" , { class: "dropdown-header" , text: I18n.get( key ) } ) ] } );
    if ( hidden.length > 0 ) items.push( heading( "play.layout.add_hidden" ) , ...hidden.map( item ) );
    if ( placed.length > 0 ) items.push( heading( "play.layout.add_elsewhere" ) , ...placed.map( item ) );
    const list = Dom.el( "ul" , { class: "dropdown-menu play-add-menu" , children: items } );
    const holder = Dom.el( "div" , { class: "dropdown play-add" , children: [ toggle , list ] } );
    if ( !toggle.disabled ) new bootstrap.Dropdown( toggle , { popperConfig: { strategy: "fixed" } } );
    return holder;
  },

  // The Options tab's own part: the preset, the customize switch, and the
  // list that works without a mouse or on a phone.
  drawEditor() {
    this.fillChooser( Dom.get( "play-layout-preset" ) );
    Dom.get( "play-layout-resizable" ).checked = this.state.resizable;
    const button = Dom.get( "play-layout-customize" );
    button.setAttribute( "aria-pressed" , String( this.customizing ) );
    button.classList.toggle( "active" , this.customizing );
    Dom.text( button.querySelector( "span" ) , I18n.get( this.customizing ? "play.layout.done" : "play.layout.customize" ) );
    Dom.show( Dom.get( "play-layout-editor" ) , this.customizing );
    if ( !this.customizing ) return;
    const row = ( key ) => Dom.el( "li" , { class: "d-flex align-items-center gap-2" , children: [
      this.icon( key ) ,
      Dom.el( "span" , { class: "me-auto text-truncate small" , text: this.label( key ) } ) ,
      this.select( key ) ,
    ] } );
    const heading = ( key ) => Dom.el( "li" , { class: "small fw-semibold text-body-secondary text-uppercase mt-1" , text: I18n.get( key ) } );
    Dom.get( "play-layout-panels" ).replaceChildren(
      heading( "play.layout.group_panels" ) ,
      ...this.panelNames.filter( ( key ) => !this.isPiece( key ) ).map( row ) ,
      heading( "play.layout.group_pieces" ) ,
      ...this.panelNames.filter( ( key ) => this.isPiece( key ) ).map( row ) );
    const tray = Dom.get( "play-layout-hidden" );
    const hidden = this.state.zones.hidden.panels;
    tray.replaceChildren( ...( hidden.length === 0
      ? [ Dom.el( "span" , { class: "small text-body-secondary" , text: I18n.get( "play.layout.hide_here" ) } ) ]
      : hidden.map( ( key ) => {
        const chip = Dom.el( "span" , { class: "badge text-bg-secondary" , text: this.label( key ) } );
        this.draggable( chip , key );
        return chip;
      } ) ) );
  },

  // ---- Events ----

  wire() {
    Dom.get( "play-layout-preset" ).addEventListener( "change" , ( event ) => {
      event.target.blur();
      this.choose( event.target.value );
    } );
    Dom.get( "play-layout-resizable" ).addEventListener( "change" , ( event ) => this.setResizable( event.target.checked ) );
    Dom.get( "play-layout-reset-sizes" ).addEventListener( "click" , () => this.resetSizes() );
    Dom.get( "play-layout-customize" ).addEventListener( "click" , () => this.setCustomizing( !this.customizing ) );
    Dom.get( "play-layout-reset" ).addEventListener( "click" , () => this.reset() );
    Nav.wide.addEventListener( "change" , () => this.apply() );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "play" ) return;
      if ( this.customizing ) this.setCustomizing( false );
      this.flush();
    } );
    window.addEventListener( "pagehide" , () => this.flush( true ) );
    window.addEventListener( "storage" , ( event ) => this.fromOtherTab( event ) );
    this.wireDrag();
    Dom.all( ".play-resizer" ).forEach( ( bar ) => this.wireResizer( bar ) );
  },

  // Where a drop lands in a zone, by the pointer rather than by what is under
  // it: before the first of the zone's items (each marked with attr) that the
  // pointer is above, or left of the middle of on its row. null: at the end.
  // zoneAttr keeps out items of a zone nested inside (the hidden tray).
  dropBefore( zone , attr , zoneAttr , key , event ) {
    const items = Dom.all( "[" + attr + "]" , zone ).filter( ( element ) => {
      if ( element.getAttribute( attr ) === key || element.closest( "[" + zoneAttr + "]" ) !== zone ) return false;
      const rect = element.getBoundingClientRect();
      return rect.width > 0 && rect.height > 0;
    } );
    const found = items.find( ( element ) => {
      const rect = element.getBoundingClientRect();
      if ( event.clientY < rect.top ) return true;
      return event.clientY <= rect.bottom && event.clientX < rect.left + rect.width / 2;
    } );
    return found ? found.getAttribute( attr ) : null;
  },

  wireDrag() {
    const root = document.documentElement;
    const clear = () => Dom.all( ".play-drop-over" ).forEach( ( element ) => element.classList.remove( "play-drop-over" ) );
    document.addEventListener( "dragstart" , ( event ) => {
      const source = event.target.closest && event.target.closest( "[data-drag-panel]" );
      if ( !source ) return;
      this.dragging = source.getAttribute( "data-drag-panel" );
      event.dataTransfer.setData( "text/plain" , this.dragging );
      event.dataTransfer.effectAllowed = "move";
      root.classList.add( "play-dragging" );
    } );
    document.addEventListener( "dragend" , () => {
      this.dragging = null;
      root.classList.remove( "play-dragging" );
      clear();
    } );
    document.addEventListener( "dragover" , ( event ) => {
      if ( this.dragging === null ) return;
      const target = event.target.closest && event.target.closest( "[data-zone]" );
      clear();
      if ( !target || !this.allowed( this.dragging , target.getAttribute( "data-zone" ) ) ) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      target.classList.add( "play-drop-over" );
    } );
    document.addEventListener( "drop" , ( event ) => {
      if ( this.dragging === null ) return;
      const target = event.target.closest && event.target.closest( "[data-zone]" );
      if ( !target ) return;
      const zone = target.getAttribute( "data-zone" );
      if ( !this.allowed( this.dragging , zone ) ) return;
      event.preventDefault();
      const key = this.dragging;
      const before = this.dropBefore( target , "data-panel-key" , "data-zone" , key , event );
      this.dragging = null;
      root.classList.remove( "play-dragging" );
      clear();
      this.move( key , zone , before );
    } );
  },

  // Dragging a zone's inner edge. The size is saved when the drag ends.
  wireResizer( bar ) {
    const shell = bar.closest( ".play-zone" );
    const zone = shell.getAttribute( "data-zone" );
    const horizontal = zone !== "bottom";
    const sign = zone === "right" || zone === "bottom" ? -1 : 1;
    bar.addEventListener( "pointerdown" , ( event ) => {
      event.preventDefault();
      bar.setPointerCapture( event.pointerId );
      const start = horizontal ? event.clientX : event.clientY;
      const size = horizontal ? shell.getBoundingClientRect().width : shell.getBoundingClientRect().height;
      const drag = ( move ) => this.setSize( zone , size + sign * ( ( horizontal ? move.clientX : move.clientY ) - start ) );
      const stop = () => {
        bar.removeEventListener( "pointermove" , drag );
        bar.removeEventListener( "pointerup" , stop );
        bar.removeEventListener( "pointercancel" , stop );
        if ( this.pendingSize ) this.sizeDone();
      };
      bar.addEventListener( "pointermove" , drag );
      bar.addEventListener( "pointerup" , stop );
      bar.addEventListener( "pointercancel" , stop );
    } );
    bar.addEventListener( "keydown" , ( event ) => {
      const grow = horizontal ? ( zone === "left" ? "ArrowRight" : "ArrowLeft" ) : "ArrowUp";
      const shrink = horizontal ? ( zone === "left" ? "ArrowLeft" : "ArrowRight" ) : "ArrowDown";
      if ( event.key !== grow && event.key !== shrink ) return;
      event.preventDefault();
      const current = this.state.zones[ zone ][ this.sized[ zone ].key ];
      this.setSize( zone , current + ( event.key === grow ? this.step : -this.step ) );
      this.sizeDone( "layout-size-" + zone );
    } );
    // A double click puts the zone back to its preset's size.
    bar.addEventListener( "dblclick" , ( event ) => {
      event.preventDefault();
      this.resetSizes( zone );
    } );
  },
};
