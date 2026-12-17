// The pictures of the sea maps: ships and warships, the pirate, villages,
// strongholds, what waits on a far shore, the great works and the small marks
// on corners. A plain script loaded after art.js, which it builds on: it uses
// Art's helpers, outline and icon format and changes nothing in Art. The gold
// and fog tiles are in Art.terrain with the other tiles.
//
// Same rules as art.js. Everything is drawn round its own 0,0, which is its
// center, inside the half sizes below; scripts/check_art_sea.js proves those
// sizes clear each other on the map. Colors are attributes, never inline
// styles.
const ArtSea = {
  shipHalf: { x: 13 , y: 13 },
  pirateHalf: { x: 20 , y: 19 },
  giftHalf: 11,
  markHalf: 10,
  bonusHalf: 7,

  // ---- ships ---------------------------------------------------------------

  // A ship under two sails in its owner's color.
  ship( color ) {
    const seat = `class="seat-fill-${color}" ${Art.outline}`;
    return Art.ellipse( 0 , 11.4 , 10.5 , 1.5 , "#1c5360" , 'opacity="0.4"' )
      + Art.line( "M0.500 -11.800V5" , "#6b4632" , 1.6 )
      + Art.path( "M1.800 -11.500Q11 -6.500 10.800 2.200H1.800Z" , "none" , seat )
      + Art.path( "M-1 -8.500Q-8.500 -4 -9 2.200H-1Z" , "none" , seat )
      + Art.path( "M1.800 -2Q7 -1 10.800 2.200H1.800Z" , "#000000" , 'opacity="0.2"' )
      + Art.path( "M-12 4H12Q10.500 10.800 6.500 11.600H-6.500Q-10.500 10.800 -12 4Z" , "#8a5a3a" , Art.outline )
      + Art.line( "M-9.600 7.200H9.600" , "#c98f5c" , 1.1 );
  },

  // The same ship armed: a dark hull with shields along it and a gold pennant.
  warship( color ) {
    const seat = `class="seat-fill-${color}" ${Art.outline}`;
    const shields = [ -7 , 0 , 7 ].map( ( x ) => Art.circle( x , 7.4 , 2.3 , "#efb93f" , 'stroke="#3f2d2a" stroke-width="0.9"' ) ).join( "" );
    return Art.ellipse( 0 , 11.4 , 10.5 , 1.5 , "#1c5360" , 'opacity="0.4"' )
      + Art.line( "M0.500 -11.800V5" , "#3f2d2a" , 1.8 )
      + Art.path( "M0.800 -12.300L-7 -10.200L0.800 -8.200Z" , "#efb93f" , 'stroke="#3f2d2a" stroke-width="0.9" stroke-linejoin="round"' )
      + Art.path( "M1.800 -11.500Q11 -6.500 10.800 2.200H1.800Z" , "none" , seat )
      + Art.path( "M-1 -6.500Q-8.500 -3.500 -9 2.200H-1Z" , "none" , seat )
      + Art.line( "M4 -6L8.200 -0.800M8.200 -6L4 -0.800" , "#fff4d6" , 1.4 )
      + Art.path( "M-12 4H12Q10.500 10.800 6.500 11.600H-6.500Q-10.500 10.800 -12 4Z" , "#4a3b36" , Art.outline )
      + shields;
  },

  // The pirate, and the corsair fleet: the bandit's hood and eyes on a black
  // sail.
  pirate() {
    const edge = 'stroke="#fff4d6" stroke-width="1.100" stroke-linejoin="round"';
    return Art.ellipse( 0 , 16.6 , 16.5 , 1.8 , "#1c5360" , 'opacity="0.45"' )
      + Art.line( "M0 -17.500V8" , "#1d1522" , 2.2 )
      + Art.path( "M0 -18L9 -15.800L0 -13.600Z" , "#b5301f" )
      + Art.path( "M-13 -12.500Q0 -15.500 13 -12.500Q15 -3 12.500 5Q0 2 -12.500 5Q-15 -3 -13 -12.500Z" , "#3a2c47" , edge )
      + Art.path( "M4 -14.200Q9 -13.700 13 -12.500Q15 -3 12.500 5Q9 4 5 3.600Q8 -5 4 -14.200Z" , "#1d1522" , 'opacity="0.55"' )
      + Art.path( "M-6 -3.500Q-6 -10 0 -10.200Q6 -10 6 -3.500Q0 0.500 -6 -3.500Z" , "#1d1522" )
      + Art.circle( -2.4 , -5 , 1.25 , "#ffd36a" ) + Art.circle( 2.4 , -5 , 1.25 , "#ffd36a" )
      + Art.path( "M-19 4.500L-14 7H14L19 3Q17.500 14.500 10.500 16.500H-10.500Q-17.500 14.500 -19 4.500Z" , "#4a3b36" , edge )
      + [ -8 , 0 , 8 ].map( ( x ) => Art.circle( x , 11 , 1.6 , "#1d1522" ) ).join( "" );
  },

  // ---- on corners ----------------------------------------------------------

  // A weavers' village: its number, and the cloth it still has as bolts in a
  // row under it.
  village( number , cloth ) {
    const hot = number === 6 || number === 8;
    const bolts = [ 0 , 1 , 2 , 3 , 4 ].map( ( i ) => Art.rect( ( i - 2 ) * 5.4 - 2.1 , 11 , 4.2 , 4.4 , i < cloth ? "#8e5fb0" : "#fff4d6" , `rx="1" stroke="#4d2f66" stroke-width="0.8"${i < cloth ? "" : ' opacity="0.55"'}` ) ).join( "" );
    return Art.path( "M-14 4.500Q-12 -14 0 -15.300Q12 -14 14 4.500Z" , "#b98544" , Art.outline )
      + Art.path( "M3 -14.800Q12 -13 14 4.500H6Q7 -6 3 -14.800Z" , "#000000" , 'opacity="0.18"' )
      + Art.line( "M-10.500 -1Q-9 -8 -4 -11.500M-3 -13Q0 -14 3 -13" , "#e5bd7c" , 1.2 )
      + Art.circle( 0 , 0.5 , 9 , "#fff4d6" , `stroke="${hot ? "#d9907a" : "#c9a873"}" stroke-width="1"` )
      + Art.number( number , 0 , 0.5 , 8.4 , hot ? Art.red : Art.ink ) + bolts;
  },

  // A corsair stronghold: a tower flying its attacker's color, and a red lamp
  // for each fight still to win.
  stronghold( color , lairs ) {
    const lamps = [ 0 , 1 , 2 ].map( ( i ) => Art.circle( ( i - 1 ) * 6 , 4 , 2.1 , i < lairs ? "#e2482f" : "#6a5f66" , 'stroke="#1d1522" stroke-width="0.8"' ) ).join( "" );
    return Art.ellipse( 0 , 13.8 , 14.5 , 1.8 , Art.shadow , 'opacity="0.4"' )
      + Art.line( "M0 -5V-15.200" , "#1d1522" , 1.4 )
      + Art.path( "M0.500 -15.200L10.500 -12.200L0.500 -9.200Z" , "none" , `class="seat-fill-${color}" ${Art.outline}` )
      + Art.path( "M-12.500 13.500L-11 -3V-7H-7V-4H-2.500V-7H2.500V-4H7V-7H11V-3L12.500 13.500Z" , "#5a4769" , 'stroke="#1d1522" stroke-width="1.200" stroke-linejoin="round"' )
      + Art.path( "M4 -4H7V-7H11V-3L12.500 13.500H6Z" , "#1d1522" , 'opacity="0.35"' )
      + Art.path( "M-3.500 13.200V10.500a3.500 3.500 0 0 1 7 0V13.200Z" , "#1d1522" ) + lamps;
  },

  // Where a line of ships has to call before its stronghold.
  landing( color ) {
    return Art.circle( 0 , 0 , 9 , "#fff4d6" , 'fill-opacity="0.75" stroke="#3f2d2a" stroke-width="1.200" stroke-dasharray="3 2.400"' )
      + Art.line( "M-3 6V-6.500" , Art.ink , 1.5 )
      + Art.path( "M-2.400 -6.500L6 -3.700L-2.400 -0.900Z" , "none" , `class="seat-fill-${color}" ${Art.outline}` );
  },

  // The points a building earned for settling a new island.
  bonus( points ) {
    return Art.circle( 0 , 0 , 6.4 , "#efb93f" , 'stroke="#7a4b2b" stroke-width="1.100"' )
      + Art.number( points , 0 , 0 , 7.4 , "#3f2d2a" );
  },

  // A corner that lets its owner take on a great work, or a barred one.
  mark( name ) {
    if ( name === "barred" ) return Art.circle( 0 , 0 , 5 , "#fff4d6" , 'stroke="#b5301f" stroke-width="1.300"' ) + Art.line( "M-2.200 -2.200L2.200 2.200M2.200 -2.200L-2.200 2.200" , "#b5301f" , 1.5 );
    return Art.circle( 0 , 0 , 9.3 , "#fff4d6" , 'stroke="#7a4b2b" stroke-width="1.200"' ) + Art.at( 0 , 0 , 0.27 , Art.paint( this.icons[ name ] ) );
  },

  // ---- on sides ------------------------------------------------------------

  // A crate on a far shore for the first ship: a point, a development card or
  // a harbor for one resource or ("") for any.
  gift( kind , resource ) {
    const crate = Art.rect( -10 , -10 , 20 , 20 , "#fff4d6" , 'rx="3.500" stroke="#7a4b2b" stroke-width="1.700"' )
      + Art.path( "M-10 -5.500V-6.500A3.500 3.500 0 0 1 -6.500 -10H-5.500ZM10 -5.500V-6.500A3.500 3.500 0 0 0 6.500 -10H5.500ZM-10 5.500V6.500A3.500 3.500 0 0 0 -6.500 10H-5.500ZM10 5.500V6.500A3.500 3.500 0 0 1 6.500 10H5.500Z" , "#a8703f" );
    if ( kind === "point" ) return crate + Art.path( "M0 -7L2 -2.300L7 -2L3.100 1.200L4.400 6L0 3.300L-4.400 6L-3.100 1.200L-7 -2L-2 -2.300Z" , "#efb93f" , 'stroke="#a97410" stroke-width="0.900" stroke-linejoin="round"' );
    if ( kind === "card" ) return crate + Art.at( 0 , 0 , 0.3 , Art.paint( Art.icons.development ) );
    if ( !resource ) return crate + Art.number( "3:1" , 0 , 0 , 7.4 , Art.ink );
    return crate + Art.at( 0 , -2.2 , 0.23 , Art.paint( Art.icons[ resource ] ) ) + Art.number( "2:1" , 0 , 6.2 , 4.4 , Art.ink );
  },

  // ---- icons ---------------------------------------------------------------

  // In Art.icons' format: the seven works, the cloth and the gold.
  icons: {
    rampart: { move: [ 0 , 1 ] , scale: 1 , shapes: [
      [ "M-23 20V-8H-16V-15H-9V-8H-3.500V-15H3.500V-8H9V-15H16V-8H23V20Z" , "steel" ] , [ "M8 -8H9V-15H16V-8H23V20H8Z" , "" , "shade" ] , [ "M-23 -1H23M-23 7H-8M8 7H23M-14 -1V7M14 -1V7M-18 7V14M18 7V14M-23 14H-8M8 14H23" , "steelDark" , "line" ] , [ "M-7 20V8A7 7 0 0 1 7 8V20Z" , "steelDark" ] ] },
    strait: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-24 -4H24V20H17A17 14 0 0 0 -17 20H-24Z" , "steel" ] , [ "M6 -4H24V20H17Q15 9 6 6.500Z" , "" , "shade" ] , [ "M-24 -8H24V-3H-24Z" , "wood" ] , [ "M-19 -8V-18H-11V-8ZM11 -8V-18H19V-8Z" , "paper" ] , [ "M-21 -17L-15 -24L-9 -17ZM9 -17L15 -24L21 -17Z" , "red" ] , [ "M-13 22q4 -3 8 0t8 0t8 0" , "#2f7f8c" , "line" ] ] },
    column: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-5 16L-3.500 -10H3.500L5 16Z" , "paper" ] , [ "M1 16V-10H3.500L5 16Z" , "" , "shade" ] , [ "M-9 -10H9V-14H-9Z" , "steel" ] , [ "M-12 16H12V20H-12ZM-17 20H17V24H-17Z" , "steel" ] , [ "M0 -26Q7.500 -20 4.500 -14H-4.500Q-7.500 -18 -2 -21Q-1 -23 0 -26Z" , "gold" ] , [ "M-22 10q-3 -8 4 -12M22 10q3 -8 -4 -12" , "green" , "line" ] ] },
    stage: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-24 -10L0 -23L24 -10Z" , "red" ] , [ "M0 -23L24 -10H0Z" , "" , "shade" ] , [ "M-21 -10H21V16H-21Z" , "steelDark" ] , [ "M-21 -10H-7Q-9 6 -21 10ZM21 -10H7Q9 6 21 10Z" , "#c9623c" ] , [ "M-21 -10H-16V16H-21ZM16 -10H21V16H16Z" , "paper" ] , [ "M-24 16H24V22H-24Z" , "steel" ] , [ "M-4 12a4 4 0 1 1 8 0v4h-8Z" , "gold" ] ] },
    keep: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-23 21V-2H-19V-6H-15V-2H-11V21ZM23 21V-2H19V-6H15V-2H11V21Z" , "oreLight" ] , [ "M-12 21V-14H-7V-19H-2.500V-14H2.500V-19H7V-14H12V21Z" , "steel" ] , [ "M4 21V-14H7V-19H7V-14H12V21Z" , "" , "shade" ] , [ "M-4.500 21V11A4.500 4.500 0 0 1 4.500 11V21Z" , "steelDark" ] , [ "M-2 -8H2V-1H-2Z" , "steelDark" ] , [ "M0 -19V-25L9 -22L0 -20Z" , "red" ] ] },
    beacon: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-8 18L-5.500 -8H5.500L8 18Z" , "paper" ] , [ "M-6.800 5H6.800L7.400 11H-7.400ZM-5.900 -4H5.900L6.200 0H-6.200Z" , "red" ] , [ "M1.500 18V-8H5.500L8 18Z" , "" , "shade" ] , [ "M-5 -16H5V-8H-5Z" , "gold" ] , [ "M-7 -16L0 -23L7 -16Z" , "steelDark" ] , [ "M-9 -12L-23 -17V-7ZM9 -12L23 -17V-7Z" , "#ffe59a" ] , [ "M-17 23Q-14 17 -6 17H6Q14 17 17 23Z" , "steel" ] ] },
    archive: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-22 -22H22V22H-22Z" , "woodDark" ] , [ "M-18 -18H18V-3H-18ZM-18 2H18V17H-18Z" , "wood" ] , [ "M-17 -15H-12V-3H-17ZM2 -17H7V-3H2ZM-4 4H1V17H-4ZM11 5H16V17H11Z" , "red" ] , [ "M-11 -17H-7V-3H-11ZM8 -14H12V-3H8ZM-17 3H-12V17H-17ZM2 6H7V17H2Z" , "green" ] , [ "M-6 -14H-1V-3H-6ZM13 -17H17V-3H13ZM-11 6H-6V17H-11Z" , "gold" ] ] },
    cloth: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-22 -9H14V13H-22Z" , "#8e5fb0" ] , [ "M-22 4H14V13H-22Z" , "" , "shade" ] , [ "M-14 -9V13M-5 -9V13M4 -9V13" , "#cfa9e4" , "line" ] , [ "M5 2a9 11 0 1 0 18 0a9 11 0 1 0 -18 0Z" , "#6a3f8c" ] , [ "M9 2a5 7 0 1 0 10 0a5 7 0 1 0 -10 0Z" , "#b58bd1" ] , [ "M12 2a2 3 0 1 0 4 0a2 3 0 1 0 -4 0Z" , "#6a3f8c" ] ] },
    gold: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-23 14L-18 1H2L7 14Z" , "goldDark" ] , [ "M-18 1H2L4.600 8H-20.600Z" , "gold" ] , [ "M-4 14L1 1H19L23 14Z" , "goldDark" ] , [ "M1 1H19L21.200 8H-1.600Z" , "gold" ] , [ "M-12 1L-7 -12H11L16 1Z" , "goldDark" ] , [ "M-7 -12H11L13.700 -5H-9.700Z" , "gold" ] , [ "M-5 -9.500H4M-16 3.500H-8M3 3.500H11" , "" , "shine" ] ] },
  },

  // For the page: an icon, a harbor ("any" for a 3:1), or a ship in a player's
  // color.
  icon( name ) { return Art.svg( Art.paint( this.icons[ name ] ) , "-26 -26 52 52" , "art-icon" ); },
  harbor( name ) { return Art.svg( Art.harbor( name === "any" ? "" : name ) , "-21 -21 42 42" , "art-icon" ); },
  piece( name , color ) { return Art.svg( this[ name ]( color ) , "-14 -14 28 28" , "art-icon" ); },
};
