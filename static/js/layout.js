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
//   board         floating over the board, each piece in its usual spot
//   bar_left, bar_center, bar_right
//                 the navbar's #play-tools, at its left, center or right
//   hidden        out of the way (options never goes here, so the way back to
//                 this screen's settings is always there)
//
// In a side or bottom zone the pieces flow in a row above the panels, which
// show as tabs or as a stack. Panels never go in the navbar or over the board.
//
// The layout is one JSON object, kept in the account (POST /api/account/layout,
// read back in /api/me as game_layout) and cached in localStorage:
//
//   { "v": 2, "preset": "classic", "custom": false,
//     "zones": { "left":       { "mode": "tabs", "width": 288, "panels": [] },
//                "right":      { "mode": "tabs", "width": 288, "panels": [ "players" , "chat" , "log" , "options" ] },
//                "bottom":     { "mode": "tabs", "height": 220, "panels": [] },
//                "board":      { "panels": [ "status" , "dice" , "trade" , "actions" , "roll" , ... ] },
//                "bar_left":   { "panels": [] },
//                "bar_center": { "panels": [] },
//                "bar_right":  { "panels": [] },
//                "hidden":     { "panels": [] } },
//     "autohide": false, "side_hidden": false }
//
// mode is "tabs" or "stack" (sections that fold). normalize() cleans anything
// it is given. The elements are moved, never rebuilt, so table.js and play.js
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
  dots: {},
  nodes: {},
  saveTimer: null,
  dragging: null,
  cacheKey: "play-layout",
  oldKeys: [ "play-side-hidden" , "play-autohide" , "play-toolbar" ],
  saveDelay: 500,
  step: 16,

  zoneNames: [ "left" , "right" , "bottom" , "board" , "bar_left" , "bar_center" , "bar_right" , "hidden" ],
  barZones: [ "bar_left" , "bar_center" , "bar_right" ],
  sized: { left: { key: "width" , min: 200 , max: 520 , fallback: 288 } ,
           right: { key: "width" , min: 200 , max: 520 , fallback: 288 } ,
           bottom: { key: "height" , min: 120 , max: 480 , fallback: 220 } },
  panelNames: [ "players" , "chat" , "log" , "options" ,
                "status" , "dice" , "trade" , "actions" , "roll" , "end_turn" , "hand" , "builds" , "trade_button" , "cards" ],
  // host: where a piece sits over the board. bulky: too big for the navbar on
  // a narrow screen, so it floats over the board there.
  panels: {
    players: { icon: "bi-people" , node: "panel-players" },
    chat: { icon: "bi-chat-dots" , node: "panel-chat" , dot: true },
    log: { icon: "bi-journal-text" , node: "panel-log" },
    options: { icon: "bi-sliders" , node: "panel-options" , keep: true },
    status: { icon: "bi-info-circle" , node: "table-status" , piece: true , host: "table-top-start" },
    dice: { icon: "bi-dice-5" , node: "table-dice" , piece: true , host: "table-top-end" },
    trade: { icon: "bi-card-text" , node: "table-trade" , piece: true , host: "board-stage" , bulky: true },
    actions: { icon: "bi-exclamation-triangle" , node: "table-actions" , piece: true , host: "table-dock-main" },
    roll: { icon: "bi-dice-3" , node: "table-roll" , piece: true , host: "table-dock-main" },
    end_turn: { icon: "bi-skip-end" , node: "table-end" , piece: true , host: "table-dock-main" },
    hand: { icon: "bi-hand-index" , node: "table-hand" , piece: true , host: "table-dock-main" , bulky: true },
    builds: { icon: "bi-hammer" , node: "table-builds" , piece: true , host: "table-dock-side" , bulky: true },
    trade_button: { icon: "bi-arrow-left-right" , node: "table-offer" , piece: true , host: "table-dock-side" },
    cards: { icon: "bi-postcard" , node: "table-cards" , piece: true , host: "table-dock-foot" , bulky: true },
  },
  // The pieces that make the old "dock" (everything but status, dice, trade).
  dockPieces: [ "actions" , "roll" , "end_turn" , "hand" , "builds" , "trade_button" , "cards" ],
  presetNames: [ "classic" , "compact" , "board_focus" , "two_sided" ],

  // A fresh copy of a preset: every zone, in the shape normalize() keeps.
  preset( name ) {
    const side = ( panels , mode ) => ( { mode: mode || "tabs" , width: 288 , panels: panels } );
    const zones = {
      left: side( [] ),
      right: side( [ "players" , "chat" , "log" , "options" ] ),
      bottom: { mode: "tabs" , height: 220 , panels: [] },
      board: { panels: [ "status" , "dice" , "trade" ].concat( this.dockPieces ) },
      bar_left: { panels: [] },
      bar_center: { panels: [] },
      bar_right: { panels: [] },
      hidden: { panels: [] },
    };
    let autohide = false;
    if ( name === "compact" ) {
      zones.bottom.panels = [ "hand" , "cards" , "builds" , "trade_button" , "actions" , "roll" , "end_turn" ];
      zones.bottom.height = 140;
      zones.board.panels = [ "status" , "dice" , "trade" ];
    } else if ( name === "board_focus" ) {
      autohide = true;
      zones.board.panels = [ "trade" ];
      zones.bar_left.panels = [ "status" , "dice" ];
      zones.bar_center.panels = [ "actions" , "roll" , "end_turn" ];
      zones.bar_right.panels = [ "hand" , "cards" , "builds" , "trade_button" ];
    } else if ( name === "two_sided" ) {
      zones.left = side( [ "players" , "log" ] , "stack" );
      zones.right = side( [ "chat" , "options" ] );
    } else {
      name = "classic";
    }
    return { v: 2 , preset: name , custom: false , zones: zones , autohide: autohide , side_hidden: false };
  },

  isPiece( key ) {
    return Boolean( this.panels[ key ] && this.panels[ key ].piece );
  },

  isBar( zone ) {
    return this.barZones.includes( zone );
  },

  // Pieces go anywhere; panels only beside or under the board (and options
  // is never hidden).
  allowed( key , zone ) {
    const panel = this.panels[ key ];
    if ( !panel || !this.zoneNames.includes( zone ) ) return false;
    if ( panel.piece ) return true;
    if ( zone === "hidden" ) return !panel.keep;
    return Boolean( this.sized[ zone ] );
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
      v: 2,
      preset: name,
      custom: source.custom === true,
      zones: zones,
      autohide: source.autohide === true,
      side_hidden: source.side_hidden === true,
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
    this.bars = {
      bar_left: Dom.get( "play-tools-left" ),
      bar_center: Dom.get( "play-tools-center" ),
      bar_right: Dom.get( "play-tools-right" ),
    };
    this.holder = Dom.get( "play-panels" );
    this.panelNames.forEach( ( key ) => {
      const node = this.node( key );
      if ( this.isPiece( key ) ) node.setAttribute( "data-panel-key" , key );
    } );
    this.dots.chat = Dom.el( "span" , { class: "chat-dot ms-1" , attrs: { id: "play-chat-dot" } } );
    this.dots.chat.hidden = true;

    let raw = me.game_layout;
    let upload = false;
    if ( !raw ) {
      raw = this.cached();
      if ( !raw ) raw = this.migrate();
      upload = Boolean( raw );
    }
    this.dropOldKeys();
    this.state = this.normalize( raw );

    this.wire();
    this.apply();
    if ( upload ) this.save();
  },

  cached() {
    try {
      const saved = JSON.parse( window.localStorage.getItem( this.cacheKey ) );
      if ( saved && saved.u === this.me.id && saved.layout ) return saved.layout;
    } catch ( error ) { /* storage blocked or not JSON: no cache */ }
    return null;
  },

  cache() {
    try {
      window.localStorage.setItem( this.cacheKey , JSON.stringify( { u: this.me.id , layout: this.state } ) );
    } catch ( error ) { /* storage blocked: it just is not cached */ }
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
    const layout = this.preset( "classic" );
    layout.side_hidden = hidden;
    layout.autohide = autohide;
    if ( toolbar ) {
      layout.custom = true;
      layout.zones.board.panels = [ "trade" ];
      layout.zones.bar_left.panels = [ "status" , "dice" ];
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
  // on a narrow screen (it has no room), so it floats over the board there.
  placeOf( key ) {
    const zone = this.zoneOf( key );
    if ( this.isBar( zone ) && this.panels[ key ].bulky && !Nav.wide.matches ) return "board";
    return zone;
  },

  // The panels drawn in a zone, in order (bulky pieces sent down from the
  // navbar on a narrow screen come last on the board).
  listOf( zone ) {
    const own = this.state.zones[ zone ].panels.filter( ( key ) => this.placeOf( key ) === zone );
    if ( zone !== "board" ) return own;
    const sent = [];
    this.barZones.forEach( ( bar ) => this.state.zones[ bar ].panels.forEach( ( key ) => {
      if ( this.placeOf( key ) === "board" ) sent.push( key );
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
    if ( zone === "board" || this.isBar( zone ) || this.isPiece( key ) ) return true;
    if ( zone === "hidden" ) return false;
    if ( this.state.zones[ zone ].mode === "stack" ) return !this.collapsed.has( key );
    return this.active[ zone ] === key;
  },

  // The side zone the panel button opens on a narrow screen.
  sideId() {
    return this.has( "right" ) || !this.has( "left" ) ? "play-side" : "play-left";
  },

  // ---- Changing it ----

  touch() {
    this.state.custom = true;
    this.apply();
    this.save();
  },

  setPreset( name ) {
    if ( !this.presetNames.includes( name ) ) return;
    const keep = this.state.side_hidden;
    this.state = this.normalize( this.preset( name ) );
    this.state.side_hidden = keep;
    this.active = {};
    this.apply();
    this.save();
  },

  reset() {
    this.setPreset( this.state.preset );
  },

  move( key , zone , before ) {
    if ( !this.allowed( key , zone ) ) return;
    this.relocate( key , zone , before );
    this.touch();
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
    this.state.zones[ zone ].mode = mode;
    this.touch();
  },

  // "Tools in the top bar": the status line and dice at the bar's left, the
  // moves at its right (or all of them back over the board).
  setToolbar( on ) {
    [ "status" , "dice" ].forEach( ( key ) => this.relocate( key , on ? "bar_left" : "board" ) );
    this.dockPieces.forEach( ( key ) => this.relocate( key , on ? "bar_right" : "board" ) );
    this.touch();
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

  setSize( zone , value ) {
    const rule = this.sized[ zone ];
    this.state.zones[ zone ][ rule.key ] = this.clamp( zone , value );
    this.sizeStyle( zone );
  },

  // A size picked somewhere other than a zone's edge (the Table layout
  // screen): set, marked custom, and saved.
  resize( zone , value ) {
    this.setSize( zone , value );
    this.state.custom = true;
    this.drawEditor();
    this.announceLayout();
    this.save();
  },

  sizeStyle( zone ) {
    const rule = this.sized[ zone ];
    this.shell[ zone ].style.setProperty( "--zone-" + rule.key , this.state.zones[ zone ][ rule.key ] + "px" );
  },

  // ---- Saving ----

  save() {
    this.cache();
    clearTimeout( this.saveTimer );
    this.saveTimer = setTimeout( () => this.flush() , this.saveDelay );
  },

  async flush() {
    if ( this.saveTimer === null ) return;
    clearTimeout( this.saveTimer );
    this.saveTimer = null;
    try {
      await Api.setLayout( this.state );
    } catch ( error ) {
      App.showError( I18n.get( "play.layout.save_failed" ) + " " + error.message );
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

  classes() {
    const root = document.documentElement;
    root.classList.toggle( "play-side-hidden" , this.state.side_hidden );
    root.classList.toggle( "play-autohide" , this.state.autohide && root.classList.contains( "play-mode" ) );
    root.classList.toggle( "play-toolbar" , [ "status" , "dice" ].every( ( key ) => this.placeOf( key ) !== "board" ) );
    root.classList.toggle( "play-toolbar-dock" , this.dockPieces.every( ( key ) => this.placeOf( key ) !== "board" ) );
    root.classList.toggle( "play-has-left" , this.has( "left" ) );
    root.classList.toggle( "play-customizing" , this.customizing );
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
    this.listOf( "board" ).forEach( ( key ) => Dom.get( this.panels[ key ].host ).appendChild( this.node( key ) ) );
    this.barZones.forEach( ( zone ) => this.bars[ zone ].replaceChildren( ...this.listOf( zone ).map( ( key ) => this.node( key ) ) ) );
    [ "left" , "right" , "bottom" ].forEach( ( zone ) => this.drawZone( zone ) );
    const left = this.has( "left" );
    const right = this.has( "right" );
    Dom.show( Dom.get( "play-left-toggle" ) , left && right );
    Dom.show( Dom.get( "play-panel-toggle" ) , left || right );
    Dom.get( "play-panel-toggle" ).setAttribute( "aria-controls" , this.sideId() );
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
    if ( this.customizing ) children.push( this.zoneHead( zone ) );
    if ( all.length === 0 ) children.push( Dom.el( "p" , { class: "play-zone-hint text-body-secondary small mb-0" , text: I18n.get( "play.layout.empty_zone" ) } ) );
    if ( pieces.length > 0 ) children.push( Dom.el( "div" , { class: "play-pieces" , children: pieces.map( ( key ) => this.node( key ) ) } ) );
    if ( keys.length > 0 ) children.push( config.mode === "stack" ? this.stack( zone , keys ) : this.tabs( zone , keys ) );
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
    const config = this.state.zones[ zone ];
    const group = Dom.el( "div" , { class: "btn-group btn-group-sm" , attrs: { role: "group" , "aria-label": I18n.get( "play.layout.zone_mode" ) + ": " + this.zoneLabel( zone ) } } );
    [ "tabs" , "stack" ].forEach( ( mode ) => {
      const on = config.mode === mode;
      const button = Dom.el( "button" , { class: "btn btn-outline-primary" + ( on ? " active" : "" ) , text: I18n.get( "play.layout." + mode ) ,
        attrs: { type: "button" , "aria-pressed": String( on ) } } );
      button.addEventListener( "click" , () => { if ( !on ) this.setMode( zone , mode ); } );
      group.appendChild( button );
    } );
    return Dom.el( "div" , { class: "play-zone-head d-flex align-items-center gap-2" ,
      children: [ Dom.el( "span" , { class: "me-auto small fw-semibold text-uppercase" , text: this.zoneLabel( zone ) } ) , group ] } );
  },

  // The Options tab's own part: the preset, the customize switch, and the
  // list that works without a mouse or on a phone.
  drawEditor() {
    const select = Dom.get( "play-layout-preset" );
    select.replaceChildren( ...this.presetNames.map( ( name ) => {
      let text = I18n.get( "play.layout.presets." + name );
      if ( name === this.state.preset && this.state.custom ) text += " (" + I18n.get( "play.layout.custom" ).toLowerCase() + ")";
      const option = Dom.el( "option" , { text: text , attrs: { value: name } } );
      option.selected = name === this.state.preset;
      return option;
    } ) );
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
    Dom.get( "play-layout-preset" ).addEventListener( "change" , ( event ) => this.setPreset( event.target.value ) );
    Dom.get( "play-layout-customize" ).addEventListener( "click" , () => this.setCustomizing( !this.customizing ) );
    Dom.get( "play-layout-reset" ).addEventListener( "click" , () => this.reset() );
    Nav.wide.addEventListener( "change" , () => this.apply() );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "play" ) return;
      if ( this.customizing ) this.setCustomizing( false );
      this.flush();
    } );
    window.addEventListener( "pagehide" , () => this.flush() );
    this.wireDrag();
    Dom.all( ".play-resizer" ).forEach( ( bar ) => this.wireResizer( bar ) );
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
      const next = event.target.closest( "[data-panel-key]" );
      const before = next && target.contains( next ) && next.getAttribute( "data-panel-key" ) !== key ? next.getAttribute( "data-panel-key" ) : null;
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
        this.state.custom = true;
        this.drawEditor();
        this.save();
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
      this.state.custom = true;
      this.drawEditor();
      this.save();
    } );
  },
};
