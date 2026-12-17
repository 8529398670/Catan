// The Cities & Knights pictures: the three commodities, knights, city walls,
// metropolises, the merchant, the barbarian ship, the event die and the track
// icons and card backs. A plain script loaded after art.js, which it builds on:
// it uses Art's helpers, outline and palette and changes nothing in Art.
//
// Same rules as art.js. Everything is drawn round its own 0,0, which is its
// center. A knight, a wall on a city and a metropolis on a city stay inside
// cityHalf; the merchant stands in merchantBox, below the number token, where
// the bandit's box is above it. scripts/check_art_knights.js proves all of it
// from the drawings' own geometry. Colors are attributes, never inline styles.
const ArtKnights = {
  // Where the merchant stands on a hex: the middle of the space between the
  // token and a city on the bottom corner, the bandit's box turned over.
  merchantBox: { x: 0 , y: 30.5 , halfX: 11 , halfY: 12 },
  // The barbarian ship, as a half width and a half height.
  raidShipHalf: { x: 24 , y: 17 },

  // Colors the commodity and track icons need beyond Art.palette. ArtKnights
  // .paint looks a color up here first, then in Art.palette.
  palette: {
    science: "#4f9a4a" , scienceDark: "#2f6f3a" , trade: "#e6a92a" , tradeDark: "#a97410" , politics: "#3f6fb5" , politicsDark: "#27487f",
    leaf: "#f7ecd0" , leafDark: "#dccaa0" , cloth: "#8e5fb0" , clothDark: "#6a3f8c" , clothLight: "#b58bd1" , rose: "#d0708a" , teal: "#3f9aa0",
    stone: "#e6dcc6" , stoneDark: "#b9a98a" , hull: "#4a3b36" , hullDark: "#2d2320" , sky: "#fff4d6",
  },

  // ---- icons ---------------------------------------------------------------

  // Same format as Art.icons: shapes of [ path , color , part ], 0,0 in the
  // middle of a 50 square, move and scale centering the drawing there and
  // making its longer side 46. The paper, cloth and coin of a city's output,
  // then the three improvement tracks.
  icons: {
    paper: { move: [ 1.5 , 0 ] , scale: 1.045 , shapes: [
      [ "M-20 -14H1V22H-20Z" , "leafDark" ] , [ "M-13 -22H9L17 -14V22H-13Z" , "leaf" ] , [ "M9 -22V-14H17Z" , "leafDark" ] , [ "M10 -14L17 -14V22H10Z" , "" , "shade" ] ,
      [ "M-8 -8H3M-8 -2H12M-8 4H12M-8 10H6" , "ink" , "line" ] , [ "M3 14a5.500 5.500 0 1 0 11 0a5.500 5.500 0 1 0 -11 0Z" , "science" ] , [ "M10 14a4 4 0 0 1 -3 4a5 5 0 0 0 7 -4Z" , "" , "shade" ] ] },
    cloth: { move: [ -1 , 0.55 ] , scale: 1.000 , shapes: [
      [ "M-22 4H20Q24 4 24 8V16Q24 20 20 20H-22Z" , "clothDark" ] , [ "M-22 4H20Q24 4 24 8V10H-22Z" , "cloth" ] , [ "M-22 -6H17Q21 -6 21 -2V2H-22Z" , "rose" ] , [ "M-22 -6H17Q21 -6 21 -2V-1H-22Z" , "" , "light" ] ,
      [ "M-16 -22H14Q19 -22 19 -17V-6H-16Z" , "teal" ] , [ "M-16 -22H14Q19 -22 19 -17V-16H-16Z" , "" , "light" ] ,
      [ "M-12 10V20M0 10V20M12 10V20" , "clothLight" , "line" ] , [ "M-10 -6V2M2 -6V2M14 -6V2" , "leaf" , "line" ] , [ "M20 10V20Q24 20 24 16V8Q24 4 20 4Z" , "" , "shade" ] ] },
    coin: { move: [ -1 , -3 ] , scale: 0.920 , shapes: [
      [ "M-24 20V14Q-24 10 -14 10Q-4 10 -4 14V20Q-4 24 -14 24Q-24 24 -24 20Z" , "goldDark" ] , [ "M-24 14Q-24 10 -14 10Q-4 10 -4 14Q-4 18 -14 18Q-24 18 -24 14Z" , "gold" ] ,
      [ "M-24 8V2Q-24 -2 -14 -2Q-4 -2 -4 2V8Q-4 12 -14 12Q-24 12 -24 8Z" , "goldDark" ] , [ "M-24 2Q-24 -2 -14 -2Q-4 -2 -4 2Q-4 6 -14 6Q-24 6 -24 2Z" , "gold" ] ,
      [ "M-2 -2a14 14 0 1 0 28 0a14 14 0 1 0 -28 0Z" , "goldDark" ] , [ "M-2 -4a14 14 0 1 0 28 0a14 14 0 1 0 -28 0Z" , "gold" ] ,
      [ "M2.500 -4a9.500 9.500 0 1 0 19 0a9.500 9.500 0 1 0 -19 0Z" , "goldDark" , "line" ] , [ "M12 -11L16 -4L12 3L8 -4Z" , "goldDark" ] , [ "M12 -11L16 -4L12 -4Z" , "" , "light" ] , [ "M12 -18A14 14 0 0 1 12 10Q20 -4 12 -18Z" , "" , "shade" ] ] },
    science: { move: [ 0 , 2.5 ] , scale: 0.958 , shapes: [
      [ "M-24 -4Q-12 -11 0 -5Q12 -11 24 -4V19Q12 13 0 19Q-12 13 -24 19Z" , "scienceDark" ] , [ "M-21 -6Q-11 -11 -1 -5V15Q-11 10 -21 16Z" , "leaf" ] , [ "M21 -6Q11 -11 1 -5V15Q11 10 21 16Z" , "leaf" ] ,
      [ "M1 -5Q11 -11 21 -6V16Q11 10 1 15Z" , "" , "shade" ] , [ "M-17 -1Q-11 -4 -5 0M-17 5Q-11 2 -5 6M5 0Q11 -4 17 -1M5 6Q11 2 17 5" , "science" , "line" ] ,
      [ "M0 -24L2.500 -17.500L9 -16.500L4.200 -12L5.500 -5.500L0 -9L-5.500 -5.500L-4.200 -12L-9 -16.500L-2.500 -17.500Z" , "gold" ] ] },
    trade: { move: [ 0 , 0.25 ] , scale: 0.767 , shapes: [
      [ "M-10 24H10L7 18H-7Z" , "tradeDark" ] , [ "M-1.500 -17H1.500V19H-1.500Z" , "tradeDark" ] , [ "M-22 -12Q0 -19 22 -12" , "tradeDark" , "line" ] ,
      [ "M-22 -12L-28 6M-22 -12L-16 6M22 -12L16 6M22 -12L28 6" , "tradeDark" , "line" ] ,
      [ "M-30 6H-14Q-15 15 -22 15Q-29 15 -30 6Z" , "trade" ] , [ "M14 6H30Q29 15 22 15Q15 15 14 6Z" , "trade" ] , [ "M-30 6H-14L-14.500 8H-29.500Z" , "tradeDark" ] , [ "M14 6H30L29.500 8H14.500Z" , "tradeDark" ] ,
      [ "M-4.500 -20a4.500 4.500 0 1 0 9 0a4.500 4.500 0 1 0 -9 0Z" , "trade" ] , [ "M-25 2a3 3 0 1 0 6 0a3 3 0 1 0 -6 0Z" , "gold" ] , [ "M19 2a3 3 0 1 0 6 0a3 3 0 1 0 -6 0Z" , "gold" ] ] },
    politics: { move: [ 0 , -0.5 ] , scale: 0.793 , shapes: [
      [ "M-26 -6L0 -24L26 -6Z" , "politics" ] , [ "M0 -24L26 -6H0Z" , "" , "shade" ] , [ "M-23 -6H23V-1H-23Z" , "politicsDark" ] ,
      [ "M-18 -1H-12V15H-18ZM-6 -1H0V15H-6ZM6 -1H12V15H6ZM18 -1H24V15H18Z" , "stone" ] , [ "M-14 -1H-12V15H-14ZM-2 -1H0V15H-2ZM10 -1H12V15H10ZM22 -1H24V15H22Z" , "" , "shade" ] ,
      [ "M-26 15H26V20H-26Z" , "politicsDark" ] , [ "M-29 20H29V25H-29Z" , "politics" ] , [ "M-4 -13a4 4 0 1 0 8 0a4 4 0 1 0 -8 0Z" , "gold" ] ] },
    // The back of a progress card: the dev card's shape in the track's color.
    scienceBack: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "science" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] , [ "M-11.500 -17.500H11.500V17.500H-11.500Z" , "gold" , "line" ] ,
      [ "M-9 -4Q-4.500 -7 0 -4Q4.500 -7 9 -4V9Q4.500 6 0 9Q-4.500 6 -9 9Z" , "leaf" ] , [ "M0 -4V9" , "scienceDark" , "line" ] , [ "M0 -15L1.500 -11.500L5 -11L2.300 -8.500L3 -5L0 -6.700L-3 -5L-2.300 -8.500L-5 -11L-1.500 -11.500Z" , "gold" ] ] },
    tradeBack: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "trade" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] , [ "M-11.500 -17.500H11.500V17.500H-11.500Z" , "tradeDark" , "line" ] ,
      [ "M0 -12V10M-8 -8Q0 -11 8 -8M-8 -8L-10 -1M-8 -8L-6 -1M8 -8L6 -1M8 -8L10 -1M-4 10H4" , "tradeDark" , "line" ] , [ "M-11 -1H-5Q-5.500 3 -8 3Q-10.500 3 -11 -1ZM5 -1H11Q10.500 3 8 3Q5.500 3 5 -1Z" , "tradeDark" ] ] },
    politicsBack: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "politics" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] , [ "M-11.500 -17.500H11.500V17.500H-11.500Z" , "gold" , "line" ] ,
      [ "M-10 -3L0 -11L10 -3Z" , "stone" ] , [ "M-8 -1H8V1H-8ZM-7 2H-4V10H-7ZM-1.500 2H1.500V10H-1.500ZM4 2H7V10H4ZM-10 11H10V13.500H-10Z" , "stone" ] ] },
  },

  // Art.paint, with the colors above as well as Art.palette's.
  paint( icon ) {
    return Object.assign( Object.create( Art ) , { palette: Object.assign( {} , Art.palette , this.palette ) } ).paint( icon );
  },

  // An icon for the page, sized by its text (style.css .art-icon).
  icon( name ) { return Art.svg( this.paint( this.icons[ name ] ) , "-26 -26 52 52" , "art-icon" ); },

  // The back of a progress card of one track.
  cardBack( track ) { return this.paint( this.icons[ this.track( track ) + "Back" ] ); },

  // ---- tiles with a merchant -----------------------------------------------

  // Whether a sprite stands where the merchant would, as Art.underRobber does
  // for the bandit.
  underMerchant( item ) {
    const spot = this.merchantBox;
    const hull = Art.hull( item );
    const xs = hull.map( ( [ x ] ) => x );
    const ys = hull.map( ( [ , y ] ) => y );
    return Math.min( ...xs ) < spot.x + spot.halfX && Math.max( ...xs ) > spot.x - spot.halfX
      && Math.min( ...ys ) < spot.y + spot.halfY && Math.max( ...ys ) > spot.y - spot.halfY;
  },

  // The sprites of a scene that may stay on a hex that holds the bandit
  // and/or the merchant.
  tileItems( terrain , scene , robbed , merchant ) {
    const scenes = Art.terrain[ terrain ].scenes;
    return scenes[ scene % scenes.length ].filter( ( item ) => !( robbed && Art.underRobber( item ) ) && !( merchant && this.underMerchant( item ) ) );
  },

  // Art.tile for a hex the merchant stands on: Art.tile itself knows only the
  // bandit, so the sprites under the merchant are left out here too.
  tile( terrain , scene , robbed , merchant ) {
    return `<g clip-path="url(#art-hex)">${Art.terrain[ terrain ].ground( Art )}`
      + this.tileItems( terrain , scene , robbed , merchant ).sort( ( a , b ) => a[ 2 ] - b[ 2 ] ).map( ( [ name , x , y , scale , tone ] ) => Art.at( x , y , scale , Art.sprites[ name ].draw( Art , tone ) ) ).join( "" )
      + ( robbed ? Art.rect( -60 , -62 , 120 , 124 , "#2f2438" , 'opacity="0.3"' ) : "" )
      + `</g>` + Art.line( Art.hexPath( 0.965 , 5 ) , "#fff1cb" , 2 );
  },

  // ---- checks on what callers pass ----------------------------------------

  // The pieces' arguments end up in attributes, so a wrong one stops here
  // rather than drawing something odd or breaking out of the markup.
  seat( color ) {
    if ( !/^[A-Za-z0-9_-]+$/.test( String( color ) ) ) throw new Error( "no such seat color: " + color );
    return `class="seat-fill-${color}" ${Art.outline}`;
  },
  track( name ) {
    if ( ![ "science" , "trade" , "politics" ].includes( name ) ) throw new Error( "no such track: " + name );
    return name;
  },

  // ---- knights -------------------------------------------------------------

  // Inside a square of cityHalf each way. The level shows in the shape: a bare
  // helm and a round shield, then a plume and a kite shield, then a bold crown
  // and a tall gold-rimmed shield with a cross; one, two or three gold chevrons
  // on the tabard say it again. An active knight is awake and holds its lance
  // up with a pennant. An inactive one has its visor down, its lance on the
  // ground and a sleeper's z clear of the helm; its tabard keeps the seat's
  // full color, so whose it is never depends on the state.
  knight( color , level , active ) {
    if ( ![ 1 , 2 , 3 ].includes( level ) ) throw new Error( "no such knight level: " + level );
    const seat = this.seat( color );
    const steel = "#c3cfda";
    const edge = Art.outline;
    let body = Art.ellipse( 0 , 14.4 , 11 , 1.5 , Art.shadow , 'opacity="0.35"' );
    if ( active ) {
      body += Art.line( "M11.500 14V-8.500" , "#3f2d2a" , 2.8 ) + Art.line( "M11.500 14V-8.500" , "#8a5a44" , 1.3 )
        + Art.path( "M11.500 -14.500L9.800 -9H13.200Z" , "#dfe7ee" , edge )
        + Art.path( "M12 -8.200Q14.500 -9.300 15.300 -7.200Q14.500 -5.300 12 -4.800Z" , "none" , seat );
    }
    // tabard, with a shade on its far side, one to three chevrons and a hem
    body += Art.path( "M-7.500 2.500Q0 -0.500 7.500 2.500L8.500 13.500H-8.500Z" , "none" , seat )
      + Art.path( "M2 1.300Q5 1.500 7.500 2.500L8.500 13.500H2Z" , "#000000" , 'opacity="0.22"' );
    for ( let i = 0; i < level; i++ ) body += Art.line( `M-3 ${4 + i * 2.900}L0 ${6.200 + i * 2.900}L3 ${4 + i * 2.900}` , "#efb93f" , 1.4 );
    // the arm that holds the lance, or the one that lets it lie
    if ( active ) body += Art.line( "M6 5L11.500 3.500" , "#3f2d2a" , 4.200 ) + Art.line( "M6 5L11.500 3.500" , steel , 2.400 );
    else body += Art.line( "M-13.500 14H13" , "#3f2d2a" , 2.800 ) + Art.line( "M-13.500 14H13" , "#8a5a44" , 1.300 ) + Art.path( "M13 12.400V15.600L14.600 14Z" , "#dfe7ee" , 'stroke="#3f2d2a" stroke-width="0.600"' );
    // the helm; the face shows when awake, the visor is down when not
    if ( level === 2 ) body += Art.path( "M0.500 -10.500Q-0.500 -14.800 5.800 -14.200Q5.500 -11.500 3.200 -10Z" , "none" , seat );
    body += Art.path( "M-5 0.500V-4.500Q-5 -10.500 0 -10.500Q5 -10.500 5 -4.500V0.500Q0 2 -5 0.500Z" , steel , edge )
      + Art.path( "M2 -10.200Q5 -9.500 5 -4.500V0.500Q3.500 1.200 2 1.400Z" , "#000000" , 'opacity="0.22"' )
      + Art.line( "M-3.500 -4.500Q-3.500 -8.300 -1 -9" , "#ffffff" , 1 , 'opacity="0.6"' );
    if ( active ) body += Art.ellipse( 0 , -2.600 , 3 , 3.300 , "#e8c39a" , 'stroke="#3f2d2a" stroke-width="0.700"' ) + Art.rect( -3 , -7.700 , 6 , 2.600 , steel , "" )
      + Art.circle( -1.300 , -3.100 , 0.7 , "#3f2d2a" ) + Art.circle( 1.300 , -3.100 , 0.7 , "#3f2d2a" );
    else body += Art.path( "M-5 -6.500H5V0.500Q0 2 -5 0.500Z" , "#6d7c8b" , edge ) + Art.line( "M-3.500 -3.500H3.500M-3.500 -1H3.500" , "#2c3340" , 0.9 );
    if ( level === 3 ) body += Art.path( "M-5 -9L-5.600 -14.500L-2.800 -12L0 -15.200L2.800 -12L5.600 -14.500L5 -9Z" , "#efb93f" , edge ) + Art.circle( 0 , -10.600 , 1 , "#b5301f" );
    // the shield, bigger at each level
    const shield = [ null ,
      Art.circle( -8 , 7.500 , 4.300 , "#f8ead0" , edge ) + Art.circle( -8 , 7.500 , 1.300 , "#efb93f" ) ,
      Art.path( "M-13.500 3.500H-4.500V8Q-4.500 12 -9 14.500Q-13.500 12 -13.500 8Z" , "#f8ead0" , edge ) + Art.line( "M-9 5.500V12" , "#3f2d2a" , 1.300 ) ,
      Art.path( "M-14.500 2H-3.500V8Q-3.500 13 -9 15Q-14.500 13 -14.500 8Z" , "#f8ead0" , edge ) + Art.line( "M-13.200 2.900H-4.800V8Q-4.800 12.600 -9 14.200Q-13.200 12.600 -13.200 8Z" , "#efb93f" , 1.100 ) + Art.line( "M-9 3.800V13" , "#efb93f" , 2.400 ) + Art.line( "M-13 7.500H-5" , "#efb93f" , 2.400 ),
    ][ level ];
    body += shield;
    // asleep: the z
    if ( !active ) body += Art.line( "M8.500 -9H12.500L8.500 -5H12.500" , "#3f2d2a" , 1.300 );
    return body;
  },

  // ---- walls ---------------------------------------------------------------

  // A low wall across the front of Art.city( color ), with a turret at each end
  // roofed in the player's color and a gate over the city's own door: draw it
  // after the city. Inside a square of cityHalf each way.
  wall( color ) {
    const seat = this.seat( color );
    const stone = this.palette.stone;
    const mortar = 'stroke="#b9a98a" stroke-width="0.800"';
    // one outline: the battlements along the top, the gate cut out of the foot
    const step = ( 30 - 17.500 ) / 4;
    let top = "M-15 15V4.500";
    for ( let i = 0; i < 5; i++ ) {
      const left = -15 + i * ( 3.500 + step );
      top += `H${left + 3.500}` + ( i < 4 ? `V7.500H${left + 3.500 + step}V4.500` : "V15" );
    }
    top += "H-3V10.500A3 3 0 0 0 -9 10.500V15Z";
    return Art.path( top , stone , Art.outline )
      + Art.path( "M-15 15V12.500H15V15Z" , "#000000" , 'opacity="0.12"' )
      + Art.line( "M-15 11.200H-9.600M-3 11.200H15M-12 7.700V10.800M-1 7.700V10.800M6 7.700V10.800M12.500 11.200V14.500" , "#b9a98a" , 0.8 )
      + Art.path( "M-15.300 4L-13.500 -1.500L-11 4Z" , "none" , seat ) + Art.path( "M11 4L13.500 -1.500L15.300 4Z" , "none" , seat )
      + Art.path( "M-15 4H-12V8H-15ZM12 4H15V8H12Z" , stone , 'stroke="none"' );
  },

  // The city with its wall, as one picture.
  walled( color ) { return Art.city( color ) + this.wall( color ); },

  // ---- metropolises --------------------------------------------------------

  // A round plaque on the tower of Art.city, a gold ring round the track's
  // emblem: science a green hexagon with an open book, trade a gold diamond
  // with scales, politics a blue shield with a pillared front. Draw it after the
  // city. Inside a square of cityHalf each way.
  metropolis( track ) {
    const kind = this.track( track );
    const ring = 'stroke="#c48a25" stroke-width="1.100" stroke-linejoin="round"';
    const at = ( body ) => Art.at( 6.300 , -1 , 0.88 , body );
    if ( kind === "science" ) return at(
      Art.path( "M0 -7.500L6.500 -3.800V3.800L0 7.500L-6.500 3.800V-3.800Z" , this.palette.science , ring )
      + Art.path( "M-4.500 -2.200Q-2.200 -3.600 0 -2.200Q2.200 -3.600 4.500 -2.200V3Q2.200 1.600 0 3Q-2.200 1.600 -4.500 3Z" , "#fff4d6" ) + Art.line( "M0 -2.200V3" , this.palette.scienceDark , 0.8 ) );
    if ( kind === "trade" ) return at(
      Art.path( "M0 -8L7.500 0L0 8L-7.500 0Z" , this.palette.trade , ring )
      + Art.line( "M0 -4V4.200M-3.800 -2.200H3.800M-3.800 -2.200L-4.800 1H-2.800ZM3.800 -2.200L2.800 1H4.800Z" , "#fff4d6" , 1 ) );
    return at(
      Art.path( "M-6.500 -6.500H6.500V1Q6.500 6 0 8Q-6.500 6 -6.500 1Z" , this.palette.politics , ring )
      + Art.path( "M-4.500 -2L0 -5L4.500 -2Z" , "#fff4d6" ) + Art.path( "M-3.500 -1H-2V4H-3.500ZM-0.700 -1H0.700V4H-0.700ZM2 -1H3.500V4H2Z" , "#fff4d6" ) );
  },

  // ---- the merchant --------------------------------------------------------

  // A traveling trader with a sack of coin, 22 wide and 24 tall like
  // merchantBox. Not in a player's color: whoever has it changes.
  merchant() {
    const edge = 'stroke="#3f2d2a" stroke-width="0.900" stroke-linejoin="round"';
    return Art.ellipse( 0 , 10.800 , 10.500 , 1.200 , Art.shadow , 'opacity="0.4"' )
      + Art.path( "M-9.800 10.500Q-10.300 3.500 -7.500 0.500Q-5 -0.500 -3.500 1.500Q-1 4 -1.800 10.500Z" , "#c9a26a" , edge )
      + Art.path( "M-8.300 0.800L-9 -2.200L-6.300 -0.600L-5 -2.800L-3.800 0.500Z" , "#c9a26a" , edge ) + Art.line( "M-8.200 0.900Q-6 2.200 -3.800 0.700" , "#3f2d2a" , 0.900 )
      + Art.circle( -5.800 , 6 , 2.100 , "#efb93f" , 'stroke="#a97410" stroke-width="0.700"' )
      + Art.path( "M-3.500 11Q-3.500 1 -0.800 -2H5.500Q8.500 1 8.500 11Z" , this.palette.teal , edge )
      + Art.path( "M3.500 -1.800H5.500Q8.500 1 8.500 11H3Q5 4 3.500 -1.800Z" , "#000000" , 'opacity="0.22"' )
      + Art.line( "M-1 3.500H6.200" , "#efb93f" , 1.200 )
      + Art.circle( 2.500 , -4.800 , 3.200 , "#e8c39a" , 'stroke="#3f2d2a" stroke-width="0.800"' )
      + Art.circle( 1.400 , -5 , 0.6 , "#3f2d2a" ) + Art.circle( 3.700 , -5 , 0.6 , "#3f2d2a" )
      + Art.ellipse( 2.500 , -7.200 , 7 , 1.700 , "#d9922e" , edge )
      + Art.path( "M-0.500 -7.500Q-0.800 -11.500 2.500 -11.500Q5.800 -11.500 5.500 -7.500Z" , "#d9922e" , edge )
      + Art.path( "M5.500 -10.600Q8.500 -11.200 9.800 -9.500Q8 -10.300 6 -9.300Z" , this.palette.politics , 'stroke="#3f2d2a" stroke-width="0.700"' )
      + Art.line( "M6.500 4.500L9 2" , "#3f2d2a" , 3.400 ) + Art.line( "M6.500 4.500L9 2" , "#e8c39a" , 1.800 )
      + Art.circle( 8.600 , -0.500 , 1.900 , "#efb93f" , 'stroke="#a97410" stroke-width="0.700"' );
  },

  // ---- the barbarians ------------------------------------------------------

  // A raiding longship with a dragon prow, bow to the right, inside raidShipHalf.
  raidShip() {
    const edge = 'stroke="#2d2320" stroke-width="1.100" stroke-linejoin="round"';
    const shields = [ -13 , -7 , -1 , 5 , 11 ].map( ( x , i ) => Art.circle( x , 3.200 , 2.300 , i % 2 ? "#efb93f" : "#b5301f" , 'stroke="#2d2320" stroke-width="0.800"' ) ).join( "" );
    return Art.ellipse( 0 , 14.800 , 20 , 1.200 , "#25717f" , 'opacity="0.45"' )
      + Art.line( "M0 5V-15" , "#2d2320" , 1.800 )
      + Art.path( "M-9.500 -14.500Q0 -12.500 9.500 -14.500V-1.500Q0 0.500 -9.500 -1.500Z" , "#b5301f" , edge )
      + Art.path( "M-3 -13.600H3V-0.500H-3Z" , "#f0e0b8" , 'opacity="0.9"' )
      + Art.path( "M-9.500 -8Q0 -6 9.500 -8V-6Q0 -4 -9.500 -6Z" , "#2d2320" , 'opacity="0.55"' )
      + Art.path( "M-18 3.500Q-22.500 2 -21.500 -7Q-19 -3.500 -16.500 -1.500Z" , "#4a3b36" , edge )
      + Art.path( "M-18 3.500H16Q17 0 16.500 -6Q18 -2 20.500 -4Q19 -8 21.500 -11.500Q22.500 -6 21.500 -2Q21 1 19 3.500Q15 11 9 12.500Q0 14 -9 12.500Q-15 10 -18 3.500Z" , "#4a3b36" , edge )
      + shields
      + Art.path( "M-15 8Q0 11 15 8Q10 12.500 0 13.500Q-10 12.500 -15 8Z" , "#2d2320" , 'opacity="0.35"' )
      + Art.line( "M-14.500 6.500Q0 9.500 14.500 6.500" , "#fff6dc" , 0.800 , 'opacity="0.4"' );
  },

  // ---- the event die -------------------------------------------------------

  // What a face shows inside Art.die's own 36 square: the ship, or one of the
  // three tracks' city gates (a domed one in green, a gabled one in gold, a
  // battlemented one in blue).
  eventDieBody( face ) {
    if ( ![ "ship" , "science" , "trade" , "politics" ].includes( face ) ) throw new Error( "no such die face: " + face );
    const track = face !== "ship";
    const rim = track ? this.palette[ face + "Dark" ] : Art.red;
    const body = Art.rect( -18 , -18 , 36 , 36 , "#e0c792" , 'rx="8"' ) + Art.rect( -18 , -18 , 36 , 33.5 , "#fff4d6" , 'rx="8"' )
      + Art.rect( -17.200 , -17.200 , 34.400 , 34.400 , "none" , `rx="7.500" stroke="${rim}" stroke-width="1.600"` );
    if ( !track ) return body + Art.at( 0 , 1 , 0.62 , this.raidShip() );
    const color = this.palette[ face ];
    const dark = this.palette[ face + "Dark" ];
    const edge = `stroke="${Art.ink}" stroke-width="1.100" stroke-linejoin="round"`;
    const gate = {
      science: Art.path( "M-12 14V-1H-6V14ZM6 14V-1H12V14Z" , color , edge ) + Art.path( "M-12.500 -1A3.500 3.500 0 0 1 -5.500 -1ZM5.500 -1A3.500 3.500 0 0 1 12.500 -1Z" , dark , edge )
        + Art.path( "M-6 14V3.500H6V14Z" , color , edge ) + Art.path( "M-3.500 14V8.500a3.500 3.500 0 0 1 7 0V14Z" , "#3f2d2a" ) + Art.line( "M0 3.500V-5" , Art.ink , 1.300 ) + Art.circle( 0 , -8 , 3 , color , edge ),
      trade: Art.path( "M-13 14V-3H-5V14ZM5 14V-3H13V14Z" , color , edge ) + Art.path( "M-14 -3L-9 -12L-4 -3ZM4 -3L9 -12L14 -3Z" , dark , edge )
        + Art.path( "M-5 14V4H5V14Z" , color , edge ) + Art.path( "M-3 14V9L0 5.500L3 9V14Z" , "#3f2d2a" ) + Art.path( "M0 -14L3.500 -10L0 -6L-3.500 -10Z" , color , edge ),
      politics: Art.path( "M-13 14V-6H-5V14ZM5 14V-6H13V14Z" , color , edge ) + Art.path( "M-13 -6V-10H-11V-8H-9V-10H-7V-8H-5V-6ZM5 -6V-10H7V-8H9V-10H11V-8H13V-6Z" , dark , edge )
        + Art.path( "M-5 14V0H5V14Z" , color , edge ) + Art.path( "M-3 14V4H3V14Z" , "#3f2d2a" ) + Art.path( "M-5 0V-3H-3V-1H-1V-3H1V-1H3V-3H5V0Z" , dark , edge ),
    }[ face ];
    return body + Art.at( 0 , 0.5 , 1 , gate );
  },

  // Art.die's cousin for the event die: ship, science, trade or politics.
  eventDie( face ) { return Art.svg( this.eventDieBody( face ) , "-18 -18 36 36" , "die-face" ); },
};
