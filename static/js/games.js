// The Games screen: the lobby. Create a table, take or give up a seat, open
// one. Any change to any table comes in over /api/games/stream, so every open
// lobby (and play.js) looks again without polling.
const Games = {
  me: null,
  source: null,
  // What the form's lists hold, in order, each with the points it is
  // usually played to: the sea maps (server/engine/sea_modes.go), the scenarios
  // on the home island (rivers.go and the rest) and the Explorers & Pirates
  // voyages (explorers.go). Each list starts with "", for none. scenario2 is a second
  // scenario beside the first.
  maps: {
    sea: { islets: 14 , archipelago: 13 , mist: 12 , divide: 14 , castaways: 13 , weavers: 14 , corsairs: 10 , works: 10 , open: 12 },
    scenario: { fishing: 10 , rivers: 10 , trains: 12 , barbarians: 12 , commerce: 13 },
    scenario2: { fishing: 10 , rivers: 10 , trains: 12 , barbarians: 12 , commerce: 13 },
    voyage: { land_ho: 8 , pirate_lairs: 12 , fish_for_catan: 15 , spices_for_catan: 15 , explorers_and_pirates: 17 },
  },
  // The scenarios Cities & Knights goes with, and what the two are played to
  // (CitiesScenarios in combinations.go). Every sea map takes it, for 2 points
  // more.
  citiesScenarios: { fishing: 13 , rivers: 13 , trains: 15 , commerce: 15 , barbarians: 13 },
  // What two scenarios together are played to (ScenarioPairs in pairs.go), by
  // both ids in the order of the list above.
  pairs: {
    fishing_rivers: 10 , fishing_trains: 12 , fishing_barbarians: 12 , fishing_commerce: 13 , rivers_trains: 12,
    rivers_barbarians: 12 , rivers_commerce: 13 , trains_barbarians: 12 , trains_commerce: 15 , barbarians_commerce: 14,
  },
  // The voyages for at most four players.
  smallVoyages: [ "land_ho" ],

  // The form's controls, and what each is called in a pick and in a reason.
  controls: {
    players: "game-players" , board: "game-board" , sea: "game-sea" , scenario: "game-scenario" , scenario2: "game-scenario2" , voyage: "game-voyage" , turns: "game-turns" ,
    cities: "game-cities" , ports: "game-ports" , events: "game-events" , duel: "game-duel" , friendly: "game-friendly",
  },
  // What does not go together, two controls at a time (clashes in
  // server/engine/combinations.go).
  clashes: [
    [ "scenario" , "cities" , ( pick , games ) => pick.scenario && pick.cities && !games.citiesScenarios[ pick.scenario ] ],
    [ "scenario" , "scenario2" , ( pick ) => pick.scenario2 && pick.scenario === pick.scenario2 ],
    [ "players" , "scenario2" , ( pick ) => pick.scenario2 && pick.players > 4 ],
    ...[ "sea" , "voyage" , "cities" , "duel" ].map( ( other ) => [ "scenario2" , other , ( pick ) => pick.scenario2 && pick[ other ] ] ),
    [ "voyage" , "cities" , ( pick ) => pick.voyage && pick.cities ],
    [ "sea" , "scenario" , ( pick ) => pick.sea && pick.scenario ],
    [ "sea" , "voyage" , ( pick ) => pick.sea && pick.voyage ],
    [ "scenario" , "voyage" , ( pick ) => pick.scenario && pick.voyage ],
    [ "players" , "voyage" , ( pick , games ) => games.smallVoyages.includes( pick.voyage ) && pick.players > 4 ],
    [ "players" , "duel" , ( pick ) => pick.duel && pick.players !== 2 ],
    ...[ "sea" , "voyage" , "cities" ].map( ( other ) => [ "duel" , other , ( pick ) => pick.duel && pick[ other ] ] ),
    ...[ "sea" , "scenario" , "voyage" , "cities" , "duel" ].map( ( other ) => [ "board" , other , ( pick ) => pick.board === "fixed" && pick[ other ] ] ),
    ...[ "sea" , "voyage" , "cities" ].map( ( other ) => [ "events" , other , ( pick ) => pick.events && pick[ other ] ] ),
    ...[ "sea" , "scenario" , "voyage" , "cities" ].map( ( other ) => [ "turns" , other , ( pick ) => pick.turns === "building" && pick[ other ] ] ),
    ...[ "ports" , "friendly" ].map( ( one ) => [ one , "voyage" , ( pick ) => pick[ one ] && pick.voyage ] ),
  ],

  async init( me ) {
    this.me = me;
    Dom.onSubmit( Dom.get( "create-game-form" ) , this.onCreate.bind( this ) );
    Object.entries( this.maps ).forEach( ( [ list , maps ] ) => {
      const option = ( id , key ) => Dom.el( "option" , { text: I18n.get( key ) , attrs: { value: id } } );
      Dom.swap( Dom.get( this.controls[ list ] ) , option( "" , "games.no_" + list ) , ...Object.keys( maps ).map( ( id ) => option( id , "games.maps." + id ) ) );
    } );
    // Five or six seats suggest the large board and allow paired turns; the
    // host can still pick any board.
    Dom.get( "game-players" ).addEventListener( "change" , () => this.seatsChanged() );
    [ "sea" , "scenario" , "scenario2" , "voyage" , "cities" , "ports" ].forEach( ( key ) => Dom.get( this.controls[ key ] ).addEventListener( "change" , () => this.formChanged( true ) ) );
    [ "board" , "turns" , "events" , "duel" , "friendly" ].forEach( ( key ) => Dom.get( this.controls[ key ] ).addEventListener( "change" , () => this.formChanged( false ) ) );
    this.formChanged( false );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "games" ) this.refresh();
    } );
    // Someone's avatar or name changed: the seats show it.
    window.addEventListener( "people-changed" , () => {
      if ( Nav.current() === "games" ) this.refresh();
    } );
    this.listen();
    await this.refresh();
  },

  // One EventSource for the whole page. Event "game" carries the game's id.
  listen() {
    if ( typeof EventSource === "undefined" ) return;
    this.source = new EventSource( "/api/games/stream" );
    this.source.addEventListener( "game" , ( event ) => {
      if ( Nav.current() === "games" ) this.refreshSoon();
      window.dispatchEvent( new CustomEvent( "game-changed" , { detail: { id: event.data } } ) );
    } );
    // A tab in the background loads nothing; it catches up when shown.
    document.addEventListener( "visibilitychange" , () => {
      if ( !document.hidden && this.stale && Nav.current() === "games" ) this.refreshSoon();
    } );
  },

  // Bots change a game every second or so, and every change is an event: the
  // list loads at most once every refreshGap ms, the last change included,
  // and not at all while the tab is hidden, so it stays well inside the
  // server's request limit beside an open table.
  refreshGap: 3000,
  refreshTimer: null,
  refreshedAt: 0,
  stale: false,
  refreshSoon() {
    if ( document.hidden ) {
      this.stale = true;
      return;
    }
    if ( this.refreshTimer ) return;
    const wait = Math.max( 0 , this.refreshedAt + this.refreshGap - Date.now() );
    this.refreshTimer = setTimeout( () => {
      this.refreshTimer = null;
      this.refreshedAt = Date.now();
      this.stale = false;
      if ( Nav.current() === "games" ) this.refresh();
    } , wait );
  },

  // What the form says now.
  picked() {
    const value = ( key ) => Dom.get( this.controls[ key ] ).value;
    const checked = ( key ) => Dom.get( this.controls[ key ] ).checked;
    return {
      players: Number( value( "players" ) ) , board: value( "board" ) , sea: value( "sea" ) , scenario: value( "scenario" ) , scenario2: value( "scenario2" ) , voyage: value( "voyage" ) , turns: value( "turns" ) ,
      cities: checked( "cities" ) , ports: checked( "ports" ) , events: checked( "events" ) , duel: checked( "duel" ) , friendly: checked( "friendly" ),
    };
  },

  // The controls that stand in the way of setting key to value.
  blockers( pick , key , value ) {
    const trial = Object.assign( {} , pick , { [ key ]: value } );
    return this.clashes.filter( ( [ a , b , bad ] ) => ( a === key || b === key ) && bad( trial , this ) )
      .map( ( [ a , b ] ) => ( a === key ? b : a ) );
  },

  // What a control is set to, as a reason names it.
  blockerName( pick , key ) {
    if ( this.maps[ key ] && key !== "scenario2" ) return I18n.get( "games.maps." + pick[ key ] );
    return I18n.get( "games.clash_names." + key );
  },

  // Says under a control why it, or some of its choices, cannot be picked; ""
  // hides the line.
  why( key , text ) {
    const line = Dom.get( this.controls[ key ] + "-why" );
    Dom.text( line , text );
    Dom.show( line , text !== "" );
  },

  seatsChanged() {
    const many = this.picked().players >= 5;
    const board = Dom.get( "game-board" );
    if ( many && board.value === "standard" ) board.value = "large";
    if ( !many && board.value === "large" ) board.value = "standard";
    // Only five or six take turns any other way.
    if ( !many ) Dom.get( "game-turns" ).value = "paired";
    this.formChanged( false );
  },

  // After any change: what clashes with it is greyed out, with the reason, so
  // nothing already chosen is ever undone. suggest sets the usual points.
  formChanged( suggest ) {
    // The second scenario takes the place of a first one taken away.
    const first = Dom.get( "game-scenario" );
    const second = Dom.get( "game-scenario2" );
    if ( !first.value && second.value ) {
      first.value = second.value;
      second.value = "";
    }
    const own = this.picked();
    // A scenario or a voyage has its own board: this is the size it will be.
    const board = Dom.get( "game-board" );
    if ( own.scenario || own.voyage ) board.value = own.players >= 5 ? "large" : "standard";
    if ( own.duel ) board.value = "standard";
    const pick = this.picked();
    const say = ( key , other ) => {
      const text = Table.fill( "games.clash." + key , { what: this.blockerName( pick , other ) } );
      return text.charAt( 0 ).toUpperCase() + text.slice( 1 );
    };
    [ "cities" , "ports" , "events" , "duel" , "friendly" ].forEach( ( key ) => {
      const other = pick[ key ] ? undefined : this.blockers( pick , key , true )[ 0 ];
      Dom.get( this.controls[ key ] ).disabled = Boolean( other );
      this.why( key , !other ? "" : other === "players" ? I18n.get( "games.clash.two_players" ) : say( "not_with" , other ) );
    } );
    [ "players" , "board" , "sea" , "scenario" , "scenario2" , "voyage" , "turns" ].forEach( ( key ) => {
      const select = Dom.get( this.controls[ key ] );
      // How many choices each control rules out; the reason names the one that
      // rules out the most.
      const counts = {};
      const options = Array.from( select.options );
      options.forEach( ( option ) => {
        const found = option.selected ? [] : this.blockers( pick , key , key === "players" ? Number( option.value ) : option.value );
        option.disabled = found.length > 0;
        // That the two scenarios differ needs no reason.
        found.filter( ( other ) => !( key.startsWith( "scenario" ) && other.startsWith( "scenario" ) ) ).forEach( ( other ) => { counts[ other ] = ( counts[ other ] || 0 ) + 1; } );
      } );
      const others = Object.keys( counts ).sort( ( a , b ) => counts[ b ] - counts[ a ] );
      const closed = options.filter( ( option ) => option.disabled ).length;
      select.disabled = closed > 0 && closed === options.length - 1;
      let text = others.length ? say( select.disabled ? "not_with" : "some" , others[ 0 ] ) : "";
      if ( key === "players" && others.length ) text = say( "players" , others[ 0 ] );
      this.why( key , text );
    } );
    const map = pick.sea ? "sea" : pick.scenario ? "scenario" : pick.voyage ? "voyage" : pick.duel ? "duel" : "";
    if ( map ) {
      board.disabled = true;
      this.why( "board" , say( "own_board" , map ) );
    }
    if ( !pick.scenario ) {
      second.disabled = true;
      this.why( "scenario2" , I18n.get( "games.clash.first_scenario" ) );
    }
    if ( pick.players < 5 ) {
      Dom.get( "game-turns" ).disabled = true;
      this.why( "turns" , "" );
    }
    this.describe( pick );
    if ( suggest ) Dom.get( "game-points" ).value = String( this.usualPoints( pick ) );
  },

  // The two scenarios picked, as pairs and pair_help name them; "" for one.
  pairOf( pick ) {
    if ( !pick.scenario || !pick.scenario2 ) return "";
    return Object.keys( this.maps.scenario ).filter( ( id ) => id === pick.scenario || id === pick.scenario2 ).join( "_" );
  },

  // The lines that say what the maps chosen change, and what they change in
  // Cities & Knights.
  describe( pick ) {
    const id = pick.sea || pick.scenario || pick.voyage || "base";
    const lines = [ I18n.get( "games.map_help." + id ) ];
    const pair = this.pairOf( pick );
    if ( pair ) lines.push( I18n.get( "games.map_help." + pick.scenario2 ) , I18n.get( "games.pair_help." + pair ) );
    if ( pick.cities && pick.scenario ) lines.push( I18n.get( "games.combo_help." + pick.scenario ) );
    Dom.swap( Dom.get( "game-sea-help" ) , ...lines.map( ( text ) => Dom.el( "div" , { class: "mb-1" , text: text } ) ) );
  },

  // What these choices are usually played to (UsualPoints in combinations.go);
  // harbor lord adds one.
  usualPoints( pick ) {
    let points = pick.cities ? 13 : 10;
    if ( pick.sea ) points = this.maps.sea[ pick.sea ] + ( pick.cities ? 2 : 0 );
    if ( pick.scenario ) points = pick.cities ? this.citiesScenarios[ pick.scenario ] : this.maps.scenario[ pick.scenario ];
    if ( this.pairOf( pick ) ) points = this.pairs[ this.pairOf( pick ) ];
    if ( pick.voyage ) points = this.maps.voyage[ pick.voyage ];
    return Math.min( 17 , points + ( pick.ports ? 1 : 0 ) );
  },

  // A short line of a game's settings: "Huge board · 12 points · friendly bandit".
  summary( game ) {
    const options = game.options || {};
    const board = options.fixed ? "fixed" : ( options.board || "standard" );
    const map = options.sea || options.scenario;
    const names = [ map , options.scenario2 ].filter( Boolean ).map( ( id ) => I18n.get( "games.maps." + id ) );
    const parts = [ names.length ? names.join( " + " ) : I18n.get( "games.summary_board_" + board ) ,
      I18n.get( "games.summary_points" ).replace( "{n}" , String( options.win_points || 10 ) ) ];
    if ( options.cities ) parts.splice( 1 , 0 , I18n.get( "games.cities_name" ) );
    if ( options.discard_limit && options.discard_limit !== 7 ) parts.push( I18n.get( "games.summary_discard" ).replace( "{n}" , String( options.discard_limit ) ) );
    if ( options.ports ) parts.push( I18n.get( "games.summary_ports" ) );
    if ( options.events ) parts.push( I18n.get( "games.summary_events" ) );
    if ( options.duel ) parts.push( I18n.get( "games.summary_duel" ) );
    if ( options.friendly_robber ) parts.push( I18n.get( "games.summary_friendly" ) );
    if ( options.paired && game.max_players >= 5 ) parts.push( I18n.get( "games.summary_paired" ) );
    if ( options.building && game.max_players >= 5 ) parts.push( I18n.get( "games.summary_building" ) );
    if ( options.takebacks && options.takebacks !== "off" ) parts.push( I18n.get( "games.summary_takebacks_" + options.takebacks ) );
    if ( options.same_dice ) parts.push( I18n.get( "games.summary_same_dice" ) );
    return parts.join( I18n.get( "games.summary_separator" ) );
  },

  // The host, or an admin, may rename or delete a table, in any status.
  canManage( game ) {
    if ( document.documentElement.hasAttribute( "data-view-only" ) ) return false;
    return game.host_id === this.me.id || App.isAdmin( this.me );
  },

  // The host or an admin removes a game for everyone, after asking. A table
  // still open or in play gets the stronger question. The server keeps it
  // restorable for a few minutes, so the toast offers Undo and Ctrl+Z works.
  async remove( game ) {
    const question = game.status === "finished" ? "games.delete_confirm" : "games.delete_confirm_active";
    if ( !( await Dom.confirm( I18n.get( question ).replace( "{name}" , () => game.name ) ) ) ) return false;
    try {
      await Api.deleteGame( game.id );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    if ( Nav.current() === "games" ) await this.refresh();
    Undo.record( {
      label: I18n.get( "undo.deleted_game" ),
      toast: true,
      // Undo from wherever it was deleted lands on the games list.
      screen: "games",
      undo: async () => { await Api.restoreGame( game.id ); if ( Nav.current() === "games" ) await this.refresh(); },
      redo: async () => { await Api.deleteGame( game.id ); if ( Nav.current() === "games" ) await this.refresh(); },
    } );
    return true;
  },

  seated( game ) {
    return game.seats.some( ( seat ) => seat.user_id === this.me.id );
  },

  status( game ) {
    const tone = { lobby: "primary" , playing: "success" , finished: "secondary" }[ game.status ] || "secondary";
    return Dom.badge( I18n.get( "games.status_" + game.status ) , tone );
  },

  actions( game ) {
    const buttons = [
      Dom.el( "a" , { class: "btn btn-sm btn-outline-primary" , text: I18n.get( "games.open_button" ) , attrs: { href: "/games/" + encodeURIComponent( game.id ) } } ),
    ];
    if ( game.status === "lobby" && !this.seated( game ) && game.seats.length < game.max_players ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-primary" , text: I18n.get( "games.join_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.join( game ) ) } } ) );
    }
    if ( game.status === "lobby" && this.seated( game ) ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "games.leave_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.leave( game ) ) } } ) );
    }
    if ( this.canManage( game ) ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-danger" , text: I18n.get( "games.delete_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.remove( game ) ) } } ) );
    }
    return Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } );
  },

  // The name edits in place for the host or an admin, with undo. It is
  // someone's own text, and Dom.editable builds with textContent.
  nameCell( game ) {
    if ( !this.canManage( game ) ) return Dom.el( "div" , { text: game.name } );
    return Dom.editable( game.name , {
      label: I18n.get( "games.rename_label" ),
      maxLength: 80,
      save: async ( value ) => {
        const previous = game.name;
        const reply = await Api.renameGame( game.id , value );
        const renamed = reply.game.name;
        if ( renamed === previous ) return previous;
        game.name = renamed;
        Undo.record( {
          label: I18n.get( "undo.game_rename" ),
          toast: true,
          undo: async () => { await Api.renameGame( game.id , previous ); await this.refresh(); },
          redo: async () => { await Api.renameGame( game.id , renamed ); await this.refresh(); },
        } );
        return renamed;
      },
    } );
  },

  row( game ) {
    const players = I18n.get( "games.players_count" )
      .replace( "{seated}" , String( game.seats.length ) )
      .replace( "{max}" , String( game.max_players ) );
    return Dom.el( "tr" , { attrs: { "data-key": "game-" + game.id } , children: [
      Dom.el( "td" , { children: [ Dom.el( "div" , { children: [ this.nameCell( game ) ] } ) , Dom.el( "div" , { class: "small text-body-secondary" , text: this.summary( game ) } ) ] } ),
      Dom.el( "td" , { children: [ Dom.el( "div" , { class: "d-flex align-items-center gap-2" , children: [
        Dom.el( "span" , { class: "avatar-stack" , children: game.seats.map( ( seat ) => Avatar.of( seat.user_id , seat.name , "sm" ) ) } ),
        Dom.el( "span" , { text: players } ),
      ] } ) ] } ),
      Dom.el( "td" , { children: [ this.status( game ) ] } ),
      Dom.el( "td" , { children: [ this.actions( game ) ] } ),
    ] } );
  },

  async refresh() {
    const body = Dom.get( "games-table" ).querySelector( "tbody" );
    await Pager.load( "games-table" , "games" , ( offset ) => Api.listGames( offset ) ,
      ( game ) => body.appendChild( this.row( game ) ) );
  },

  async onCreate( event ) {
    event.preventDefault();
    const form = Dom.get( "create-game-form" );
    const name = Dom.get( "game-name" ).value.trim();
    const pick = this.picked();
    const players = pick.players;
    // The base game leaves sea and scenario out: the API knows only their ids.
    const options = {
      sea: pick.sea || undefined,
      scenario: pick.scenario || pick.voyage || undefined,
      scenario2: pick.scenario2 || undefined,
      board: pick.board === "fixed" ? ( players >= 5 ? "large" : "standard" ) : pick.board,
      fixed: pick.board === "fixed",
      cities: pick.cities,
      win_points: Number( Dom.get( "game-points" ).value ),
      discard_limit: Number( Dom.get( "game-discard" ).value ),
      friendly_robber: pick.friendly,
      ports: pick.ports,
      events: pick.events,
      duel: pick.duel,
      paired: pick.turns === "paired",
      building: pick.turns === "building",
      takebacks: Dom.get( "game-takebacks" ).value,
      same_dice: Dom.get( "game-same-dice" ).value === "same",
    };
    let game = null;
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_create" ),
        do: async () => {
          const reply = await Api.createGame( name , players , options );
          game = reply.game;
        },
        undo: async () => { if ( game ) await Api.leaveGame( game.id ); },
      } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    form.reset();
    this.formChanged( false );
    Undo.saved( form );
    Dom.toast( I18n.get( "games.created_toast" ) , "ok" );
    await this.refresh();
  },

  async join( game ) {
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_join" ),
        toast: true,
        do: () => Api.joinGame( game.id ),
        undo: () => Api.leaveGame( game.id ),
      } );
      Dom.toast( I18n.get( "games.joined_toast" ).replace( "{name}" , () => game.name ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    await this.refresh();
  },

  async leave( game ) {
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_leave" ),
        toast: true,
        do: () => Api.leaveGame( game.id ),
        undo: () => Api.joinGame( game.id ),
      } );
      Dom.toast( I18n.get( "games.left_toast" ).replace( "{name}" , () => game.name ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    await this.refresh();
  },
};
