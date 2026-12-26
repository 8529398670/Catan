// What the two-player duel adds to the table (options.duel, view.duel;
// server/engine/duel.go): the two neutral colors with their pieces, the
// choices that put up a neutral's piece, the second roll of a turn, and the
// trade tokens with what they buy. js/traders.js, table.js, board.js ask for
// each part; without the variant view.duel is missing and nothing here shows.
const Duel = {
  // The choices this file answers on the map, and the one in a dialog.
  onMap: [ "neutral_road" , "neutral_bridge" , "neutral_settlement" , "neutral_knight" , "neutral_post" , "neutral_promotion" , "neutral_retreat" , "neutral_desertion" ],
  // Those about a neutral knight on a corner (Knights and Guilds) that have no
  // color to choose.
  knights: [ "neutral_retreat" , "neutral_desertion" ],

  on() { return Boolean( Table.view && Table.view.duel ); },
  // The trade tokens are gone in Fishing Grounds, where fish take their place.
  tokens() { return this.on() && !Traders.fishing(); },

  // The seat color of a neutral by its number on the board, 1 or 2; "neutral"
  // for the gray pieces of other maps.
  color( view , side ) {
    const neutral = view.duel && side ? view.duel.neutrals[ side - 1 ] : null;
    return neutral ? neutral.color : "neutral";
  },

  // "White (neutral)"; side counts from 0 here and below.
  name( side ) {
    const neutral = Table.view.duel.neutrals[ side ];
    return Table.fill( "game.duel.neutral" , { color: I18n.get( "game.colors." + neutral.color ) } );
  },

  swatch( side ) {
    return Dom.el( "span" , { class: "seat-swatch seat-color-" + Table.view.duel.neutrals[ side ].color , attrs: { "aria-hidden": "true" } } );
  },

  // ---- picking on the map ----------------------------------------------------

  // What a neutral's piece stands on.
  field( choice ) { return [ "neutral_settlement" , "neutral_post" , "neutral_promotion" ].includes( choice.kind ) ? "vertex" : "edge"; },

  // A neutral's piece: the places only one color can take, and those both can.
  choicePicks( choice ) {
    if ( choice.kind === "neutral_knight" ) return [ { kind: "edge" , act: "choose_edge" , spots: choice.spots } ];
    if ( this.knights.includes( choice.kind ) ) return [ { kind: "vertex" , act: "neutral_corner" , spots: choice.spots } ];
    if ( !this.onMap.includes( choice.kind ) ) return null;
    const kind = this.field( choice );
    const [ first , second ] = choice.sides;
    const both = first.filter( ( spot ) => second.includes( spot ) );
    return [
      { kind: kind , act: "neutral_0" , spots: first.filter( ( spot ) => !both.includes( spot ) ) , title: this.name( 0 ) , tint: "seat-stroke-" + this.color( Table.view , 1 ) },
      { kind: kind , act: "neutral_1" , spots: second.filter( ( spot ) => !both.includes( spot ) ) , title: this.name( 1 ) , tint: "seat-stroke-" + this.color( Table.view , 2 ) },
      { kind: kind , act: "neutral_both" , spots: both , title: I18n.get( "game.duel.either" ) },
    ];
  },

  picks( mode ) {
    const legal = Table.view.legal;
    if ( !legal || !legal.duel ) return null;
    if ( mode === "cash_knight" ) return [ { kind: "vertex" , act: "cash_knight" , spots: legal.duel.cash || [] } ];
    if ( mode !== "send_robber" ) return null;
    return [ { kind: "hex" , act: "send_robber" , spots: legal.duel.send_to } ];
  },

  pick( act , index ) {
    const choice = Table.view.legal && Table.view.legal.choice;
    const place = ( side ) => Table.move( { type: "choose" , choice: choice.id , target: side , [ this.field( choice ) ]: index } );
    switch ( act ) {
      case "neutral_0": place( 0 ); return true;
      case "neutral_1": place( 1 ); return true;
      case "neutral_both":
        Cities.buttonsDialog( I18n.get( "game.duel.whose_heading" ) , I18n.get( "game.duel.whose_hint" ) ,
          [ 0 , 1 ].map( ( side ) => ( { icon: this.swatch( side ) , text: this.name( side ) , click: () => place( side ) } ) ) );
        return true;
      case "neutral_corner": Table.move( { type: "choose" , choice: choice.id , vertex: index } ); return true;
      case "cash_knight":
        Table.setMode( "cash_knight" );
        Table.move( { type: "cash_knight" , vertex: index } );
        return true;
      case "send_robber":
        Table.setMode( "send_robber" );
        Table.move( { type: "send_robber" , hex: index } );
        return true;
      default: return false;
    }
  },

  // ---- the status line -------------------------------------------------------

  // The turn's second production has its own line.
  statusKey( key ) {
    const duel = Table.view.duel;
    if ( !duel || duel.rolls !== 1 ) return key;
    if ( key === "roll" ) return "roll_again";
    if ( key === "roll_you" ) return "roll_again_you";
    if ( key === "roll_you_events" ) return "roll_again_you_events";
    return key;
  },

  // A vote for a duel's wagons names no place.
  choiceKey( kind ) { return kind === "bid" && this.on() ? "bid_duel" : kind; },

  // ---- tokens ------------------------------------------------------------------

  icon() { return Dom.el( "i" , { class: "bi bi-hexagon-fill" , attrs: { "aria-hidden": "true" } } ); },

  // Opens the token dialog: on your turn, before the first roll too.
  button() {
    const legal = Table.view.legal.duel;
    const open = legal && ( legal.can_trade || legal.can_send || legal.can_cash );
    return Table.button( I18n.get( "game.duel.button" ) , "bi-hexagon-fill" ,
      { disabled: !open , active: [ "send_robber" , "cash_knight" ].includes( Table.mode ) , title: this.count( Table.mine().trade_tokens || 0 ) , click: () => this.dialog() } );
  },

  count( n ) { return Table.fill( "game.duel.tokens" + ( n === 1 ? "_one" : "" ) , { n: n } ); },

  // What sending the bandit away is called: some maps have raiders instead.
  sendKey() { return Traders.siege() || Traders.commerce() ? "send_raider" : Traders.trains() ? "send_off" : "send"; },

  dialog() {
    const view = Table.view;
    const legal = view.legal && view.legal.duel;
    if ( !legal ) return;
    const price = ( text ) => Dom.el( "span" , { class: "badge text-bg-info" , text: text } );
    const cost = () => price( "−" + legal.cost );
    const list = [
      { icon: cost() , text: I18n.get( "game.duel.trade" + ( Cities.on() ? "_resources" : "" ) ) , disabled: !legal.can_trade , click: () => Table.move( { type: "forced_trade" } ) },
      Cities.on() ? { icon: price( "−" + 2 * legal.cost ) , text: I18n.get( "game.duel.trade_all" ) , disabled: !legal.can_trade_all , click: () => Table.move( { type: "forced_trade" , take: "all" } ) } : null,
      { icon: cost() , text: I18n.get( "game.duel." + this.sendKey() ) , disabled: !legal.can_send , click: () => {
        if ( legal.send_to.length < 2 ) return Table.move( { type: "send_robber" } );
        if ( Table.mode !== "send_robber" ) Table.setMode( "send_robber" );
        return true;
      } },
    ].filter( Boolean );
    // With Knights and Guilds one of your own knights on the map goes, for as
    // many tokens as its level.
    if ( Cities.on() ) {
      list.push( { icon: price( "+1–3" ) , text: I18n.get( "game.duel.cash_level" ) , disabled: !legal.can_cash , click: () => {
        if ( Table.mode !== "cash_knight" ) Table.setMode( "cash_knight" );
        return true;
      } } );
    // Raider Coast has no knight cards to hand in.
    } else if ( !Traders.siege() ) list.push( { icon: price( "+2" ) , text: I18n.get( "game.duel.cash" ) , disabled: !legal.can_cash , click: () => Table.move( { type: "cash_knight" } ) } );
    const hint = [ this.count( Table.mine().trade_tokens || 0 ) + "." , Table.fill( "game.duel.hint" + ( legal.cost === 1 ? "_one" : "" ) , { n: legal.cost } ) ];
    if ( view.duel.spent ) hint.push( I18n.get( "game.duel.spent" ) );
    Cities.buttonsDialog( I18n.get( "game.duel.heading" ) , hint.join( " " ) , list );
  },

  // ---- the players panel -------------------------------------------------------

  stats( player ) {
    return this.tokens() ? [ [ "bi-hexagon-fill" , this.count( player.trade_tokens || 0 ) , false ] ] : [];
  },

  // A row for each neutral color, below the players.
  rows() {
    const duel = Table.view.duel;
    if ( !duel ) return [];
    return duel.neutrals.map( ( neutral , side ) => Dom.el( "li" , { class: "list-group-item d-flex flex-wrap align-items-center gap-2 small" , attrs: { "data-key": "neutral-" + side } , children: [
      this.swatch( side ),
      Dom.el( "span" , { class: "fw-semibold" , text: this.name( side ) } ),
      Dom.el( "span" , { class: "text-body-secondary" , text: Table.fill( "game.duel.left" + ( Traders.rivers() ? "_rivers" : "" ) , { roads: neutral.roads , bridges: neutral.bridges || 0 , settlements: neutral.settlements } ) } ),
      Traders.commerce() ? null : Dom.el( "span" , { class: "text-body-secondary" , text: Table.fill( "game.players.road" , { n: neutral.road_length } ) } ),
      duel.route === side ? Dom.badge( I18n.get( "game.awards.longest_road" ) , "warning" ) : null,
    ].filter( Boolean ) } ) );
  },

  // ---- the log -------------------------------------------------------------------

  logLine( entry , values ) {
    if ( !this.on() ) return null;
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.duel.log." + key , Object.assign( {} , values , more || {} ) );
    const many = ( key , n , more ) => say( key + ( n === 1 ? "_one" : "" ) , Object.assign( { n: n } , more || {} ) );
    switch ( entry.kind ) {
      case "tokens": return many( "tokens" , args.count );
      case "neutral_road":
      case "neutral_bridge":
      case "neutral_settlement": return say( entry.kind , { color: this.name( args.side ) } );
      case "neutral_route": return say( "neutral_route" , { color: this.name( args.side ) , length: args.length } );
      case "neutral_knight": return say( "neutral_knight" );
      case "neutral_post":
      case "neutral_retreat":
      case "displace_neutral": return say( entry.kind , { color: this.name( args.side ) } );
      case "neutral_promotion":
      case "neutral_lost":
      case "neutral_deserts": return say( entry.kind , { color: this.name( args.side ) , level: I18n.get( "game.cities.knights." + args.level ) } );
      case "remove_neutral_road": return say( entry.kind , { color: this.name( args.side ) } );
      case "neutral_prisoners": return many( "neutral_prisoners" , args.count );
      case "forced_trade": return many( args.all ? "forced_trade_all" : "forced_trade" , args.tokens , { target: Table.nameOf( args.target ) } );
      case "send_robber": return many( args.hex < 0 ? "send_off" : "send_robber" , args.tokens );
      case "send_barbarian": return many( "send_raider" , args.tokens );
      case "cash_knight": return many( "cash_knight" , args.count );
      case "largest_army": return entry.seat < 0 ? say( "no_army" ) : null;
      case "gift": {
        if ( !args.count ) return null;
        const target = Table.nameOf( args.target );
        if ( entry.private && entry.private.cards ) return Table.fill( "game.traders.log.gift_private" , Object.assign( {} , values , { target: target , cards: Table.resText( entry.private.cards ) } ) );
        return many( "gift" , args.count , { target: target } );
      }
      case "bid": return args.votes > 0 ? many( "bid" , args.votes ) : null;
      case "votes": return args.picker === undefined ? many( "votes_tie" , args.total ) : many( "votes_picker" , args.total );
      case "ransom": return args.tokens ? say( "ransom" , { gold: args.gold } ) : null;
      case "knight_lost": return args.tokens ? say( "knight_lost" , { edge: args.edge , gold: args.gold } ) : null;
      case "roll_off": {
        const rolls = Object.keys( args.rolls || {} ).map( ( seat ) => ( Number( seat ) < 0 ? I18n.get( "game.duel.knight" ) : Table.nameOf( Number( seat ) ) ) + " " + args.rolls[ seat ] );
        return Table.fill( "game.siege.log.roll_off" , { rolls: rolls.join( ", " ) } );
      }
      case "wagon_move": return args.gold && args.payee === undefined ? say( "wagon_toll" , { mp: args.mp , gold: args.gold } ) : null;
      default: return null;
    }
  },
};
