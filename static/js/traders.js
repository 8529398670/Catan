// What the Traders & Barbarians variants add to the table (js/table.js asks
// for each part): the event card drawn in place of the dice, the harbor
// masters award, roads an earthquake damaged and their repair, the choices an
// event puts to a player, and the log lines only they write; the River
// Crossings scenario's bridges and wealth tiles (options.scenarios "rivers");
// the Fishing Grounds scenario's fish tokens, what they buy, and the old
// boot (options.scenarios "fishing"); and the Caravan Trails scenario's voting
// round for a wagon (options.scenarios "trains", view.trains); and the Raider
// Coast scenario's cards answered on the map, knights marched along the sides,
// captives and log lines (options.scenarios "barbarians", view.siege); and the
// Trade Wagons scenario's wagons, raiders and commodity hexes (options.scenarios
// "commerce", view.commerce). Two scenarios can be played together
// (two in options.scenarios), or all five, and then all of them show. The two-player duel is js/duel.js. In a game with none of them view.events is missing, ports_holder is -1 and
// nothing here shows.
const Traders = {
  // The choices this file answers; quake, bid and wagon are answered on the map.
  kinds: [ "quake" , "pass" , "help" , "rob" , "bounty" , "bid" , "wagon" , "capture" , "bribe_from" , "bribe_to" , "landing" , "muster" , "rider" , "raid_from" , "raid_to" , "drive" , "post" , "push" , "drive_bandit" , "neutral_road" , "neutral_bridge" , "neutral_settlement" , "neutral_knight" , "neutral_post" , "neutral_promotion" , "neutral_retreat" , "neutral_desertion" , "hand_over" ],
  onMap: [ "quake" , "wagon" , "capture" , "bribe_from" , "bribe_to" , "landing" , "muster" , "rider" , "raid_from" , "raid_to" , "drive" , "post" , "push" , "drive_bandit" , ...Duel.onMap ],
  // Raider Coast's own cards, each with its picture.
  siegeIcons: { capture: "capture" , muster: "knighthood" , rider: "swift_knight" , bribe: "treason_attack" },
  // The side of the knight picked up to march, or -1.
  marching: -1,

  eventName( kind ) { return I18n.get( "game.traders.events." + kind ); },
  eventHelp( kind ) { return I18n.get( "game.traders.event_help." + kind ); },
  mine( choice ) { return Boolean( choice ) && this.kinds.includes( choice.kind ); },

  // A piece as an icon, like Cities.piece.
  piece( markup ) { return Art.svg( markup , "-17 -17 34 34" , "art-icon" ); },

  // ---- the event card ------------------------------------------------------

  // The card drawn this turn, shown after the dice; null without one.
  eventFace() {
    const events = Table.view.events;
    if ( !events || !events.card ) return null;
    const kind = events.card.kind;
    return Dom.el( "span" , { class: "event-card" + ( kind === "fair" ? " event-card-quiet" : "" ) , text: this.eventName( kind ) ,
      attrs: { title: this.eventHelp( kind ) + " " + Table.fill( "game.traders.cards_left" , { n: events.left } ) } } );
  },

  // What the dice say aloud with a card drawn, or "".
  diceLabel() {
    const view = Table.view;
    if ( !view.events || !view.events.card ) return "";
    return Table.fill( "game.traders.dice" , { sum: view.dice[ 0 ] + view.dice[ 1 ] , event: this.eventName( view.events.card.kind ) } );
  },

  // ---- picking on the map --------------------------------------------------

  // The quake's road, picked on the map by whoever is asked.
  choicePicks() {
    const choice = Table.view.legal ? Table.view.legal.choice : null;
    if ( !choice ) return null;
    if ( choice.kind === "quake" ) return [ { kind: "edge" , act: "choose_quake" , spots: choice.spots } ];
    // In a duel a vote names no place: the winner picks it.
    if ( choice.kind === "bid" && Duel.on() ) return null;
    if ( choice.kind === "bid" ) return [ { kind: "edge" , act: "bid_place" , spots: choice.spots } ];
    if ( choice.kind === "wagon" ) return [ { kind: "edge" , act: "choose_wagon" , spots: choice.spots } ];
    if ( [ "capture" , "bribe_from" , "bribe_to" , "landing" , "push" , "drive_bandit" ].includes( choice.kind ) ) return [ { kind: "hex" , act: "choose_hex" , spots: choice.spots } ];
    if ( choice.kind === "muster" || choice.kind === "rider" ) return [ { kind: "edge" , act: "choose_edge" , spots: choice.spots } ];
    if ( [ "raid_from" , "raid_to" , "drive" , "post" ].includes( choice.kind ) ) return [ { kind: "edge" , act: "choose_edge" , spots: choice.spots , title: I18n.get( "game.commerce.title." + choice.kind ) } ];
    return Duel.choicePicks( choice );
  },

  // What may move at the end of a turn: knights, the wagon, or with both
  // scenarios either, until a knight is picked up.
  movePicks() {
    const knights = this.marchPicks();
    if ( knights && this.marching >= 0 ) return knights;
    const list = ( knights || [] ).concat( this.wagonPicks() || [] );
    return list.length ? list : null;
  },

  // The knights fish can move, then where the one picked up can go.
  fishMarchPicks() {
    const moves = Table.view.legal.fish_marches || [];
    const chosen = moves.find( ( move ) => move.from === this.marching );
    const list = [ { kind: "edge" , act: "march_select" , spots: moves.filter( ( move ) => move !== chosen ).map( ( move ) => move.from ) , title: I18n.get( "game.siege.march_pick" ) } ];
    if ( !chosen ) return list;
    return list.concat( [
      { kind: "edge" , act: "march_unselect" , spots: [ chosen.from ] , title: I18n.get( "game.siege.march_drop" ) },
      { kind: "edge" , act: "fish_march" , spots: chosen.near.concat( chosen.far ) , title: I18n.get( "game.siege.march_near" ) },
    ] );
  },

  // Raider Coast: in the main phase the knights that can march are lit; one
  // picked up shows where it can go, near sides and, for a grain, far ones.
  // With Cities & Knights the far ones put it to sleep, and it may drive a
  // weaker rival off.
  marchPicks() {
    const legal = Table.view.legal;
    const siege = legal && legal.siege;
    if ( !siege || !siege.marches || !siege.marches.length ) {
      this.marching = -1;
      return null;
    }
    const chosen = siege.marches.find( ( march ) => march.from === this.marching );
    if ( !chosen ) {
      this.marching = -1;
      return [ { kind: "edge" , act: "march_select" , spots: siege.marches.map( ( march ) => march.from ) , title: I18n.get( "game.siege.march_pick" ) } ];
    }
    const others = siege.marches.map( ( march ) => march.from ).filter( ( edge ) => edge !== chosen.from );
    return [
      { kind: "edge" , act: "march_unselect" , spots: [ chosen.from ] , title: I18n.get( "game.siege.march_drop" ) },
      { kind: "edge" , act: "march_select" , spots: others , title: I18n.get( "game.siege.march_pick" ) },
      { kind: "edge" , act: "march_to" , spots: chosen.near , title: I18n.get( "game.siege.march_near" ) },
      { kind: "edge" , act: "march_far" , spots: chosen.far , title: I18n.get( Cities.on() ? "game.siege.march_far_asleep" : Table.view.siege.spurred && this.allFive() ? "game.siege.march_near" : "game.siege.march_far" ) },
      { kind: "edge" , act: "march_foe" , spots: chosen.foes || [] , title: I18n.get( "game.siege.march_foe" ) },
    ];
  },

  // Trade Wagons: in the main phase the corners the wagon can reach are lit,
  // grouped by what getting there costs, and the raiders it may try to drive
  // off.
  wagonPicks() {
    const legal = Table.view.legal;
    const wagon = legal && legal.commerce;
    if ( !wagon ) return null;
    const groups = {};
    ( wagon.steps || [] ).forEach( ( step ) => {
      let title = Table.fill( "game.commerce.step" , { mp: step.mp } );
      if ( step.gold ) title += " " + Table.fill( "game.commerce.step_gold" , { gold: step.gold } );
      if ( step.fresh ) title += " " + I18n.get( "game.commerce.step_fresh" );
      ( groups[ title ] = groups[ title ] || [] ).push( step.to );
    } );
    const list = Object.entries( groups ).map( ( [ title , spots ] ) => ( { kind: "vertex" , act: "wagon_step" , spots: spots , title: title } ) );
    if ( ( wagon.drives || [] ).length ) list.push( { kind: "raider" , act: "drive_off" , spots: wagon.drives , title: I18n.get( "game.commerce.title.drive_off" ) } );
    return list.length ? list : null;
  },

  picks( mode ) {
    const legal = Table.view.legal;
    if ( !legal ) return null;
    if ( mode === "repair" ) return [ { kind: "edge" , act: "repair_road" , spots: legal.repairs } ];
    if ( mode === "bridge" ) return [ { kind: "edge" , act: "build_bridge" , spots: legal.bridges || [] } ];
    if ( mode === "fish_road" ) return [ { kind: "edge" , act: "fish_road" , spots: legal.fish_roads || [] } ];
    if ( mode === "fish_ship" ) return [ { kind: "edge" , act: "fish_ship" , spots: legal.fish_ships || [] } ];
    if ( mode === "fish_bridge" ) return [ { kind: "edge" , act: "fish_bridge" , spots: legal.fish_bridges || [] } ];
    if ( mode === "fish_march" ) return this.fishMarchPicks();
    if ( mode === "fish_sail" ) return [ { kind: "edge" , act: "fish_sail" , spots: ( legal.fish_sails || [] ).map( ( id ) => Explorers.ship( id ).edge ) } ];
    return Duel.picks( mode );
  },

  // A press on one of them; false for a spot that is not this file's.
  pick( act , index ) {
    switch ( act ) {
      case "choose_quake":
      case "choose_wagon": Table.move( { type: "choose" , choice: Table.view.legal.choice.id , edge: index } ); return true;
      case "bid_place": this.bidDialog( index ); return true;
      case "choose_hex": Table.move( { type: "choose" , choice: Table.view.legal.choice.id , hex: index } ); return true;
      case "choose_edge": Table.move( { type: "choose" , choice: Table.view.legal.choice.id , edge: index } ); return true;
      case "wagon_step": Table.move( { type: "move_wagon" , vertex: index } ); return true;
      case "drive_off": Table.move( { type: "drive_off" , edge: index } ); return true;
      case "march_select": this.marching = index; Table.render(); return true;
      case "march_unselect": this.marching = -1; Table.render(); return true;
      case "march_to":
      case "march_foe":
      case "march_far": {
        const from = this.marching;
        this.marching = -1;
        Table.move( { type: "move_knight" , from: from , edge: index } );
        return true;
      }
      case "repair_road": Table.move( { type: "repair_road" , edge: index } ); return true;
      case "build_bridge": Table.move( { type: "build_bridge" , edge: index } ); return true;
      case "fish_road": Table.setMode( "fish_road" ); Table.move( { type: "spend_fish" , fish: "road" , edge: index } ); return true;
      case "fish_ship": Table.setMode( "fish_ship" ); Table.move( { type: "spend_fish" , fish: "ship" , edge: index } ); return true;
      case "fish_bridge": Table.setMode( "fish_bridge" ); Table.move( { type: "spend_fish" , fish: "bridge" , edge: index } ); return true;
      case "fish_sail": {
        const ids = Table.view.legal.fish_sails;
        const ship = Explorers.ships().find( ( one ) => one.edge === index && ids.includes( one.id ) );
        Table.setMode( "fish_sail" );
        Table.move( { type: "spend_fish" , fish: "sail" , ship: ship.id } );
        return true;
      }
      case "fish_march": {
        const from = this.marching;
        Table.setMode( "fish_march" );
        Table.move( { type: "spend_fish" , fish: "march" , from: from , edge: index } );
        return true;
      }
      default: return Duel.pick( act , index );
    }
  },

  modeHint( mode ) {
    if ( mode === "send_robber" ) return I18n.get( "game.duel.send_hint" );
    if ( mode === "cash_knight" ) return I18n.get( "game.duel.cash_hint" );
    const fish = mode.startsWith( "fish_" ) ? this.fishPrice( mode.slice( 5 ) ) : 0;
    return [ "repair" , "bridge" , "fish_road" , "fish_ship" , "fish_bridge" , "fish_march" , "fish_sail" ].includes( mode ) ? Table.fill( "game.traders.hint." + mode , { n: fish } ) : "";
  },

  // Whether the game is, or is a pair with, this scenario.
  plays( id ) { return Boolean( Table.view && Table.view.options ) && ( Table.view.options.scenarios || [] ).includes( id ); },
  rivers() { return this.plays( "rivers" ); },
  trains() { return Boolean( Table.view && Table.view.trains ); },
  siege() { return Boolean( Table.view && Table.view.siege ); },
  commerce() { return Boolean( Table.view && Table.view.commerce ); },

  // All five scenarios together.
  allFive() { return Boolean( Table.view && Table.view.options ) && ( Table.view.options.scenarios || [] ).length > 2; },
  // All five: a caravan wagon was earned and has somewhere to go, so the vote
  // comes before the knights and the trade wagon, and ending the action phase
  // starts it.
  voteDue() {
    const view = Table.view;
    return this.allFive() && Boolean( view.trains && view.trains.earned ) && view.trains.supply > 0;
  },
  voteHint() { return this.voteDue() ? " " + I18n.get( "game.traders.trains.vote_due" ) : ""; },
  // Trade Wagons: what a commodity hex takes and gives, "" for any other hex.
  // With a second scenario it can also make what another terrain does.
  hexTrade( hex ) {
    if ( ![ "quarry" , "glassworks" , "palace" ].includes( hex.terrain ) ) return "";
    const trade = I18n.get( "game.commerce.trade." + hex.terrain );
    const resource = { pasture: "wool" , hills: "brick" , forest: "wood" }[ hex.yields ];
    return resource && hex.number ? trade + ", " + Table.fill( "game.commerce.makes" , { resource: Table.word( resource ).toLowerCase() } ) : trade;
  },

  // A commodity hex by its name alone, in the log.
  placeName( index ) {
    const hex = Table.view.board.hexes[ index ];
    return hex ? I18n.get( "game.terrain." + hex.terrain ) : String( index );
  },

  // Trade Wagons: the line under the status once the wagon has started: moves
  // still to begin, and the grain.
  cartHint() {
    const view = Table.view;
    const commerce = view.commerce;
    if ( !commerce || !commerce.moving ) return "";
    let text = "";
    if ( commerce.legs > 0 ) text += " " + Table.fill( "game.commerce.legs" + ( commerce.legs === 1 ? "_one" : "" ) , { n: commerce.legs } );
    return text;
  },

  // What to do on a turn in Trade Wagons: moving the wagon ends the action phase.
  wagonHint() {
    const view = Table.view;
    const legal = view.legal;
    if ( !view.commerce || !legal || !legal.commerce ) return "";
    if ( view.commerce.moving ) return this.cartHint();
    // The status line already says what is left of the turn.
    if ( this.allFive() && view.siege.marching ) return "";
    let text = " " + I18n.get( "game.commerce.hint" );
    if ( this.allFive() && legal.siege && legal.siege.marches.length ) text += " " + I18n.get( "game.commerce.hint_order" );
    return text;
  },

  // What to do on a turn in Raider Coast: marching ends the action phase.
  siegeHint() {
    const view = Table.view;
    const legal = view.legal;
    if ( !view.siege || !legal || !legal.siege ) return "";
    // The status line already says the knights are marching.
    let text = view.siege.marching ? "" : " " + I18n.get( "game.siege.hint" );
    // All five have plenty to say already: nothing about knights without any.
    if ( this.allFive() && !legal.siege.marches.length ) text = "";
    // With Trade Wagons the wagon may have set out first.
    if ( view.commerce && view.commerce.moving ) text = legal.siege.marches.length ? " " + I18n.get( "game.siege.hint_wagon" ) : "";
    if ( legal.siege.bound.length ) text += " " + I18n.get( "game.siege.bound" );
    return text;
  },

  // The cards left in the deck, after the cost of buying one.
  deckText() { return Table.view && Table.view.siege ? " " + Table.fill( "game.siege.deck" , { n: Table.view.deck_count } ) : ""; },

  // A coastal hex by its number: "Pasture 9".
  hexText( index ) {
    const board = Table.view.board;
    return board.hexes[ index ] ? Board.hexLabel( board.hexes[ index ] , true ) : String( index );
  },
  fishing() { return this.plays( "fishing" ); },

  // ---- the dock ------------------------------------------------------------

  buttons( me ) {
    const legal = Table.view.legal;
    const list = [];
    if ( !legal ) return list;
    if ( this.rivers() ) {
      list.push( Table.button( I18n.get( "game.dock.bridge" ) , this.piece( ArtTraders.bridge( 26 , me.color ) ) ,
        { disabled: !legal.can_bridge , active: Table.mode === "bridge" , title: Table.costText( Table.view.costs.bridge ) , click: () => Table.setMode( "bridge" ) } ) );
    }
    if ( Table.view.gold_on ) {
      list.push( Table.button( I18n.get( "game.traders.gold.buy" ) , "bi-coin" ,
        { disabled: !legal.can_buy_resource , title: I18n.get( "game.traders.gold.buy_title" ) , click: () => this.buyDialog() } ) );
    }
    if ( legal.repairs && legal.repairs.length ) {
      list.push( Table.button( I18n.get( "game.traders.dock.repair" ) , this.piece( ArtTraders.damagedRoad( 28 , me.color ) ) ,
        { disabled: !legal.can_repair , active: Table.mode === "repair" , title: Table.costText( Table.view.costs.repair ) , click: () => Table.setMode( "repair" ) } ) );
    }
    if ( this.fishing() ) list.push( this.fishButton() );
    if ( Duel.tokens() ) list.push( Duel.button() );
    if ( this.commerce() && legal.commerce ) {
      const wagon = legal.commerce;
      const cart = Table.view.commerce.carts[ Table.view.you ];
      const cost = wagon.upgrade_cost;
      list.push( Table.button( I18n.get( "game.commerce.upgrade" ) , this.piece( ArtTraders.tradeWagon( me.color , Math.min( 5 , ( cart ? cart.level : 1 ) + 1 ) ) ) ,
        { disabled: !wagon.can_upgrade , title: cost ? Table.costText( cost ) : I18n.get( "game.commerce.top" ) , click: () => Table.move( { type: "upgrade_wagon" } ) } ) );
      if ( wagon.drive_bandit ) {
        list.push( Table.button( I18n.get( "game.commerce.drive_bandit" ) , this.piece( Art.robber() ) ,
          { title: I18n.get( "game.commerce.drive_bandit_title" ) , click: () => Table.move( { type: "drive_off" , edge: -1 } ) } ) );
      }
      // All five have no grain for the wagon.
      if ( !this.allFive() ) list.push( Table.button( I18n.get( "game.commerce.boost" ) , "bi-lightning-charge" ,
        { disabled: !wagon.can_boost , title: I18n.get( "game.commerce.boost_title" ) , click: () => Table.move( { type: "boost_wagon" } ) } ) );
    }
    return list;
  },

  // ---- fish (T-7) ------------------------------------------------------------

  // What fish buy, cheapest first, and the price of each (server/engine/fishing.go).
  fishPrices: { robber: 2 , pirate: 2 , march: 2 , boost: 2 , pass: 2 , steal: 3 , resource: 4 , road: 5 , ship: 5 , bridge: 6 , card: 7 , sail: 7 },
  // Those this game has: each scenario played beside this one changes the list.
  fishKinds() {
    const prices = Table.view.legal.fish_prices || {};
    return Object.keys( this.fishPrices ).filter( ( kind ) => kind in prices );
  },
  // Those that are finished on the map, in a mode of their own.
  fishOnMap: [ "road" , "ship" , "bridge" , "march" , "sail" ],

  // What a purchase costs you now: in a duel the player behind pays a fish less.
  fishPrice( kind ) {
    const legal = Table.view.legal;
    return ( legal && legal.fish_prices && legal.fish_prices[ kind ] ) || this.fishPrices[ kind ];
  },

  // A fish token's picture: its worth (1-3) face up, the boot, or the back.
  fishIcon( worth ) {
    const name = worth === "boot" ? "boot" : worth >= 1 && worth <= 3 ? "fish_" + worth : "fish_back";
    const icon = ArtTradersCards.icon( name );
    icon.classList.add( "fish-icon" );
    return icon;
  },

  // The button that opens the fish dialog: on your turn, before the roll
  // too, when there is something to buy or a boot to hand on.
  fishButton() {
    const legal = Table.view.legal;
    const me = Table.mine();
    const total = ( me.fish || [] ).reduce( ( sum , n ) => sum + n , 0 );
    const open = legal && ( ( legal.fish_buys || [] ).length > 0 || ( legal.boot_to || [] ).length > 0 );
    return Table.button( I18n.get( "game.traders.fish.button" ) , this.fishIcon( 0 ) ,
      { disabled: !open , active: String( Table.mode ).startsWith( "fish_" ) , title: Table.fill( "game.traders.fish.total" , { n: total } ) , click: () => this.fishDialog() } );
  },

  // Your tokens, and a button for each purchase and for the boot.
  fishDialog() {
    const view = Table.view;
    const legal = view.legal;
    if ( !legal ) return;
    const me = Table.mine();
    const fish = me.fish || [];
    const total = fish.reduce( ( sum , n ) => sum + n , 0 );
    const buys = legal.fish_buys || [];
    const send = ( more ) => Table.move( Object.assign( { type: "spend_fish" } , more ) );
    const tokens = Dom.el( "div" , { class: "d-flex flex-wrap gap-1 align-items-center fish-tokens" , children: fish.map( ( worth ) => this.fishIcon( worth ) ) } );
    if ( me.boot ) tokens.appendChild( this.fishIcon( "boot" ) );
    const onMap = ( kind ) => () => {
      if ( Table.mode !== "fish_" + kind ) Table.setMode( "fish_" + kind );
      return true;
    };
    const pick = {
      robber: () => send( { fish: "robber" } ),
      pirate: () => send( { fish: "pirate" } ),
      boost: () => send( { fish: "boost" } ),
      pass: () => send( { fish: "pass" } ),
      sail: onMap( "sail" ),
      road: onMap( "road" ),
      ship: onMap( "ship" ),
      bridge: onMap( "bridge" ),
      march: onMap( "march" ),
      card: () => {
        if ( !Cities.on() ) return send( { fish: "card" } );
        Cities.buttonsDialog( I18n.get( "game.traders.fish.progress_heading" ) , I18n.get( "game.traders.fish.progress_hint" ) ,
          Cities.cardChoices( legal.fish_cards || [] , ( kind ) => send( { fish: "card" , card: kind } ) ) );
        return false;
      },
      steal: () => {
        Cities.buttonsDialog( I18n.get( "game.traders.fish.steal_heading" ) , I18n.get( "game.traders.fish.steal_hint" ) ,
          ( legal.fish_steal || [] ).map( ( seat ) => Cities.seatChoice( seat , () => send( { fish: "steal" , target: seat } ) ) ) );
        return false;
      },
      resource: () => {
        Cities.buttonsDialog( I18n.get( "game.traders.fish.resource_heading" ) , I18n.get( "game.traders.fish.resource_hint" ) ,
          Table.resources().slice( 0 , 5 ).map( ( name , i ) => ( { icon: Table.icon( name ) , text: Table.word( name ) , disabled: view.bank[ i ] === 0 ,
            click: () => send( { fish: "resource" , resource: name } ) } ) ) );
        return false;
      },
    };
    const list = this.fishKinds().map( ( kind ) => ( {
      icon: Dom.el( "span" , { class: "badge text-bg-info" , text: Table.fill( "game.traders.fish.price" , { n: this.fishPrice( kind ) } ) } ),
      text: I18n.get( "game.traders.fish.buy." + ( kind === "card" && Cities.on() ? "progress" : kind ) ),
      disabled: !buys.includes( kind ) || ( this.fishOnMap.includes( kind ) && view.phase !== "main" && view.phase !== "roll" ),
      click: pick[ kind ],
    } ) );
    if ( ( legal.boot_to || [] ).length ) {
      list.push( { icon: this.fishIcon( "boot" ) , text: I18n.get( "game.traders.fish.pass_boot" ) , click: () => {
        Cities.buttonsDialog( I18n.get( "game.traders.fish.boot_heading" ) , I18n.get( "game.traders.fish.boot_hint" ) ,
          legal.boot_to.map( ( seat ) => Cities.seatChoice( seat , () => Table.move( { type: "pass_boot" , target: seat } ) ) ) );
        return false;
      } } );
    }
    let mine = 0;
    Table.dialog( I18n.get( "game.traders.fish.heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.traders.fish.hint" , { n: total , count: fish.length } ) } ),
      fish.length || me.boot ? tokens : null,
      Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: list.map( ( one ) => {
        const button = Dom.el( "button" , { class: "btn btn-outline-primary d-flex align-items-center gap-2" , attrs: { type: "button" } ,
          children: [ one.icon , Dom.el( "span" , { class: "me-auto text-start" , text: one.text } ) ] ,
          on: { click: async () => { if ( await one.click() && Table.dialogs === mine ) Table.close(); } } } );
        button.disabled = Boolean( one.disabled );
        return button;
      } ) } ),
    ].filter( Boolean ) , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
    mine = Table.dialogs;
  },

  // ---- gold (T-6) ------------------------------------------------------------

  // A chip for an amount of gold, marked when it is more than you have.
  goldChip( n , short ) {
    const name = I18n.get( "game.traders.gold.name" );
    return Dom.el( "span" , { class: "res-chip res-gold" + ( short ? " res-short" : "" ) , attrs: { title: name } , children: [
      Dom.el( "i" , { class: "bi bi-coin" , attrs: { "aria-hidden": "true" } } ),
      Dom.el( "span" , { class: "res-count" , text: String( n ) } ),
      Dom.el( "span" , { class: "visually-hidden" , text: " " + name } ),
    ] } );
  },

  // Gold to give and to get in a trade window, or null in a game without
  // gold. bank( true ) hides the side the bank does not take.
  goldRow( settings ) {
    if ( !Table.view.gold_on ) return null;
    const have = Table.mine().gold || 0;
    const field = ( key , value , max ) => {
      const id = "trade-gold-" + key;
      const input = Dom.el( "input" , { class: "form-control form-control-sm" , attrs: { type: "number" , id: id , min: "0" , step: "1" , inputmode: "numeric" , value: String( value || 0 ) } ,
        on: { input: () => settings.onChange() } } );
      if ( max !== null ) input.max = String( max );
      const wrap = Dom.el( "div" , { children: [ Dom.el( "label" , { class: "form-label small mb-1" , attrs: { for: id } , text: I18n.get( "game.traders.gold." + key ) } ) , input ] } );
      return { input: input , wrap: wrap };
    };
    const give = field( "you_give" , Math.min( settings.give || 0 , have ) , have );
    const get = field( "you_get" , settings.get || 0 , null );
    const hint = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const number = ( input , max ) => {
      const n = Math.floor( Number( input.value ) );
      return Number.isFinite( n ) && n > 0 ? Math.min( n , max === undefined ? n : max ) : 0;
    };
    let bank = false;
    const node = Dom.el( "div" , { children: [
      Dom.el( "h3" , { class: "h6" , text: I18n.get( "game.traders.gold.name" ) } ),
      Dom.el( "div" , { class: "trade-gold" , children: [ give.wrap , get.wrap ] } ),
      hint,
    ] } );
    const drawHint = () => {
      const text = Table.fill( "game.traders.gold.you_have" , { n: have } );
      hint.textContent = bank ? text + " " + I18n.get( "game.traders.gold.bank_hint" ) : text;
    };
    drawHint();
    return {
      node: node,
      give: () => ( bank ? 0 : number( give.input , have ) ),
      get: () => number( get.input ),
      bank: ( on ) => {
        if ( bank === on ) return;
        bank = on;
        Dom.show( give.wrap , !on );
        drawHint();
      },
      reset: () => { give.input.value = "0"; get.input.value = "0"; },
    };
  },

  // Two gold for one resource from the bank.
  buyDialog() {
    const view = Table.view;
    if ( !view.legal || !view.legal.can_buy_resource ) return;
    const left = 2 - ( view.gold_bought || 0 );
    const buttons = Table.resources().slice( 0 , 5 ).map( ( name , i ) => {
      const button = Dom.el( "button" , { class: "btn btn-outline-primary" , attrs: { type: "button" } , children: [ Table.named( name ) ] ,
        on: { click: async () => { if ( await Table.move( { type: "buy_resource" , resource: name } ) ) Table.close(); } } } );
      button.disabled = view.bank[ i ] === 0;
      return button;
    } );
    Table.dialog( I18n.get( "game.traders.gold.buy_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.traders.gold.buy_hint" , { n: left } ) } ),
      Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } ),
    ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
  },

  // The button that opens a choice's dialog again; nothing for the quake,
  // which the map answers.
  choiceButtons( choice ) {
    if ( this.onMap.includes( choice.kind ) ) return [];
    if ( choice.kind === "bid" ) {
      return [
        Table.button( I18n.get( "game.traders.trains.pass" ) , "bi-x-circle" , { tone: "btn-outline-secondary" , click: () => this.passBid() } ),
        Table.button( I18n.get( "game.traders.trains.vote_heading" ) , "bi-hand-index" , { tone: "btn-warning" , click: () => this.choiceDialog() } ),
      ];
    }
    return [ Table.button( I18n.get( "game.traders.dock.choose" ) , "bi-hand-index" , { tone: "btn-warning" , click: () => this.choiceDialog() } ) ];
  },

  // ---- choices in a dialog -------------------------------------------------

  choiceDialog() {
    const choice = Table.view.legal.choice;
    const answer = ( more ) => Table.move( Object.assign( { type: "choose" , choice: choice.id } , more ) );
    const hand = Table.mine().hand.map( ( n , i ) => ( i < 5 ? n : 0 ) );
    switch ( choice.kind ) {
      case "bounty": this.countDialog( choice , Table.view.bank.map( ( n , i ) => ( i < 5 ? Math.min( n , choice.count ) : 0 ) ) , ( counts ) => answer( { want: counts } ) ); break;
      // The other half of a forced trade: resources only when it was for those.
      case "hand_over": this.countDialog( choice , choice.plain ? hand : Table.mine().hand , ( counts ) => answer( { give: counts } ) ); break;
      case "pass": this.countDialog( choice , hand , ( counts ) => answer( { give: counts } ) ); break;
      case "help":
        Cities.buttonsDialog( I18n.get( "game.traders.choice.help_heading" ) , I18n.get( "game.traders.choice.help_to" ) ,
          choice.spots.map( ( seat ) => Cities.seatChoice( seat , () => {
            this.countDialog( choice , hand , ( counts ) => answer( { target: seat , give: counts } ) , seat );
            return false;
          } ) ) );
        break;
      case "rob":
        Cities.buttonsDialog( I18n.get( "game.traders.choice.rob_heading" ) , I18n.get( "game.traders.choice.rob_hint" ) ,
          choice.spots.map( ( seat ) => Cities.seatChoice( seat , () => answer( { target: seat } ) ) ) );
        break;
      case "bid": this.voteDialog(); break;
      default: break;
    }
  },

  // ---- the caravan vote (T-9) -----------------------------------------------

  // The two resources that are votes, as the texts name them
  // ({cards}): two, or one with all five scenarios.
  ballot() {
    const cards = ( this.trains() && Table.view.trains.cards ) || [ "wool" , "grain" ];
    const words = cards.map( ( card ) => Table.word( card ).toLowerCase() );
    return { cards: words.join( " " + I18n.get( "game.traders.trains.or" ) + " " ) };
  },

  // The round so far and what to do: pick a place on the map, or pass.
  voteDialog() {
    const trains = Table.view.trains;
    const bids = ( trains && trains.bids ) || [];
    const lines = bids.map( ( bid ) => Dom.el( "li" , { text: bid.votes > 0
      ? Table.fill( Duel.on() ? "game.duel.bid_votes" : "game.traders.trains.bid_votes" , { name: Table.nameOf( bid.seat ) , n: bid.votes , edge: bid.edge } )
      : Table.fill( "game.traders.trains.bid_pass" , { name: Table.nameOf( bid.seat ) } ) } ) );
    Table.dialog( I18n.get( "game.traders.trains.vote_heading" ) , [
      Dom.el( "p" , { text: Table.fill( Duel.on() ? "game.duel.vote_hint" : "game.traders.trains.vote_hint" , this.ballot() ) } ),
      Dom.el( "p" , { class: "small text-body-secondary" , text: Table.fill( "game.traders.trains.wagons" , { n: trains ? trains.supply : 0 } ) } ),
      Dom.el( "h3" , { class: "h6" , text: I18n.get( "game.traders.trains.bids" ) } ),
      lines.length ? Dom.el( "ul" , { class: "small" , children: lines } ) : Dom.el( "p" , { class: "small text-body-secondary" , text: I18n.get( "game.traders.trains.no_bids" ) } ),
    ] , [
      { label: I18n.get( "game.traders.trains.pass" ) , tone: "btn-outline-secondary" , click: () => this.passBid() },
      Duel.on() ? { label: I18n.get( "game.traders.trains.bid_button" ) , tone: "btn-primary" , click: () => { this.bidDialog( 0 ); return false; } }
        : { label: I18n.get( "game.traders.trains.pick" ) , tone: "btn-primary" , click: () => true },
    ] );
  },

  passBid() {
    const choice = Table.view.legal && Table.view.legal.choice;
    if ( !choice || choice.kind !== "bid" ) return false;
    return Table.move( { type: "choose" , choice: choice.id , give: [ 0 , 0 , 0 , 0 , 0 ] } );
  },

  // Votes laid on the place at edge.
  bidDialog( edge ) {
    const choice = Table.view.legal && Table.view.legal.choice;
    if ( !choice || choice.kind !== "bid" ) return;
    const hand = Table.mine().hand;
    const cards = Table.view.trains.cards;
    const limits = hand.map( ( n , i ) => ( cards.includes( Table.resources()[ i ] ) ? n : 0 ) );
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = TradePlan.total( counts );
      counter.textContent = Table.fill( "game.traders.trains.wagons" , { n: Table.view.trains.supply } );
      if ( send ) send.disabled = chosen < 1;
    };
    const picker = Table.picker( limits , null , update , null , null , true );
    Table.dialog( I18n.get( Duel.on() ? "game.duel.bid_heading" : "game.traders.trains.bid_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.traders.trains.bid_hint" , this.ballot() ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.traders.trains.bid_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } ,
        click: () => Table.move( { type: "choose" , choice: choice.id , edge: edge , give: picker.counts.slice( 0 , 5 ) } ) },
    ] );
    update( picker.counts );
  },

  // Plus and minus for exactly choice.count cards out of limits; to is the
  // seat they go to, when the choice does not say.
  countDialog( choice , limits , click , to ) {
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = TradePlan.total( counts );
      counter.textContent = Table.fill( "game.dialog.chosen" , { n: chosen , total: choice.count } );
      if ( send ) send.disabled = chosen !== choice.count;
    };
    const picker = Table.picker( limits , null , update , null , null , true );
    update( picker.counts );
    const other = to === undefined ? choice.other : to;
    const giving = choice.kind !== "bounty";
    Table.dialog( I18n.get( "game.traders.choice." + choice.kind + "_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.traders.choice." + choice.kind + "_hint" , { name: other === undefined ? "" : Table.nameOf( other ) , count: choice.count } ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( giving ? "game.traders.give_button" : "game.dialog.take_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } , click: () => click( picker.counts ) },
    ] );
  },

  // ---- the players panel ---------------------------------------------------

  // A player's gold and harbor points, as [ icon , text , award ].
  stats( player , seat ) {
    const view = Table.view;
    const list = [];
    if ( view.gold_on ) list.push( [ "bi-coin" , Table.fill( "game.traders.gold.count" , { n: player.gold || 0 } ) , false ] );
    if ( view.options && view.options.ports ) list.push( [ "bi-life-preserver" , Table.fill( "game.traders.port_points" , { n: player.port_points || 0 } ) , view.ports_holder === seat ] );
    if ( player.poor ) list.push( [ "bi-emoji-frown" , I18n.get( "game.traders.poorest" ) , false ] );
    if ( this.siege() ) {
      const captives = player.prisoners || 0;
      list.push( [ "bi-person-x" , Table.fill( "game.siege.captives" , { n: captives , vp: Math.floor( captives / ( Cities.on() ? 3 : 2 ) ) } ) , false ] );
      if ( !Cities.on() ) list.push( [ "bi-shield-fill" , Table.fill( "game.siege.stock" , { n: player.lances || 0 } ) , false ] );
    }
    if ( this.commerce() ) {
      const cart = view.commerce.carts[ seat ];
      list.push( [ this.piece( ArtTraders.tradeWagon( player.color , cart.level ) ) , Table.fill( "game.commerce.level" , { n: cart.level } ) , false ] );
      list.push( [ cart.load ? ArtTradersCards.icon( "cargo_" + cart.load ) : "bi-box" , cart.load ? Table.fill( "game.commerce.load" , { good: I18n.get( "game.commerce.goods." + cart.load ) } ) : I18n.get( "game.commerce.empty" ) , false ] );
      list.push( [ "bi-patch-check" , Table.fill( "game.commerce.delivered" , { n: cart.delivered || 0 } ) , false ] );
    }
    if ( this.fishing() ) {
      const count = player.fish_count || 0;
      let text = Table.fill( "game.traders.fish.count" + ( count === 1 ? "_one" : "" ) , { n: count } );
      if ( player.fish ) text += " " + Table.fill( "game.traders.fish.worth" , { n: player.fish.reduce( ( sum , n ) => sum + n , 0 ) } );
      list.push( [ this.fishIcon( 0 ) , text , false ] );
      if ( player.boot ) list.push( [ this.fishIcon( "boot" ) , Table.fill( "game.traders.fish.boot" , { n: ( view.options.win_points || 10 ) + 1 } ) , false ] );
    }
    return list.concat( Duel.stats( player ) );
  },

  awards( seat ) {
    const list = Table.view.ports_holder === seat ? [ I18n.get( "game.traders.award" ) ] : [];
    const player = Table.view.players[ seat ];
    if ( player && player.wealthiest ) list.push( I18n.get( "game.traders.richest" ) );
    return list;
  },

  // ---- the log -------------------------------------------------------------

  // The lines Raider Coast writes; null for any other kind.
  siegeLine( entry , values ) {
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.siege.log." + key , Object.assign( {} , values , more || {} ) );
    switch ( entry.kind ) {
      case "landing": {
        const more = { sum: args.sum , hex: this.hexText( args.hex ) };
        if ( args.hex < 0 ) return say( "landing_none" , more );
        if ( args.count === undefined ) return say( "landing_full" , more );
        return args.conquered ? say( "landing_conquered" , more ) : say( "landing" , Object.assign( more , { count: args.count } ) );
      }
      // All five: a number that is nowhere on the coast, and a raider driven
      // off with no free side left.
      case "landing_missed": return say( "landing_none" , { sum: args.sum } );
      case "raider_inland": return say( "raider_inland" , { hex: this.hexText( args.hex ) } );
      case "siege_card":
      case "siege_found":
      case "siege_redrawn": return say( entry.kind , { card: I18n.get( "game.siege.cards." + args.card ) } );
      case "capture": return say( "capture" , { hex: this.hexText( args.hex ) } );
      case "prisoners": return say( args.count === 1 ? "prisoners_one" : "prisoners" , { count: args.count } );
      case "lance": return say( "lance" , { edge: args.edge } );
      case "no_lance": return say( "no_lance" );
      case "bribe_gold": return say( "bribe_gold" , { gold: args.gold } );
      case "bribe_from": return say( "bribe_from" , { hex: this.hexText( args.hex ) } );
      case "bribe_to": return say( args.conquered ? "bribe_to_conquered" : "bribe_to" , { hex: this.hexText( args.hex ) } );
      case "bribe_supply": return say( args.count === 1 ? "bribe_supply_one" : "bribe_supply" , { count: args.count } );
      case "march": return say( args.grain ? "march_grain" : "march" , { from: args.from , to: args.to } );
      case "expel": return say( "expel" , { hex: this.hexText( args.hex ) , barbarians: args.barbarians , knights: args.knights } );
      case "roll_off": {
        const rolls = Object.keys( args.rolls || {} ).map( ( seat ) => Table.nameOf( Number( seat ) ) + " " + args.rolls[ seat ] );
        return say( "roll_off" , { rolls: rolls.join( ", " ) } );
      }
      case "ransom": return say( "ransom" , { gold: args.gold } );
      // Driven off with nowhere to go it pays nothing, and Cities has the line.
      case "knight_lost": return args.gold === undefined ? null : say( "knight_lost" , { edge: args.edge , gold: args.gold } );
      case "knight_losses": return args.demoted ? say( "knight_losses_demoted" , { face: args.face , lost: args.lost , demoted: args.demoted , hex: this.hexText( args.hex ) } ) : say( args.lost === 1 ? "knight_losses_one" : "knight_losses" , { face: args.face , lost: args.lost , hex: this.hexText( args.hex ) } );
      case "reshuffle": return say( "reshuffle" );
      // With Trade Wagons: where raiders stand.
      case "post": return say( "post" , { hex: this.hexText( args.hex ) , edge: args.edge } );
      case "push": return say( args.conquered ? "push_conquered" : "push" , { hex: this.hexText( args.hex ) } );
      default: return null;
    }
  },

  // The lines Trade Wagons writes; null for any other kind.
  commerceLine( entry , values ) {
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.commerce.log." + key , Object.assign( {} , values , more || {} ) );
    const good = () => I18n.get( "game.commerce.goods." + args.good );
    switch ( entry.kind ) {
      case "raider": return say( "raider" , { from: args.from , to: args.to } );
      case "wagon_move": return args.payee !== undefined ? say( "wagon_toll" , { mp: args.mp , gold: args.gold , payee: Table.nameOf( args.payee ) } ) : say( "wagon_move" , { mp: args.mp } );
      case "deliver": return say( "deliver" , { good: good() , hex: this.placeName( args.hex ) , gold: args.gold } );
      case "pick_up": return say( "pick_up" , { good: good() , hex: this.placeName( args.hex ) } );
      case "wagon_boost": return say( "wagon_boost" , { mp: args.mp } );
      case "drive_off": return say( args.driven ? "drive_won" : "drive_lost" , { edge: args.edge , face: args.face } );
      case "drive_bandit": return say( args.driven ? "bandit_won" : "bandit_lost" , { face: args.face } );
      case "wagon_upgrade": return say( "wagon_upgrade" , { level: args.level } );
      case "journey": return say( "journey" );
      default: return null;
    }
  },

  logLine( entry , values ) {
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.traders.log." + key , Object.assign( {} , values , more || {} ) );
    const duel = Duel.logLine( entry , values );
    if ( duel ) return duel;
    if ( this.commerce() ) {
      const line = this.commerceLine( entry , values );
      if ( line ) return line;
    }
    if ( this.siege() ) {
      const line = this.siegeLine( entry , values );
      if ( line ) return line;
    }
    switch ( entry.kind ) {
      case "roll": return args.card ? say( "draw" , { sum: args.sum , event: this.eventName( args.card ) } ) : null;
      case "bandit_retreats": return say( args.hex < 0 ? "bandit_leaves" : entry.kind );
      case "berth_robber": return say( entry.kind , { n: Table.view.board.grounds[ args.ground - 1 ].number } );
      case "new_year":
      case "road_damaged":
      case "build_bridge":
      case "repair_road": return say( entry.kind );
      case "river_gold": return say( entry.kind , { gold: args.gold } );
      case "fish": {
        const parts = [];
        if ( entry.private && entry.private.fish ) parts.push( say( "fish_private" , { fish: entry.private.fish.join( ", " ) , n: entry.private.fish.reduce( ( sum , n ) => sum + n , 0 ) } ) );
        else if ( args.count ) parts.push( say( args.count === 1 ? "fish_one" : "fish" , { count: args.count } ) );
        if ( args.boot ) parts.push( say( "boot_found" ) );
        return parts.join( " " );
      }
      case "spend_fish": {
        const more = { paid: args.paid , buy: I18n.get( "game.traders.fish.did." + ( args.buy === "card" && Cities.on() ? "progress" : args.buy ) ) };
        if ( args.buy === "steal" ) return say( "spend_fish_steal" , Object.assign( more , { target: Table.nameOf( args.target ) } ) );
        if ( args.buy === "resource" ) return say( "spend_fish_resource" , Object.assign( more , { resource: Table.word( args.resource ) } ) );
        if ( args.buy === "card" && entry.private && entry.private.card ) return say( "spend_fish_card" , Object.assign( more , { card: I18n.get( "game.cards." + entry.private.card ) } ) );
        if ( args.buy === "march" ) return say( "spend_fish_march" , Object.assign( more , { from: args.from , to: args.to } ) );
        return say( "spend_fish" , more );
      }
      case "pass_boot": return say( "pass_boot" , { target: Table.nameOf( args.target ) } );
      case "vote": return say( "vote" );
      case "bid": return args.votes > 0 ? say( "bid" , { votes: args.votes , edge: args.edge } ) : say( "bid_pass" );
      case "votes": return args.picker === undefined ? say( "votes_place" , { edge: args.edge , total: args.total } ) : say( args.total === 1 ? "votes_picker_one" : "votes_picker" , { total: args.total } );
      case "pick_wagon": return say( "pick_wagon" , { edge: args.edge } );
      case "wagon": return say( "wagon" , { edge: args.edge , left: args.left } );
      case "ports":
        if ( entry.seat < 0 ) return say( "ports_none" );
        return say( "ports" , { points: args.points } );
      case "gift":
        values.target = Table.nameOf( args.target );
        if ( entry.private && entry.private.cards ) return say( "gift_private" , { target: values.target , cards: Table.resText( entry.private.cards ) } );
        return say( "gift" , { target: values.target } );
      default: return null;
    }
  },
};
