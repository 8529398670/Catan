// The game's pictures: terrain, number tokens, buildings, harbors, the bandit,
// dice, resources and development cards, all drawn here as SVG. Nothing else
// holds art, so another style is another version of this file (and the
// --board colors in style.css). js/board.js places these on the map and
// js/table.js uses the icons in the hand, the trades and the build guide.
//
// Everything is drawn round its own 0,0 and that point is its center, so a
// caller only moves it to where it goes. Sizes are board units: a hex corner
// is 60 from the hex's center.
//
// What may overlap is fixed by size. On a hex the number token has the middle
// (tokenRadius), each corner keeps a square free for a city (cityHalf), each
// side a strip for a road (roadHalf), and the bandit stands above the token
// (robberBox). Scenery is either background, which runs under all of those, or
// a sprite (a tree, a sheep), which keeps out of them: scripts/check_art.js
// proves it from each sprite's hull. Run it after moving or resizing anything.
//
// Colors are attributes, not inline styles, which the page's
// Content-Security-Policy refuses. A player's color is the seat-fill class.
const Art = {
  ns: "http://www.w3.org/2000/svg",

  tokenRadius: 16,
  settlementHalf: 12,
  cityHalf: 16,
  roadHalf: 4.5,
  // The space kept between two things that could touch.
  gap: 1.5,
  harborHalf: { x: 19 , y: 20 },
  // Where the bandit stands on a numbered hex: the middle of the space
  // between the token and a city on the top corner.
  robberBox: { x: 0 , y: -30.75 , halfX: 11 , halfY: 12.5 },

  ink: "#3f2d2a",
  red: "#b5301f",
  shadow: "#3b2350",

  // ---- drawing helpers -----------------------------------------------------

  path( d , fill , more ) { return `<path d="${d}" fill="${fill}"${more ? " " + more : ""}/>`; },
  line( d , stroke , width , more ) {
    return `<path d="${d}" fill="none" stroke="${stroke}" stroke-width="${width}" stroke-linecap="round" stroke-linejoin="round"${more ? " " + more : ""}/>`;
  },
  circle( x , y , r , fill , more ) { return `<circle cx="${x}" cy="${y}" r="${r}" fill="${fill}"${more ? " " + more : ""}/>`; },
  ellipse( x , y , rx , ry , fill , more ) { return `<ellipse cx="${x}" cy="${y}" rx="${rx}" ry="${ry}" fill="${fill}"${more ? " " + more : ""}/>`; },
  rect( x , y , w , h , fill , more ) { return `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}"${more ? " " + more : ""}/>`; },
  at( x , y , scale , body ) { return `<g transform="translate(${x} ${y}) scale(${scale})">${body}</g>`; },

  // Markup into a <g> (board) or an <svg> (page). It is only ever this file's
  // own drawing, never text from a person or the server.
  group( markup , attrs ) {
    const element = document.createElementNS( this.ns , "g" );
    Object.entries( attrs || {} ).forEach( ( [ name , value ] ) => element.setAttribute( name , String( value ) ) );
    element.innerHTML = markup;
    return element;
  },

  svg( markup , box , className ) {
    const element = document.createElementNS( this.ns , "svg" );
    element.setAttribute( "viewBox" , box );
    element.setAttribute( "class" , className );
    element.setAttribute( "aria-hidden" , "true" );
    element.setAttribute( "focusable" , "false" );
    element.innerHTML = markup;
    return element;
  },

  // ---- numerals ------------------------------------------------------------

  // Shapes rather than text: a font's own spacing moves a number off center by
  // a different amount on each device. Each is [ width , path ], 100 tall,
  // standing on y 0. Outlines of Fraunces SemiBold (The Fraunces Project
  // Authors, SIL Open Font License 1.1).
  glyphGap: 8,
  glyphs: {
    "0": [ 83 , "M42 -100Q55 -100 65 -94Q74 -88 79 -76Q83 -65 83 -49Q83 -33 78 -21Q73 -10 64 -4Q54 2 41 2Q28 2 19 -4Q10 -10 5 -21Q0 -33 0 -49Q0 -65 5 -76Q10 -87 20 -94Q29 -100 42 -100ZM61 -46Q61 -63 59 -73Q57 -84 52 -89Q48 -94 41 -94Q35 -94 31 -89Q27 -85 24 -75Q22 -66 22 -52Q22 -35 24 -24Q27 -14 31 -9Q36 -4 42 -4Q48 -4 53 -8Q57 -13 59 -22Q61 -31 61 -46Z" ],
    "1": [ 54 , "M5 -85H13Q15 -85 16 -84Q17 -83 17 -80V-13Q17 -11 16 -10Q15 -8 13 -8L4 -7Q0 -6 0 -3Q0 -2 1 -1Q2 0 4 0H51Q53 0 54 -1Q54 -2 54 -3Q54 -6 51 -7L43 -8Q41 -9 40 -10Q39 -11 39 -13V-96Q39 -100 35 -100Q34 -100 33 -100Q31 -99 30 -98Q26 -95 23 -94Q19 -93 14 -93H5Q3 -93 2 -92Q1 -91 1 -89Q1 -87 2 -86Q3 -85 5 -85Z" ],
    "2": [ 76 , "M11 -18 7 -21 24 -34Q33 -40 38 -45Q43 -51 46 -57Q49 -64 49 -72Q49 -80 47 -85Q45 -90 42 -92Q39 -94 35 -94Q29 -94 26 -90Q23 -86 23 -80V-73Q23 -68 20 -65Q17 -62 12 -62Q8 -62 5 -65Q2 -68 2 -74Q2 -81 6 -86Q10 -92 18 -96Q26 -100 37 -100Q49 -100 56 -96Q64 -93 67 -86Q71 -80 71 -72Q71 -66 68 -59Q64 -53 57 -47Q49 -41 36 -34ZM0 -9Q0 -16 5 -21Q11 -25 21 -25Q26 -25 30 -24Q35 -23 39 -21Q44 -20 48 -19Q53 -17 57 -17Q62 -17 65 -19Q68 -22 70 -26Q71 -27 72 -28Q73 -29 74 -28Q75 -28 76 -27Q77 -26 76 -24Q75 -14 73 -9Q70 -3 65 0Q61 2 55 2Q50 2 46 1Q42 -1 39 -4Q36 -7 33 -12Q31 -15 29 -16Q27 -18 25 -18Q23 -18 22 -16Q20 -14 20 -9Q20 -5 18 -3Q17 0 15 1Q12 2 9 2Q5 2 3 -1Q0 -4 0 -9Z" ],
    "3": [ 70 , "M30 -51 28 -53Q29 -53 30 -54Q32 -54 33 -54Q35 -54 36 -54Q46 -54 54 -51Q61 -48 65 -42Q69 -36 69 -28Q69 -19 65 -12Q60 -5 52 -2Q44 2 33 2Q22 2 15 -1Q7 -4 4 -9Q0 -13 0 -20Q0 -25 3 -28Q6 -31 11 -31Q16 -31 18 -29Q20 -26 20 -21V-15Q20 -10 24 -6Q27 -3 33 -3Q37 -3 41 -6Q44 -8 46 -13Q48 -17 48 -25Q48 -36 44 -41Q39 -47 30 -47H25Q23 -47 22 -48Q21 -49 21 -50Q21 -51 22 -53Q22 -54 24 -55L56 -87L56 -81H18Q15 -81 14 -80Q13 -79 12 -77L10 -70Q10 -69 9 -68Q8 -67 6 -67Q5 -67 4 -68Q2 -69 3 -71L5 -93Q5 -95 7 -96Q8 -98 11 -98H65Q67 -98 69 -97Q70 -96 70 -94Q70 -93 69 -92Q68 -91 65 -88Z" ],
    "4": [ 79 , "M43 -48Q43 -50 44 -51Q44 -52 45 -53L58 -65Q59 -66 60 -66Q61 -67 62 -67Q63 -67 63 -66Q64 -66 64 -64L64 -13Q64 -11 65 -10Q66 -8 68 -8L74 -7Q75 -6 76 -5Q77 -5 77 -3Q77 -2 76 -1Q75 0 73 0H34Q29 0 29 -3Q29 -6 33 -7L39 -8Q41 -8 42 -9Q43 -11 43 -13ZM32 -65Q34 -68 36 -70Q37 -72 37 -75Q37 -77 36 -78Q35 -80 35 -82Q34 -83 33 -85Q32 -87 32 -90Q32 -93 34 -96Q35 -98 38 -100Q42 -101 46 -101Q52 -101 55 -98Q59 -95 59 -90Q59 -87 58 -84Q57 -82 55 -78Q52 -75 47 -70L7 -28L6 -31H75Q77 -31 78 -31Q79 -30 79 -28Q79 -25 75 -25H5Q2 -25 1 -26Q0 -27 0 -29Q0 -30 1 -31Q1 -32 3 -34Z" ],
    "5": [ 69 , "M0 -20Q0 -25 3 -28Q6 -31 11 -31Q16 -31 18 -28Q20 -26 20 -21V-13Q20 -9 24 -6Q27 -3 33 -3Q40 -3 44 -9Q48 -15 48 -27Q48 -40 43 -46Q39 -52 31 -52Q28 -52 25 -51Q22 -50 19 -48Q17 -46 14 -43Q13 -41 11 -41Q10 -40 9 -40Q7 -40 6 -41Q5 -42 5 -44V-94Q5 -96 6 -98Q8 -99 11 -99Q12 -99 14 -99Q16 -98 19 -97Q22 -96 26 -95Q29 -94 34 -93Q38 -92 43 -92Q50 -92 55 -94Q60 -96 62 -99Q64 -100 65 -101Q66 -101 67 -101Q68 -100 68 -100Q69 -99 68 -97Q67 -89 63 -84Q60 -79 54 -77Q47 -75 39 -75Q33 -75 28 -76Q22 -77 17 -78Q12 -80 8 -82L13 -88V-46L10 -46Q13 -50 17 -53Q21 -56 26 -57Q31 -59 37 -59Q46 -59 54 -55Q61 -51 65 -45Q69 -38 69 -29Q69 -20 64 -12Q60 -5 51 -2Q43 2 32 2Q22 2 14 -1Q7 -4 4 -9Q0 -14 0 -20Z" ],
    "6": [ 76 , "M44 -100Q53 -100 60 -97Q66 -94 70 -89Q73 -85 73 -79Q73 -74 70 -71Q68 -68 63 -68Q57 -68 55 -71Q52 -73 52 -78V-84Q52 -89 50 -91Q47 -94 42 -94Q38 -94 34 -91Q30 -89 27 -83Q25 -77 23 -68Q21 -58 21 -45Q21 -29 24 -20Q26 -11 30 -7Q35 -4 40 -4Q47 -4 51 -10Q56 -16 56 -28Q56 -39 51 -45Q46 -51 38 -51Q34 -51 30 -49Q26 -47 23 -43Q20 -39 20 -34L16 -36Q16 -42 20 -47Q24 -53 31 -56Q38 -59 46 -59Q55 -59 62 -56Q69 -52 73 -46Q76 -39 76 -30Q76 -21 72 -13Q67 -6 59 -2Q51 2 40 2Q27 2 18 -3Q9 -9 5 -20Q0 -31 0 -46Q0 -63 5 -75Q11 -87 21 -94Q31 -100 44 -100Z" ],
    "7": [ 70 , "M54 -81 58 -79H15Q13 -79 12 -79Q11 -78 10 -75L8 -67Q8 -66 7 -65Q5 -64 4 -64Q2 -64 1 -65Q0 -66 0 -68L2 -93Q2 -95 4 -96Q5 -98 8 -98H64Q67 -98 69 -96Q70 -95 70 -93Q70 -92 69 -90Q69 -89 66 -86L49 -61Q45 -55 42 -51Q39 -46 37 -43Q35 -40 35 -37Q34 -34 34 -32Q34 -28 36 -26Q37 -23 39 -21Q40 -19 42 -16Q43 -14 43 -10Q43 -5 39 -1Q36 2 29 2Q23 2 19 -2Q14 -6 14 -15Q14 -20 16 -26Q18 -31 22 -38Q26 -45 34 -54Z" ],
    "8": [ 74 , "M34 2Q23 2 15 -1Q7 -4 4 -9Q0 -15 0 -22Q0 -27 3 -32Q6 -36 13 -40Q19 -43 30 -44L30 -43Q25 -40 23 -34Q21 -29 21 -23Q21 -14 25 -8Q29 -3 37 -3Q44 -3 48 -7Q52 -11 52 -19Q52 -24 50 -28Q48 -31 43 -35Q38 -38 30 -40Q14 -45 7 -52Q0 -60 0 -70Q0 -78 5 -85Q9 -91 18 -96Q26 -100 39 -100Q50 -100 58 -96Q65 -93 69 -87Q74 -81 74 -73Q74 -67 70 -61Q67 -56 60 -52Q53 -48 43 -47L41 -49Q44 -51 47 -55Q50 -58 52 -63Q53 -68 53 -73Q53 -80 51 -85Q49 -89 45 -92Q42 -94 36 -94Q31 -94 28 -92Q24 -90 22 -86Q21 -82 21 -77Q21 -71 23 -67Q25 -62 30 -58Q35 -54 45 -51Q60 -47 67 -40Q74 -33 74 -25Q74 -17 69 -11Q64 -5 55 -1Q47 2 34 2Z" ],
    "9": [ 76 , "M32 2Q23 2 16 -1Q10 -4 6 -8Q3 -13 3 -18Q3 -24 6 -27Q8 -30 13 -30Q18 -30 21 -27Q24 -24 24 -19V-14Q24 -9 27 -6Q29 -4 35 -4Q40 -4 45 -9Q49 -13 52 -24Q55 -35 55 -53Q55 -69 52 -77Q50 -86 46 -90Q42 -94 37 -94Q29 -94 25 -88Q21 -82 21 -70Q21 -59 25 -53Q30 -48 38 -48Q43 -48 47 -50Q51 -52 53 -56Q56 -59 56 -64L60 -63Q60 -57 56 -51Q52 -46 45 -43Q38 -40 30 -40Q21 -40 14 -43Q7 -46 4 -53Q0 -59 0 -68Q0 -77 5 -84Q9 -92 17 -96Q25 -100 37 -100Q49 -100 58 -94Q67 -88 72 -78Q76 -67 76 -52Q76 -35 71 -22Q65 -10 56 -4Q46 2 32 2Z" ],
    ":": [ 25 , "M12 2Q9 2 6 0Q3 -2 2 -5Q0 -8 0 -11Q0 -15 2 -17Q3 -20 6 -22Q9 -24 12 -24Q16 -24 19 -22Q21 -20 23 -17Q25 -15 25 -11Q25 -8 23 -5Q21 -2 19 0Q16 2 12 2ZM12 -40Q9 -40 6 -42Q3 -44 2 -47Q0 -50 0 -53Q0 -56 2 -59Q3 -62 6 -64Q9 -66 12 -66Q16 -66 19 -64Q21 -62 23 -59Q25 -56 25 -53Q25 -50 23 -47Q21 -44 19 -42Q16 -40 12 -40Z" ],
  },

  numberWidth( text , height ) {
    const list = [ ...String( text ) ];
    return ( list.reduce( ( sum , ch ) => sum + this.glyphs[ ch ][ 0 ] , 0 ) + this.glyphGap * ( list.length - 1 ) ) * height / 100;
  },

  // text (digits and colons) centered on x, y.
  number( text , x , y , height , fill ) {
    const scale = height / 100;
    let left = x - this.numberWidth( text , height ) / 2;
    return [ ...String( text ) ].map( ( ch ) => {
      const [ width , d ] = this.glyphs[ ch ];
      const glyph = `<path transform="translate(${left.toFixed( 2 )} ${( y + height / 2 ).toFixed( 2 )}) scale(${scale})" d="${d}" fill="${fill}"/>`;
      left += ( width + this.glyphGap ) * scale;
      return glyph;
    } ).join( "" );
  },

  // ---- the number token ----------------------------------------------------

  // The number and its dots are one block, centered in the disc.
  token( number ) {
    const hot = number === 6 || number === 8;
    const fill = hot ? this.red : this.ink;
    const pips = 6 - Math.abs( 7 - number );
    const height = 12.2;
    const pip = 1.35;
    const space = 2.8;
    const top = -( height + space + pip * 2 ) / 2;
    let body = this.circle( 0.6 , 1.2 , this.tokenRadius , this.shadow , 'opacity="0.28"' )
      + this.circle( 0 , 0 , this.tokenRadius , "#fff4d6" , `stroke="${hot ? "#d9907a" : "#c9a873"}" stroke-width="1.1"` )
      + this.number( number , 0 , top + height / 2 , height , fill );
    for ( let i = 0; i < pips; i++ ) body += this.circle( ( ( i - ( pips - 1 ) / 2 ) * 3.9 ).toFixed( 2 ) , ( -top - pip ).toFixed( 2 ) , pip , fill );
    return body;
  },

  // ---- terrain -------------------------------------------------------------

  // Sprites: hull is the outline that has to stay clear of the pieces, draw
  // the picture. Light comes from the upper left.
  sprites: {
    pine: {
      hull: [ [ -2 , 2 ] , [ -10 , -2 ] , [ 0 , -28 ] , [ 10 , -2 ] , [ 2 , 2 ] ],
      draw( art , tone ) {
        const [ light , dark ] = tone === 1 ? [ "#4c8a5a" , "#35704d" ] : [ "#2f7050" , "#1f5642" ];
        return art.rect( -1.5 , -3 , 3 , 5 , "#6b4a2f" ) + [ 0 , 1 , 2 ].map( ( i ) => {
          const w = 10 - i * 2.4;
          const y = -2 - i * 6.5;
          return art.path( `M0 ${y - 13}Q${w * 0.35} ${y - 5} ${w} ${y}Q0 ${y + 3.5} ${-w} ${y}Q${-w * 0.35} ${y - 5} 0 ${y - 13}Z` , light )
            + art.path( `M0 ${y - 13}Q${w * 0.35} ${y - 5} ${w} ${y}Q${w * 0.5} ${y + 2} 1 ${y + 1.8}Q3 ${y - 5} 0 ${y - 13}Z` , dark );
        } ).join( "" );
      },
    },
    oak: {
      hull: [ [ -10.5 , -12 ] , [ -5 , -21 ] , [ 5 , -21 ] , [ 10.5 , -12 ] , [ 9 , -3 ] , [ 2 , 3 ] , [ -2 , 3 ] , [ -9 , -3 ] ],
      draw( art ) {
        return art.rect( -1.5 , -5 , 3 , 8 , "#6b4a2f" )
          + art.path( "M-7.500 -3.500A5.500 5.500 0 0 1 -8 -13A7 7 0 0 1 0 -20.500A7 7 0 0 1 8 -13A5.500 5.500 0 0 1 7.500 -3.500Q0 -0.500 -7.500 -3.500Z" , "#7fb04f" )
          + art.path( "M5.500 -17.500A7 7 0 0 1 8 -13A5.500 5.500 0 0 1 7.500 -3.500Q0 -0.500 -7.500 -3.500Q6 -4 5.500 -17.500Z" , "#5c9142" )
          + art.line( "M-5 -13Q-4 -16.500 -1 -17.500" , "#a9cf74" , 1.5 );
      },
    },
    bush: {
      hull: [ [ -8 , 1 ] , [ -7 , -5 ] , [ 0 , -8 ] , [ 7 , -5 ] , [ 8 , 1 ] ],
      draw( art ) {
        return art.path( "M-7 1A3.500 3.500 0 0 1 -5 -4.500A5 5 0 0 1 4 -5.500A4 4 0 0 1 7 1Z" , "#7fb04f" )
          + art.path( "M4 -5.500A4 4 0 0 1 7 1H-2Q4 -0.500 4 -5.500Z" , "#5c9142" );
      },
    },
    sheep: {
      hull: [ [ -13.5 , -3 ] , [ -10 , -8.5 ] , [ 0 , -10.1 ] , [ 9 , -6 ] , [ 11 , 0 ] , [ 9 , 9 ] , [ -9 , 9 ] ],
      draw( art ) {
        return art.ellipse( 0 , 7 , 10 , 2 , "#4d7a35" , 'opacity="0.45"' )
          + art.rect( -5 , 2 , 2 , 5 , "#4a3b36" ) + art.rect( 4 , 2 , 2 , 5 , "#4a3b36" )
          + art.path( "M-8 2a4.500 4.500 0 0 1 0 -8a5 5 0 0 1 8 -3a5 5 0 0 1 8 3a4.500 4.500 0 0 1 0 8a6 4 0 0 1 -8 1a6 4 0 0 1 -8 -1Z" , "#fffaf0" )
          + art.path( "M-8 2a6 4 0 0 0 8 1a6 4 0 0 0 8 -1a4.500 4.500 0 0 0 2.500 -4q-8 5 -18 2Z" , "#d9d2cf" )
          + art.ellipse( -9.8 , -3.8 , 3.4 , 4 , "#4a3b36" );
      },
    },
    lamb: {
      hull: [ [ -11 , 0 ] , [ -9 , -6 ] , [ 0 , -10.1 ] , [ 10 , -8.5 ] , [ 13.5 , -3 ] , [ 9 , 9 ] , [ -9 , 9 ] ],
      draw( art ) {
        return art.ellipse( 0 , 7 , 10 , 2 , "#4d7a35" , 'opacity="0.45"' )
          + art.rect( -6 , 2 , 2 , 5 , "#4a3b36" ) + art.rect( 3 , 2 , 2 , 5 , "#4a3b36" )
          + art.path( "M-8 2a4.500 4.500 0 0 1 0 -8a5 5 0 0 1 8 -3a5 5 0 0 1 8 3a4.500 4.500 0 0 1 0 8a6 4 0 0 1 -8 1a6 4 0 0 1 -8 -1Z" , "#fffaf0" )
          + art.path( "M-8 2a6 4 0 0 0 8 1a6 4 0 0 0 8 -1a4.500 4.500 0 0 0 2.500 -4q-8 5 -18 2Z" , "#d9d2cf" )
          + art.ellipse( 9.8 , -3.8 , 3.4 , 4 , "#4a3b36" );
      },
    },
    fence: {
      hull: [ [ -11 , -6 ] , [ 11 , -6 ] , [ 11 , 6 ] , [ -11 , 6 ] ],
      draw( art ) { return art.line( "M-8 -5V5M0 -5V5M8 -5V5M-10 -2H10M-10 2H10" , "#8a6440" , 1.8 ); },
    },
    sheaf: {
      hull: [ [ -9 , 13 ] , [ -10 , -13 ] , [ 0 , -16.5 ] , [ 10 , -13 ] , [ 9 , 13 ] ],
      draw( art ) {
        return art.ellipse( 0 , 10 , 9 , 2.4 , "#a56b1c" , 'opacity="0.5"' )
          + art.path( "M-7 10Q-2 0 -10 -13Q0 -19 10 -13Q2 0 7 10Z" , "#ffd96b" )
          + art.path( "M2 -15.900Q7 -15.500 10 -13Q2 0 7 10H1Q-1 -2 2 -15.900Z" , "#e0a334" )
          + art.line( "M-5.500 -12L-2 -2M0 -14.500V-3" , "#e0a334" , 1 )
          + art.line( "M-3.800 0Q0 2 3.800 0" , "#a8432f" , 2.6 );
      },
    },
    kiln: {
      hull: [ [ -10 , 6 ] , [ -10 , -9 ] , [ 2 , -21 ] , [ 8 , -21 ] , [ 10 , -8 ] , [ 10 , 6 ] ],
      draw( art ) {
        return art.rect( 3 , -20 , 5 , 10 , "#9c3d29" ) + art.rect( 2.3 , -20.5 , 6.4 , 2.2 , "#7e2f20" )
          + art.path( "M-10 6V-8Q0 -18 10 -8V6Z" , "#b5482f" )
          + art.path( "M3 -12.800Q7 -11.500 10 -8V6H3Z" , "#8c3424" )
          + art.path( "M-4 6V-1a4 4 0 0 1 8 0V6Z" , "#3f1d18" ) + art.circle( 0 , 2.8 , 2.2 , "#ffc65a" )
          + art.line( "M-8 -6Q-4 -10.500 0 -11.500" , "#d8704c" , 1.3 );
      },
    },
    bricks: {
      hull: [ [ -11 , 5 ] , [ -11 , -1 ] , [ -5.5 , -7.4 ] , [ 5.5 , -7.4 ] , [ 11 , -1 ] , [ 11 , 5 ] ],
      draw( art ) {
        const edge = 'stroke="#7e2f20" stroke-width="0.8" stroke-linejoin="round"';
        return art.rect( -10.4 , -1 , 10.2 , 5.4 , "#f2b183" , edge ) + art.rect( 0.2 , -1 , 10.2 , 5.4 , "#e99d6c" , edge )
          + art.rect( -5.1 , -6.7 , 10.2 , 5.4 , "#f8c79d" , edge )
          + art.path( "M-10 2.600h9.400v1.400h-9.400ZM0.600 2.600h9.400v1.400h-9.400ZM-4.700 -3.100h9.400v1.400h-9.400Z" , "#a94e33" , 'opacity="0.6"' );
      },
    },
    nuggets: {
      hull: [ [ -11 , 5 ] , [ -10 , -3 ] , [ -3 , -8 ] , [ 4 , -8 ] , [ 10 , -3 ] , [ 11 , 5 ] ],
      draw( art ) {
        const edge = 'stroke="#8f5f16" stroke-width="0.9" stroke-linejoin="round"';
        return art.ellipse( 0 , 4.2 , 10 , 1.2 , "#8f5f16" , 'opacity="0.45"' )
          + art.path( "M-5 -1L-3 -6.500L2 -7.500L6 -4L5 1L-3 2Z" , "#ffd75e" , edge )
          + art.path( "M-10.400 4L-9.500 -1.500L-4 -3L0 0.500L-1 4Z" , "#ffca45" , edge )
          + art.path( "M-0.500 4L0 -0.500L5 -2.500L9.500 -0.500L10.400 4Z" , "#eeb02e" , edge )
          + art.line( "M-8 0L-5.500 -1.200M-1.800 -4.700L1.500 -5.600M2 0.800L4.800 -0.400" , "#fff6cf" , 1.3 );
      },
    },
    boulder: {
      hull: [ [ -9 , 5 ] , [ -8 , -2 ] , [ -2 , -7 ] , [ 5 , -5 ] , [ 9 , 1 ] , [ 9 , 5 ] ],
      draw( art ) {
        return art.path( "M-9 5L-7.500 -2L-2 -7L5 -5L9 1V5Z" , "#b9c6d4" ) + art.path( "M-2 -7L5 -5L9 1V5H0L2 -1Z" , "#7f90a8" );
      },
    },
    cactus: {
      hull: [ [ -11 , -10 ] , [ -3 , -17 ] , [ 3 , -17 ] , [ 11 , -13 ] , [ 11 , -4 ] , [ 6 , 9.2 ] , [ -6 , 9.2 ] , [ -11 , -2 ] ],
      draw( art ) {
        return art.ellipse( 0 , 7.8 , 6 , 1.4 , "#a97b45" , 'opacity="0.5"' )
          + art.line( "M0 6V-14M0 -1H-8V-8M0 -4H8V-11" , "#6c9a5f" , 5 )
          + art.line( "M1.300 6V-13.500M9.300 -4V-10.500" , "#4b7b4c" , 2.2 );
      },
    },
    palm: {
      hull: [ [ -12 , -13 ] , [ 0 , -20 ] , [ 12 , -13 ] , [ 12 , -7 ] , [ 5 , 3 ] , [ -5 , 3 ] , [ -12 , -7 ] ],
      draw( art ) {
        return art.ellipse( 0 , 1.5 , 5 , 1.3 , "#a97b45" , 'opacity="0.5"' )
          + art.line( "M0 1Q2 -6 0 -14" , "#8a5f3a" , 2.4 )
          + art.path( "M0 -14Q-6 -20 -11.500 -14Q-5 -16 0 -14ZM0 -14Q-9 -14 -10.500 -7Q-6 -12 0 -14ZM0 -14Q-1 -19.500 4 -19.500Q2 -17 0 -14Z" , "#7fa85a" )
          + art.path( "M0 -14Q6 -20 11.500 -14Q5 -16 0 -14ZM0 -14Q9 -14 10.500 -7Q6 -12 0 -14Z" , "#5c8a4c" );
      },
    },
  },

  // One background per terrain, then three arrangements of sprites, dealt
  // out in turn so neighbors of one terrain differ: [ sprite , x , y , scale ,
  // tone ].
  terrain: {
    forest: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#8fb573" )
          + art.path( "M-60 -22Q-20 -42 12 -26T60 -30V62H-60Z" , "#7ba765" )
          + art.path( "M-60 6Q-20 -10 20 4T60 0V62H-60Z" , "#669653" )
          + art.path( "M-60 32Q0 20 60 32V62H-60Z" , "#568a4d" );
      },
      scenes: [
        [ [ "pine" , -24 , -17 , 0.72 , 1 ] , [ "pine" , 24 , -17 , 0.72 , 1 ] , [ "pine" , -12 , -20 , 0.82 ] , [ "pine" , 12 , -20 , 0.82 ] , [ "pine" , 0 , -21 , 0.8 , 1 ] ,
          [ "oak" , -32 , 9 , 0.9 ] , [ "oak" , 32 , 9 , 0.9 ] , [ "pine" , -20 , 36 , 0.72 ] , [ "pine" , 20 , 36 , 0.72 ] , [ "oak" , 0 , 40 , 0.85 ] ],
        [ [ "oak" , -21 , -19 , 0.85 ] , [ "pine" , -7 , -20 , 0.82 ] , [ "pine" , 7 , -20 , 0.74 , 1 ] , [ "oak" , 21 , -19 , 0.85 ] ,
          [ "pine" , -32 , 11 , 0.8 ] , [ "pine" , 32 , 11 , 0.8 ] , [ "oak" , -17 , 37 , 0.75 ] , [ "pine" , 0 , 41 , 0.76 ] , [ "oak" , 17 , 37 , 0.75 ] ],
        [ [ "pine" , -23 , -17 , 0.76 ] , [ "oak" , -9 , -20 , 0.92 ] , [ "pine" , 9 , -20 , 0.84 ] , [ "pine" , 23 , -17 , 0.72 , 1 ] ,
          [ "pine" , -36 , 10 , 0.6 , 1 ] , [ "pine" , -27 , 12 , 0.68 ] , [ "oak" , 32 , 9 , 0.9 ] , [ "oak" , -12 , 39 , 0.8 ] , [ "pine" , 6 , 40 , 0.72 ] , [ "pine" , 19 , 36 , 0.66 , 1 ] ],
      ],
    },
    hills: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#f0b27a" )
          + art.path( "M-60 -14Q-38 -44 -14 -20Q6 -48 30 -22Q46 -34 60 -18V62H-60Z" , "#dd8450" )
          + art.path( "M-14 -20Q6 -48 30 -22Q22 -12 22 4H-2Q2 -14 -14 -20Z" , "#cf7445" )
          + art.path( "M-60 10Q-30 -16 0 6Q28 -14 60 8V62H-60Z" , "#c4623c" )
          + art.path( "M0 6Q28 -14 60 8V62H20Q26 18 0 6Z" , "#b25636" )
          + art.line( "M-47 6Q-34 -4 -20 3M22 2Q34 -4 47 5" , "#e99a63" , 1.6 )
          + art.path( "M-60 40Q0 24 60 38V62H-60Z" , "#9c472f" );
      },
      scenes: [
        [ [ "kiln" , 0 , -24 , 0.9 ] , [ "bricks" , -31 , 4 , 0.9 ] , [ "bricks" , 0 , 33 , 1 ] , [ "bush" , 32 , 5 , 0.9 ] , [ "bush" , -20 , 33 , 0.8 ] ],
        [ [ "bricks" , 0 , -25 , 1.05 ] , [ "kiln" , 32 , 5 , 0.84 ] , [ "bush" , -32 , 5 , 1 ] , [ "bush" , 17 , 35 , 0.85 ] , [ "bricks" , -10 , 34 , 0.85 ] ],
        [ [ "kiln" , 0 , -24 , 0.9 ] , [ "bush" , -20 , -20 , 0.9 ] , [ "bricks" , 31 , 4 , 0.9 ] , [ "bush" , -32 , 5 , 0.9 ] , [ "bush" , 0 , 37 , 0.95 ] , [ "bricks" , 18 , 31 , 0.7 ] ],
      ],
    },
    pasture: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#cfe39a" )
          + art.path( "M-60 -20Q-26 -46 4 -24T60 -30V62H-60Z" , "#aed172" )
          + art.path( "M-60 2Q-20 -16 16 2T60 -4V62H-60Z" , "#93bf58" )
          + art.path( "M-60 32Q10 18 60 30V62H-60Z" , "#7aab4a" )
          + [ [ -28 , -20 ] , [ 25 , -32 ] , [ -42 , 12 ] , [ 22 , 24 ] , [ 42 , -12 ] ].map( ( [ x , y ] ) => art.circle( x , y , 1.3 , "#fff7d6" ) ).join( "" )
          + [ [ -22 , 22 ] , [ 30 , -14 ] , [ -42 , -12 ] , [ 28 , 34 ] ].map( ( [ x , y ] ) => art.circle( x , y , 1.3 , "#f0879b" ) ).join( "" );
      },
      scenes: [
        [ [ "sheep" , 0 , -30 , 0.95 ] , [ "lamb" , -32 , 0 , 0.92 ] , [ "oak" , 32 , 9 , 0.92 ] , [ "fence" , -10 , 31 , 0.9 ] , [ "sheep" , 15 , 31 , 0.8 ] ],
        [ [ "oak" , -19 , -20 , 0.82 ] , [ "lamb" , 5 , -29 , 0.95 ] , [ "sheep" , 32 , 0 , 0.92 ] , [ "fence" , -32 , 1 , 0.95 ] , [ "lamb" , 0 , 32 , 0.98 ] ],
        [ [ "fence" , 0 , -30 , 1 ] , [ "sheep" , -32 , 0 , 0.92 ] , [ "lamb" , 32 , 0 , 0.92 ] , [ "sheep" , -11 , 31 , 0.88 ] , [ "bush" , 15 , 34 , 0.9 ] ],
      ],
    },
    fields: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#fbe3a0" )
          + art.path( "M-60 -26Q0 -44 60 -28V62H-60Z" , "#f3c95a" )
          + art.path( "M-60 -8Q0 -24 60 -10V62H-60Z" , "#eebb48" )
          + art.path( "M-60 20Q0 8 60 18V62H-60Z" , "#dfa436" )
          + [ -5 , -3.4 , -1.8 , 0 , 1.8 , 3.4 , 5 ].map( ( i ) => art.line( `M${i * 5} -34Q${i * 8} -6 ${i * 15} 56` , "#c98722" , 1.2 , 'opacity="0.5"' ) ).join( "" );
      },
      scenes: [
        [ [ "sheaf" , 0 , -30.5 , 0.78 ] , [ "sheaf" , -21 , -25 , 0.62 ] , [ "sheaf" , 21 , -25 , 0.62 ] , [ "sheaf" , -32 , 1 , 0.8 ] , [ "sheaf" , 32 , 1 , 0.8 ] , [ "sheaf" , -12 , 30.5 , 0.72 ] , [ "sheaf" , 12 , 30.5 , 0.72 ] ],
        [ [ "sheaf" , -11 , -29.5 , 0.74 ] , [ "sheaf" , 11 , -29.5 , 0.74 ] , [ "sheaf" , -32 , 1 , 0.8 ] , [ "sheaf" , 32 , 1 , 0.8 ] , [ "sheaf" , 0 , 32 , 0.8 ] , [ "sheaf" , -19 , 27 , 0.55 ] , [ "sheaf" , 19 , 27 , 0.55 ] ],
        [ [ "sheaf" , 0 , -30.5 , 0.78 ] , [ "sheaf" , 19 , -26 , 0.64 ] , [ "sheaf" , -32 , 1 , 0.8 ] , [ "fence" , 32 , 1 , 0.95 ] , [ "sheaf" , -14 , 29.5 , 0.72 ] , [ "sheaf" , 4 , 31.5 , 0.78 ] , [ "sheaf" , 21 , 27 , 0.56 ] ],
      ],
    },
    mountains: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#d5e0e7" )
          + art.path( "M-60 -6L-38 -28L-24 -14L-2 -32L22 -12L40 -30L60 -8V62H-60Z" , "#b3c1cf" )
          + art.path( "M-60 22L-34 -14L-20 -2L0 -43L22 -4L36 -18L60 18V62H-60Z" , "#8c9cb2" )
          + art.path( "M0 -43L22 -4L14 30H-4Q8 0 0 -43ZM36 -18L60 18V40H40Q44 8 36 -18Z" , "#687894" )
          + art.path( "M0 -43L11.500 -22.600L6 -25.500L2 -19.500L-3 -25.500L-9.200 -23.500Z" , "#fffdf6" )
          + art.path( "M0 -43L11.500 -22.600L6 -25.500L2.500 -20.200Q3.500 -32 0 -43Z" , "#d4dfec" )
          + art.path( "M-34 -14L-27 -8L-31 -9.500L-36 -5L-41 -4.300Z" , "#fffdf6" ) + art.path( "M36 -18L43 -7.500L38.500 -9.500L35 -6L29.500 -11.500Z" , "#fffdf6" )
          + art.path( "M-60 24Q-10 12 60 24V62H-60Z" , "#93a58d" ) + art.path( "M-60 40Q0 26 60 40V62H-60Z" , "#7c9479" );
      },
      scenes: [
        [ [ "pine" , -24 , 33 , 0.62 , 1 ] , [ "pine" , -14 , 37 , 0.7 ] , [ "boulder" , 8 , 34 , 0.95 ] , [ "pine" , 24 , 33 , 0.62 , 1 ] ],
        [ [ "boulder" , -18 , 31 , 0.9 ] , [ "pine" , 0 , 39 , 0.72 ] , [ "pine" , 12 , 37 , 0.66 , 1 ] , [ "boulder" , 25 , 27 , 0.62 ] ],
        [ [ "pine" , -10 , 38 , 0.68 ] , [ "pine" , 1 , 40 , 0.72 , 1 ] , [ "boulder" , 17 , 32 , 0.9 ] , [ "boulder" , -25 , 27 , 0.65 ] ],
      ],
    },
    desert: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#fbe7bd" )
          + art.circle( 0 , -33 , 8 , "#fff8e2" )
          + art.path( "M-60 -12Q-28 -32 8 -16T60 -20V62H-60Z" , "#f2cf93" )
          + art.path( "M-60 12Q-10 -10 22 8T60 4V62H-60Z" , "#e9bd7e" )
          + art.path( "M22 8Q44 16 60 4V62H4Q30 34 22 8Z" , "#dbaa6b" )
          + art.path( "M-60 38Q0 22 60 38V62H-60Z" , "#d9a868" )
          + art.line( "M-16 29q8 -4 16 0M6 34q6 -3 12 0M-22 -20q7 -4 14 -1" , "#c18f55" , 1.4 );
      },
      scenes: [ [ [ "cactus" , -31 , 3 , 0.95 ] , [ "palm" , 31 , 9 , 0.98 ] ] ],
    },
    // Sea maps only, from here on. Open sea has no tile: the map shows through.
    gold_field: {
      ground( art ) {
        return art.rect( -60 , -62 , 120 , 124 , "#f7e3a4" )
          + art.path( "M-60 -14Q-34 -40 -8 -20Q18 -44 60 -20V62H-60Z" , "#e6c06a" )
          + art.path( "M-60 6Q-30 -12 4 4T60 0V62H-60Z" , "#c99a4b" )
          + art.path( "M-60 34Q0 18 60 34V62H-60Z" , "#b07f3a" )
          + art.path( "M34 -62Q16 -34 30 -14Q44 6 18 22Q-4 36 8 62H30Q20 42 36 28Q62 8 46 -14Q34 -34 52 -62Z" , "#7cc3c9" )
          + art.line( "M40 -50Q28 -32 37 -16M42 4Q38 18 24 27M16 40Q14 48 18 56" , "#d3efe9" , 1.6 , 'opacity="0.8"' )
          + [ [ -40 , -8 ] , [ -18 , -38 ] , [ -24 , 18 ] , [ 4 , -32 ] , [ -38 , 36 ] , [ 48 , 30 ] ].map( ( [ x , y ] ) => art.path( `M${x} ${y - 3}l1 2l2 1l-2 1l-1 2l-1 -2l-2 -1l2 -1Z` , "#fff6cf" ) ).join( "" );
      },
      scenes: [
        [ [ "nuggets" , 0 , -25 , 1.05 ] , [ "bush" , -32 , 5 , 1 ] , [ "nuggets" , 31 , 4 , 0.85 ] , [ "nuggets" , -10 , 34 , 0.85 ] , [ "bush" , 17 , 35 , 0.85 ] ],
        [ [ "nuggets" , -31 , 4 , 0.9 ] , [ "nuggets" , 0 , 33 , 1 ] , [ "bush" , 32 , 5 , 0.9 ] , [ "bush" , 0 , -23 , 1 ] ],
      ],
    },
    // A hex nobody has reached yet.
    fog: {
      ground( art ) {
        const puff = ( x , y , r , fill ) => art.path( `M${x - r * 1.7} ${y + r * 0.6}a${r * 0.7} ${r * 0.7} 0 0 1 ${r * 0.5} ${-r * 1.2}a${r} ${r} 0 0 1 ${r * 1.8} ${-r * 0.35}a${r * 0.75} ${r * 0.75} 0 0 1 ${r * 1.1} ${r * 1.55}Z` , fill );
        return art.rect( -60 , -62 , 120 , 124 , "#93a7b4" )
          + puff( -26 , -30 , 17 , "#a9bac5" ) + puff( 26 , -22 , 19 , "#b5c4cd" ) + puff( -14 , 6 , 22 , "#c3d0d7" )
          + puff( 30 , 22 , 17 , "#b5c4cd" ) + puff( -28 , 40 , 18 , "#b5c4cd" ) + puff( 10 , 48 , 17 , "#a9bac5" )
          + art.line( "M-40 -8h18M8 -44h14M22 4h16M-8 28h20" , "#e6edf0" , 2 , 'opacity="0.7"' );
      },
      scenes: [ [] ],
    },
  },

  scenes( terrain ) { return this.terrain[ terrain ].scenes.length; },

  // A sprite's hull where a scene puts it.
  hull( [ name , x , y , scale ] ) {
    return this.sprites[ name ].hull.map( ( [ dx , dy ] ) => [ x + dx * scale , y + dy * scale ] );
  },

  // Whether a sprite stands where the bandit would. Boxes are enough here: a
  // sprite left out needlessly shows as a little more ground.
  underRobber( item ) {
    const box = this.robberBox;
    const hull = this.hull( item );
    const xs = hull.map( ( [ x ] ) => x );
    const ys = hull.map( ( [ , y ] ) => y );
    return Math.min( ...xs ) < box.x + box.halfX && Math.max( ...xs ) > box.x - box.halfX
      && Math.min( ...ys ) < box.y + box.halfY && Math.max( ...ys ) > box.y - box.halfY;
  },

  // A whole tile, without its token. robbed leaves out what the bandit would
  // stand on and shades the ground, as that hex pays nobody.
  tile( terrain , scene , robbed ) {
    const kind = this.terrain[ terrain ];
    const items = kind.scenes[ scene % kind.scenes.length ].filter( ( item ) => !robbed || !this.underRobber( item ) );
    return `<g clip-path="url(#art-hex)">${kind.ground( this )}`
      + items.slice().sort( ( a , b ) => a[ 2 ] - b[ 2 ] ).map( ( [ name , x , y , scale , tone ] ) => this.at( x , y , scale , this.sprites[ name ].draw( this , tone ) ) ).join( "" )
      + ( robbed ? this.rect( -60 , -62 , 120 , 124 , "#2f2438" , 'opacity="0.3"' ) : "" )
      + `</g>` + this.line( this.hexPath( 0.965 , 5 ) , "#fff1cb" , 2 );
  },

  // A hex outline with rounded corners.
  hexPath( scale , round ) {
    const half = 30 * Math.sqrt( 3 );
    const corners = [ [ 0 , -60 ] , [ half , -30 ] , [ half , 30 ] , [ 0 , 60 ] , [ -half , 30 ] , [ -half , -30 ] ].map( ( [ x , y ] ) => [ x * scale , y * scale ] );
    const toward = ( from , to ) => from.map( ( v , i ) => v + ( to[ i ] - v ) * round / ( 60 * scale ) );
    const say = ( point ) => point.map( ( v ) => v.toFixed( 2 ) ).join( " " );
    return corners.map( ( corner , i ) =>
      ( i ? "L" : "M" ) + say( toward( corner , corners[ ( i + 5 ) % 6 ] ) ) + "Q" + say( corner ) + " " + say( toward( corner , corners[ ( i + 1 ) % 6 ] ) ) ).join( "" ) + "Z";
  },

  // What the tiles and the sea refer to: once inside the board's <svg>.
  defs() {
    const waves = [ [ 14 , 22 ] , [ 96 , 12 ] , [ 176 , 34 ] , [ 52 , 66 ] , [ 140 , 82 ] , [ 206 , 104 ] , [ 22 , 118 ] , [ 92 , 138 ] , [ 168 , 152 ] ];
    let body = `<clipPath id="art-hex"><path d="${this.hexPath( 0.965 , 5 )}"/></clipPath>`
      + '<pattern id="art-waves" width="240" height="172" patternUnits="userSpaceOnUse">'
      + waves.map( ( [ x , y ] , i ) => this.line( `M${x} ${y}q6 -5 12 0t12 0` , i % 3 ? "#8fd0c8" : "#25717f" , 2 , 'opacity="0.55"' ) ).join( "" ) + "</pattern>";
    Object.entries( this.terrain ).forEach( ( [ name , kind ] ) => kind.scenes.forEach( ( items , scene ) => {
      body += `<g id="art-${name}-${scene}">${this.tile( name , scene , false )}</g>`;
    } ) );
    const element = document.createElementNS( this.ns , "defs" );
    element.innerHTML = body;
    return element;
  },

  // ---- pieces --------------------------------------------------------------

  outline: 'stroke="#3f2d2a" stroke-width="1.3" stroke-linejoin="round"',

  // Inside a square of settlementHalf each way.
  settlement( color ) {
    return this.ellipse( 0 , 10 , 11.6 , 2 , this.shadow , 'opacity="0.35"' )
      + this.rect( 4 , -11 , 3 , 7 , "#8a5a44" , this.outline )
      + this.path( "M-8 9.500V-1.500H8V9.500Z" , "#f8ead0" , this.outline )
      + this.path( "M3 9V-1.500H7.500V9Z" , "#dcc6a6" )
      + this.path( "M-11 -0.500L-5 -9H5L11 -0.500Z" , "none" , `class="seat-fill-${color}" ${this.outline}` )
      + this.path( "M1.500 -8.500H4.700L10 -1H3.500Z" , "#000000" , 'opacity="0.24"' )
      + this.line( "M-8.300 -2.200L-4.500 -7.500H0" , "#ffffff" , 1.1 , 'opacity="0.55"' )
      + this.path( "M-3.500 9V4.500a2.250 2.250 0 0 1 4.500 0V9Z" , "#6b4632" );
  },

  // Inside a square of cityHalf each way.
  city( color ) {
    const seat = `class="seat-fill-${color}" ${this.outline}`;
    return this.ellipse( 0 , 13.6 , 15.6 , 2.2 , this.shadow , 'opacity="0.35"' )
      + this.path( "M-12.500 13V1H1V13Z" , "#f8ead0" , this.outline )
      + this.path( "M-15 2L-9.500 -6H1V2Z" , "none" , seat )
      + this.line( "M-12 0.300L-8.800 -4.300H-3" , "#ffffff" , 1.1 , 'opacity="0.55"' )
      + this.path( "M1 13V-5H13V13Z" , "#efdcbc" , this.outline )
      + this.path( "M9 12.500V-5H12.500V12.500Z" , "#cfb694" )
      + this.path( "M-1 -4L7 -15L15 -4Z" , "none" , seat )
      + this.path( "M7 -14L14 -4.600H8.500Z" , "#000000" , 'opacity="0.24"' )
      + this.line( "M1.800 -5.600L6.300 -11.800" , "#ffffff" , 1.1 , 'opacity="0.55"' )
      + this.path( "M-8.500 12.500V8a2.500 2.500 0 0 1 5 0V12.500Z" , "#6b4632" )
      + this.rect( 4.2 , -1 , 3.4 , 4.6 , "#6b4632" , 'rx="1.500"' ) + this.rect( 4.2 , 6.6 , 3.4 , 3.6 , "#ffd36a" , 'rx="1"' );
  },

  // A road lying along x, length long, centered.
  road( length , color ) {
    const half = this.roadHalf - 0.6;
    const left = -length / 2 + 0.6;
    const width = length - 1.2;
    return this.rect( left , -half , width , half * 2 , "none" , `rx="2.200" class="seat-fill-${color}" stroke="#3f2d2a" stroke-width="1.200"` )
      + this.rect( left + 0.6 , 1 , width - 1.2 , half - 1.5 , "#000000" , 'rx="1" opacity="0.22"' )
      + this.line( `M${left + 3} -1.700H${left + width - 3}` , "#ffffff" , 1.1 , 'opacity="0.55"' );
  },

  // How far from its corner a road starts: the same at every corner, so each
  // road is centered on its side whatever stands at its ends. With nothing
  // there it stops short of the other roads that meet at the corner; with a
  // piece there its end goes under the piece, which is drawn over the roads.
  // Starting further in under a piece pushed the road toward a narrow piece
  // (a knight) at the other end. along is the side's direction.
  roadStart( along , half ) {
    return 7;
  },

  // How far from its corner something on a side starts so it keeps clear of
  // the whole square round the piece there (a ship, which is not covered).
  clearStart( along , half ) {
    if ( !half ) return 7;
    const [ dx , dy ] = along.map( Math.abs );
    const clear = half + this.gap;
    const past = ( main , cross ) => main < 0.01 ? Infinity : ( clear + this.roadHalf * cross ) / main;
    return Math.min( past( dx , dy ) , past( dy , dx ) );
  },

  // The bandit, 22 wide and 25 tall like robberBox.
  robber() {
    return this.ellipse( 0 , 11.2 , 10.8 , 1.3 , "#1d1522" , 'opacity="0.45"' )
      + this.path( "M-9.500 11Q-8.500 -1 -4.800 -4Q-6.500 -11.500 0 -11.900Q6.500 -11.500 4.800 -4Q8.500 -1 9.500 11Z" , "#5a4769" , 'stroke="#fff4d6" stroke-width="1.100" stroke-linejoin="round"' )
      + this.path( "M0.500 -11.300Q6 -11 4.300 -3.800Q8 -1 8.900 10.500H3Q5 -1 1 -4.500Q4.500 -7.500 0.500 -11.300Z" , "#3a2c47" )
      + this.path( "M-3.600 -5.300Q-3.600 -9.600 0 -9.700Q3.600 -9.600 3.600 -5.300Q0 -2.900 -3.600 -5.300Z" , "#1d1522" )
      + this.circle( -1.5 , -6.5 , 0.85 , "#ffd36a" ) + this.circle( 1.5 , -6.5 , 0.85 , "#ffd36a" )
      + this.path( "M-3.800 10.500a4.300 4.300 0 1 1 7.600 0Z" , "#a87546" ) + this.line( "M-1.800 2.300L1.800 2.300" , "#5f3c22" , 1.4 );
  },

  // A trading ship: its cargo on the sail and the rate on the hull, or for a
  // harbor that takes anything, the rate on the sail.
  harbor( resource ) {
    const sail = this.line( "M0 -19V6" , "#6b4632" , 2 )
      + this.path( "M-14 -17.500Q0 -20.500 14 -17.500Q16 -6.500 14 4Q0 1 -14 4Q-16 -6.500 -14 -17.500Z" , "#fff4d6" , 'stroke="#b08a5c" stroke-width="1"' );
    const hull = this.path( "M-18.500 6H18.500Q16 18.500 10 19.500H-10Q-16 18.500 -18.500 6Z" , "#8a5a3a" , 'stroke="#5f3c26" stroke-width="1"' );
    if ( !resource ) return sail + this.number( "3:1" , 0 , -7.2 , 10.5 , this.ink ) + hull + this.line( "M-14 10.700H14M-12 15H12" , "#6f4529" , 1.2 );
    return sail + this.at( 0 , -7.2 , 0.4 , this.paint( this.icons[ resource ] ) ) + hull + this.number( "2:1" , 0 , 12.7 , 8.4 , "#fff4d6" );
  },

  // ---- dice ----------------------------------------------------------------

  spots: { 1: [ 4 ] , 2: [ 0 , 8 ] , 3: [ 0 , 4 , 8 ] , 4: [ 0 , 2 , 6 , 8 ] , 5: [ 0 , 2 , 4 , 6 , 8 ] , 6: [ 0 , 2 , 3 , 5 , 6 , 8 ] },

  die( value , hot ) {
    const body = this.rect( -18 , -18 , 36 , 36 , "#e0c792" , 'rx="8"' ) + this.rect( -18 , -18 , 36 , 33.5 , "#fff4d6" , 'rx="8"' )
      + this.rect( -17.2 , -17.2 , 34.4 , 34.4 , "none" , `rx="7.500" stroke="${hot ? this.red : "#b08a5c"}" stroke-width="1.600"` );
    const dots = this.spots[ value ].map( ( i ) => this.circle( ( i % 3 - 1 ) * 9.2 , ( Math.floor( i / 3 ) - 1 ) * 9.2 , 3.3 , hot ? this.red : this.ink ) ).join( "" );
    return this.svg( body + dots , "-18 -18 36 36" , "die-face" );
  },

  // ---- icons ---------------------------------------------------------------

  palette: {
    wood: "#a86f42" , woodLight: "#e2b27c" , woodDark: "#7a4b2b" , brick: "#c9623c" , brickLight: "#dc7d50" , wool: "#fffaf0" , face: "#4a3b36",
    grain: "#f3c04a" , grainDark: "#b97e23" , ore: "#7789a3" , oreLight: "#95a7bd" , gold: "#efb93f" , goldDark: "#c48a25" , red: "#b8452f",
    steel: "#a9b7c4" , steelDark: "#3c4658" , paper: "#f5e3c0" , green: "#6b9a50" , ink: "#8a6440",
  },

  // Each icon is shapes of [ path , color , part ]: part is nothing for a
  // filled shape, "shade", "light" or "line". A color is a palette name or
  // its own code. They sit in a 50 square, 0,0 in
  // its middle; move and scale put the middle of a drawing there and make its
  // longer side 46, so they all sit centered and look one size.
  icons: {
    wood: { move: [ 0.63 , 1.06 ] , scale: 0.88 , shapes: [
      [ "M-20 2L12 -8A8 8 0 0 1 17 7L-15 17Z" , "wood" ] , [ "M-18 11L16 0L17 7L-15 17Z" , "" , "shade" ] , [ "M-20 2a8 8 0 1 0 5 15a8 8 0 1 0 -5 -15Z" , "woodLight" ] , [ "M-19 6a4 4 0 1 0 3 7a4 4 0 1 0 -3 -7" , "woodDark" , "line" ],
      [ "M-10 -12L18 -20A7 7 0 0 1 22 -7L-6 2Z" , "wood" ] , [ "M-8 -3L21 -12L22 -7L-6 2Z" , "" , "shade" ] , [ "M-10 -12a7 7 0 1 0 4 14a7 7 0 1 0 -4 -14Z" , "woodLight" ] , [ "M-9 -8a3.400 3.400 0 1 0 2 6" , "woodDark" , "line" ] ] },
    brick: { move: [ 0 , -3 ] , scale: 1.05 , shapes: [
      [ "M-22 4h21v13h-21Z" , "brick" ] , [ "M1 4h21v13h-21Z" , "brick" ] , [ "M-11 -11h22v13h-22Z" , "brickLight" ] , [ "M-22 12h21v5h-21ZM1 12h21v5h-21ZM-11 -3h22v5h-22Z" , "" , "shade" ] , [ "M-19 6.500h9M4 6.500h9M-8 -8.500h9" , "" , "shine" ] ] },
    wool: { move: [ 2.84 , -0.99 ] , scale: 1.04 , shapes: [
      [ "M-11 10v9h4v-9ZM6 10v9h4v-9Z" , "face" ] , [ "M-16 8a8 8 0 0 1 -1 -14a9 9 0 0 1 13 -8a10 10 0 0 1 16 4a8 8 0 0 1 5 13a8 8 0 0 1 -9 8a9 9 0 0 1 -12 1a9 9 0 0 1 -12 -4Z" , "wool" , "edge" ],
      [ "M-16 8a8 8 0 0 0 12 4a9 9 0 0 0 12 -1a8 8 0 0 0 9 -8q-6 5 -14 3q-9 4 -19 2Z" , "" , "shade" ] , [ "M-25 -6q0 -7 7 -7t7 8t-7 9t-7 -10Z" , "face" ] , [ "M-12 -10l5 -1l-3 5Z" , "face" ] ] },
    grain: { move: [ 0 , 1.55 ] , scale: 1.02 , shapes: [
      [ "M-3 20Q-2 0 -12 -14M0 20V-18M3 20Q2 0 12 -14" , "grainDark" , "line" ] , [ "M0 -24q5 5 0 10q-5 -5 0 -10ZM-5 -14q6 1 5 8q-7 -1 -5 -8ZM5 -14q-6 1 -5 8q7 -1 5 -8ZM-5 -4q6 1 5 8q-7 -1 -5 -8ZM5 -4q-6 1 -5 8q7 -1 5 -8Z" , "grain" ],
      [ "M-15 -20q5 3 3 9q-6 -3 -3 -9ZM-18 -9q7 0 8 7q-7 0 -8 -7ZM-6 -13q-5 3 -3 9q6 -4 3 -9ZM-15 1q7 -1 9 6q-7 1 -9 -6Z" , "grain" ] , [ "M15 -20q-5 3 -3 9q6 -3 3 -9ZM18 -9q-7 0 -8 7q7 0 8 -7ZM6 -13q5 3 3 9q-6 -4 -3 -9ZM15 1q-7 -1 -9 6q7 1 9 -6Z" , "grain" ] , [ "M-8 9h16l-1 5h-14Z" , "red" ] ] },
    ore: { move: [ -0.49 , 2 ] , scale: 1.12 , shapes: [
      [ "M-20 16L-16 0L-5 -8L2 4L4 16Z" , "ore" ] , [ "M-4 16L-2 -10L8 -20L19 -6L21 16Z" , "oreLight" ] , [ "M8 -20L10 16H21L19 -6ZM-5 -8L-6 16H4L2 4Z" , "" , "shade" ] , [ "M-2 -10L8 -20L9 -7ZM-16 0L-5 -8L-9 2Z" , "" , "light" ] ] },
    knight: { move: [ 1.47 , 5.81 ] , scale: 0.83 , shapes: [
      [ "M-14 18V-4Q-14 -22 0 -24Q14 -22 14 -4V18L5 22V4H-5V22Z" , "steel" ] , [ "M3 -23.500Q14 -21 14 -4V18L5 22V4H3Z" , "" , "shade" ] , [ "M-14 -5H14V1H-14Z" , "steelDark" ] , [ "M0 -24Q-3 -36 -17 -33Q-8 -30 -9 -24Q-5 -27 0 -24Z" , "red" ] , [ "M-2.500 -22h5v17h-5Z" , "gold" ] ] },
    road_building: { move: [ 0 , -1 ] , scale: 0.96 , shapes: [
      [ "M-9 22L-3 -20H3L9 22Z" , "paper" ] , [ "M3 -20L9 22H3L1 -20Z" , "" , "shade" ] , [ "M0 14V8M0 2V-3M0 -9V-13" , "ink" , "line" ] , [ "M-24 22q4 -12 13 -11l-3 11ZM24 22q-4 -12 -13 -11l3 11Z" , "green" ],
      [ "M-18 -6h10v12h-10Z" , "woodLight" ] , [ "M-20 -5L-13 -13L-6 -5Z" , "red" ] , [ "M8 -6h10v12h-10Z" , "woodLight" ] , [ "M6 -5L13 -13L20 -5Z" , "red" ] ] },
    year_of_plenty: { move: [ 0.02 , 2.03 ] , scale: 1.05 , shapes: [
      [ "M-18 -2a7 7 0 1 1 13 0ZM5 -2a7 7 0 1 1 14 0Z" , "red" ] , [ "M-9 -3q-1 -10 8 -13q10 3 9 13Z" , "brickLight" ] , [ "M-4 -10q-2 -10 4 -14q6 4 4 14Z" , "grain" ] , [ "M-21 -3H21L16 19H-16Z" , "wood" ],
      [ "M-19 5H19M-18 12H18M-10 -3L-8 19M0 -3V19M10 -3L8 19" , "woodDark" , "line" ] , [ "M8 -3H21L16 19H6Z" , "" , "shade" ] ] },
    monopoly: { move: [ -0.02 , 0.5 ] , scale: 1 , shapes: [
      [ "M-20 12L-23 -12L-11 -2L0 -20L11 -2L23 -12L20 12Z" , "gold" ] , [ "M0 -20L11 -2L23 -12L20 12H0Z" , "" , "shade" ] , [ "M-20 12H20V19H-20Z" , "goldDark" ] , [ "M-3 4a3 3 0 1 0 6 0a3 3 0 1 0 -6 0M-14 5a2 2 0 1 0 4 0a2 2 0 1 0 -4 0M10 5a2 2 0 1 0 4 0a2 2 0 1 0 -4 0" , "red" ] ] },
    victory_point: { move: [ 2 , 6.98 ] , scale: 0.85 , shapes: [
      [ "M-19 20V-2H-3V20Z" , "paper" ] , [ "M-22 -1L-11 -12L0 -1Z" , "red" ] , [ "M-3 20V-12H15V20Z" , "paper" ] , [ "M-6 -11L6 -27L18 -11Z" , "red" ] , [ "M6 -27L18 -11H6ZM6 -12H15V20H6Z" , "" , "shade" ] , [ "M2 20V10a4 4 0 0 1 8 0V20ZM3.500 -6h5v7h-5ZM-13 20v-8h5v8Z" , "woodDark" ] , [ "M6 -27V-34L14 -31L6 -29Z" , "gold" ] ] },
    // The back of a development card.
    development: { move: [ 0 , 0 ] , scale: 1.05 , shapes: [
      [ "M-11 -22H11a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-11a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "paper" , "edge" ] , [ "M10 -22H11a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H10Z" , "" , "shade" ] , [ "M-11 -19.500H11a2.500 2.500 0 0 1 2.500 2.500V17a2.500 2.500 0 0 1 -2.500 2.500H-11a2.500 2.500 0 0 1 -2.500 -2.500V-17a2.500 2.500 0 0 1 2.500 -2.500ZM-11 -18.600a1.600 1.600 0 0 0 -1.600 1.600V17a1.600 1.600 0 0 0 1.600 1.600H11a1.600 1.600 0 0 0 1.600 -1.600V-17a1.600 1.600 0 0 0 -1.600 -1.600Z" , "#c9a874" ] , [ "M-11 0A11 11 0 0 1 11 0H7.800A7.800 7.800 0 0 0 -7.800 0Z" , "red" ] , [ "M-11 0A11 11 0 0 0 11 0H7.800A7.800 7.800 0 0 1 -7.800 0Z" , "#2f5d9a" ] , [ "M-7.8 0a7.8 7.8 0 1 0 15.6 0a7.8 7.8 0 1 0 -15.6 0ZM5 0a5 5 0 1 1 -10 0a5 5 0 1 1 10 0Z" , "gold" ] , [ "M-5 0a5 5 0 1 0 10 0a5 5 0 1 0 -10 0Z" , "#2f5d9a" ] , [ "M-2.8 0a2.8 2.8 0 1 0 5.6 0a2.8 2.8 0 1 0 -5.6 0Z" , "steel" ] , [ "M-2.8 0a2.8 2.8 0 1 0 5.6 0a2.8 2.8 0 1 0 -5.6 0Z" , "steelDark" , "line" ] ] },
  },

  paint( icon ) {
    const [ x , y ] = icon.move;
    const body = icon.shapes.map( ( [ d , color , part ] ) => {
      switch ( part ) {
        case "shade": return this.path( d , this.shadow , 'opacity="0.2"' );
        case "light": return this.path( d , "#fff6dc" , 'opacity="0.5"' );
        case "shine": return this.line( d , "#fff6dc" , 1.6 , 'opacity="0.7"' );
        case "line": return this.line( d , ( this.palette[ color ] || color ) , 1.8 );
        case "edge": return this.path( d , ( this.palette[ color ] || color ) , 'stroke="#b9a99c" stroke-width="1"' );
        default: return this.path( d , ( this.palette[ color ] || color ) );
      }
    } ).join( "" );
    return `<g transform="scale(${icon.scale}) translate(${x} ${y})">${body}</g>`;
  },

  // An icon for the page, sized by its text (style.css .art-icon).
  icon( name ) { return this.svg( this.paint( this.icons[ name ] ) , "-26 -26 52 52" , "art-icon" ); },

  // A road, settlement or city in a player's color, for the page.
  piece( name , color ) {
    const body = name === "road" ? `<g transform="rotate(-30)">${this.road( 30 , color )}</g>` : this[ name ]( color );
    const half = { road: 16 , settlement: 13 , city: 17 }[ name ];
    return this.svg( body , `${-half} ${-half} ${half * 2} ${half * 2}` , "art-icon" );
  },
};
