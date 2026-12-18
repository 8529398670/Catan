// The pictures of the Traders & Barbarians expansion: six terrains, the river
// overlay, the plaza and fishing grounds, and the edge and corner pieces. It
// is a plain script loaded after art.js and uses Art's helpers, palette and
// size constants; Art itself is not touched.
//
// The rules of art.js hold here. Everything is drawn round its own 0,0, sizes
// are board units, and what lies on a tile either runs under the number token,
// the cities and the roads (the ground) or keeps out of them (a sprite, with a
// hull). scripts/check_art_traders.js proves it. None of the six terrains
// carries a number token (the lake prints its own four numbers), but the
// bandit may stand on the lake and the swamp, and a plaza fills the middle of
// the three commodity hexes, so sprites keep out of those places.
//
// Edge pieces lie along x and are centered on their edge, like Art.road; the
// board turns them. Figures (knight, raider) and markers stand upright and are
// not turned. A wagon has its front at +x, so it is turned by the edge's true
// direction, not folded like a road.
// A hull that is a box with its corners cut by c: the outline of a drawing that
// is mostly round at its corners.
function frame( x0 , x1 , y0 , y1 , c ) {
  return [ [ x0 + c , y0 ] , [ x1 - c , y0 ] , [ x1 , y0 + c ] , [ x1 , y1 - c ] , [ x1 - c , y1 ] , [ x0 + c , y1 ] , [ x0 , y1 - c ] , [ x0 , y0 + c ] ];
}

const ArtTraders = {
  // ---- sizes ---------------------------------------------------------------

  apothem: 30 * Math.sqrt( 3 ),
  // A river is riverHalf wide each way of its middle and bankHalf with its banks.
  riverHalf: 3.6,
  bankHalf: 5,
  // A bridge is wider than a road, so it reads as one that crosses something.
  bridgeHalf: 6,
  // A closed-edge sign is a disc this big.
  closedHalf: 6.5,
  // The caravan lies beside a road: draw it, then move it caravanY along its
  // own y so it clears the road; cities at both ends of a short side still
  // leave it room.
  caravanHalf: { x: 7 , y: 5 },
  caravanY: -( Art.roadHalf + Art.gap + 5 ),
  // Standing figures, centered on their edge.
  knightHalf: { x: 8 , y: 10 },
  raiderHalf: { x: 8 , y: 10 },
  // Three raiders on a coastal hex stand in a row above the token, where the
  // bandit would stand.
  raiderSpots: [ [ -17.5 , -28 ] , [ 0 , -28 ] , [ 17.5 , -28 ] ],
  // A trade wagon stands on a corner, below the city that may be there.
  wagonHalf: { x: 13.5 , y: 12.5 },
  wagonSpot: [ 0 , Art.cityHalf + Art.gap + 12.5 ],
  conqueredHalf: Art.cityHalf,
  plazaRadius: 14,
  // A fishing ground lies in the sea along two coast sides; its three posts are
  // the corners it touches, 0,0 being the middle of the ground.
  fishingHalf: { x: 50 , y: 21.5 },
  fishingPosts: [ [ -44 , 15 ] , [ 0 , 15 ] , [ 44 , 15 ] ],

  // Water and the colors of what is built.
  water: { bank: "#efe2b4" , edge: "#cdb98a" , river: "#46a8e4" , channel: "#8ccdf0" , shine: "#e9f7ff" , lake: "#62b8d4" , mud: "#4a6b52" , marsh: "#5f8870" , marshShine: "#9ac2ae" },
  castleEdges: [ "#6d8f4f" , "#8a5a38" , "#7a4fa0" , "#6d8f4f" , "#8a5a38" , "#7a4fa0" ],

  // ---- helpers -------------------------------------------------------------

  // A stroked line that stops square, so rivers of two tiles meet without a bump.
  stroke( d , color , width , more ) {
    return `<path d="${d}" fill="none" stroke="${color}" stroke-width="${width}" stroke-linejoin="round"${more ? " " + more : ""}/>`;
  },

  polar( angle , radius ) { return [ Math.cos( angle ) * radius , Math.sin( angle ) * radius ]; },

  // The number of a side, or null for none. Sides are Art.hexPath's: side i
  // joins corner i to the next, side 0 being the upper right.
  side( value ) {
    if ( value === null || value === undefined || value === "" ) return null;
    const number = Number( value );
    return Number.isFinite( number ) ? ( ( Math.round( number ) % 6 ) + 6 ) % 6 : null;
  },

  // Where side i faces, pointing out of the hex.
  normal( side ) { return this.polar( ( -60 + 60 * side ) * Math.PI / 180 , 1 ); },
  // The middle of a side.
  mouth( side ) { return this.normal( side ).map( ( v ) => v * this.apothem ); },

  // A row of numerals centered on x, y; the width it takes comes back too.
  numberRow( list , x , y , height , fill , gap ) {
    const widths = list.map( ( text ) => Art.numberWidth( text , height ) );
    const total = widths.reduce( ( sum , w ) => sum + w , 0 ) + gap * ( list.length - 1 );
    let left = x - total / 2;
    return { width: total , body: list.map( ( text , i ) => {
      const part = Art.number( text , left + widths[ i ] / 2 , y , height , fill );
      left += widths[ i ] + gap;
      return part;
    } ).join( "" ) };
  },

  // A cubic's point at t.
  bezier( [ p0 , p1 , p2 , p3 ] , t ) {
    const u = 1 - t;
    return [ 0 , 1 ].map( ( i ) => u * u * u * p0[ i ] + 3 * u * u * t * p1[ i ] + 3 * u * t * t * p2[ i ] + t * t * t * p3[ i ] );
  },

  // How far a point is from a polygon: 0 inside it.
  distanceToHull( [ px , py ] , hull ) {
    let inside = false;
    let best = Infinity;
    hull.forEach( ( [ ax , ay ] , i ) => {
      const [ bx , by ] = hull[ ( i + 1 ) % hull.length ];
      if ( ( ay > py ) !== ( by > py ) && px < ( bx - ax ) * ( py - ay ) / ( by - ay ) + ax ) inside = !inside;
      const length = ( bx - ax ) ** 2 + ( by - ay ) ** 2;
      const t = length ? Math.max( 0 , Math.min( 1 , ( ( px - ax ) * ( bx - ax ) + ( py - ay ) * ( by - ay ) ) / length ) ) : 0;
      best = Math.min( best , Math.hypot( px - ax - t * ( bx - ax ) , py - ay - t * ( by - ay ) ) );
    } );
    return inside ? 0 : best;
  },

  // ---- rivers --------------------------------------------------------------

  // The curves a river follows on one tile, in the order it flows: from a side
  // (or its spring) to a side (or its end). Each leaves and enters a side
  // square on, so two tiles that share a side meet in a straight line, and it
  // swings round the middle, where the number token is.
  course( from , to ) {
    let a = this.side( from );
    let b = this.side( to );
    if ( a !== null && a === b ) b = null;
    if ( a === null && b === null ) return { curves: [] , spring: null , end: null , pond: [ 0 , 0 ] };
    if ( a === null ) {
      const curves = this.fromSpring( b );
      return { curves , spring: curves[ 0 ][ 0 ] , end: null };
    }
    if ( b === null ) {
      const curves = this.fromSpring( a ).map( ( c ) => c.slice().reverse() ).reverse();
      return { curves , spring: null , end: curves[ curves.length - 1 ][ 3 ] };
    }
    const turn = ( b - a + 6 ) % 6;
    const d = turn > 3 ? turn - 6 : turn;
    const [ nx , ny ] = this.normal( a );
    const [ mx , my ] = this.normal( b );
    const p0 = this.mouth( a );
    const p3 = this.mouth( b );
    const angle = ( -60 + 60 * a + 30 * d ) * Math.PI / 180;
    const radius = { 1: 36 , 2: 35 , 3: 27 }[ Math.abs( d ) ];
    const waypoint = this.polar( angle , radius );
    // Straight on at the waypoint, in the direction the river is turning.
    const sign = d < 0 ? -1 : 1;
    const tx = -Math.sin( angle ) * sign;
    const ty = Math.cos( angle ) * sign;
    const reach = ( p , q ) => Math.hypot( p[ 0 ] - q[ 0 ] , p[ 1 ] - q[ 1 ] ) * 0.5;
    const l1 = reach( p0 , waypoint );
    const l2 = reach( p3 , waypoint );
    return { curves: [
      [ p0 , [ p0[ 0 ] - nx * l1 , p0[ 1 ] - ny * l1 ] , [ waypoint[ 0 ] - tx * l1 , waypoint[ 1 ] - ty * l1 ] , waypoint ],
      [ waypoint , [ waypoint[ 0 ] + tx * l2 , waypoint[ 1 ] + ty * l2 ] , [ p3[ 0 ] - mx * l2 , p3[ 1 ] - my * l2 ] , p3 ],
    ] , spring: null , end: null };
  },

  // A river that begins on the tile: from a spring a little way round the middle.
  fromSpring( side ) {
    const [ nx , ny ] = this.normal( side );
    const angle = ( -60 + 60 * side + 75 ) * Math.PI / 180;
    const spring = this.polar( angle , 40 );
    const toward = [ Math.sin( angle ) , -Math.cos( angle ) ];
    const mouth = this.mouth( side );
    return [ [ spring , [ spring[ 0 ] + toward[ 0 ] * 12 , spring[ 1 ] + toward[ 1 ] * 12 ] , [ mouth[ 0 ] - nx * 14 , mouth[ 1 ] - ny * 14 ] , mouth ] ];
  },

  // Points along a river, for checks and for keeping sprites off it.
  samples( from , to , steps ) {
    const course = this.course( from , to );
    const points = [];
    course.curves.forEach( ( curve ) => { for ( let i = 0; i <= ( steps || 24 ); i++ ) points.push( this.bezier( curve , i / ( steps || 24 ) ) ); } );
    if ( !course.curves.length ) points.push( course.pond );
    return points;
  },

  // The path of a river, a little past its sides so two tiles overlap.
  riverPath( course , from , to ) {
    const say = ( p ) => p.map( ( v ) => v.toFixed( 2 ) ).join( " " );
    const out = ( side , p , by ) => { const [ x , y ] = this.normal( side ); return [ p[ 0 ] + x * by , p[ 1 ] + y * by ]; };
    const [ a , b ] = [ this.side( from ) , this.side( to ) ];
    const curves = course.curves;
    if ( !curves.length ) return "";
    const first = curves[ 0 ][ 0 ];
    const last = curves[ curves.length - 1 ][ 3 ];
    const entering = a !== null && a !== b ? a : null;
    const leaving = b !== null && a !== b ? b : null;
    let d = entering === null ? `M${say( first )}` : `M${say( out( entering , first , 1 ) )}L${say( first )}`;
    curves.forEach( ( [ , p1 , p2 , p3 ] ) => { d += `C${say( p1 )} ${say( p2 )} ${say( p3 )}`; } );
    if ( leaving !== null ) d += `L${say( out( leaving , last , 1 ) )}`;
    return d;
  },

  // The middle of a river as points, with straight pieces past its sides.
  centerline( course , from , to ) {
    const out = ( side , p , by ) => { const [ x , y ] = this.normal( side ); return [ p[ 0 ] + x * by , p[ 1 ] + y * by ]; };
    const [ a , b ] = [ this.side( from ) , this.side( to ) ];
    const points = [];
    if ( !course.curves.length ) return points;
    if ( a !== null && a !== b ) points.push( out( a , course.curves[ 0 ][ 0 ] , 1 ) );
    course.curves.forEach( ( curve , k ) => { for ( let i = k ? 1 : 0; i <= 24; i++ ) points.push( this.bezier( curve , i / 24 ) ); } );
    if ( b !== null && a !== b ) points.push( out( b , course.curves[ course.curves.length - 1 ][ 3 ] , 1 ) );
    return points;
  },

  // A band along points, half wide each way but for a wobble that is nothing at
  // the ends (so two tiles still meet) and different on each bank.
  ribbon( points , half , wobble , phase ) {
    const n = points.length;
    const left = [];
    const right = [];
    points.forEach( ( p , i ) => {
      const [ a , b ] = [ points[ Math.max( 0 , i - 1 ) ] , points[ Math.min( n - 1 , i + 1 ) ] ];
      const length = Math.hypot( b[ 0 ] - a[ 0 ] , b[ 1 ] - a[ 1 ] ) || 1;
      const [ nx , ny ] = [ -( b[ 1 ] - a[ 1 ] ) / length , ( b[ 0 ] - a[ 0 ] ) / length ];
      const s = i / ( n - 1 );
      const env = Math.sin( Math.PI * s );
      const wl = half - wobble * env * ( 0.5 + 0.5 * Math.sin( 11 * s + phase ) );
      const wr = half - wobble * env * ( 0.5 + 0.5 * Math.sin( 13 * s + phase * 1.7 + 2 ) );
      left.push( [ p[ 0 ] + nx * wl , p[ 1 ] + ny * wl ] );
      right.push( [ p[ 0 ] - nx * wr , p[ 1 ] - ny * wr ] );
    } );
    return "M" + left.concat( right.reverse() ).map( ( p ) => p.map( ( v ) => v.toFixed( 2 ) ).join( " " ) ).join( "L" ) + "Z";
  },

  // An irregular rounded outline, the same for the same seed.
  blob( x , y , rx , ry , seed ) {
    const count = 9;
    const points = Array.from( { length: count } , ( _ , i ) => {
      const noise = Math.sin( seed * 12.9898 + i * 78.233 ) * 43758.5453;
      const k = 0.84 + 0.28 * ( noise - Math.floor( noise ) );
      return [ x + Math.cos( i * 2 * Math.PI / count ) * rx * k , y + Math.sin( i * 2 * Math.PI / count ) * ry * k ];
    } );
    const say = ( p ) => p.map( ( v ) => v.toFixed( 2 ) ).join( " " );
    const middle = ( p , q ) => [ ( p[ 0 ] + q[ 0 ] ) / 2 , ( p[ 1 ] + q[ 1 ] ) / 2 ];
    return `M${say( middle( points[ count - 1 ] , points[ 0 ] ) )}` + points.map( ( p , i ) => `Q${say( p )} ${say( middle( p , points[ ( i + 1 ) % count ] ) )}` ).join( "" ) + "Z";
  },

  // Where a river rises: a little pool in a sandy rim with a couple of stones.
  spring( x , y , rx , ry ) {
    const seed = x * 0.37 + y * 0.11;
    return Art.path( this.blob( x , y , rx + 1.600 , ry + 1.600 , seed ) , this.water.edge )
      + Art.path( this.blob( x , y , rx + 1 , ry + 1 , seed ) , this.water.bank )
      + Art.path( this.blob( x , y , rx , ry , seed + 1 ) , this.water.river )
      + Art.path( this.blob( x - 0.500 , y - 0.300 , rx * 0.55 , ry * 0.5 , seed + 2 ) , this.water.channel , 'opacity="0.8"' )
      + Art.ellipse( x - rx - 0.600 , y + ry * 0.5 , 1.500 , 1.100 , "#a9b1b8" , 'stroke="#6d7680" stroke-width="0.5"' )
      + Art.ellipse( x + rx * 0.8 , y - ry - 0.700 , 1.100 , 0.800 , "#b9c0c6" , 'stroke="#6d7680" stroke-width="0.5"' )
      + Art.ellipse( x + rx + 0.300 , y + ry * 0.6 , 0.800 , 0.600 , "#9aa2a9" );
  },

  // Where a river ends: it spreads into the swamp's own water.
  marsh( x , y , rx , ry ) {
    const seed = x * 0.23 + y * 0.31;
    return Art.path( this.blob( x , y , rx + 1.500 , ry + 1.500 , seed ) , this.water.mud )
      + Art.path( this.blob( x , y , rx , ry , seed + 1 ) , this.water.marsh )
      + Art.path( this.blob( x - 1 , y - 0.500 , rx * 0.5 , ry * 0.45 , seed + 2 ) , this.water.marshShine , 'opacity="0.55"' )
      + Art.line( `M${x - rx * 0.5} ${y + ry * 0.3}q${rx * 0.2} -1.600 ${rx * 0.4} 0` , this.water.marshShine , 0.9 , 'opacity="0.8"' );
  },

  // A river laid on a tile: enters by side from and leaves by side to (0 to 5,
  // as in Art.hexPath). A side left out is the end that lies on the tile: a
  // spring when it is from, the end of the river (a pool) when it is to.
  river( from , to ) {
    const course = this.course( from , to );
    if ( !course.curves.length ) return this.spring( 0 , 0 , 8 , 6 );
    const points = this.centerline( course , from , to );
    const phase = ( this.side( from ) ?? 7 ) * 1.3 + ( this.side( to ) ?? 7 ) * 0.7 + 1;
    let body = Art.path( this.ribbon( points , this.bankHalf + 0.5 , 1 , phase ) , this.water.edge )
      + Art.path( this.ribbon( points , this.bankHalf , 1 , phase ) , this.water.bank )
      + Art.path( this.ribbon( points , this.riverHalf , 0.5 , phase + 3 ) , this.water.river )
      + this.stroke( this.riverPath( course , from , to ) , this.water.channel , 2.200 , 'opacity="0.7"' );
    // A few short ripples, off the middle.
    [ 0.24 , 0.42 , 0.6 , 0.78 ].forEach( ( s , k ) => {
      const i = Math.round( s * ( points.length - 1 ) );
      const [ a , b ] = [ points[ i - 1 ] , points[ i + 1 ] ];
      const length = Math.hypot( b[ 0 ] - a[ 0 ] , b[ 1 ] - a[ 1 ] ) || 1;
      const [ tx , ty ] = [ ( b[ 0 ] - a[ 0 ] ) / length , ( b[ 1 ] - a[ 1 ] ) / length ];
      const off = k % 2 ? 1.300 : -1.300;
      const [ cx , cy ] = [ points[ i ][ 0 ] - ty * off , points[ i ][ 1 ] + tx * off ];
      const say = ( x , y ) => `${x.toFixed( 2 )} ${y.toFixed( 2 )}`;
      body += Art.line( `M${say( cx - tx * 2.600 , cy - ty * 2.600 )}Q${say( cx - tx * 1.300 + ty * 1.100 , cy - ty * 1.300 - tx * 1.100 )} ${say( cx , cy )}T${say( cx + tx * 2.600 , cy + ty * 2.600 )}` , this.water.shine , 0.8 , 'opacity="0.75"' );
    } );
    if ( course.spring ) body += this.spring( course.spring[ 0 ] , course.spring[ 1 ] , 6 , 5 );
    if ( course.end ) body += this.marsh( course.end[ 0 ] , course.end[ 1 ] , 12 , 8.500 );
    return body;
  },

  // The part of a river that crosses the tile's border, to lay over the outline.
  riverMouths( from , to ) {
    return [ this.side( from ) , this.side( to ) ].filter( ( side , i , all ) => side !== null && ( i === 0 || side !== all[ 0 ] ) ).map( ( side ) => {
      const [ x , y ] = this.normal( side );
      const d = `M${( x * 44 ).toFixed( 2 )} ${( y * 44 ).toFixed( 2 )}L${( x * ( this.apothem + 1 ) ).toFixed( 2 )} ${( y * ( this.apothem + 1 ) ).toFixed( 2 )}`;
      return this.stroke( d , this.water.edge , this.bankHalf * 2 + 1 ) + this.stroke( d , this.water.bank , this.bankHalf * 2 ) + this.stroke( d , this.water.river , this.riverHalf * 2 );
    } ).join( "" );
  },

  // ---- sprites -------------------------------------------------------------

  sprites: {
    reed: {
      hull: frame( -7.8 , 7.8 , -13.6 , 4.3 , 2 ),
      draw( art ) {
        return art.ellipse( 0 , 2.2 , 7.5 , 1.8 , "#2f4a38" , 'opacity="0.4"' )
          + art.line( "M-4 2Q-5.500 -5 -6 -11M0.500 2Q0 -7 -1 -12.500M4 2Q5 -5 6 -10" , "#5f9a4a" , 1.7 )
          + art.line( "M-2 2Q-2 -3 -3.500 -8" , "#8cc063" , 1.2 )
          + art.rect( -1.800 , -12 , 3.200 , 8 , "#7a4b2b" , 'rx="1.500"' );
      },
    },
    lily: {
      hull: frame( -7.6 , 8.2 , -3.8 , 4.6 , 3 ),
      draw( art ) {
        return art.ellipse( 0.400 , 0.900 , 7.500 , 3.400 , "#1f6a80" , 'opacity="0.35"' )
          + art.path( "M0 0L7 -1.500A7.300 3.300 0 1 1 3 -3Z" , "#58a85a" )
          + art.path( "M0 0L-5 3A7.300 3.300 0 0 1 -7.200 0Z" , "#3f8a4a" )
          + art.line( "M0 0L-5 -2.500M0 0L5 2.600" , "#3a7d46" , 0.7 )
          + art.circle( 1 , -1.300 , 2.200 , "#f4a8c0" ) + art.circle( 1 , -1.500 , 1 , "#ffe27a" );
      },
    },
    ripple: {
      hull: frame( -9 , 9 , -2.4 , 3.9 , 1.5 ),
      draw( art ) {
        return art.line( "M-8 0q4 -3 8 0t8 0" , "#e6f7fb" , 1.3 , 'opacity="0.9"' ) + art.line( "M-5 2.200q2.500 -1.800 5 0t5 0" , "#e6f7fb" , 1 , 'opacity="0.7"' );
      },
    },
    fish: {
      hull: frame( -8.9 , 8.9 , -5.3 , 4.6 , 2 ),
      draw( art ) {
        return art.line( "M-8 3.800Q-4 0 -1 3.800M1.500 3.800Q4.500 0.500 8 3.800" , "#e6f7fb" , 1.1 , 'opacity="0.85"' )
          + art.path( "M-5 -1Q0 -6.500 5.500 -2.500Q1 1.500 -5 -1Z" , "#f3a24f" )
          + art.path( "M5 -2.500L8.200 -5L7.500 0Z" , "#d9822f" )
          + art.path( "M-5 -1Q0 -1.500 5.500 -2.500Q1 1.500 -5 -1Z" , "#fbe3c4" )
          + art.circle( -2.600 , -0.200 , 0.9 , "#3f2d2a" );
      },
    },
    duck: {
      hull: frame( -8.3 , 8.3 , -8.3 , 4.5 , 3 ),
      draw( art ) {
        return art.ellipse( 0 , 2.500 , 8 , 1.700 , "#e6f7fb" , 'opacity="0.7"' )
          + art.path( "M-6.500 1Q-6.500 -3.500 -1.500 -3.200Q-1 -6 -3.500 -5.500Q-3.500 -8 -0.500 -8Q2.500 -8 2.200 -4.800L2.700 -3Q6.500 -3.200 6.800 0.200Q5 2.200 -6.500 1Z" , "#fffaf0" )
          + art.path( "M-6.500 0.800Q0 3 6.700 0.200Q6.500 2.600 0 2.800Q-5.500 2.800 -6.500 0.800Z" , "#d9d2cf" )
          + art.path( "M-3.800 -6.500Q-3.400 -8 -0.800 -7.800Q-1.800 -5.700 -3.800 -6.500Z" , "#3f8a4a" )
          + art.path( "M2.300 -6.500L5 -5.500L2.400 -4.700Z" , "#f0902f" ) + art.circle( 0.700 , -6.400 , 0.55 , "#3f2d2a" );
      },
    },
    snag: {
      hull: frame( -9.3 , 9.3 , -19.5 , 4.8 , 4 ),
      draw( art ) {
        return art.ellipse( 0 , 2.500 , 9 , 2 , "#2b3a2a" , 'opacity="0.45"' )
          + art.line( "M0 3V-15M0 -6L-7 -11M0 -10L6.500 -17M-2.500 -12L-4.500 -18M0.500 -3L7 -7" , "#4e3d2a" , 2.4 )
          + art.line( "M-0.800 2V-14M-5 -9L-6.500 -10.500" , "#7b6446" , 0.9 , 'opacity="0.8"' )
          + art.path( "M-3 3Q-6 1 -8 3.500Q-3 3.800 -3 3Z" , "#4e3d2a" );
      },
    },
    mound: {
      hull: frame( -9.3 , 9.4 , -8.9 , 2.8 , 3 ),
      draw( art ) {
        return art.path( "M-9 2.500Q-8 -3 -2 -4.500Q4 -6 8 -2.500Q9.500 0 9 2.500Z" , "#7a6540" )
          + art.path( "M3 -5Q8 -3 9 2.500H2Q5 -1 3 -5Z" , "#5f4e30" )
          + art.line( "M-4 -4L-5 -7.500M-2 -4.500L-1.500 -8M-6 -3L-8 -5.500" , "#7ea45a" , 1.2 )
          + art.line( "M-6 0q2 -1 4 0" , "#a68f5e" , 1 );
      },
    },
    frog: {
      hull: frame( -5.8 , 5.8 , -4.6 , 4.5 , 1.5 ),
      draw( art ) {
        return art.ellipse( 0 , 3 , 5.500 , 1.200 , "#2b3a2a" , 'opacity="0.4"' )
          + art.path( "M-4.500 2.500Q-4.500 -2 0 -2.200Q4.500 -2 4.500 2.500Q0 3.600 -4.500 2.500Z" , "#6fb04e" )
          + art.path( "M1 -2.100Q4.500 -2 4.500 2.500Q2 3.200 0.500 2.800Q3 0.500 1 -2.100Z" , "#4f9040" )
          + art.circle( -2 , -2.800 , 1.500 , "#8fd06a" ) + art.circle( 2 , -2.800 , 1.500 , "#8fd06a" )
          + art.circle( -2 , -2.900 , 0.6 , "#3f2d2a" ) + art.circle( 2 , -2.900 , 0.6 , "#3f2d2a" );
      },
    },
    tent: {
      hull: frame( -11.3 , 11.3 , -16.3 , 6.1 , 4 ),
      draw( art ) {
        return art.ellipse( 0 , 4 , 11 , 1.800 , "#a97b45" , 'opacity="0.45"' )
          + art.path( "M-10 4L-1 -11.500L0 -12L1 -11.500L10 4Z" , "#f5e8c8" )
          + art.path( "M1 -11.500L10 4H3Q3 -4 1 -11.500Z" , "#d9c79e" )
          + art.path( "M-3.500 4L0 -4L3.500 4Z" , "#5a3f2e" )
          + art.path( "M-5.300 -4.500L5.300 -4.500L6.800 -1.500L-6.800 -1.500Z" , "#c0452f" , 'opacity="0.9"' )
          + art.line( "M0 -12V-15.500" , "#6b4632" , 1 ) + art.path( "M0 -15.500L4 -14.500L0 -13.300Z" , "#c0452f" );
      },
    },
    camel: {
      hull: frame( -10.3 , 14.6 , -18.7 , 7.9 , 4 ),
      draw( art ) {
        return art.ellipse( 0 , 6 , 10 , 1.600 , "#a97b45" , 'opacity="0.5"' )
          + art.line( "M-6 -1V5.500M-2.500 0V5.500M3 0V5.500M6.500 -1V5.500" , "#a47a45" , 1.700 )
          + art.line( "M-8 -5Q-10 -2 -9 1" , "#a47a45" , 1.200 )
          + art.path( "M-8.500 -5Q-8 -9 -3.500 -8.500Q0 -11.500 3.500 -8.500Q8 -9 8.500 -4Q8.500 0 5 0.500H-5Q-8.500 0 -8.500 -5Z" , "#d5a566" )
          + art.path( "M3.500 -8.500Q8 -9 8.500 -4Q8.500 0 5 0.500H1Q6 -2 3.500 -8.500Z" , "#b98a4e" )
          + art.path( "M-3.500 -8.500Q-2.500 -13.500 0.500 -12.500Q2.500 -11 3.500 -8.500Z" , "#d5a566" )
          + art.line( "M6 -5Q8 -10 9.500 -15" , "#d5a566" , 3.400 )
          + art.path( "M7.500 -17.200Q11 -19.500 14.200 -17.200L14.300 -14.500Q10.500 -13.500 7.800 -14.500Z" , "#d5a566" )
          + art.circle( 9.200 , -16.800 , 0.6 , "#3f2d2a" );
      },
    },
    blocks: {
      hull: frame( -11.8 , 11.8 , -7.9 , 6.9 , 2.5 ),
      draw( art ) {
        const edge = 'stroke="#5f5a52" stroke-width="0.8" stroke-linejoin="round"';
        return art.ellipse( 0 , 5 , 11.500 , 1.600 , "#6f6a60" , 'opacity="0.4"' )
          + art.rect( -10.500 , -1.200 , 10.500 , 6 , "#c4c0b6" , edge ) + art.rect( 0.200 , -1.200 , 10.500 , 6 , "#a9a59b" , edge )
          + art.rect( -5.200 , -7.200 , 10.500 , 6 , "#d9d6cc" , edge )
          + art.path( "M-10 3.200h9.400v1H-10ZM0.700 3.200h9.400v1H0.700ZM-4.700 -2.800h9.400v1H-4.700Z" , "#7f7a70" , 'opacity="0.55"' );
      },
    },
    crane: {
      hull: frame( -10.3 , 12.5 , -20.4 , 6.1 , 3 ),
      draw( art ) {
        return art.ellipse( 0 , 4.200 , 10 , 1.600 , "#6f6a60" , 'opacity="0.4"' )
          + art.line( "M-7 4L-1 -19M5 4L-1 -19M-5 -3H3" , "#8a6440" , 2 )
          + art.line( "M-1 -19L10 -17.500" , "#6b4632" , 2.200 )
          + art.line( "M9 -17.500V-9" , "#3f2d2a" , 0.8 )
          + art.rect( 6.200 , -9.200 , 5.600 , 5 , "#c4c0b6" , 'stroke="#5f5a52" stroke-width="0.8" stroke-linejoin="round"' );
      },
    },
    cart: {
      hull: frame( -10.8 , 10.8 , -8.3 , 7.8 , 2.5 ),
      draw( art ) {
        return art.ellipse( 0 , 6 , 10.500 , 1.500 , "#6f6a60" , 'opacity="0.4"' )
          + art.path( "M-10 -3H10L7.500 3H-7.500Z" , "#8a6440" , 'stroke="#3f2d2a" stroke-width="1" stroke-linejoin="round"' )
          + art.path( "M-8 -3Q-6 -8 -2 -6.500Q1 -9 4 -6.500Q8 -7 8.500 -3Z" , "#7f90a8" )
          + art.path( "M1 -8Q4 -6.500 8.500 -3H3Z" , "#5d6e88" )
          + art.circle( -5 , 3.800 , 2.300 , "#4a3b36" ) + art.circle( 5 , 3.800 , 2.300 , "#4a3b36" )
          + art.circle( -5 , 3.800 , 0.8 , "#c4c0b6" ) + art.circle( 5 , 3.800 , 0.8 , "#c4c0b6" );
      },
    },
    furnace: {
      hull: frame( -10.8 , 10.8 , -22.8 , 8 , 3 ),
      draw( art ) {
        return art.ellipse( 0 , 6 , 10.500 , 1.700 , "#8a6a3a" , 'opacity="0.45"' )
          + art.rect( 3 , -22 , 4.800 , 11 , "#7b6f66" ) + art.rect( 2.400 , -22.500 , 6 , 2 , "#5f554e" )
          + art.path( "M-9 6V-6Q0 -17 9 -6V6Z" , "#9a8c80" )
          + art.path( "M3 -12Q7 -10 9 -6V6H3Z" , "#75685d" )
          + art.path( "M-4.500 6V0a4.500 4.500 0 0 1 9 0V6Z" , "#3a2a22" ) + art.path( "M-2.500 6V1.500a2.500 2.500 0 0 1 5 0V6Z" , "#ffb347" ) + art.circle( 0 , 4 , 1.300 , "#fff1a8" )
          + art.line( "M-7 -4Q-4 -9.500 0 -11" , "#c0b3a6" , 1.200 );
      },
    },
    sandpile: {
      hull: frame( -11.8 , 11.8 , -6.8 , 6.2 , 3 ),
      draw( art ) {
        return art.path( "M-11.500 5Q-9 -1 -4.500 -4Q0 -9 4 -4Q9 -1 11.500 5Z" , "#f9d77a" , 'stroke="#b88a3a" stroke-width="0.8" stroke-linejoin="round"' )
          + art.path( "M4 -4Q9 -1 11.500 5H1Q6 1 4 -4Z" , "#d9a542" )
          + art.line( "M-8 2.500Q-3 0 -1 -3M-3 4Q2 2 3 -1" , "#fff0b8" , 1 , 'opacity="0.9"' )
          + art.circle( 7 , 4.500 , 1 , "#b88a3a" ) + art.circle( -9 , 5 , 0.9 , "#b88a3a" );
      },
    },
    bottles: {
      hull: frame( -9.3 , 9.3 , -13.1 , 6.7 , 2 ),
      draw( art ) {
        const one = ( x , h , fill ) => art.path( `M${x - 2.800} 5V${-h + 5}Q${x - 2.800} ${-h + 3} ${x - 1} ${-h + 2.500}V${-h - 1.500}H${x + 1}V${-h + 2.500}Q${x + 2.800} ${-h + 3} ${x + 2.800} ${-h + 5}V5Z` , fill , 'stroke="#3d6f78" stroke-width="0.7" stroke-linejoin="round"' )
          + art.line( `M${x - 1.600} ${-h + 5}V3` , "#ffffff" , 0.9 , 'opacity="0.7"' );
        return art.ellipse( 0 , 5 , 9 , 1.400 , "#8a6a3a" , 'opacity="0.4"' ) + one( -4.500 , 9 , "#8fd6d0" ) + one( 4.500 , 7 , "#b6e6c4" ) + one( 0 , 11 , "#9fdcec" );
      },
    },
    barrel: {
      hull: frame( -6.8 , 6.8 , -8.2 , 6.5 , 2 ),
      draw( art ) {
        return art.ellipse( 0 , 5 , 6.500 , 1.200 , "#8a6a3a" , 'opacity="0.4"' )
          + art.path( "M-5 5Q-7 -1.500 -4.500 -7.500H4.500Q7 -1.500 5 5Z" , "#a8774a" , 'stroke="#5f3c26" stroke-width="0.8" stroke-linejoin="round"' )
          + art.path( "M2 -7.500H4.500Q7 -1.500 5 5H2.500Q4.500 -1 2 -7.500Z" , "#7e552f" )
          + art.line( "M-5.800 -3H5.800M-5.800 1.800H5.800" , "#4a3b36" , 1 );
      },
    },
  },

  // The sprite called name, one of these or one of Art's.
  sprite( name ) { return this.sprites[ name ] || Art.sprites[ name ]; },

  // ---- terrain -------------------------------------------------------------

  // The four numbers printed on the lake (T-7.1): the lake has no token. The
  // second lake of the 5-6 player board prints its own two instead (T-12.3).
  lakeNumbers: [ 2 , 3 , 11 , 12 ],  // two rows: 2 3 over 11 12
  lakeSign: { halfX: 15 , halfY: 11 },

  // The sign in the middle of a lake: up to two numbers in a single row, more
  // in two.
  lakeBoard( numbers ) {
    const split = numbers.length > 2 ? Math.ceil( numbers.length / 2 ) : numbers.length;
    const rows = [ numbers.slice( 0 , split ) , numbers.slice( split ) ].filter( ( list ) => list.length );
    const { halfX , halfY } = this.lakeSign;
    return Art.rect( -halfX , -halfY , halfX * 2 , halfY * 2 , "#fff4d6" , 'rx="6" stroke="#b08a5c" stroke-width="1"' )
      + rows.map( ( list , i ) => this.numberRow( list , 0 , rows.length > 1 ? ( i ? 4.600 : -4.600 ) : 0 , rows.length > 1 ? 7.600 : 10 , Art.ink , 4 ).body ).join( "" );
  },

  // Same shape as Art.terrain: ground, then three arrangements of sprites [
  // sprite , x , y , scale , tone ]. The commodity hexes keep their sprites on
  // the three sides that carry X markers (T-11.1) and their plaza tracks on the
  // other four corners; the quarry and the castle are drawn as the spec turns
  // them, the glassworks like the quarry and the board turns it (see turnsFor).
  terrain: {
    lake: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#bcd98c" )
          + art.path( art.hexPath( 0.9 , 14 ) , "#efdfae" )
          + art.path( art.hexPath( 0.84 , 14 ) , "#6cc0da" )
          + art.path( art.hexPath( 0.7 , 16 ) , "#5ab2d0" )
          + art.path( art.hexPath( 0.5 , 16 ) , "#49a3c6" )
          + art.line( "M-32 -24q6 -4 12 0t12 0M10 -33q6 -4 12 0t12 0M-38 18q6 -4 12 0t12 0M16 26q6 -4 12 0t12 0M30 -10q5 -3 10 0" , "#b5e4f0" , 1.600 , 'opacity="0.8"' )
          + art.line( "M-14 28q5 -3 10 0t10 0" , "#2f86ac" , 1.600 , 'opacity="0.7"' )
          + ArtTraders.lakeBoard( ArtTraders.lakeNumbers );
      },
      scenes: [
        [ [ "lily" , -26 , -23 , 1 ] , [ "duck" , 25 , -22 , 0.9 ] , [ "lily" , -36.5 , 9.5 , 0.8 ] , [ "reed" , 28 , 18.5 , 0.9 ] , [ "fish" , -2 , 27 , 0.9 ] , [ "ripple" , 24 , 26 , 0.9 ] ],
        [ [ "fish" , -25 , -24 , 0.9 ] , [ "lily" , 24 , -24 , 0.9 ] , [ "ripple" , -27 , 15 , 0.9 ] , [ "duck" , -4 , 29 , 0.9 ] , [ "reed" , 34.5 , 10 , 0.8 ] ],
        [ [ "ripple" , -24 , -25 , 0.9 ] , [ "reed" , 28.5 , -20.5 , 0.85 ] , [ "lily" , -35.5 , 9 , 0.9 ] , [ "lily" , -22 , 24 , 0.7 ] , [ "fish" , 20 , 28 , 0.9 ] ],
      ],
    },
    watering_hole: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#f7e4b4" )
          + art.path( "M-60 -22Q-24 -40 8 -26T60 -30V62H-60Z" , "#f2d89c" )
          + art.path( "M-60 22Q-10 8 28 24T60 18V62H-60Z" , "#ead08e" )
          + art.ellipse( 0 , 0 , 41 , 30 , "#9cc86a" )
          + art.ellipse( 0 , 0 , 35.500 , 25.500 , "#cfe08e" )
          + art.ellipse( 0 , 0.500 , 30 , 20.500 , "#4ea8c8" )
          + art.ellipse( -2 , -1 , 22 , 14 , "#69bdd8" )
          + art.ellipse( -5 , -3 , 11 , 6 , "#8fd2e4" )
          + art.line( "M-20 4q5 -3 10 0t10 0M4 -8q5 -3 10 0t10 0M-10 9q4 -2 8 0" , "#d3f0f8" , 1.300 , 'opacity="0.85"' )
          + [ [ -34 , 22 ] , [ 36 , 16 ] , [ -28 , -26 ] , [ 30 , -24 ] , [ 3 , 37 ] ].map( ( [ x , y ] ) => art.circle( x , y , 1.400 , "#d9ba7a" ) ).join( "" );
      },
      scenes: [
        [ [ "palm" , -23.5 , -17 , 0.95 ] , [ "palm" , 24.5 , -15.5 , 0.88 ] , [ "camel" , -35 , 7 , 0.8 ] , [ "tent" , 32 , 8 , 0.85 ] , [ "bush" , -21 , 34.5 , 0.85 ] , [ "reed" , 16 , 35.5 , 0.9 ] ],
        [ [ "palm" , 0.5 , -25 , 0.9 ] , [ "tent" , -25.5 , -9 , 0.85 ] , [ "camel" , 29 , 7 , 0.8 ] , [ "bush" , -35.5 , 12.5 , 0.85 ] , [ "palm" , 0 , 40 , 0.85 ] ],
        [ [ "palm" , -24 , -19.5 , 0.9 ] , [ "bush" , 14 , -33 , 0.9 ] , [ "camel" , 33 , 4 , 0.8 ] , [ "palm" , 25 , 29.5 , 0.85 ] , [ "tent" , -34.5 , 8.5 , 0.8 ] , [ "bush" , -8 , 38 , 0.9 ] ],
      ],
    },
    swamp: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#7f8d54" )
          + art.path( "M-60 -22Q-24 -42 8 -26T60 -30V62H-60Z" , "#738248" )
          + art.path( "M-60 8Q-20 -8 18 6T60 0V62H-60Z" , "#657640" )
          + art.path( "M-60 34Q0 22 60 34V62H-60Z" , "#566b38" )
          + art.ellipse( -26 , 4 , 17 , 8 , "#4a6b52" ) + art.ellipse( -26 , 3 , 14 , 6 , "#5f8870" )
          + art.ellipse( 24 , 20 , 15 , 7 , "#4a6b52" ) + art.ellipse( 24 , 19 , 12 , 5.500 , "#5f8870" )
          + art.ellipse( 6 , -2 , 12 , 6 , "#4a6b52" ) + art.ellipse( 6 , -3 , 9.500 , 4.200 , "#5f8870" )
          + art.ellipse( 16 , -32 , 10 , 5 , "#4a6b52" ) + art.ellipse( 16 , -33 , 7.500 , 3.500 , "#5f8870" )
          + art.line( "M-30 2q4 -2 8 0M2 -4q3 -2 6 0M20 17q4 -2 8 0" , "#9ac2ae" , 1.100 , 'opacity="0.8"' )
          + [ [ -44 , -14 ] , [ 40 , -10 ] , [ -12 , 30 ] , [ 44 , 34 ] , [ -40 , 30 ] ].map( ( [ x , y ] ) => art.ellipse( x , y , 4.500 , 2 , "#6b5a3b" ) ).join( "" );
      },
      scenes: [
        [ [ "snag" , -20 , -19.5 , 0.9 ] , [ "reed" , 22 , -22 , 0.95 ] , [ "snag" , 33 , 6 , 0.8 ] , [ "mound" , -26.5 , 24 , 0.9 ] , [ "frog" , -2 , 34 , 1 ] , [ "reed" , 24.5 , 30.5 , 0.85 ]  ],
        [ [ "reed" , -24 , -22 , 0.9 ] , [ "snag" , 18.5 , -21.5 , 0.85 ] , [ "lily" , -35 , 2 , 0.9 ] , [ "mound" , 33 , 6 , 0.85 ] , [ "snag" , -4 , 37 , 0.85 ] , [ "frog" , 27.5 , 28.5 , 1 ] ],
        [ [ "mound" , -20 , -21 , 0.9 ] , [ "snag" , 23.5 , -17.5 , 0.9 ] , [ "reed" , -34 , 2 , 0.9 ] , [ "lily" , 34 , 4 , 0.9 ] , [ "reed" , 0 , 36 , 0.95 ] , [ "frog" , -26 , 29.5 , 1 ] ],
      ],
    },
    // X markers on sides 5, 0 and 1; the plaza joins corners 2 to 5.
    quarry: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#e4dcc6" )
          + art.path( "M-60 -20Q-26 -40 8 -26T60 -30V62H-60Z" , "#dcd2b6" )
          + art.path( "M-52 4Q-40 -26 -4 -28Q38 -30 50 -2Q56 24 22 38Q-20 48 -44 32Q-56 22 -52 4Z" , "#c9b995" )
          + art.path( "M-40 6Q-30 -16 0 -18Q32 -20 40 0Q44 18 18 28Q-14 36 -34 24Q-44 16 -40 6Z" , "#b3a07a" )
          + art.path( "M-28 8Q-20 -6 2 -8Q24 -8 28 6Q28 16 10 20Q-12 24 -24 16Q-30 12 -28 8Z" , "#9a8662" )
          + art.path( "M2 -8Q24 -8 28 6Q28 16 10 20Q22 8 2 -8Z" , "#7f6c4c" )
          + art.path( "M-52 4Q-40 -26 -4 -28Q-30 -20 -40 6Q-46 20 -44 32Q-56 22 -52 4Z" , "#e9dfc7" , 'opacity="0.55"' )
          + art.line( "M-46 -2Q-34 -14 -14 -20M-34 14Q-24 4 -4 3M38 -10Q44 6 36 16" , "#f3ead3" , 1.300 , 'opacity="0.8"' )
          + art.path( "M-60 40Q0 26 60 40V62H-60Z" , "#cdbf9d" );
      },
      scenes: [
        [ [ "crane" , -12 , -24 , 0.75 ] , [ "blocks" , 22 , -27 , 0.8 ] , [ "cart" , 34 , -7.5 , 0.7 ] , [ "boulder" , 37.5 , 6.5 , 0.8 ]  ],
        [ [ "blocks" , -14 , -28 , 0.8 ] , [ "crane" , 17.5 , -22 , 0.75 ] , [ "boulder" , 36.5 , -8.5 , 0.7 ] , [ "cart" , 36 , 5 , 0.7 ] ],
      ],
    },
    // X markers on sides 5, 4 and 3; the plaza joins corners 0 to 3. Its six towers
    // are the six edges the knights stand on, in the colors of the castle table
    // (T-10.1): opposite edges match.
    castle: {
      ground( art ) {
        const wall = art.hexPath( 0.7 , 8 );
        let towers = "";
        for ( let i = 0; i < 6; i++ ) {
          const [ x , y ] = ArtTraders.normal( i ).map( ( v ) => v * ArtTraders.apothem * 0.7 );
          towers += art.circle( x , y + 1 , 9 , "#6f6a60" , 'opacity="0.35"' )
            + art.circle( x , y , 8.600 , "#c8c1b0" , 'stroke="#5f5a52" stroke-width="1"' )
            + art.circle( x , y , 5.200 , ArtTraders.castleEdges[ i ] , 'stroke="#3f2d2a" stroke-width="0.8"' )
            + art.circle( x - 1.200 , y - 1.400 , 1.600 , "#ffffff" , 'opacity="0.35"' );
        }
        return art.rect( -60 , -62 , 120 , 124 , "#a9c47e" )
          + art.path( art.hexPath( 0.84 , 10 ) , "#5fa8c4" )
          + art.path( art.hexPath( 0.77 , 9 ) , "#c4be9f" )
          + art.path( wall , "#d6d0bc" , 'stroke="#6f6a60" stroke-width="2.200" stroke-linejoin="round"' )
          + art.path( art.hexPath( 0.5 , 8 ) , "#bfb8a3" , 'stroke="#8a8372" stroke-width="1"' )
          + towers
          + art.rect( -11 , -12 , 22 , 24 , "#cbc4b0" , 'rx="2" stroke="#5f5a52" stroke-width="1.200"' )
          + art.path( "M-12 -12L0 -23L12 -12Z" , "#b5482f" , 'stroke="#7e2f20" stroke-width="1" stroke-linejoin="round"' )
          + art.path( "M0 -23L12 -12H4Q4 -18 0 -23Z" , "#8c3424" )
          + art.path( "M-3 12V4a3 3 0 0 1 6 0V12Z" , "#4a3b36" )
          + art.line( "M0 -23V-31" , "#6b4632" , 1.200 ) + art.path( "M0 -31L7 -29L0 -27Z" , "#c0452f" );
      },
      scenes: [ [] ],
    },
    // Trade Wagons' palace: marble paving inside a ring of six columns, and no keep
    // in the middle, where the plaza goes. X markers on sides 5, 4 and 3 like the
    // castle, whose place on the board it takes.
    palace: {
      ground( art ) {
        let columns = "";
        for ( let i = 0; i < 6; i++ ) {
          const [ x , y ] = ArtTraders.normal( i ).map( ( v ) => v * ArtTraders.apothem * 0.7 );
          columns += art.circle( x , y + 1 , 8 , "#6f6a60" , 'opacity="0.35"' )
            + art.circle( x , y , 7.400 , "#ece6d8" , 'stroke="#8a8372" stroke-width="1"' )
            + art.circle( x , y , 4.400 , "#d7d0c4" , 'stroke="#aaa194" stroke-width="0.8"' )
            + art.circle( x - 1.200 , y - 1.400 , 1.400 , "#ffffff" , 'opacity="0.5"' );
        }
        return art.rect( -60 , -62 , 120 , 124 , "#b9cf8c" )
          + art.path( art.hexPath( 0.84 , 10 ) , "#d9c9a0" )
          + art.path( art.hexPath( 0.77 , 9 ) , "#f1ecdf" , 'stroke="#aaa194" stroke-width="1.600" stroke-linejoin="round"' )
          + art.path( art.hexPath( 0.5 , 8 ) , "#e4ddcc" , 'stroke="#aaa194" stroke-width="1"' )
          + art.path( art.hexPath( 0.3 , 8 ) , "#d7d0c4" )
          + columns;
      },
      scenes: [ [] ],
    },
    // Drawn with X markers on sides 5, 0 and 1 like the quarry; turned twice.
    glassworks: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#f5e3b4" )
          + art.path( "M-60 -18Q-26 -38 8 -24T60 -28V62H-60Z" , "#efd79c" )
          + art.path( "M-60 14Q-16 -4 22 12T60 8V62H-60Z" , "#e8cb88" )
          + art.path( "M22 12Q44 20 60 8V62H4Q30 36 22 12Z" , "#d9b874" )
          + art.path( "M-60 38Q0 24 60 38V62H-60Z" , "#d9b874" )
          + art.ellipse( -24 , 8 , 13 , 6 , "#7fcfc9" ) + art.ellipse( -25 , 6.800 , 10.500 , 4 , "#a8e6df" )
          + art.ellipse( 18 , 28 , 11 , 5 , "#7fcfc9" ) + art.ellipse( 17 , 27 , 8.500 , 3.200 , "#a8e6df" )
          + art.line( "M-30 7q3 -2 6 0M14 27q3 -2 6 0" , "#e6fbf8" , 1 , 'opacity="0.9"' )
          + art.line( "M-20 -20q7 -4 14 -1M8 33q6 -3 12 0" , "#c9a468" , 1.300 );
      },
      scenes: [
        [ [ "furnace" , -6 , -24 , 0.7 ] , [ "sandpile" , 24 , -27 , 0.8 ] , [ "barrel" , 38.5 , -6.5 , 0.8 ] , [ "bottles" , 25 , -0.5 , 0.7 ] ],
        [ [ "sandpile" , -14 , -28 , 0.8 ] , [ "furnace" , 16 , -23 , 0.7 ] , [ "bottles" , 37.5 , -4 , 0.7 ] , [ "barrel" , 24 , -1 , 0.8 ]  ],
      ],
    },
  },

  // Which corners the plaza of each commodity hex joins, as drawn.
  plazaCorners: { quarry: [ 2 , 3 , 4 , 5 ] , castle: [ 0 , 1 , 2 , 3 ] , palace: [ 0 , 1 , 2 , 3 ] , glassworks: [ 2 , 3 , 4 , 5 ] },
  // How many sixths of a turn clockwise the board turns a commodity hex's
  // drawing to put its X markers on the coast: joined is the corners its plaza
  // joins on the board. An open hex, with all six joined (T-12.7), stays as
  // drawn.
  turnsFor( kind , joined ) {
    const first = ( corners ) => [ 0 , 1 , 2 , 3 , 4 , 5 ].find( ( i ) => corners.includes( i ) && !corners.includes( ( i + 5 ) % 6 ) );
    const [ drawn , wanted ] = [ first( this.plazaCorners[ kind ] ) , first( joined ) ];
    return wanted === undefined ? 0 : ( wanted - drawn + 6 ) % 6;
  },

  // Art's terrain or one of these.
  kind( name ) { return this.terrain[ name ] || Art.terrain[ name ]; },
  scenes( name ) { return this.kind( name ).scenes.length; },

  // A sprite's hull where a scene puts it.
  hull( [ name , x , y , scale ] ) {
    return this.sprite( name ).hull.map( ( [ dx , dy ] ) => [ x + dx * scale , y + dy * scale ] );
  },

  // Like Art.tile, for these terrains and for Art's with a river. river is [
  // from , to ]: laid under the sprites, which give way to it.
  tile( name , scene , robbed , river ) {
    const kind = this.kind( name );
    const scenes = kind.scenes[ scene % kind.scenes.length ];
    const points = river ? this.samples( river[ 0 ] , river[ 1 ] ) : [];
    const wet = ( item ) => points.some( ( p ) => this.distanceToHull( p , this.hull( item ) ) < this.bankHalf + 1.5 );
    const shown = scenes.filter( ( item ) => !wet( item ) && ( !robbed || !this.underBandit( item ) ) );
    return `<g clip-path="url(#art-hex)">${kind.ground( Art )}`
      + ( river ? this.river( river[ 0 ] , river[ 1 ] ) : "" )
      + shown.slice().sort( ( a , b ) => a[ 2 ] - b[ 2 ] ).map( ( [ sprite , x , y , scale , tone ] ) => Art.at( x , y , scale , this.sprite( sprite ).draw( Art , tone ) ) ).join( "" )
      + ( robbed ? Art.rect( -60 , -62 , 120 , 124 , "#2f2438" , 'opacity="0.3"' ) : "" )
      + `</g>` + Art.line( Art.hexPath( 0.965 , 5 ) , "#fff1cb" , 2 )
      + ( river ? this.riverMouths( river[ 0 ] , river[ 1 ] ) : "" );
  },

  // Art.underRobber, for sprites of either file.
  underBandit( item ) {
    const box = Art.robberBox;
    const hull = this.hull( item );
    const xs = hull.map( ( [ x ] ) => x );
    const ys = hull.map( ( [ , y ] ) => y );
    return Math.min( ...xs ) < box.x + box.halfX && Math.max( ...xs ) > box.x - box.halfX
      && Math.min( ...ys ) < box.y + box.halfY && Math.max( ...ys ) > box.y - box.halfY;
  },

  // A tile of one of Art's terrains with a river through it.
  riverTile( name , scene , from , to , robbed ) { return this.tile( name , scene , robbed , [ from , to ] ); },

  // What the tiles refer to, like Art.defs: once inside the board's <svg>.
  defs() {
    let body = "";
    Object.entries( this.terrain ).forEach( ( [ name , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
      body += `<g id="art-${name}-${scene}">${this.tile( name , scene , false )}</g>`;
    } ) );
    const element = document.createElementNS( Art.ns , "defs" );
    element.innerHTML = body;
    return element;
  },

  // ---- plaza and fishing ground --------------------------------------------

  // The plaza of a commodity hex, plazaRadius across. paths lists the corners
  // (0 to 5) whose tracks run out to it; leave it out for the plaza alone.
  plaza( paths ) {
    const r = this.plazaRadius;
    // Cart tracks of packed earth: a worn band with two ruts and a few pebbles.
    const tracks = ( paths || [] ).map( ( corner ) => {
      const angle = ( -90 + 60 * corner ) * Math.PI / 180;
      const [ ux , uy ] = this.polar( angle , 1 );
      const at = ( d , o ) => `${( ux * d - uy * o ).toFixed( 2 )} ${( uy * d + ux * o ).toFixed( 2 )}`;
      let body = this.stroke( `M0 0L${at( 54 , 0 )}` , "#b9a070" , 6.400 , 'opacity="0.85" stroke-linecap="butt"' )
        + this.stroke( `M${at( 12 , -1.600 )}L${at( 54 , -1.600 )}M${at( 12 , 1.600 )}L${at( 54 , 1.600 )}` , "#8e7548" , 0.9 , 'opacity="0.7" stroke-linecap="butt"' );
      [ 18 , 27 , 35 , 44 , 50 ].forEach( ( d , k ) => { body += Art.circle( ( ux * d - uy * ( k % 2 ? 2.500 : -2.500 ) ).toFixed( 2 ) , ( uy * d + ux * ( k % 2 ? 2.500 : -2.500 ) ).toFixed( 2 ) , 0.6 , k % 2 ? "#e0cf9f" : "#8e7548" ); } );
      return body;
    } ).join( "" );
    let spokes = "";
    for ( let i = 0; i < 8; i++ ) {
      const [ x , y ] = this.polar( i * Math.PI / 4 + Math.PI / 8 , r - 2.200 );
      spokes += `M${( x * 0.42 ).toFixed( 2 )} ${( y * 0.42 ).toFixed( 2 )}L${x.toFixed( 2 )} ${y.toFixed( 2 )}`;
    }
    return tracks + Art.circle( 0.500 , 0.900 , r - 1.500 , Art.shadow , 'opacity="0.3"' )
      + Art.circle( 0 , 0 , r - 1.400 , "#d4c3a0" , 'stroke="#3f2d2a" stroke-width="1.200"' )
      + Art.circle( 0 , 0 , r - 4 , "#ebdcb8" )
      + Art.line( spokes , "#b59a6b" , 1 )
      + Art.circle( 0 , 0 , 5.500 , "#b59a6b" ) + Art.circle( 0 , 0 , 4.200 , "#f6ecd2" )
      + Art.circle( 0 , 0 , 1.800 , Art.red )
      + Art.path( "M-9 -8Q-6 -11.500 -2 -12.500" , "none" , 'stroke="#ffffff" stroke-width="1.100" stroke-linecap="round" opacity="0.55"' );
  },

  // A fishing ground (T-7.1) with its number, 4 to 10 but not 7. Anything that
  // is not a whole number from 0 up leaves the plaque blank.
  fishingGround( number ) {
    const shown = Number.isInteger( number ) && number >= 0 && number <= 99 ? number : null;
    const hot = shown === 6 || shown === 8;
    const fill = hot ? Art.red : Art.ink;
    const shoal = ( x , y , flip ) => `<g transform="translate(${x} ${y}) scale(${flip} 1)">`
      + Art.path( "M-5.500 0Q-1 -4.500 4.500 -0.800Q0.500 3.200 -5.500 0Z" , "#f7ead0" )
      + Art.path( "M4.200 -0.800L7.600 -3.400L7 1.600Z" , "#e7cfa6" ) + Art.circle( -2.800 , -0.600 , 0.7 , "#3f2d2a" ) + `</g>`;
    return Art.ellipse( 0.800 , 1.600 , 48.600 , 18.600 , Art.shadow , 'opacity="0.25"' )
      + Art.path( "M-49 0Q-46 -17 -24 -18.500Q0 -22 24 -18.500Q46 -17 49 0Q46 15 24 17Q0 20 -24 17Q-46 15 -49 0Z" , "#9ad8e6" , 'stroke="#fff4d6" stroke-width="1.600" stroke-linejoin="round"' )
      + Art.path( "M-40 0Q-37 -11.500 -20 -13Q0 -16 20 -13Q37 -11.500 40 0Q37 10 20 12Q0 15 -20 12Q-37 10 -40 0Z" , "#6cc0da" )
      + Art.line( "M-43 -9q4 -3 8 0t8 0M20 11q4 -3 8 0t8 0M-30 12q3 -2 6 0t6 0" , "#e6f7fb" , 1.200 , 'opacity="0.85"' )
      + shoal( -29 , -3 , 1 ) + shoal( -23 , 5 , 1 ) + shoal( 29 , -2 , -1 ) + shoal( 24 , 6 , -1 )
      + Art.circle( 0 , 0 , 13 , "#fff4d6" , `stroke="${hot ? "#d9907a" : "#c9a873"}" stroke-width="1.100"` )
      + ( shown === null ? "" : Art.number( shown , 0 , 0 , 11 , fill ) )
      + this.fishingPosts.map( ( [ x , y ] ) => Art.circle( x , y - 0.600 , 2.800 , "#8a5a3a" , 'stroke="#3f2d2a" stroke-width="1"' ) + Art.circle( x - 0.700 , y - 1.400 , 0.9 , "#e2b27c" ) ).join( "" );
  },

  // ---- edge pieces ---------------------------------------------------------

  // How far from its corner a bridge starts: as Art.roadStart, under the piece
  // that stands there.
  bridgeStart( along , half ) {
    return Art.roadStart( along , half );
  },

  // A bridge, length long: a plank deck that rises in the middle, with a rail
  // in the player's color down each side and a post at each end.
  bridge( length , color ) {
    const l = Math.max( 8 , Number( length ) || 0 ) / 2 - 0.8;
    const h0 = 4.200;
    const h1 = this.bridgeHalf - 0.8;
    const arch = ( top , bottom , sign ) => {
      const c = ( 2 * top - bottom );
      return `${-l} ${sign * bottom}Q0 ${sign * c} ${l} ${sign * bottom}`;
    };
    const deck = `M${arch( h1 , h0 , -1 )}V${h0}Q0 ${2 * h1 - h0} ${-l} ${h0}Z`;
    const rail = ( sign ) => {
      const inner = [ h1 - 3.200 , h0 - 3.200 ];
      return `M${-l} ${sign * h0}Q0 ${sign * ( 2 * h1 - h0 )} ${l} ${sign * h0}L${l} ${sign * inner[ 1 ]}Q0 ${sign * ( 2 * inner[ 0 ] - inner[ 1 ] )} ${-l} ${sign * inner[ 1 ]}Z`;
    };
    let planks = "";
    for ( let x = -l + 3.200; x < l - 2; x += 3.400 ) {
      const t = ( x + l ) / ( 2 * l );
      const top = h0 + 4 * t * ( 1 - t ) * ( h1 - h0 );
      planks += `M${x.toFixed( 2 )} ${( -top + 3.200 ).toFixed( 2 )}V${( top - 3.200 ).toFixed( 2 )}`;
    }
    const post = ( x , y ) => Art.rect( x - 1.700 , y - 1.700 , 3.400 , 3.400 , "none" , `rx="0.800" class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.8"` );
    return Art.path( deck , "#d4aa72" , Art.outline )
      + Art.line( planks , "#8a6440" , 0.8 , 'opacity="0.75"' )
      + Art.path( rail( -1 ) , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.9" stroke-linejoin="round"` )
      + Art.path( rail( 1 ) , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.9" stroke-linejoin="round"` )
      + Art.path( rail( 1 ) , "#000000" , 'opacity="0.24"' )
      + Art.line( `M${-l + 3} ${-h0 + 0.200}Q0 ${-( 2 * h1 - h0 ) + 0.600} ${l - 3} ${-h0 + 0.200}` , "#ffffff" , 0.8 , 'opacity="0.5"' )
      + post( -l + 1.700 , -3.800 ) + post( l - 1.700 , -3.800 ) + post( -l + 1.700 , 3.800 ) + post( l - 1.700 , 3.800 );
  },

  // A road with its middle broken away (the earthquake of T-4.3.1).
  damagedRoad( length , color ) {
    const h = Art.roadHalf - 0.6;
    const span = Math.max( 14 , Number( length ) || 0 );
    const left = -span / 2 + 0.6;
    const right = span / 2 - 0.6;
    const gap = Math.min( 3.200 , Math.max( 1.500 , span * 0.1 ) );
    const z = 2.400 * gap / 3.200;
    const mark = `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="1.200" stroke-linejoin="round"`;
    const g = gap;
    const half = ( s ) => [ [ s * g , -h ] , [ s * ( g - z ) , -2.800 ] , [ s * g , 0.400 ] , [ s * ( g - z * 0.92 ) , 3.200 ] , [ s * g , h ] ];
    const edge = ( s ) => half( s ).slice( 1 , 4 ).map( ( [ x , y ] ) => `L${x} ${y}` ).join( "" ) + `L${half( s )[ 4 ][ 0 ]} ${h}`;
    const pit = half( -1 ).concat( half( 1 ).reverse() ).map( ( [ x , y ] ) => `${x} ${y}` ).join( "L" );
    return Art.path( `M${pit}Z` , "#4a3326" )
      + Art.path( `M${left + 1.800} ${-h}H${-g}${edge( -1 )}H${left + 1.800}A1.800 1.800 0 0 1 ${left} ${h - 1.800}V${-h + 1.800}A1.800 1.800 0 0 1 ${left + 1.800} ${-h}Z` , "none" , mark )
      + Art.path( `M${right - 1.800} ${-h}H${g}${edge( 1 )}H${right - 1.800}A1.800 1.800 0 0 0 ${right} ${h - 1.800}V${-h + 1.800}A1.800 1.800 0 0 0 ${right - 1.800} ${-h}Z` , "none" , mark )
      + Art.rect( left + 0.800 , 1 , ( -g - left ) - 1.800 , h - 1.500 , "#000000" , 'rx="1" opacity="0.22"' )
      + Art.rect( g + 1 , 1 , ( right - g ) - 1.800 , h - 1.500 , "#000000" , 'rx="1" opacity="0.22"' )
      + Art.line( `M${left + 3} -1.700H${-g - z}M${g + z} -1.700H${right - 3}` , "#ffffff" , 1.100 , 'opacity="0.55"' )
      + Art.circle( -0.300 , 0.200 , 0.900 , "#8a8374" ) + Art.circle( 0.900 , -1.800 , 0.600 , "#a39b8a" ) + Art.circle( -0.800 , 2.300 , 0.600 , "#a39b8a" );
  },

  // An edge nothing may be built on (the X of T-11.1): a sign, closedHalf across.
  closed() {
    const r = this.closedHalf;
    return Art.circle( 0.500 , 0.900 , r - 1.200 , Art.shadow , 'opacity="0.3"' )
      + Art.circle( 0 , 0 , r - 1.600 , "#fff4d6" , 'stroke="#3f2d2a" stroke-width="1.200"' )
      + Art.circle( 0 , 0 , r - 3.200 , Art.red )
      + Art.line( "M-2.300 -2.300L2.300 2.300M2.300 -2.300L-2.300 2.300" , "#fff4d6" , 1.700 );
  },

  // The caravan: a covered wagon, front to +x, lying beside a road. Draw it,
  // then move it by caravanY along the edge's perpendicular.
  caravan() {
    const wheel = ( x ) => Art.circle( x , 2.400 , 2.600 , "#4a3b36" ) + Art.circle( x , 2.400 , 1.100 , "#e2b27c" );
    return Art.path( "M-6.300 1.800V-0.400Q-6.300 -4.200 -0.600 -4.200Q5.200 -4.200 5.200 -0.400V1.800Z" , "#fff4d6" , Art.outline )
      + Art.path( "M1.600 -4.100Q5.200 -3.800 5.200 -0.400V1.800H1.600Z" , "#d9c79e" )
      + Art.rect( -6.300 , 0.600 , 11.500 , 1.800 , "#9c6b3c" , 'stroke="#3f2d2a" stroke-width="0.8"' )
      + Art.line( "M5.200 1.600L6.200 2.200" , "#6b4632" , 1 )
      + wheel( -3.400 ) + wheel( 2.800 );
  },

  // A trade wagon (T-11.5) at level 1 to 5: more cover, better wheels, more gold
  // studs on the bed, and a pennant from level 4. Front to +x.
  tradeWagon( color , level ) {
    return Art.at( 0 , 3.300 , 1 , this.wagonBody( color , level ) );
  },

  wagonBody( color , level ) {
    const n = Math.min( 5 , Math.max( 1 , Math.round( Number( level ) || 1 ) ) );
    const seat = `class="seat-fill-${color}" ${Art.outline}`;
    const wr = n >= 3 ? 3.900 : 3.300;
    const wheel = ( x ) => Art.circle( x , 4.800 , wr , "#4a3b36" ) + Art.circle( x , 4.800 , wr - 1.400 , n >= 5 ? "#efb93f" : "#c9a06a" ) + Art.circle( x , 4.800 , 0.8 , "#4a3b36" );
    let body = Art.ellipse( 0 , 7.900 , 12 , 0.900 , Art.shadow , 'opacity="0.3"' );
    body += Art.line( "M9 2.600L12.500 4" , "#6b4632" , 1.600 );
    if ( n < 2 ) body += Art.line( "M-10 0L-12.500 -4" , "#6b4632" , 1.400 );
    body += Art.path( "M-10 -0.800H10V4.600H-10Z" , n >= 5 ? "#b9833f" : "#9c6b3c" , Art.outline );
    if ( n === 1 ) body += Art.rect( -7 , -4.800 , 6 , 4.200 , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.9"` ) + Art.rect( 0 , -3.400 , 4.600 , 2.800 , "#c9a06a" , 'stroke="#3f2d2a" stroke-width="0.9"' )
      + Art.rect( -10 , -0.800 , 20 , 1.800 , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.7"` )
      + Art.line( "M8.500 -0.800V-6.500" , "#6b4632" , 0.9 ) + Art.path( "M8.500 -6.500L12.500 -5.100L8.500 -3.700Z" , "none" , `class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="0.7" stroke-linejoin="round"` );
    if ( n === 2 ) body += Art.path( "M-9 -0.800V-3Q-9 -7 -4.500 -7.200Q0 -7 0 -3V-0.800Z" , "none" , seat ) + Art.rect( 2.500 , -4.200 , 5 , 3.400 , "#c9a06a" , 'stroke="#3f2d2a" stroke-width="0.9"' );
    if ( n >= 3 ) {
      const top = n >= 4 ? -10 : -9.200;
      body += Art.path( `M-9.500 -0.800V-4Q-9.500 ${top} -1 ${top}Q7.500 ${top} 7.500 -4V-0.800Z` , "none" , seat )
        + Art.path( `M0 ${top + 0.200}Q7.500 ${top} 7.500 -4V-0.800H3Q4 -6 0 ${top + 0.200}Z` , "#000000" , 'opacity="0.22"' )
        + Art.line( `M-6.500 -1.200Q-7 ${top + 3} -5.500 ${top + 1.500}` , "#ffffff" , 1 , 'opacity="0.5"' )
        + Art.line( "M-1 -1V-9M-5 -1V-8" , "#f5e8c8" , 0.8 , 'opacity="0.6"' );
    }
    if ( n >= 4 ) body += Art.line( "M-9 -9.500V-15" , "#6b4632" , 1 ) + Art.path( "M-9 -15L-3 -13.500L-9 -12Z" , "#efb93f" , 'stroke="#3f2d2a" stroke-width="0.7" stroke-linejoin="round"' );
    if ( n >= 5 ) body += Art.rect( -9.500 , -4.600 , 17 , 1.600 , "#efb93f" , 'stroke="#7e5a1a" stroke-width="0.5"' ) + Art.line( "M6.500 -9V-14" , "#6b4632" , 1 ) + Art.path( "M6.500 -14L12 -12.500L6.500 -11Z" , "#efb93f" , 'stroke="#3f2d2a" stroke-width="0.7" stroke-linejoin="round"' );
    for ( let i = 0; i < n; i++ ) body += Art.circle( -7 + i * 3.500 , 1.900 , 1 , "#ffd96b" , 'stroke="#7e5a1a" stroke-width="0.5"' );
    return body + wheel( -5.500 ) + wheel( 5.500 );
  },

  // A knight on an edge (T-10.4): standing, a shield in the player's color. An
  // active knight has its sword raised and a plume; a spent one is greyed with
  // its sword down.
  knight( color , active ) {
    const steel = active ? "#b9c6d4" : "#8d98a5";
    const dark = active ? "#7f90a8" : "#626b78";
    return Art.ellipse( 0 , 8.200 , 6.500 , 0.8 , Art.shadow , 'opacity="0.4"' )
      + Art.path( "M-3.400 3.200H-0.500V8H-3.400ZM0.500 3.200H3.400V8H0.500Z" , dark , 'stroke="#3f2d2a" stroke-width="0.8" stroke-linejoin="round"' )
      + ( active ? Art.line( "M5.600 -1.500V-8.800" , "#e8edf2" , 1.400 ) + Art.line( "M3.800 -3.100H7.400" , "#efb93f" , 1.200 ) : Art.line( "M5.600 2.500V8" , "#c3ccd6" , 1.400 ) + Art.line( "M3.800 2.800H7.400" , "#b08a2f" , 1.200 ) )
      + Art.path( "M-4.800 3.600V-2Q-4.800 -4.400 -2.400 -4.400H2.400Q4.800 -4.400 4.800 -2V3.600Z" , steel , Art.outline )
      + Art.path( "M1.500 -4.200H2.400Q4.800 -4.400 4.800 -2V3.600H1.500Z" , dark )
      + Art.path( "M-6.800 -2.800H-1.400V2.200Q-1.400 4.600 -4.100 5.800Q-6.800 4.600 -6.800 2.200Z" , "none" , `class="seat-fill-${color}" ${Art.outline}` )
      + Art.line( "M-5.500 -1.600V1.600" , "#ffffff" , 0.9 , 'opacity="0.5"' )
      + Art.circle( 0 , -6.200 , 3 , steel , Art.outline )
      + Art.path( "M-2.200 -6.800H2.200V-5.400H-2.200Z" , "#3a2c47" )
      + ( active ? Art.path( "M1.200 -8.900Q5.800 -9.600 5.900 -5.200Q3.400 -6.800 1.200 -8.900Z" , "#c0452f" , 'stroke="#3f2d2a" stroke-width="0.6"' ) : "" );
  },

  // A raider, on an edge or one of three on a coastal hex: fur, a horned helmet,
  // an axe, in dark colors that no player's color matches.
  barbarian() {
    return Art.at( 0 , 0.400 , 0.960 , this.raiderBody() );
  },

  raiderBody() {
    return Art.ellipse( 0 , 8.200 , 6.500 , 0.8 , Art.shadow , 'opacity="0.4"' )
      + Art.line( "M5.200 8V-4" , "#6b4632" , 1.300 )
      + Art.path( "M5.200 -2.500Q8.200 -4.200 7.800 -7.200Q6.400 -8.600 5.200 -8Z" , "#c3ccd6" , 'stroke="#3f2d2a" stroke-width="0.8" stroke-linejoin="round"' )
      + Art.path( "M-3.600 3.400H-0.500V8H-3.600ZM0.500 3.400H3.600V8H0.500Z" , "#4a3225" , 'stroke="#3f2d2a" stroke-width="0.8" stroke-linejoin="round"' )
      + Art.path( "M-5.200 4Q-6 -2.500 -3.200 -4.200H3.200Q6 -2.500 5.200 4Z" , "#7a5538" , Art.outline )
      + Art.path( "M2 -4.200H3.200Q6 -2.500 5.200 4H2Q3.500 -1 2 -4.200Z" , "#4f3624" )
      + Art.path( "M-5.200 -2L-3 -3.800L-1.500 -2L0 -3.800L1.500 -2L3 -3.800L5.200 -2" , "none" , 'stroke="#d9c79e" stroke-width="0.9" stroke-linejoin="round"' )
      + Art.path( "M-5.200 -1Q-6.800 0 -5.800 3.400Q-4.500 1 -3.800 0.800Z" , "#c98f63" , 'stroke="#3f2d2a" stroke-width="0.7" stroke-linejoin="round"' )
      + Art.path( "M-3.400 -6.800Q-3.400 -9.200 0 -9.200Q3.400 -9.200 3.400 -6.800L3.400 -5Q0 -3.500 -3.400 -5Z" , "#c98f63" , Art.outline )
      + Art.path( "M-3.600 -6.700Q-3.600 -9.800 0 -9.800Q3.600 -9.800 3.600 -6.700Z" , "#5b5f66" , 'stroke="#3f2d2a" stroke-width="0.9" stroke-linejoin="round"' )
      + Art.path( "M-3.600 -7.600Q-6.800 -8.200 -6.200 -8.800" , "none" , 'stroke="#efe3c3" stroke-width="1.500" stroke-linecap="round"' )
      + Art.path( "M3.600 -7.600Q6.800 -8.200 6.200 -8.800" , "none" , 'stroke="#efe3c3" stroke-width="1.500" stroke-linecap="round"' )
      + Art.line( "M-2 -5.200H-0.600M0.600 -5.200H2" , "#b5301f" , 1.100 ) + Art.line( "M-2 -3.800Q0 -2.800 2 -3.800" , "#b5301f" , 0.8 );
  },

  // Laid over a settlement or city a raider has taken: a black banner on a
  // pole with a red cross, and ash round its foot. conqueredHalf each way.
  conquered() {
    return Art.ellipse( 0 , 11.500 , 14 , 3.200 , "#2f2438" , 'opacity="0.45"' )
      + Art.path( "M-13.500 8Q-8 3 -3 8Q2 4 7 8Q12 5 13.500 9Q4 14 -13.500 8Z" , "#3a3038" , 'opacity="0.5"' )
      + Art.line( "M-3 12.500L2 -15" , "#6b4632" , 2 )
      + Art.path( "M2 -14.500L13.500 -11L10.200 -6.500L12.800 -2L1.200 -5.500Z" , "#2f2438" , Art.outline )
      + Art.line( "M4.600 -10.500L9.600 -5.800M9.800 -11.500L5 -5.400" , "#d9453a" , 1.500 )
      + Art.path( "M1.200 -15.800L2.800 -15.800L2.300 -14L0.700 -14.200Z" , "#c3ccd6" );
  },
};
