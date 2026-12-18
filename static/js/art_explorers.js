// The pictures of Explorers & Pirates: the shoal, the spice farm, the council
// hex and the two hidden-hex backs; the pirate lair; the harbor settlement; the
// ships, the pirate ship and the loose pieces they carry; and the icons. It
// runs after js/art.js and uses its helpers, sizes and style; Art itself is not
// changed. Plain sea and gold fields are Seafarers' and Traders & Barbarians'
// to draw, and so is gold.
//
// As in art.js everything is drawn round its own 0,0, in board units, and
// scripts/check_art_explorers.js proves from the drawings themselves that
// they keep to the room set here: run it after moving or resizing anything.
const ArtExplorers = {
  // ---- room -----------------------------------------------------------------

  // A ship lies along its edge: bow toward +x, half as long and wide as this
  // (outline included). The edge between two cities is only 14 long on a slanted
  // side, so this is as large as a ship can be and still clear both.
  vesselHalf: { x: 6.8 , y: 4.5 },
  // Where a ship's middle lies across its edge (+y is the side turned to the
  // lower right), by how many ships share the edge. Two ships keep 2 apart.
  vesselLanes: { 1: [ 0 ] , 2: [ -5.5 , 5.5 ] },
  // The two carrying spaces of a ship, from the bow's side: left, top, width,
  // height. A large piece uses both and a small one either.
  vesselBays: [ { x: -4.9 , y: -2 , w: 3.7 , h: 4 } , { x: -0.4 , y: -2 , w: 3.7 , h: 4 } ],

  // The loose pieces: how far each reaches from its middle, outline included.
  pieceHalf: { settler: { x: 8.7 , y: 8.3 } , crew: { x: 4.5 , y: 6.5 } , fish_haul: { x: 9.3 , y: 6.5 } , spice_sack: { x: 5.5 , y: 6.5 } },
  // Settler and fish haul take both spaces, crew and spice sack one.
  large: { settler: true , fish_haul: true },
  // The pirate ship sits in the middle of a sea hex.
  pirateHalf: { x: 15.5 , y: 17 },
  // The harbor settlement fills a city's square, no more.
  harborSettlementHalf: 16,

  // Crews stand in one row below the middle of a hex, on a lair (up to 3) or
  // a spice farm (up to 6).
  crewRow: { y: 26.5 , step: 9.4 },
  // What a shoal hex keeps free: the die face to the left of the middle, the
  // fish haul to the right, and the pirate ship in the middle (halves).
  shoalSpots: { die: { x: -27 , y: -2 , half: 9 } , haul: { x: 27 , y: 4 , halfX: 10 , halfY: 7.5 } , pirate: { x: 0 , y: 0 , halfX: 15.5 , halfY: 17 } },
  // The corners of the council hex that carry a dock, counted from the top one
  // to the right: the top and the bottom, as the engine's councilDocks.
  dockCorners: [ 0 , 3 ],

  thin: 'stroke="#3f2d2a" stroke-width="0.9" stroke-linejoin="round"',
  cream: "#fff4d6",
  skin: "#f1c9a0",

  // ---- placing --------------------------------------------------------------

  // Where ship number index of count (1 or 2) lies across its edge.
  lane( count , index ) { return this.vesselLanes[ count === 2 ? 2 : 1 ][ count === 2 ? index : 0 ] || 0; },

  // The turn of a ship along an edge with this direction, in degrees: the same
  // rule as a road's, so a ship's bow is always the right or the lower end.
  angle( dx , dy ) {
    let degrees = Math.atan2( dy , dx ) * 180 / Math.PI;
    if ( degrees > 90 ) degrees -= 180;
    if ( degrees <= -90 ) degrees += 180;
    return degrees;
  },

  // Where crews stand: count of them centered under the middle.
  crewSpots( count ) {
    const n = Math.max( 0 , Math.min( 6 , Math.floor( count ) || 0 ) );
    return Array.from( { length: n } , ( _ , i ) => [ ( i - ( n - 1 ) / 2 ) * this.crewRow.step , this.crewRow.y ] );
  },

  // ---- loose pieces ---------------------------------------------------------

  // A settler: a traveler in the player's color, a cottage on the back.
  settler( color ) {
    const seat = `class="seat-fill-${color}" ${this.thin}`;
    return Art.ellipse( 0 , 7.2 , 7.8 , 1 , Art.shadow , 'opacity="0.35"' )
      + Art.path( "M1.600 7V0.200H7.200V7Z" , this.cream , this.thin )
      + Art.path( "M0.600 0.500L4.400 -4.200L8.200 0.500Z" , "none" , seat )
      + Art.rect( 3.700 , 3.600 , 1.500 , 3.400 , "#6b4632" )
      + Art.path( "M-7.200 7V1.800Q-7.200 -0.800 -4.800 -1H-1.600Q0.800 -0.800 0.800 1.800V7Z" , "none" , seat )
      + Art.line( "M-6 2.200H-0.400" , "#ffffff" , 0.8 , 'opacity="0.5"' )
      + Art.circle( -3.200 , -3.300 , 2.100 , this.skin , this.thin )
      + Art.path( "M-8.200 -4.600Q-3.200 -7.200 1.800 -4.600Q-3.200 -3 -8.200 -4.600Z" , "#e8cf8a" , this.thin )
      + Art.path( "M-5.200 -4.800Q-5.200 -7.700 -3.200 -7.700Q-1.200 -7.700 -1.200 -4.800Q-3.200 -4 -5.200 -4.800Z" , "#e8cf8a" , this.thin )
      + Art.line( "M-5.100 -5.300Q-3.200 -4.700 -1.300 -5.300" , "#8a5a34" , 0.8 );
  },

  // A crew: a sailor in the player's color, striped, with a red bandana.
  crew( color ) {
    const seat = `class="seat-fill-${color}" ${this.thin}`;
    return Art.ellipse( 0 , 6 , 4.200 , 0.800 , Art.shadow , 'opacity="0.35"' )
      + Art.path( "M-3.800 5.800V1.300Q-3.800 -1 -1.800 -1.300H1.800Q3.800 -1 3.800 1.300V5.800Z" , "none" , seat )
      + Art.line( "M-3.500 2.600H3.500M-3.500 4.300H3.500" , "#ffffff" , 0.8 , 'opacity="0.75"' )
      + Art.circle( 0 , -3.300 , 2.200 , this.skin , this.thin )
      + Art.path( "M-2.200 -3.700Q-2.300 -6 0 -6Q2.300 -6 2.200 -3.700Q0 -4.600 -2.200 -3.700Z" , "#b5301f" , this.thin )
      + Art.line( "M2 -5L3.600 -3.800" , "#b5301f" , 1 );
  },

  // A fish haul: two silver-blue fish in a rope net.
  fishHaul() {
    const fish = ( x , y , s , body ) => Art.at( x , y , s , Art.path( "M-6.500 0Q-3 -4 2.500 -3.200Q5.500 -2.500 7 0Q5.500 2.500 2.500 3.200Q-3 4 -6.500 0Z" , body , this.thin )
      + Art.path( "M-6 0L-9.500 -3.500V3.500Z" , body , this.thin ) + Art.path( "M-5 1Q0 3.500 5 1.400Q0 3.800 -5 1Z" , "#e8f0f5" )
      + Art.circle( 4 , -0.800 , 0.700 , Art.ink ) );
    return Art.ellipse( 0 , 6.200 , 8 , 0.800 , Art.shadow , 'opacity="0.35"' )
      + fish( 1.800 , -2.600 , 0.800 , "#5e95bd" ) + fish( 0.300 , 0.200 , 0.950 , "#7fb4d6" )
      + Art.path( "M-8 -0.500Q-8 6 0 6Q8 6 8 -0.500Q0 1.500 -8 -0.500Z" , "#c9a873" , this.thin )
      + Art.line( "M-5.500 1.500L-3 5.600M-1.500 2.200V5.900M2.500 2L1 5.700M6 1.200L4.500 5" , "#8a6440" , 0.7 );
  },

  // A spice sack: burlap, tied at the neck, spice showing at the top.
  spiceSack() {
    return Art.ellipse( 0 , 6.200 , 5.200 , 0.800 , Art.shadow , 'opacity="0.35"' )
      + Art.path( "M-2.600 -4.200Q0 -2.600 2.600 -4.200Q1.600 -6 0 -5.800Q-1.600 -6 -2.600 -4.200Z" , "#e07b2c" , this.thin )
      + Art.path( "M-2.500 -3.300Q-5.300 -0.500 -4.700 3.200Q-4.300 5.800 0 5.800Q4.300 5.800 4.700 3.200Q5.300 -0.500 2.500 -3.300Q0 -2.200 -2.500 -3.300Z" , "#d6a461" , this.thin )
      + Art.path( "M2.500 -3.300Q5.300 -0.500 4.700 3.200Q4.300 5.800 0 5.800Q3 4 2.600 0Z" , "#a8763a" , 'opacity="0.55"' )
      + Art.line( "M-2.600 -2.800Q0 -1.600 2.600 -2.800" , "#a8321f" , 1.200 )
      + Art.circle( -1.400 , 2.100 , 0.700 , "#a8321f" ) + Art.circle( 1.300 , 3.200 , 0.600 , "#a8321f" );
  },

  // ---- ships ----------------------------------------------------------------

  // The pieces a ship can carry, in the order the spec names them.
  cargoNames: [ "settler" , "crew" , "fish_haul" , "spice_sack" ],

  // What stands in the two bays: [ name , first bay , bays used ] for what
  // fits. Anything unknown, or that finds no room, is left out.
  cargoPlaces( cargo ) {
    const placed = [];
    let used = 0;
    ( Array.isArray( cargo ) ? cargo : [] ).forEach( ( name ) => {
      const size = this.large[ name ] ? 2 : 1;
      if ( !this.cargoNames.includes( name ) || used + size > 2 ) return;
      placed.push( [ name , used , size ] );
      used += size;
    } );
    return placed;
  },

  // A ship seen from above, on its edge: all of it the player's color but
  // the two carrying spaces, with what is in them. cargo is a
  // list of up to two of settler, crew, fish_haul and spice_sack (a settler or
  // a fish haul takes both spaces). Never mistaken for Art.harbor, which is a
  // sailing ship seen from the side, as big again.
  vessel( color , cargo ) {
    const [ left , right ] = this.vesselBays;
    // A light floor with a shadow under its top edge: empty it is plainly empty,
    // and a piece in the owner's color stands out from the hull.
    const bay = ( b ) => Art.rect( b.x , b.y , b.w , b.h , "#efe0bd" , 'rx="0.6" stroke="#3f2d2a" stroke-width="0.5"' )
      + Art.line( `M${b.x + 0.5} ${b.y + 0.7}H${b.x + b.w - 0.5}` , "#b89b6a" , 0.7 );
    let body = Art.path( "M6.300 0C4.800 -2.600 3 -4 0.800 -4H-4.800Q-6.300 -4 -6.300 -2.500V2.500Q-6.300 4 -4.800 4H0.800C3 4 4.800 2.600 6.300 0Z" , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="1" stroke-linejoin="round"` )
      + Art.path( "M5.100 0C4 -1.900 2.600 -3 0.800 -3H-4.700Q-5.300 -3 -5.300 -2.400V2.400Q-5.300 3 -4.700 3H0.800C2.600 3 4 1.900 5.100 0Z" , "#000000" , 'opacity="0.16"' )
      + Art.line( "M-4.500 -3.700H0.500" , "#ffffff" , 0.7 , 'opacity="0.5"' )
      + bay( left ) + bay( right );
    this.cargoPlaces( cargo ).forEach( ( [ name , first , size ] ) => {
      const from = this.vesselBays[ first ];
      const to = this.vesselBays[ first + size - 1 ];
      const box = { x: from.x , y: from.y , w: to.x + to.w - from.x , h: from.h };
      const half = this.pieceHalf[ name ];
      const scale = Math.min( ( box.w - 0.4 ) / ( half.x * 2 ) , ( box.h - 0.4 ) / ( half.y * 2 ) );
      body += Art.at( box.x + box.w / 2 , box.y + box.h / 2 , scale.toFixed( 3 ) , this[ name === "settler" ? "settler" : name === "crew" ? "crew" : name === "fish_haul" ? "fishHaul" : "spiceSack" ]( color ) );
    } );
    return body;
  },

  // The pirate ship: black hull, dark sails, a skull on the mainsail, and the
  // owner's color on the pennant, the sail's band and the hull's stripe.
  pirateShip( color ) {
    const seat = `class="seat-fill-${color}" ${this.thin}`;
    const sail = "#3a2c47";
    const body = Art.ellipse( 0 , 15.200 , 13 , 1.600 , "#1d1522" , 'opacity="0.4"' )
      + Art.line( "M-14.500 15.500q3 -2.200 6 0t6 0t6 0t6 0t6 0" , "#e6f6f1" , 1.200 , 'opacity="0.7"' )
      + Art.line( "M-3.500 6.500V-15M6.500 6.500V-10.500M13 6L17.500 2.500" , "#6b4a2f" , 1.400 )
      + Art.path( "M-11 -13.500H4L3 -3.500Q-3.500 -1.500 -10 -3.500Z" , sail , this.thin )
      + Art.path( "M-10.500 -6.500L3.500 -6.500L3.200 -4.800Q-3.500 -3.100 -10 -4.800Z" , "none" , seat )
      + Art.path( "M7.500 -10H13L12.500 -3Q9.500 -1.800 7 -3Z" , sail , this.thin )
      + Art.circle( -3.500 , -10.200 , 1.800 , this.cream ) + Art.rect( -4.800 , -8.600 , 2.600 , 1.200 , this.cream )
      + Art.circle( -4.300 , -10.300 , 0.500 , sail ) + Art.circle( -2.700 , -10.300 , 0.500 , sail )
      + Art.line( "M-5.500 -7L-1.500 -5.500M-1.500 -7L-5.500 -5.500" , this.cream , 0.6 )
      + Art.path( "M-3.500 -15L-10.500 -17.500L-3.500 -19.500Z" , "none" , seat )
      + Art.path( "M-15 5.500H15Q11.500 14 5 15H-8Q-13 14 -15 5.500Z" , "#2b2230" , this.thin )
      + Art.path( "M-14.600 8H14.200" , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="2.200"` )
      + Art.circle( -8 , 10.800 , 0.800 , this.cream ) + Art.circle( -3 , 11.400 , 0.800 , this.cream ) + Art.circle( 2 , 11.400 , 0.800 , this.cream ) + Art.circle( 7 , 10.800 , 0.800 , this.cream );
    // Drawn a little large, then scaled to the room and centered in it.
    return Art.at( -1.1 , 1.2 , 0.9 , body );
  },

  // ---- buildings and the lair -----------------------------------------------

  // A harbor settlement: a warehouse on a pier with the owner's roof, a mast
  // and pennant, and an anchor on the wall. Wider than a settlement and not
  // tall like a city, inside the city's square.
  harborSettlement( color ) {
    const seat = `class="seat-fill-${color}" ${Art.outline}`;
    return Art.ellipse( 0 , 14 , 15 , 1.700 , Art.shadow , 'opacity="0.35"' )
      + Art.rect( 8.600 , -13 , 1.700 , 21 , "#8a5a44" , Art.outline )
      + Art.path( "M10.300 -13L15 -11L10.300 -9Z" , "none" , seat )
      + Art.path( "M-11.500 8.500V-0.500H7V8.500Z" , "#f8ead0" , Art.outline )
      + Art.path( "M2 8.500V-0.500H7V8.500Z" , "#dcc6a6" )
      + Art.path( "M-14 0L-9 -8.500H4L9 0Z" , "none" , seat )
      + Art.path( "M1 -8L4 -8L9 -0.500H3Z" , "#000000" , 'opacity="0.24"' )
      + Art.line( "M-12.500 -0.800L-8.400 -7.200H-3" , "#ffffff" , 1.100 , 'opacity="0.55"' )
      + Art.path( "M-8.500 8.500V4.500a2.250 2.250 0 0 1 4.500 0V8.500Z" , "#6b4632" )
      + Art.circle( -0.500 , 3.200 , 3 , "#2e3550" )
      + Art.line( "M-0.500 1.200V5.400M-1.900 2.200H0.900M-2.200 4.200Q-0.500 6.300 1.200 4.200" , this.cream , 0.8 )
      + Art.path( "M-15 8.500H14.800V13.500H-15Z" , "#b98a58" , Art.outline )
      + Art.line( "M-9 8.800V13.200M-3 8.800V13.200M3 8.800V13.200M9 8.800V13.200" , "#7a4b2b" , 0.8 )
      + Art.rect( -15.100 , 5.600 , 2.200 , 4.200 , "#7a4b2b" , Art.outline );
  },

  // The pirate lair marker, as wide as a number token (Art.tokenRadius) so it
  // stands where the token will once the lair is captured: a skull face down
  // (number null) and its number face up.
  lairMarker( number ) {
    const r = Art.tokenRadius;
    const dark = "#2f2438";
    let body = Art.circle( 0.6 , 1.2 , r , Art.shadow , 'opacity="0.28"' )
      + Art.circle( 0 , 0 , r , dark , 'stroke="#b5301f" stroke-width="1.400"' )
      + Art.circle( 0 , 0 , r - 3 , "none" , 'stroke="#fff4d6" stroke-width="0.6" opacity="0.4"' );
    const skull = ( x , y , s ) => Art.at( x , y , s , Art.line( "M-7 6L7 -2M7 6L-7 -2" , this.cream , 2.200 )
      + Art.circle( 0 , -2.500 , 5.200 , this.cream ) + Art.rect( -3.200 , 1 , 6.400 , 3.600 , this.cream , 'rx="1"' )
      + Art.circle( -2 , -2.300 , 1.300 , dark ) + Art.circle( 2 , -2.300 , 1.300 , dark )
      + Art.path( "M0 0.200L-0.900 1.700H0.900Z" , dark ) + Art.line( "M-1 4.400V2.400M1 4.400V2.400" , dark , 0.6 ) );
    if ( number === null || number === undefined ) return body + skull( 0 , 0 , 1.300 );
    return body + skull( 0 , -8.600 , 0.480 ) + Art.number( number , 0 , 3.200 , 11.500 , number === 6 || number === 8 ? "#ffb08a" : this.cream );
  },

  // The lair on a gold field: the marker and, in the row below it, three marks
  // for crews with a crew on each of crews (a list of colors, 3 at most).
  lair( number , crews ) {
    const spots = this.crewSpots( 3 );
    let body = this.lairMarker( number );
    spots.forEach( ( [ x , y ] ) => { body += Art.ellipse( x , y + 5.200 , 4.800 , 1.300 , Art.shadow , 'opacity="0.3"' ); } );
    this.crewList( crews , 3 ).forEach( ( who , i ) => { body += Art.at( spots[ i ][ 0 ] , spots[ i ][ 1 ] , 1 , this.crew( who ) ); } );
    return body;
  },

  // A list of colors, no longer than room allows; anything else is none.
  crewList( crews , room ) { return ( Array.isArray( crews ) ? crews : [] ).filter( ( c ) => c !== null && c !== undefined ).slice( 0 , room ); },

  // The crews of a spice farm, as a row.
  crewRowOf( crews ) {
    const list = this.crewList( crews , 6 );
    return this.crewSpots( list.length ).map( ( [ x , y ] , i ) => Art.at( x , y , 1 , this.crew( list[ i ] ) ) ).join( "" );
  },

  // What stands on a spice farm: its crews (a list of colors), then the sacks
  // still to be taken, in one row with a place for each player.
  farmRow( crews , sacks ) {
    const list = this.crewList( crews , 6 );
    const count = Math.min( 6 , list.length + Math.max( 0 , Math.floor( sacks ) || 0 ) );
    return this.crewSpots( count ).map( ( [ x , y ] , i ) => ( i < list.length ? Art.at( x , y , 1 , this.crew( list[ i ] ) ) : Art.at( x , y + 1 , 0.8 , this.spiceSack() ) ) ).join( "" );
  },

  // The perk marker on a spice farm, token-sized: the perk's icon, and under it
  // the number that says when it works (pirate bonus), in a space of its own.
  perkMarker( perk , number ) {
    const r = Art.tokenRadius;
    const icon = this.icons[ perk ] ? this.paint( this.icons[ perk ] ) : "";
    const body = Art.circle( 0.6 , 1.2 , r , Art.shadow , 'opacity="0.28"' ) + Art.circle( 0 , 0 , r , this.cream , 'stroke="#c9a873" stroke-width="1.1"' );
    if ( !number ) return body + Art.at( 0 , 0 , 0.46 , icon );
    return body + Art.at( 0 , -5.200 , 0.4 , icon ) + Art.number( number , 0 , 9.800 , 8 , Art.ink );
  },

  // ---- terrain --------------------------------------------------------------

  // Sprites for the new terrains, as in Art.sprites.
  sprites: {
    fish: {
      hull: [ [ -9.500 , -3.800 ] , [ 5.500 , -3.600 ] , [ 8 , 0 ] , [ 5.500 , 3.600 ] , [ -9.500 , 3.800 ] ],
      draw( art , tone ) {
        const [ body , dark ] = tone === 1 ? [ "#f0b24a" , "#c9852a" ] : [ "#e3eef5" , "#9fb7c9" ];
        return art.ellipse( 0 , 5 , 7 , 1.200 , "#25717f" , 'opacity="0.3"' )
          + art.path( "M-6 0Q-2.500 -4 3 -3.300Q6 -2.500 7.500 0Q6 2.500 3 3.300Q-2.500 4 -6 0Z" , body )
          + art.path( "M-6 0L-9 -3.500Q-8 0 -9 3.500Z" , dark )
          + art.path( "M-4.500 1Q0 3.600 5.500 1.300Q1 3.900 -4.500 1Z" , dark , 'opacity="0.6"' )
          + art.line( "M0.500 -3.200Q2 -5 4 -3" , dark , 1 ) + art.circle( 4.500 , -0.900 , 0.7 , "#2f4a58" );
      },
    },
    bubbles: {
      hull: [ [ -4 , -5 ] , [ 4 , -5 ] , [ 4 , 3 ] , [ -4 , 3 ] ],
      draw( art ) {
        return art.circle( -1.500 , 1 , 1.800 , "none" , 'stroke="#f2fbf8" stroke-width="0.9"' ) + art.circle( 1.500 , -2 , 1.200 , "none" , 'stroke="#f2fbf8" stroke-width="0.9"' )
          + art.circle( -0.500 , -4 , 0.800 , "none" , 'stroke="#f2fbf8" stroke-width="0.9"' );
      },
    },
    chili: {
      hull: [ [ -7.500 , 2 ] , [ -8 , -6 ] , [ 0 , -12.500 ] , [ 8 , -6 ] , [ 7.500 , 2 ] ],
      draw( art ) {
        return art.ellipse( 0 , 1.500 , 8 , 1.600 , "#2f5a3a" , 'opacity="0.45"' )
          + art.path( "M-7 1Q-9 -6 -2 -9Q0 -12.500 3 -9Q9 -6 7 1Z" , "#4f9a4f" )
          + art.path( "M3 -9Q9 -6 7 1H0Q4 -3 3 -9Z" , "#2f7a45" )
          + art.path( "M-4 -4Q-6 0 -3.500 2.500Q-4.500 -1 -2 -4Z" , "#c8382a" ) + art.path( "M1 -3Q-1 1 1.500 3Q0.500 0 3 -3Z" , "#e0502a" )
          + art.path( "M5 -3Q3.500 1 5.500 2Q5 0 6.500 -3Z" , "#c8382a" );
      },
    },
    turmeric: {
      hull: [ [ -9 , 2.500 ] , [ -9 , -4 ] , [ 0 , -9.500 ] , [ 9 , -4 ] , [ 9 , 2.500 ] ],
      draw( art ) {
        return art.ellipse( 0 , 2 , 9 , 1.500 , "#8a5a1c" , 'opacity="0.4"' )
          + art.path( "M-8 2Q-9 -5 -4 -4Q-3 -9 0 -9Q3 -9 4 -4Q9 -5 8 2Z" , "#8fc24f" )
          + art.path( "M4 -4Q9 -5 8 2H1Q5 -1 4 -4Z" , "#5f9a3f" )
          + art.path( "M-5 2.300Q-6 -0.500 -3.500 -1.500Q-1.500 0 -2.500 2.300Z" , "#f0a42a" ) + art.path( "M1 2.300Q0 -0.500 2.500 -1.500Q4.500 0 3.500 2.300Z" , "#f0a42a" );
      },
    },
    clove: {
      hull: [ [ -8 , -14 ] , [ -4 , -20.500 ] , [ 4 , -20.500 ] , [ 8 , -14 ] , [ 7 , -4 ] , [ 2 , 3 ] , [ -2 , 3 ] , [ -7 , -4 ] ],
      draw( art ) {
        return art.rect( -1.500 , -5 , 3 , 8 , "#6b4a2f" )
          + art.path( "M-6.500 -3.500Q-9 -9 -6 -14Q-3 -21 3 -20Q9 -19 8 -13Q9 -7 6.500 -3.500Q0 -1.500 -6.500 -3.500Z" , "#3f8a52" )
          + art.path( "M3 -20Q9 -19 8 -13Q9 -7 6.500 -3.500Q0 -1.500 -2 -3.500Q6 -5 3 -20Z" , "#2f7045" )
          + [ [ -4 , -12 ] , [ 0 , -16 ] , [ 3 , -9 ] , [ -3 , -6.500 ] , [ 5 , -13.500 ] ].map( ( [ x , y ] ) => art.circle( x , y , 1.300 , "#e8788f" ) + art.circle( x , y - 1.300 , 0.600 , "#a8321f" ) ).join( "" );
      },
    },
    terrace: {
      hull: [ [ -12 , -4 ] , [ 12 , -4 ] , [ 12 , 5 ] , [ -12 , 5 ] ],
      draw( art ) {
        return art.path( "M-12 5V-0.500H12V5Z" , "#b8885a" ) + art.path( "M-12 -0.500H12V1H-12Z" , "#d9b27c" )
          + art.path( "M-12 1.500H12" , "none" , 'stroke="#8a5a34" stroke-width="0.7"' )
          + [ -9 , -4.500 , 0 , 4.500 , 9 ].map( ( x , i ) => art.path( `M${x} -0.500Q${x - 3} -3 ${x - 1.500} -4Q${x} -2.500 ${x} -0.500Q${x} -2.500 ${x + 1.500} -4Q${x + 3} -3 ${x} -0.500Z` , i % 2 ? "#6fb05a" : "#8fc24f" ) ).join( "" );
      },
    },
    hall: {
      hull: [ [ -12 , -18 ] , [ 12 , -18 ] , [ 19 , -8 ] , [ 19 , 8 ] , [ 12 , 18 ] , [ -12 , 18 ] , [ -19 , 8 ] , [ -19 , -8 ] ],
      draw( art ) {
        return art.ellipse( 0 , 3 , 19 , 17 , "#25717f" , 'opacity="0.35"' )
          + art.ellipse( 0 , 0 , 18 , 16.500 , "#d8cfc0" , 'stroke="#8a7c68" stroke-width="1"' )
          + art.ellipse( 0 , 0 , 14 , 12.500 , "#c4baa8" )
          + art.path( "M-8 6V-4H8V6Z" , "#f3ead4" , 'stroke="#8a7c68" stroke-width="0.9" stroke-linejoin="round"' )
          + art.path( "M-10 -3.500Q0 -17 10 -3.500Z" , "#b5482f" , 'stroke="#7e2f20" stroke-width="0.9" stroke-linejoin="round"' )
          + art.path( "M0 -12.500Q8 -10 10 -3.500H3Q4 -8 0 -12.500Z" , "#8c3424" )
          + art.line( "M0 -12.500V-17.500" , "#6b4a2f" , 1 ) + art.path( "M0 -17.500L5 -16L0 -14.500Z" , "#e8b84a" )
          + art.path( "M-2.500 6V1a2.500 2.500 0 0 1 5 0V6Z" , "#6b4632" )
          + art.rect( -6.500 -0.500 , -1.500 , 2.500 , 3 , "#6b4632" ).replace( 'x="-7"' , 'x="-7"' ) + art.rect( 4 , -1.500 , 2.500 , 3 , "#6b4632" );
      },
    },
    dock: {
      hull: [ [ -6 , -8.500 ] , [ 6 , -8.500 ] , [ 9 , -4 ] , [ 9 , 4 ] , [ 6 , 8.500 ] , [ -6 , 8.500 ] , [ -9 , 4 ] , [ -9 , -4 ] ],
      draw( art ) {
        return art.ellipse( 0 , 1.500 , 9 , 8.500 , "#1f5a68" , 'opacity="0.35"' )
          + art.ellipse( 0 , 0 , 8.500 , 8 , "#b98a58" , 'stroke="#5f3c26" stroke-width="1"' )
          + art.ellipse( 0 , 0 , 6 , 5.500 , "#e2b27c" )
          + art.line( "M0 -3.800V3.600M-2.300 -1.800H2.300M-3.500 1Q0 5.200 3.500 1" , "#2e3550" , 1.300 ) + art.circle( 0 , -4.800 , 0.800 , "none" , 'stroke="#2e3550" stroke-width="1"' );
      },
    },
  },

  // The new terrains in Art.terrain's form: ground, then three arrangements of
  // sprites as [ sprite , x , y , scale , tone ].
  terrain: {
    shoal: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#5fb3bd" )
          + art.ellipse( 0 , 0 , 52 , 56 , "#82cbc8" ) + art.ellipse( 0 , 0 , 40 , 44 , "#9bd8cf" ) + art.ellipse( 0 , 0 , 27 , 31 , "#b4e4d8" )
          + art.line( "M-44 -14q4 -3 8 0t8 0M20 -40q4 -3 8 0t8 0M30 24q4 -3 8 0t8 0M-30 34q4 -3 8 0t8 0M-14 -44q4 -3 8 0t8 0" , "#e6f6f1" , 1.600 , 'opacity="0.75"' )
          + art.line( "M-46 18q4 -3 8 0t8 0M34 -14q4 -3 8 0t8 0M6 42q4 -3 8 0t8 0" , "#2f7f8c" , 1.600 , 'opacity="0.45"' );
      },
      scenes: [
        [ [ "fish" , -11 , -31 , 1 ] , [ "fish" , 12 , -34 , 0.8 , 1 ] , [ "bubbles" , 25 , -28 , 1 ] , [ "fish" , -11 , 31 , 0.9 , 1 ] , [ "fish" , 10 , 34 , 1 ] , [ "bubbles" , -26 , 28 , 1 ] ],
        [ [ "fish" , 0 , -32 , 1.050 ] , [ "fish" , -20 , -29 , 0.75 , 1 ] , [ "fish" , 20 , 30 , 0.9 , 1 ] , [ "fish" , -4 , 36 , 0.8 ] , [ "bubbles" , 14 , -30 , 1 ] ],
        [ [ "fish" , -9 , -31 , 0.85 ] , [ "fish" , 8 , -30 , 1 , 1 ] , [ "fish" , 20 , 31 , 0.8 ] , [ "fish" , -8 , 33 , 1.050 , 1 ] , [ "bubbles" , -24 , 30 , 1 ] , [ "bubbles" , 26 , -26 , 1 ] ],
      ],
    },
    spice_farm: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#7aa653" )
          + art.path( "M-60 -22Q-20 -34 20 -26T60 -30V62H-60Z" , "#6a9a4c" )
          + art.path( "M-60 -4Q-20 -16 20 -8T60 -12V62H-60Z" , "#5a8a45" )
          + art.path( "M-60 16Q-20 4 20 12T60 8V62H-60Z" , "#4b7c40" )
          + art.path( "M-60 38Q-20 28 20 36T60 32V62H-60Z" , "#3f6e3a" )
          + art.line( "M-60 -22Q-20 -34 20 -26T60 -30M-60 -4Q-20 -16 20 -8T60 -12M-60 16Q-20 4 20 12T60 8M-60 38Q-20 28 20 36T60 32" , "#a8c878" , 1.200 , 'opacity="0.6"' )
          + [ [ -40 , -16 ] , [ 34 , -20 ] , [ -26 , 2 ] , [ 40 , 0 ] , [ -42 , 24 ] , [ 38 , 22 ] ].map( ( [ x , y ] , i ) => art.circle( x , y , 1.400 , [ "#e07b2c" , "#f0b42e" , "#c8382a" ][ i % 3 ] ) ).join( "" );
      },
      scenes: [
        [ [ "clove" , -20 , -14 , 0.82 ] , [ "chili" , 0 , -30 , 0.9 ] , [ "clove" , 20 , -14 , 0.82 ] , [ "turmeric" , -32 , 2 , 0.9 ] , [ "chili" , 32 , 2 , 0.9 ] ],
        [ [ "terrace" , 0 , -28 , 0.95 ] , [ "chili" , -26 , -22 , 0.8 ] , [ "turmeric" , 26 , -22 , 0.85 ] , [ "clove" , -32 , 5 , 0.8 ] , [ "terrace" , 32 , 5 , 0.7 ] ],
        [ [ "chili" , -17 , -28 , 0.85 ] , [ "turmeric" , 17 , -28 , 0.85 ] , [ "clove" , 0 , -25 , 0.55 ] , [ "terrace" , -32 , 2 , 0.7 ] , [ "clove" , 32 , 6 , 0.8 ] ],
      ],
    },
    council: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#3f93a2" )
          + art.ellipse( 0 , 0 , 50 , 54 , "#4aa0ab" ) + art.ellipse( 0 , 0 , 34 , 38 , "#5cb1b6" )
          + art.line( "M-44 -14q4 -3 8 0t8 0M20 -40q4 -3 8 0t8 0M30 24q4 -3 8 0t8 0M-30 34q4 -3 8 0t8 0M-14 -44q4 -3 8 0t8 0M-46 16q4 -3 8 0t8 0M34 -6q4 -3 8 0t8 0" , "#b9e4e0" , 1.600 , 'opacity="0.6"' );
      },
      scenes: [ [ [ "hall" , 0 , 0 , 0.95 ] , [ "dock" , 0 , -33.500 , 1 ] , [ "dock" , 0 , 33.500 , 1 ] ] ],
    },
    // The back of an unexplored hex in the north: blue, diagonal stripes, a
    // compass star whose north point is long.
    hidden_north: {
      ground( art ) {
        const stripes = art.line( Array.from( { length: 12 } , ( _ , i ) => `M${-130 + i * 22} 70L${i * 22 - 10} -70` ).join( "" ) , "#46699a" , 8 );
        return art.rect( -60 , -62 , 120 , 124 , "#2f4a78" ) + stripes
          + art.line( art.hexPath( 0.84 , 4 ) , "#c8d8ee" , 1.200 , 'opacity="0.7"' )
          + art.circle( 0 , 0 , 20 , "#243a60" , 'stroke="#c8d8ee" stroke-width="1.200"' )
          + art.path( "M0 -17L3.500 -3.500L10 0L3.500 3.500L0 10L-3.500 3.500L-10 0L-3.500 -3.500Z" , "#f0e6c8" )
          + art.path( "M0 -17L3.500 -3.500H0Z" , "#e8b84a" ) + art.path( "M0 -17L-3.500 -3.500H0Z" , "#c48a25" );
      },
      scenes: [ [] ],
    },
    // The back of an unexplored hex in the south: terracotta, dotted lattice, a sun.
    hidden_south: {
      ground( art ) {
        let dots = "";
        for ( let row = 0; row < 9; row++ ) for ( let col = 0; col < 9; col++ ) {
          const x = -64 + col * 16 + ( row % 2 ? 8 : 0 );
          const y = -64 + row * 14;
          dots += art.circle( x , y , 2.600 , "#d98a52" );
        }
        const rays = Array.from( { length: 8 } , ( _ , i ) => `<path d="M-2.600 -11.500L0 -17L2.600 -11.500Z" fill="#f0e6c8" transform="rotate(${i * 45})"/>` ).join( "" );
        return art.rect( -60 , -62 , 120 , 124 , "#a85a34" ) + dots
          + art.line( art.hexPath( 0.84 , 4 ) , "#f2d4b8" , 1.200 , 'opacity="0.7"' )
          + art.circle( 0 , 0 , 20 , "#7e3f24" , 'stroke="#f2d4b8" stroke-width="1.200"' )
          + rays + art.circle( 0 , 0 , 7 , "#f0e6c8" ) + art.circle( 0 , 0 , 4 , "#e8b84a" );
      },
      scenes: [ [] ],
    },
  },

  scenes( terrain ) { return this.view.scenes( terrain ); },
  hull( item ) { return this.view.hull( item ); },
  tile( terrain , scene , robbed ) { return this.view.tile( terrain , scene , robbed ); },

  // What the tiles refer to, as Art.defs does for its own: once inside the
  // board's <svg>, after Art.defs (which holds the hex clip).
  defs() {
    let body = "";
    Object.entries( this.terrain ).forEach( ( [ name , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
      body += `<g id="art-${name}-${scene}">${this.tile( name , scene , false )}</g>`;
    } ) );
    const element = document.createElementNS( Art.ns , "defs" );
    element.innerHTML = body;
    return element;
  },

  // ---- icons ----------------------------------------------------------------

  // Colors Art.palette lacks; Art.paint reads only Art.palette and cannot be
  // handed another, so paint below runs it on a view that has both.
  palette: {
    sea: "#5fb3bd" , seaDeep: "#2f7f8c" , foam: "#e6f6f1" , fish: "#7fb4d6" , fishDark: "#4f86b0" , silver: "#e3eef5" ,
    spice: "#e07b2c" , paprika: "#b5301f" , saffron: "#f0b42e" , leaf: "#4f9a4f" , sack: "#d6a461" , sackDark: "#a8763a" ,
    skin: "#f1c9a0" , straw: "#e2c57a" , night: "#2f2438" , navy: "#2e3550" , cloth: "#6b8fc4" , stripe: "#ffffff" , bone: "#fff4d6" , rope: "#c9a873" ,
  },

  // As Art.icons: shapes of [ path , color , part ] in a 50 square, with move
  // and scale putting the drawing's middle at 0,0 and its longer side at 46.
  icons: {
    harbor_settlement: { move: [ -2 , 0 ] , scale: 1.045 , shapes: [
      [ "M-20 14H20V20H-20Z" , "wood" ] , [ "M-10 14V20M0 14V20M10 14V20" , "woodDark" , "line" ] , [ "M-17 14V-2H9V14Z" , "paper" ] , [ "M3 -2H9V14H3Z" , "" , "shade" ] ,
      [ "M-20 -1L-13 -12H5L12 -1Z" , "red" ] , [ "M0 -12H5L12 -1H0Z" , "" , "shade" ] , [ "M-12 14V7a4 4 0 0 1 8 0V14Z" , "woodDark" ] , [ "M1 2h6v6h-6Z" , "navy" ] ,
      [ "M16 -20V14" , "woodDark" , "line" ] , [ "M16 -20L24 -17L16 -14Z" , "red" ] ] },
    vessel: { move: [ 0 , 1.8 ] , scale: 0.878 , shapes: [
      [ "M-22 6H22Q18 17 10 18H-10Q-18 17 -22 6Z" , "woodDark" ] , [ "M-22 6H22L21 8.500H-21.500Z" , "red" ] , [ "M0 -22V6" , "wood" , "line" ] ,
      [ "M-2 -20Q-14 -12 -17 3H-2Z" , "paper" ] , [ "M2 -22Q14 -12 17 3H2Z" , "paper" ] , [ "M2 -22Q14 -12 17 3H9Q10 -8 2 -22Z" , "" , "shade" ] , [ "M0 -22L9 -25L0 -28Z" , "red" ] ,
      [ "M-20 22q4 -3 8 0t8 0t8 0t8 0t8 0" , "seaDeep" , "line" ] ] },
    settler: { move: [ 0.5 , 0 ] , scale: 1.022 , shapes: [
      [ "M2 20V4H20V20Z" , "paper" ] , [ "M14 4H20V20H14Z" , "" , "shade" ] , [ "M0 5L11 -8L22 5Z" , "red" ] , [ "M8 20V13H13V20Z" , "woodDark" ] ,
      [ "M-20 20V6Q-20 0 -14 -1H-6Q0 0 0 6V20Z" , "cloth" ] , [ "M-17 -9a5 5 0 1 0 10 0a5 5 0 1 0 -10 0" , "skin" ] , [ "M-23 -11Q-12 -17 -1 -11Q-12 -6 -23 -11Z" , "straw" ] , [ "M-17.500 -12Q-17.500 -20 -12 -20Q-6.500 -20 -6.500 -12Q-12 -9.500 -17.500 -12Z" , "straw" ] , [ "M-17 -13Q-12 -11 -7 -13" , "woodDark" , "line" ] ] },
    crew: { move: [ -0.55 , -1 ] , scale: 1.095 , shapes: [
      [ "M-12 22V6Q-12 0 -6 -1H6Q12 0 12 6V22Z" , "cloth" ] , [ "M-12 11H12M-12 17H12" , "stripe" , "line" ] , [ "M-7 -8a7 7 0 1 0 14 0a7 7 0 1 0 -14 0" , "skin" ] ,
      [ "M-7.500 -9Q-7 -20 0 -20Q7 -20 7.500 -9Q0 -12 -7.500 -9Z" , "red" ] , [ "M6 -15L14 -10L10 -17Z" , "red" ] ] },
    fish_haul: { move: [ 0.5 , -1.29 ] , scale: 1.022 , shapes: [
      [ "M-22 -4Q-22 20 0 20Q22 20 22 -4Q0 4 -22 -4Z" , "rope" ] , [ "M-14 4L-8 18M0 6V20M8 6L4 19M16 3L12 16" , "ink" , "line" ] ,
      [ "M-14 -4Q-6 -18 8 -16Q18 -14 20 -6Q16 2 4 4Q-8 6 -14 -4Z" , "fishDark" ] , [ "M-14 -4L-23 -13V3Z" , "fishDark" ] , [ "M-10 -4Q-14 -14 -2 -18Q8 -20 18 -10Q8 -16 -4 -14Z" , "fish" ] , [ "M-8 -3Q4 4 17 -4Q6 8 -8 -3Z" , "silver" ] , [ "M12 -8a1.800 1.800 0 1 0 0.100 0" , "ink" ] ] },
    spice_sack: { move: [ 0 , -0.45 ] , scale: 1.067 , shapes: [
      [ "M-9 -14Q0 -8 9 -14Q6 -22 0 -21Q-6 -22 -9 -14Z" , "spice" ] , [ "M-9 -11Q-21 -1 -19 12Q-17 22 0 22Q17 22 19 12Q21 -1 9 -11Q0 -6 -9 -11Z" , "sack" ] ,
      [ "M9 -11Q21 -1 19 12Q17 22 0 22Q11 15 9 0Z" , "" , "shade" ] , [ "M-10 -9Q0 -4 10 -9" , "paprika" , "line" ] , [ "M-6 8a2 2 0 1 0 4 0a2 2 0 1 0 -4 0M3 13a1.800 1.800 0 1 0 3.600 0a1.800 1.800 0 1 0 -3.600 0" , "paprika" ] ] },
    pirate_ship: { move: [ -2.95 , 4 ] , scale: 0.885 , shapes: [
      [ "M-22 8H22Q17 21 8 22H-12Q-19 21 -22 8Z" , "night" ] , [ "M-21 12H21" , "red" , "line" ] , [ "M-5 -20V8M10 -14V8M18 8L27 2" , "woodDark" , "line" ] ,
      [ "M-16 -18H6L5 -5Q-5 -2 -15 -5Z" , "steelDark" ] , [ "M12 -13H21L20 -4Q16 -2 11 -4Z" , "steelDark" ] , [ "M-11 -13a5 5 0 1 0 10 0a5 5 0 1 0 -10 0M-8.500 -9h5v4h-5Z" , "bone" ] , [ "M-9.500 -14a1.200 1.200 0 1 0 2.400 0a1.200 1.200 0 1 0 -2.400 0M-5 -14a1.200 1.200 0 1 0 2.400 0a1.200 1.200 0 1 0 -2.400 0" , "night" ] , [ "M-5 -23L-15 -27L-5 -30Z" , "red" ] ] },
    mission_lairs: { move: [ 0 , 6.45 ] , scale: 0.87 , shapes: [
      [ "M-22 20V4Q-22 -20 0 -22Q22 -20 22 4V20Z" , "ore" ] , [ "M0 -22Q22 -20 22 4V20H8Q14 0 0 -22Z" , "" , "shade" ] , [ "M-12 20V6Q-12 -8 0 -8Q12 -8 12 6V20Z" , "night" ] ,
      [ "M-5.500 3a5.500 5.500 0 1 0 11 0a5.500 5.500 0 1 0 -11 0M-3.200 7h6.400v5h-6.400Z" , "bone" ] , [ "M-3.600 2.500a1.700 1.700 0 1 0 3.400 0a1.700 1.700 0 1 0 -3.400 0M0.200 2.500a1.700 1.700 0 1 0 3.400 0a1.700 1.700 0 1 0 -3.400 0" , "night" ] ,
      [ "M-1 9.500V11.500M1 9.500V11.500" , "night" , "line" ] , [ "M0 -22V-32" , "woodDark" , "line" ] , [ "M0 -32L10 -29L0 -26Z" , "red" ] ] },
    mission_fish: { move: [ -1.45 , -2.2 ] , scale: 0.904 , shapes: [
      [ "M-14 0Q-6 -14 8 -13Q20 -10 22 0Q18 10 6 13Q-6 14 -14 0Z" , "fish" ] , [ "M-14 0L-24 -10V10Z" , "fishDark" ] , [ "M-10 3Q4 12 19 3Q8 15 -10 3Z" , "silver" ] ,
      [ "M2 -12Q6 -20 12 -12Z" , "fishDark" ] , [ "M12 -4a2.200 2.200 0 1 0 0.100 0" , "ink" ] , [ "M-22 18q4 -3 8 0t8 0t8 0t8 0t8 0t8 0" , "seaDeep" , "line" ] ] },
    mission_spices: { move: [ -3.5 , 1.79 ] , scale: 0.995 , shapes: [
      [ "M-14 -12Q-18 4 -6 16Q8 24 14 20Q4 14 0 -2Q-2 -10 -14 -12Z" , "paprika" ] , [ "M-14 -12Q-18 4 -6 16Q-8 4 -10 -6Z" , "" , "light" ] ,
      [ "M-14 -12Q-14 -20 -6 -22Q0 -18 -2 -12Q-8 -9 -14 -12Z" , "leaf" ] , [ "M-8 -22Q-2 -26 4 -22" , "leaf" , "line" ] ,
      [ "M10 -2Q6 8 12 14Q20 16 22 10Q16 8 16 -2Q14 -6 10 -2Z" , "spice" ] ] },
    bonus_lairs: { move: [ 0 , -2 ] , scale: 0.958 , shapes: [
      [ "M-8 8L-14 24L-7 21L-3 26L1 10Z" , "red" ] , [ "M8 8L14 24L7 21L3 26L-1 10Z" , "paprika" ] , [ "M-16 -6a16 16 0 1 0 32 0a16 16 0 1 0 -32 0" , "gold" ] ,
      [ "M-12 -6a12 12 0 1 0 24 0a12 12 0 1 0 -24 0" , "goldDark" , "line" ] , [ "M-9 -14L9 4M9 -14L-9 4" , "steelDark" , "line" ] , [ "M-5 -13L-9 -14L-9 -10ZM5 -13L9 -14L9 -10Z" , "steelDark" ] ] },
    bonus_fish: { move: [ 0 , -2 ] , scale: 0.958 , shapes: [
      [ "M-8 8L-14 24L-7 21L-3 26L1 10Z" , "red" ] , [ "M8 8L14 24L7 21L3 26L-1 10Z" , "paprika" ] , [ "M-16 -6a16 16 0 1 0 32 0a16 16 0 1 0 -32 0" , "gold" ] ,
      [ "M-12 -6a12 12 0 1 0 24 0a12 12 0 1 0 -24 0" , "goldDark" , "line" ] , [ "M-8 -6Q-3 -13 4 -12Q9 -10 10 -6Q8 -1 2 0Q-4 1 -8 -6Z" , "fishDark" ] , [ "M-8 -6L-13 -11V-1Z" , "fishDark" ] , [ "M-4 -4Q3 0 9 -5Q3 3 -4 -4Z" , "silver" ] ] },
    bonus_spices: { move: [ 0 , -2 ] , scale: 0.958 , shapes: [
      [ "M-8 8L-14 24L-7 21L-3 26L1 10Z" , "red" ] , [ "M8 8L14 24L7 21L3 26L-1 10Z" , "paprika" ] , [ "M-16 -6a16 16 0 1 0 32 0a16 16 0 1 0 -32 0" , "gold" ] ,
      [ "M-12 -6a12 12 0 1 0 24 0a12 12 0 1 0 -24 0" , "goldDark" , "line" ] , [ "M-6 -14Q0 -9 6 -14Q4 -18 0 -18Q-4 -18 -6 -14Z" , "spice" ] , [ "M-6 -13Q-10 -8 -8 -3Q-6 1 0 1Q6 1 8 -3Q10 -8 6 -13Q0 -10 -6 -13Z" , "sack" ] ] },
    perk_swift: { move: [ 1.45 , 5 ] , scale: 0.981 , shapes: [
      [ "M-12 6H22Q18 17 10 18H-6Q-10 17 -12 6Z" , "woodDark" ] , [ "M5 -22V6" , "wood" , "line" ] , [ "M7 -20Q18 -12 21 3H7Z" , "paper" ] , [ "M3 -17Q-6 -10 -9 3H3Z" , "paper" ] , [ "M5 -22L13 -25L5 -28Z" , "red" ] ,
      [ "M-24 -8H-12M-22 -1H-10M-24 6H-16" , "seaDeep" , "line" ] ] },
    perk_pirate: { move: [ 3.07 , -1.63 ] , scale: 0.974 , shapes: [
      [ "M-8.850 13.250L-11.150 10.750L-24.150 22.750L-21.850 25.250Z" , "woodDark" ] , [ "M-9 10.500L14 -22L18 -19L-5.500 13.500Z" , "steel" ] , [ "M14 -22L18 -19L16.500 -17Z" , "steel" ] , [ "M-8 11L14 -22L16 -20.500L-6 12.500Z" , "" , "light" ] , [ "M-14 7.500L-3.500 17" , "gold" , "line" ] ,
      [ "M-14 -10H6a4 4 0 0 1 4 4V14a4 4 0 0 1 -4 4H-14a4 4 0 0 1 -4 -4V-6a4 4 0 0 1 4 -4Z" , "paper" ] , [ "M10 2V14a4 4 0 0 1 -4 4H-6Z" , "" , "shade" ] ,
      [ "M-13 -5a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0M-3 -5a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0M-13 4a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0M-3 4a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0M-13 13a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0M-3 13a2.200 2.200 0 1 0 4.400 0a2.200 2.200 0 1 0 -4.400 0" , "red" ] ] },
    perk_fast_gold: { move: [ -5 , -2 ] , scale: 0.657 , shapes: [
      [ "M-27 -9H-16a3 3 0 0 1 3 3V10a3 3 0 0 1 -3 3H-27a3 3 0 0 1 -3 -3V-6a3 3 0 0 1 3 -3Z" , "paper" ] , [ "M-26 -3H-18M-26 2H-18M-26 7H-21" , "ink" , "line" ] ,
      [ "M-10 2H-3V-3L5 3.500L-3 10V5H-10Z" , "red" ] ,
      [ "M6 2a17 17 0 1 0 34 0a17 17 0 1 0 -34 0" , "goldDark" ] , [ "M6.800 2a16.200 16.200 0 1 0 32.400 0a16.200 16.200 0 1 0 -32.400 0" , "gold" ] , [ "M12.500 2a10.500 10.500 0 1 0 21 0a10.500 10.500 0 1 0 -21 0" , "goldDark" , "line" ] ,
      [ "M13 -4Q22 -15 33 -8" , "" , "shine" ] , [ "M23 -3V8M20.500 -0.500L23 -3" , "goldDark" , "line" ] ] },
  },

  // Art.paint, with this file's colors as well as Art's.
  paint( icon ) { return Art.paint.call( this.view , icon ); },

  // An icon for the page, sized by its text (style.css .art-icon).
  icon( name ) { return Art.svg( this.paint( this.icons[ name ] ) , "-26 -26 52 52" , "art-icon" ); },

  // A piece in a player's color for the page, as Art.piece.
  piece( name , color ) {
    const bodies = { harbor_settlement: [ this.harborSettlement( color ) , 16 ] , vessel: [ `<g transform="scale(2)">${this.vessel( color , [] )}</g>` , 14 ] , pirate_ship: [ this.pirateShip( color ) , 20 ] ,
      settler: [ this.settler( color ) , 9 ] , crew: [ this.crew( color ) , 8 ] , fish_haul: [ this.fishHaul() , 9 ] , spice_sack: [ this.spiceSack() , 8 ] };
    const [ body , half ] = bodies[ name ];
    return Art.svg( body , `${-half} ${-half} ${half * 2} ${half * 2}` , "art-icon" );
  },
};

// Art's own code (Art.tile, Art.defs' scenes, Art.paint) looks sprites,
// terrain and colors up on itself; this is Art with this file's added, so that
// code runs on both without Art being touched.
ArtExplorers.view = Object.assign( Object.create( Art ) , {
  sprites: Object.assign( {} , Art.sprites , ArtExplorers.sprites ),
  terrain: Object.assign( {} , Art.terrain , ArtExplorers.terrain ),
  palette: Object.assign( {} , Art.palette , ArtExplorers.palette ),
} );
