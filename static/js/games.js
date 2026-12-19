// The Games screen: the lobby. Create a table, take or give up a seat, open
// one. Any change to any table comes in over /api/games/stream, so every open
// lobby (and play.js) looks again without polling.
const Games = {
  me: null,
  source: null,
  // What the server says a game can be made of (GET /api/games/setup): the maps
  // with the points they are usually played to, and what does not go together.
  setup: null,

  // The form's controls, and what each is called in a pick and in a reason.
  controls: {
    players: "game-players" , board: "game-board" , sea: "game-sea" , scenario: "game-scenario" , scenario2: "game-scenario2" , voyage: "game-voyage" , turns: "game-turns" ,
    cities: "game-cities" , ports: "game-ports" , events: "game-events" , duel: "game-duel" , friendly: "game-friendly",
  },
  // The form's lists, each the ids it offers: scenario and scenario2 are the
  // scenarios on the home island, voyage the Explorers & Pirates ones. The
  // first list ends with "all", every scenario on the home island in one game.
  lists() {
    const ids = ( voyage ) => this.setup.scenarios.filter( ( one ) => one.voyage === voyage ).map( ( one ) => one.id );
    return { sea: this.setup.sea.map( ( one ) => one.id ) , scenario: ids( false ).concat( "all" ) , scenario2: ids( false ) , voyage: ids( true ) };
  },
  scenarioOf( id ) { return this.setup.scenarios.find( ( one ) => one.id === id ); },
  // The scenarios of a pick, in the server's order.
  scenariosOf( pick ) {
    if ( pick.scenario === "all" ) return this.setup.scenarios.filter( ( one ) => !one.voyage ).map( ( one ) => one.id );
    return this.setup.scenarios.map( ( one ) => one.id ).filter( ( id ) => [ pick.scenario , pick.scenario2 , pick.voyage ].includes( id ) );
  },
  // The set these scenarios make, if they can be played together.
  setOf( ids ) { return this.setup.sets.find( ( set ) => set.scenarios.join() === ids.join() ); },

  // The controls that give a pick each part the server's clashes name; none
  // when it does not have it.
  controlsOf( pick , part ) {
    const set = ( ...keys ) => keys.filter( ( key ) => pick[ key ] );
    switch ( part ) {
      case "scenario": return set( "scenario" , "voyage" );
      case "together": return pick.scenario === "all" ? [ "scenario" ] : set( "scenario2" );
      case "fixed": return pick.board === "fixed" ? [ "board" ] : [];
      case "building": return pick.turns === "building" ? [ "turns" ] : [];
      default: return set( part );
    }
  },

  // What does not go together in a pick, two controls at a time.
  clashesOf( pick ) {
    const found = [];
    const all = ( ones , others ) => ones.forEach( ( one ) => others.forEach( ( other ) => found.push( [ one , other ] ) ) );
    this.setup.clashes.forEach( ( clash ) => clash.others.forEach( ( other ) => all( this.controlsOf( pick , clash.part ) , this.controlsOf( pick , other ) ) ) );
    const everything = pick.scenario === "all";
    const chosen = [ "scenario" , "scenario2" , "voyage" ].filter( ( key ) => pick[ key ] && pick[ key ] !== "all" );
    if ( everything && pick.voyage ) found.push( [ "scenario" , "voyage" ] );
    chosen.forEach( ( key , i ) => {
      const scenario = this.scenarioOf( pick[ key ] );
      if ( pick.cities && !scenario.cities_points ) found.push( [ key , "cities" ] );
      if ( pick.players > scenario.max_players ) found.push( [ "players" , key ] );
      chosen.slice( i + 1 ).forEach( ( other ) => {
        if ( pick[ key ] === pick[ other ] || !this.setOf( this.scenariosOf( { [ key ]: pick[ key ] , [ other ]: pick[ other ] } ) ) ) found.push( [ key , other ] );
      } );
    } );
    const set = this.setOf( this.scenariosOf( pick ) );
    if ( set && pick.players > set.max_players ) found.push( [ "players" , everything ? "scenario" : "scenario2" ] );
    if ( pick.duel && pick.players !== this.setup.duel_players ) found.push( [ "players" , "duel" ] );
    return found;
  },

  async init( me ) {
    this.me = me;
    Dom.onSubmit( Dom.get( "create-game-form" ) , this.onCreate.bind( this ) );
    this.setup = await Api.gameSetup();
    const points = Dom.get( "game-points" );
    points.min = String( this.setup.min_points );
    points.max = String( this.setup.max_points );
    Object.entries( this.lists() ).forEach( ( [ list , ids ] ) => {
      const option = ( id , key ) => Dom.el( "option" , { text: I18n.get( key ) , attrs: { value: id } } );
      Dom.swap( Dom.get( this.controls[ list ] ) , option( "" , "games.no_" + list ) , ...ids.map( ( id ) => option( id , "games.maps." + id ) ) );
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
    return this.clashesOf( trial ).filter( ( pair ) => pair.includes( key ) )
      .map( ( [ a , b ] ) => ( a === key ? b : a ) );
  },

  // What a control is set to, as a reason names it.
  blockerName( pick , key ) {
    if ( [ "sea" , "scenario" , "voyage" ].includes( key ) ) return I18n.get( "games.maps." + pick[ key ] );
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

  // Whether harbor lord was on before all five scenarios were picked; null
  // while they are not.
  portsBefore: null,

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
    // Harbor lord is part of all five: on while they are picked, then as it was.
    const ports = Dom.get( "game-ports" );
    const always = first.value === "all";
    // The second is one of the five.
    if ( always ) second.value = "";
    if ( always && this.portsBefore === null ) {
      this.portsBefore = ports.checked;
      ports.checked = true;
    } else if ( !always && this.portsBefore !== null ) {
      ports.checked = this.portsBefore;
      this.portsBefore = null;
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
    if ( always ) {
      ports.disabled = true;
      this.why( "ports" , I18n.get( "games.clash.always" ) );
      second.disabled = true;
      this.why( "scenario2" , I18n.get( "games.clash.all" ) );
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

  // The lines that say what the maps chosen change, and what they change in
  // Cities & Knights.
  describe( pick ) {
    const id = pick.sea || pick.scenario || pick.voyage || "base";
    const lines = [ I18n.get( "games.map_help." + id ) ];
    const set = this.setOf( this.scenariosOf( pick ) );
    if ( set && pick.scenario2 ) lines.push( I18n.get( "games.map_help." + pick.scenario2 ) , I18n.get( "games.pair_help." + set.scenarios.join( "_" ) ) );
    if ( pick.cities && pick.scenario ) lines.push( I18n.get( "games.combo_help." + pick.scenario ) );
    Dom.swap( Dom.get( "game-sea-help" ) , ...lines.map( ( text ) => Dom.el( "div" , { class: "mb-1" , text: text } ) ) );
  },

  // What these choices are usually played to (UsualPoints in combinations.go);
  // harbor lord adds one, unless the set's points count it already.
  usualPoints( pick ) {
    const setup = this.setup;
    const ids = this.scenariosOf( pick );
    const set = this.setOf( ids );
    let points = pick.cities ? setup.cities_points : setup.points;
    if ( pick.sea ) points = setup.sea.find( ( one ) => one.id === pick.sea ).points + ( pick.cities ? setup.cities_sea_points : 0 );
    else if ( set ) points = set.points;
    else if ( ids.length ) points = this.scenarioOf( ids[ 0 ] )[ pick.cities ? "cities_points" : "points" ];
    return Math.min( setup.max_points , points + ( pick.ports && !( set && set.ports ) ? setup.ports_points : 0 ) );
  },

  // A short line of a game's settings: "Huge board · 12 points · friendly bandit".
  summary( game ) {
    const options = game.options || {};
    const board = options.fixed ? "fixed" : ( options.board || "standard" );
    const scenarios = options.scenarios || [];
    const names = ( options.sea ? [ options.sea ] : scenarios.length > 2 ? [ "all" ] : scenarios ).map( ( id ) => I18n.get( "games.maps." + id ) );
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
    // The base game leaves sea out: the API knows only the maps' ids.
    const options = {
      sea: pick.sea || undefined,
      scenarios: this.scenariosOf( pick ),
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
