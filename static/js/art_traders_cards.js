// The Traders & Barbarians card pictures and tokens: event cards, the raider
// and wagon scenario cards, gold, fish tokens, and the wagon's commodities,
// all original SVG. This is a plain script loaded after art.js and drawn by
// the same code: each icon is in the Art.icons format (shapes of
// [ path , color , part ], in a 50 square, moved and scaled so the middle of
// the drawing is 0,0 and its longer side is 46). Each shows what its card
// does, so it can be told apart at 24px. Explorers & Pirates uses "gold" too.
const ArtTradersCards = {
  // These pictures need a few colors Art.palette does not have, so they are
  // added here, and paint( ) below looks colors up in both. Nothing in art.js
  // changes.
  palette: {
    night: "#3a2c47" , black: "#1d1522" , sea: "#4f8fb8" , seaLight: "#9bcbe3" , seaDark: "#2f5f86" , purple: "#7b5a99" , sand: "#e6cf94" ,
    bone: "#cdb98a" , skin: "#e0b48a" , greenDark: "#44703a" , glass: "#8fd3d0" , marble: "#d7d0c4" , marbleLight: "#efeae1" , marbleDark: "#aaa194",
  },

  icons: {

    // ---- event cards (T-4.3) ----
    // A hooded bandit with a dagger: the same thing as a rolled 7.
    robber_attacks: { move: [ -5.37 , 1 ] , scale: 0.973 , shapes: [
      [ "M-18 22Q-20 -4 -7 -20Q-3 -24 1 -20Q14 -4 12 22Z" , "night" ] , [ "M1 -20Q14 -4 12 22H3Q8 0 1 -20Z" , "" , "shade" ] , [ "M-11 -8Q-3 -14 5 -8Q6 2 -3 5Q-12 2 -11 -8Z" , "black" ] ,
      [ "M-8.4 -5.5a1.9 1.9 0 1 0 3.8 0a1.9 1.9 0 1 0 -3.8 0Z" , "gold" ] , [ "M-1.4 -5.5a1.9 1.9 0 1 0 3.8 0a1.9 1.9 0 1 0 -3.8 0Z" , "gold" ] , [ "M21 -24L25 -4L17 -4Z" , "steel" ] ,
      [ "M21 -24L19 -4L17 -4Z" , "" , "light" ] , [ "M13 -4H29V0H13Z" , "gold" ] , [ "M19 0H23V10H19Z" , "woodDark" ] ] },
    // A plague doctor: a beaked mask under a wide hat.
    epidemic: { move: [ 0 , 0.5 ] , scale: 0.958 , shapes: [
      [ "M-22 23Q-19 9 -8 8H8Q19 9 22 23Z" , "night" ] , [ "M8 8Q19 9 22 23H12Q12 14 8 8Z" , "" , "shade" ] , [ "M-9 -8Q-10 4 -3 9Q6 7 8 -2Q8 -9 0 -10Q-8 -10 -9 -8Z" , "wood" ] ,
      [ "M4 -3Q18 -1 17 20Q7 13 2 8Z" , "woodLight" ] , [ "M10 0Q17 5 17 20Q13 16 9 12Z" , "" , "shade" ] , [ "M-7.1 -3.5a3.6 3.6 0 1 0 7.2 0a3.6 3.6 0 1 0 -7.2 0Z" , "paper" ] ,
      [ "M-4.5 -3.2a1.7 1.7 0 1 0 3.4 0a1.7 1.7 0 1 0 -3.4 0Z" , "night" ] , [ "M-9 -9Q0 -12 9 -9Q0 -7 -9 -9Z" , "black" ] , [ "M-24 -7Q0 -14 24 -7Q22 -3 0 -4Q-22 -3 -24 -7Z" , "night" ] ,
      [ "M24 -7Q22 -3 0 -4Q16 -6 24 -7Z" , "" , "shade" ] , [ "M-10 -7Q-10 -23 0 -24Q10 -23 10 -7Z" , "night" ] , [ "M-10 -10H10V-7H-10Z" , "red" ] ] },
    // Cracked, split ground.
    earthquake: { move: [ 0 , -7 ] , scale: 1 , shapes: [
      [ "M-5 -10L3 -6L-1 2L5 10L0 23L-8 23L-3 8L-9 0Z" , "black" ] , [ "M-23 -10L-5 -10L-9 0L-3 8L-8 23L-23 23Z" , "brick" ] , [ "M3 -6L23 -6L23 16L4 16L5 10L-1 2Z" , "brickLight" ] ,
      [ "M-8 23L-3 8L-9 0L-10 6L-14 23Z" , "" , "shade" ] , [ "M-19 -4H-12M-20 6H-14M10 2H20M9 9H17" , "" , "shine" ] , [ "M8 20L14 18L17 23L9 24Z" , "steel" ] ] },
    // Two equal houses with a card handed across to the left.
    good_neighbors: { move: [ 0 , -2.12 ] , scale: 0.958 , shapes: [
      [ "M-22 6H-8V22H-22Z" , "woodLight" ] , [ "M-24 7L-15 -4L-6 7Z" , "red" ] , [ "M-18 14H-12V22H-18Z" , "woodDark" ] , [ "M8 6H22V22H8Z" , "woodLight" ] ,
      [ "M6 7L15 -4L24 7Z" , "brick" ] , [ "M13 14H19V22H13Z" , "woodDark" ] , [ "M15 6H22V22H15Z" , "" , "shade" ] , [ "M12 -9Q0 -26 -11 -10" , "gold" , "line" ] ,
      [ "M-15 -8L-6 -9L-9 -17Z" , "gold" ] , [ "M-5 -12H5V0H-5Z" , "paper" , "edge" ] ] },
    // A trophy cup for the most knights.
    tournament: { move: [ 0 , -1 ] , scale: 1.092 , shapes: [
      [ "M-13 -14Q-24 -14 -20 -6Q-17 0 -11 0" , "goldDark" , "line" ] , [ "M13 -14Q24 -14 20 -6Q17 0 11 0" , "goldDark" , "line" ] , [ "M-14 -20H14Q14 4 0 7Q-14 4 -14 -20Z" , "gold" ] ,
      [ "M14 -20Q14 4 0 7Q8 2 7 -20Z" , "" , "shade" ] , [ "M-11 -17H-7Q-8 -2 -5 3Q-11 -1 -11 -17Z" , "" , "light" ] , [ "M-3 6H3V14H-3Z" , "goldDark" ] ,
      [ "M-11 14H11V22H-11Z" , "woodDark" ] , [ "M-11 14H11V16.500H-11Z" , "" , "light" ] ,
      [ "M0 -13.2L1.35 -9.86L4.95 -9.61L2.19 -7.29L3.06 -3.79L0 -5.7L-3.06 -3.79L-2.19 -7.29L-4.95 -9.61L-1.35 -9.86Z" , "red" ] ] },
    // The longest road: red road pieces winding along, a card pulled to the end.
    trade_advantage: { move: [ 3.85 , 1.79 ] , scale: 0.932 , shapes: [
      [ "M-21.01 14.96L-8.13 13.12L-6.99 21.04L-19.87 22.88Z" , "red" ] , [ "M-20.33 19.71L-7.45 17.87L-6.99 21.04L-19.87 22.88Z" , "" , "shade" ] ,
      [ "M-8.02 13.08L4.86 7.56L8.02 14.92L-4.86 20.44Z" , "red" ] , [ "M-6.12 17.5L6.76 11.98L8.02 14.92L-4.86 20.44Z" , "" , "shade" ] ,
      [ "M3.51 8.98L8.11 -2.06L15.49 1.02L10.89 12.06Z" , "red" ] , [ "M7.94 10.83L12.54 -0.21L15.49 1.02L10.89 12.06Z" , "" , "shade" ] ,
      [ "M8.44 0.89L2 -8.31L8.56 -12.89L15 -3.69Z" , "red" ] , [ "M12.38 -1.86L5.94 -11.06L8.56 -12.89L15 -3.69Z" , "" , "shade" ] ,
      [ "M3.19 -7.4L-6.93 -11.08L-4.19 -18.6L5.93 -14.92Z" , "red" ] , [ "M4.83 -11.91L-5.29 -15.59L-4.19 -18.6L5.93 -14.92Z" , "" , "shade" ] ,
      [ "M-23.18 -22.75L-11.77 -26.46L-6.82 -11.25L-18.23 -7.54Z" , "paper" , "edge" ] , [ "M-17.6 -17a2.6 2.6 0 1 0 5.2 0a2.6 2.6 0 1 0 -5.2 0Z" , "gold" ] ] },
    // A sailboat on calm water.
    calm_seas: { move: [ 0 , -0.5 ] , scale: 1 , shapes: [
      [ "M-23 4Q-17 -2 -11.500 4T0 4T11.500 4T23 4V10H-23Z" , "seaLight" ] , [ "M-23 11Q-17 5 -11.500 11T0 11T11.500 11T23 11V17H-23Z" , "sea" ] ,
      [ "M-23 18Q-17 12 -11.500 18T0 18T11.500 18T23 18V23H-23Z" , "seaDark" ] , [ "M-10 -2H10L7 4H-7Z" , "wood" ] , [ "M0 -22V-2" , "woodDark" , "line" ] , [ "M2 -21L16 -4H2Z" , "paper" ] ,
      [ "M-2 -16L-12 -4H-2Z" , "paper" ] , [ "M2 -21L16 -4H8Z" , "" , "shade" ] ] },
    // A bandit running off with a sack.
    robber_flees: { move: [ 1.86 , -3.5 ] , scale: 1.039 , shapes: [
      [ "M-24 -6H-14M-23 2H-11M-24 10H-14" , "steel" , "line" ] , [ "M-12 7a7 7 0 1 0 14 0a7 7 0 1 0 -14 0Z" , "wood" ] , [ "M-7.4 6a2.4 2.4 0 1 0 4.8 0a2.4 2.4 0 1 0 -4.8 0Z" , "gold" ] ,
      [ "M-1 22Q0 -2 8 -14Q11 -22 17 -14Q23 -2 18 22Z" , "night" ] , [ "M17 -14Q23 -2 18 22H11Q16 0 17 -14Z" , "" , "shade" ] , [ "M9 -9Q13 -13 17 -8Q16 -2 11 -1Q8 -4 9 -9Z" , "black" ] ,
      [ "M10.6 -7a1.4 1.4 0 1 0 2.8 0a1.4 1.4 0 1 0 -2.8 0Z" , "gold" ] , [ "M-1 22H8V25H-1ZM11 22H20V25H11Z" , "woodDark" ] ] },
    // A tall house helps a small one: a card passed down.
    helpful_neighbor: { move: [ 0.5 , 0.5 ] , scale: 0.939 , shapes: [
      [ "M-23 22V-8L-13 -20L-3 -8V22Z" , "woodLight" ] , [ "M-25 -7L-13 -23L-1 -7Z" , "red" ] , [ "M-17 8H-9V22H-17Z" , "woodDark" ] , [ "M-17 -6H-9V0H-17Z" , "paper" ] ,
      [ "M-13 -20L-3 -8V22H-9V-8Z" , "" , "shade" ] , [ "M10 22V14L16 8L22 14V22Z" , "woodLight" ] , [ "M8 14L16 5L24 14Z" , "brick" ] , [ "M0 -12Q10 -16 16 0" , "gold" , "line" ] ,
      [ "M12 -2L19 -3L16 5Z" , "gold" ] , [ "M0 -18H10V-8H0Z" , "paper" , "edge" ] ] },
    // Two crossed swords: a fight, the army that takes a card.
    conflict: { move: [ 0 , -0.37 ] , scale: 1.263 , shapes: [
      [ "M-16.06 -17.84L-9.59 -15.58L7.14 2.99L2.23 7.41L-14.5 -11.17Z" , "steel" ] , [ "M-14.72 -16.35L4.68 5.2L2.23 7.41L-14.5 -11.17Z" , "" , "light" ] ,
      [ "M-2 11.22L11.37 -0.82L13.71 1.78L0.34 13.83Z" , "gold" ] , [ "M5.69 9.01L8.36 6.6L14.39 13.29L11.71 15.7Z" , "woodDark" ] ,
      [ "M11.79 15.98a2.6 2.6 0 1 0 5.2 0a2.6 2.6 0 1 0 -5.2 0Z" , "gold" ] , [ "M16.06 -17.84L14.5 -11.17L-2.23 7.41L-7.14 2.99L9.59 -15.58Z" , "steel" ] ,
      [ "M14.72 -16.35L-4.68 5.2L-7.14 2.99L9.59 -15.58Z" , "" , "light" ] , [ "M-11.37 -0.82L2 11.22L-0.34 13.83L-13.71 1.78Z" , "gold" ] ,
      [ "M-8.36 6.6L-5.69 9.01L-11.71 15.7L-14.39 13.29Z" , "woodDark" ] , [ "M-16.99 15.98a2.6 2.6 0 1 0 5.2 0a2.6 2.6 0 1 0 -5.2 0Z" , "gold" ] ] },
    // An overflowing handcart: everyone gains one.
    plentiful_year: { move: [ 3.5 , 1 ] , scale: 0.92 , shapes: [
      [ "M-14 12L-26 22" , "woodDark" , "line" ] , [ "M-17 1H17L13 16H-13Z" , "wood" ] , [ "M17 1L13 16H3L7 1Z" , "" , "shade" ] , [ "M-17 1H17V4H-17Z" , "woodDark" ] ,
      [ "M-7 17a7 7 0 1 0 14 0a7 7 0 1 0 -14 0Z" , "woodDark" ] , [ "M-2.8 17a2.8 2.8 0 1 0 5.6 0a2.8 2.8 0 1 0 -5.6 0Z" , "paper" ] ,
      [ "M-16.5 -4a6.5 6.5 0 1 0 13 0a6.5 6.5 0 1 0 -13 0Z" , "red" ] , [ "M-4.5 -6a6.5 6.5 0 1 0 13 0a6.5 6.5 0 1 0 -13 0Z" , "grain" ] ,
      [ "M7 -3a6 6 0 1 0 12 0a6 6 0 1 0 -12 0Z" , "brickLight" ] , [ "M-8.5 -15a5.5 5.5 0 1 0 11 0a5.5 5.5 0 1 0 -11 0Z" , "red" ] , [ "M3 -14a5 5 0 1 0 10 0a5 5 0 1 0 -10 0Z" , "grain" ] ,
      [ "M-3 -20Q-2 -26 4 -26Q3 -20 -3 -20Z" , "green" ] , [ "M-13 -7Q-12 -9 -9 -9Q-11 -8 -13 -7Z" , "" , "light" ] ] },
    // A plain sunny day: nothing happens.
    a_beautiful_day: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-4 -15L0 -23L4 -15Z" , "gold" ] , [ "M7.78 -13.44L16.26 -16.26L13.44 -7.78Z" , "goldDark" ] , [ "M15 -4L23 0L15 4Z" , "gold" ] ,
      [ "M13.44 7.78L16.26 16.26L7.78 13.44Z" , "goldDark" ] , [ "M4 15L0 23L-4 15Z" , "gold" ] , [ "M-7.78 13.44L-16.26 16.26L-13.44 7.78Z" , "goldDark" ] ,
      [ "M-15 4L-23 0L-15 -4Z" , "gold" ] , [ "M-13.44 -7.78L-16.26 -16.26L-7.78 -13.44Z" , "goldDark" ] , [ "M-14 0a14 14 0 1 0 28 0a14 14 0 1 0 -28 0Z" , "gold" ] ,
      [ "M13 -4A14 14 0 0 1 -8 11.500A14 14 0 0 0 13 -4Z" , "" , "shade" ] , [ "M-10 -6A11 11 0 0 1 -3 -11Q-8 -10 -10 -6Z" , "" , "light" ] ] },
    // A fan of cards with a circling arrow: the deck is rebuilt.
    new_year: { move: [ 0 , -2.37 ] , scale: 0.907 , shapes: [
      [ "M-19.49 2.58L-3.31 -5.31L8.97 19.85L-7.21 27.74Z" , "purple" , "edge" ] , [ "M3.31 -5.31L19.49 2.58L7.21 27.74L-8.97 19.85Z" , "sea" , "edge" ] ,
      [ "M-9 -4L9 -4L9 22L-9 22Z" , "gold" , "edge" ] , [ "M0 3L1.65 6.73L5.71 7.15L2.66 9.87L3.53 13.85L0 11.8L-3.53 13.85L-2.66 9.87L-5.71 7.15L-1.65 6.73Z" , "red" ] ,
      [ "M-17 -9A17 17 0 0 1 11 -17" , "green" , "line" ] , [ "M13 -23L16 -10L5 -14Z" , "green" ] ] },
    // Back of an event card: a die on purple.
    event_back: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "purple" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] ,
      [ "M-11.5 -17.5H11.5V17.5H-11.5Z" , "gold" , "line" ] , [ "M-11.500 -17.500H11.500V17.500H-11.500Z" , "gold" , "line" ] ,
      [ "M-7 -7H7a2 2 0 0 1 2 2V9a2 2 0 0 1 -2 2H-7a2 2 0 0 1 -2 -2V-5a2 2 0 0 1 2 -2Z" , "paper" ] , [ "M-6 -2.5a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "night" ] ,
      [ "M3 -2.5a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "night" ] , [ "M-1.5 2a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "night" ] ,
      [ "M-6 6.5a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "night" ] , [ "M3 6.5a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "night" ] ] },

    // ---- raider scenario cards (T-10.4) ----
    // Shackles: a barbarian taken prisoner.
    capture: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-22 11a11 11 0 1 0 22 0a11 11 0 1 0 -22 0ZM-17 11a6 6 0 1 1 12 0a6 6 0 1 1 -12 0Z" , "steel" ] ,
      [ "M0 -11a11 11 0 1 0 22 0a11 11 0 1 0 -22 0ZM5 -11a6 6 0 1 1 12 0a6 6 0 1 1 -12 0Z" , "steel" ] , [ "M-11 22A11 11 0 0 0 0 11H-5A6 6 0 0 1 -11 17Z" , "" , "shade" ] ,
      [ "M11 0A11 11 0 0 0 22 -11H17A6 6 0 0 1 11 -5Z" , "" , "shade" ] , [ "M-7.2 4a3.2 3.2 0 1 0 6.4 0a3.2 3.2 0 1 0 -6.4 0Z" , "steelDark" ] ,
      [ "M-3.2 0a3.2 3.2 0 1 0 6.4 0a3.2 3.2 0 1 0 -6.4 0Z" , "steelDark" ] , [ "M0.8 -4a3.2 3.2 0 1 0 6.4 0a3.2 3.2 0 1 0 -6.4 0Z" , "steelDark" ] , [ "M-19 4Q-22 8 -20 12" , "" , "shine" ] ] },
    // A tower: a knight placed on a castle-hex edge.
    knighthood: { move: [ 0 , 2 ] , scale: 0.958 , shapes: [
      [ "M-11 22V-8H11V22Z" , "steel" ] , [ "M4 -8H11V22H4Z" , "" , "shade" ] , [ "M-14 -8V-17H-8V-13H-3V-17H3V-13H8V-17H14V-8Z" , "steel" ] , [ "M8 -17H14V-8H8Z" , "" , "shade" ] ,
      [ "M-4 22V11Q0 5 4 11V22Z" , "night" ] , [ "M0 -17V-26" , "woodDark" , "line" ] , [ "M0 -26L11 -22.500L0 -19Z" , "red" ] ,
      [ "M-1.500 -6H1.500V0H-1.500ZM-4.500 -3.500H4.500V-0.500H-4.500Z" , "gold" ] ] },
    // A helmet with a streaming plume and speed lines: a knight placed anywhere.
    swift_knight: { move: [ 3.5 , 0 ] , scale: 1.045 , shapes: [
      [ "M-24 2H-14M-22 9H-12M-24 16H-15" , "steel" , "line" ] , [ "M2 -16Q-8 -28 -22 -16Q-10 -16 -6 -10Z" , "red" ] , [ "M-8 6Q-8 -14 4 -17Q17 -14 17 -2V22H-2V12Q-8 10 -8 6Z" , "steel" ] ,
      [ "M4 -17Q17 -14 17 -2V22H8V-2Q8 -14 4 -17Z" , "" , "shade" ] , [ "M2 -5H17V0H2Z" , "steelDark" ] , [ "M-4 -2Q-3 -12 3 -14Q-3 -10 -4 -2Z" , "" , "light" ] ] },
    // A dagger driven into a stack of gold: two gold, and barbarians betrayed.
    treason_attack: { move: [ 0 , 2.15 ] , scale: 1.038 , shapes: [
      [ "M-4 -2L4 -2L0 20Z" , "steel" ] , [ "M-4 -2L0 -2L0 20Z" , "" , "light" ] , [ "M-10 -5H10V-1H-10Z" , "red" ] , [ "M-2.500 -19H2.500V-5H-2.500Z" , "woodDark" ] ,
      [ "M-3.3 -21a3.3 3.3 0 1 0 6.6 0a3.3 3.3 0 1 0 -6.6 0Z" , "red" ] , [ "M-17 17V12H17V17Q0 23 -17 17Z" , "goldDark" ] , [ "M-17 12a17 5.5 0 1 0 34 0a17 5.5 0 1 0 -34 0Z" , "gold" ] ,
      [ "M-10 12a10 3 0 1 0 20 0a10 3 0 1 0 -20 0Z" , "goldDark" , "line" ] , [ "M-4 12.500H4" , "night" , "line" ] ] },
    // Back of a raider-scenario card: a horned helmet.
    raider_back: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "steelDark" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] ,
      [ "M-11.5 -17.5H11.5V17.5H-11.5Z" , "gold" , "line" ] , [ "M-8 8Q-10 -8 0 -9Q10 -8 8 8Z" , "gold" ] , [ "M-8 -1Q-13 -1 -12 -12Q-9 -8 -6 -6Z" , "bone" ] ,
      [ "M8 -1Q13 -1 12 -12Q9 -8 6 -6Z" , "bone" ] , [ "M-8 2H8V7H-8Z" , "goldDark" ] , [ "M-2 -9H2V8H-2Z" , "goldDark" ] ] },

    // ---- wagon scenario cards (T-11.8) ----
    // A barbarian's helmet with an arrow: a barbarian is moved.
    wagon_knight: { move: [ 0 , -4 ] , scale: 1.145 , shapes: [
      [ "M-10 -3Q-21 -3 -20 -15Q-15 -10 -9 -9Z" , "bone" ] , [ "M10 -3Q21 -3 20 -15Q15 -10 9 -9Z" , "bone" ] , [ "M-11 10Q-13 -13 0 -14Q13 -13 11 10Z" , "steel" ] ,
      [ "M0 -14Q13 -13 11 10H5Q6 -8 0 -14Z" , "" , "shade" ] , [ "M-2.500 -8H2.500V10H-2.500Z" , "steelDark" ] , [ "M-8 -7Q-6 -11 -2 -12Q-6 -10 -8 -7Z" , "" , "light" ] ,
      [ "M-16 18Q0 27 16 18" , "red" , "line" ] , [ "M12 13L20 18L11 23Z" , "red" ] ] },
    // Build 2 free roads: the same thing as the base game's Road Building card, so it is that icon.
    wagon_road_building: Art.icons.road_building,
    // A covered wagon with speed marks: a second move.
    swift_journey: { move: [ 1.5 , -3.75 ] , scale: 0.979 , shapes: [
      [ "M-24 -4H-17M-25 4H-15M-24 12H-17" , "steel" , "line" ] , [ "M-12 -5H14L11 9H-10Z" , "wood" ] , [ "M14 -5L11 9H1L5 -5Z" , "" , "shade" ] ,
      [ "M-12 -5Q0 -22 14 -5Z" , "paper" , "edge" ] , [ "M-10 12a7 7 0 1 0 14 0a7 7 0 1 0 -14 0Z" , "woodDark" ] , [ "M-6 12a3 3 0 1 0 6 0a3 3 0 1 0 -6 0Z" , "paper" ] ,
      [ "M5 12a5 5 0 1 0 10 0a5 5 0 1 0 -10 0Z" , "woodDark" ] , [ "M8 12a2 2 0 1 0 4 0a2 2 0 1 0 -4 0Z" , "paper" ] , [ "M17 -2L22 4L17 10M17 15L22 21M17 -2" , "gold" , "line" ] ] },
    // 1 VP: the same thing as the base game's Victory Point card, so it is that icon.
    wagon_victory_point: Art.icons.victory_point,
    // Back of a wagon-scenario card: a wagon wheel.
    wagon_back: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-12 -22H12a4 4 0 0 1 4 4V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4V-18a4 4 0 0 1 4 -4Z" , "wood" ] , [ "M16 -10V18a4 4 0 0 1 -4 4H-12a4 4 0 0 1 -4 -4Z" , "" , "shade" ] ,
      [ "M-11.5 -17.5H11.5V17.5H-11.5Z" , "gold" , "line" ] , [ "M-11.5 0a11.5 11.5 0 1 0 23 0a11.5 11.5 0 1 0 -23 0ZM-8.5 0a8.5 8.5 0 1 1 17 0a8.5 8.5 0 1 1 -17 0Z" , "gold" ] ,
      [ "M0 -8.500V8.500M-8.500 0H8.500M-6 -6L6 6M6 -6L-6 6" , "gold" , "line" ] , [ "M-2.7 0a2.7 2.7 0 1 0 5.4 0a2.7 2.7 0 1 0 -5.4 0Z" , "goldDark" ] ] },

    // ---- gold, tokens and tiles (T-4.2, T-4.4, T-6, T-7, T-8.5) ----
    // A stack of gold coins.
    gold: { move: [ 0 , -8 ] , scale: 1.278 , shapes: [
      [ "M-15 14V20A15 6 0 0 0 15 20V14A15 6 0 0 1 -15 14Z" , "goldDark" ] , [ "M-15 14a15 6 0 1 0 30 0a15 6 0 1 0 -30 0Z" , "gold" ] ,
      [ "M-9 14a9 3.5 0 1 0 18 0a9 3.5 0 1 0 -18 0Z" , "goldDark" , "line" ] , [ "M-15 5V11A15 6 0 0 0 15 11V5A15 6 0 0 1 -15 5Z" , "goldDark" ] ,
      [ "M-15 5a15 6 0 1 0 30 0a15 6 0 1 0 -30 0Z" , "gold" ] , [ "M-9 5a9 3.5 0 1 0 18 0a9 3.5 0 1 0 -18 0Z" , "goldDark" , "line" ] ,
      [ "M-15 -4V2A15 6 0 0 0 15 2V-4A15 6 0 0 1 -15 -4Z" , "goldDark" ] , [ "M-15 -4a15 6 0 1 0 30 0a15 6 0 1 0 -30 0Z" , "gold" ] ,
      [ "M-9 -4a9 3.5 0 1 0 18 0a9 3.5 0 1 0 -18 0Z" , "goldDark" , "line" ] , [ "M-9 -6.500Q-6 -9 -2 -9.500" , "" , "shine" ] ] },
    // A blue round token with two arrows going opposite ways.
    trade_token: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-22 0a22 22 0 1 0 44 0a22 22 0 1 0 -44 0Z" , "seaDark" ] , [ "M-19 0a19 19 0 1 0 38 0a19 19 0 1 0 -38 0Z" , "sea" ] ,
      [ "M19 0A19 19 0 0 1 -13 13.500A19 19 0 0 0 19 0Z" , "" , "shade" ] , [ "M-12 -9H4V-14L14 -6L4 2V-3H-12Z" , "paper" ] , [ "M12 9H-4V14L-14 6L-4 -2V3H12Z" , "paper" ] ] },
    // A tile with an anchor.
    harbor_award: { move: [ 0 , 0 ] , scale: 1.045 , shapes: [
      [ "M-16 -22H16a6 6 0 0 1 6 6V16a6 6 0 0 1 -6 6H-16a6 6 0 0 1 -6 -6V-16a6 6 0 0 1 6 -6Z" , "seaDark" ] ,
      [ "M-14 -19H14a5 5 0 0 1 5 5V14a5 5 0 0 1 -5 5H-14a5 5 0 0 1 -5 -5V-14a5 5 0 0 1 5 -5Z" , "sea" ] , [ "M19 -14V14a5 5 0 0 1 -5 5H-14a5 5 0 0 1 -5 -5L-3 15Z" , "" , "shade" ] ,
      [ "M-3.8 -11a3.8 3.8 0 1 0 7.6 0a3.8 3.8 0 1 0 -7.6 0ZM-1.8 -11a1.8 1.8 0 1 1 3.6 0a1.8 1.8 0 1 1 -3.6 0Z" , "paper" ] , [ "M-1.800 -8H1.800V13H-1.800Z" , "paper" ] ,
      [ "M-8 -3H8V0H-8Z" , "paper" ] , [ "M-13 4Q-12 15 0 15Q12 15 13 4L8 8Q5 11 0 11Q-5 11 -8 8Z" , "paper" ] , [ "M-13 4L-10 1L-8 8ZM13 4L10 1L8 8Z" , "gold" ] ,
      [ "M-16 -18.500H16" , "gold" , "line" ] ] },
    // A bulging bag of coins with sparkle: the wealthiest.
    richest: { move: [ 0.91 , 0.25 ] , scale: 0.911 , shapes: [
      [ "M-12.5 -14a5.5 5.5 0 1 0 11 0a5.5 5.5 0 1 0 -11 0Z" , "gold" ] , [ "M-0.5 -17a5.5 5.5 0 1 0 11 0a5.5 5.5 0 1 0 -11 0Z" , "gold" ] ,
      [ "M7 -9a5 5 0 1 0 10 0a5 5 0 1 0 -10 0Z" , "goldDark" ] , [ "M-15 23Q-24 8 -11 -3L-7 -9H7L11 -3Q24 8 15 23Q0 27 -15 23Z" , "woodLight" ] ,
      [ "M11 -3Q24 8 15 23Q5 25 0 25Q12 14 11 -3Z" , "" , "shade" ] , [ "M-8 -9H8V-4H-8Z" , "red" ] , [ "M-7 10a7 7 0 1 0 14 0a7 7 0 1 0 -14 0Z" , "gold" ] ,
      [ "M-3.5 10a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0 -7 0Z" , "goldDark" , "line" ] ,
      [ "M-17 -25.5L-16.15 -22.85L-13.5 -22L-16.15 -21.15L-17 -18.5L-17.85 -21.15L-20.5 -22L-17.85 -22.85Z" , "gold" ] ] },
    // A limp empty pouch with a hole: the poorest.
    poorest: { move: [ -1.65 , -7.15 ] , scale: 1.303 , shapes: [
      [ "M-16 22Q-9 23 0 21Q9 23 16 22Q11 6 5 -3L-5 -3Q-11 6 -16 22Z" , "wood" ] , [ "M16 22Q11 6 5 -3L1 -3Q9 8 8 22Z" , "" , "shade" ] , [ "M-7 -3Q0 -9 7 -3Q0 1 -7 -3Z" , "night" ] ,
      [ "M-7 -3Q-10 -8 -5 -9Q0 -6 5 -9Q10 -8 7 -3" , "woodLight" ] , [ "M-6 11a3 3.7 0 1 0 6 0a3 3.7 0 1 0 -6 0Z" , "black" ] ,
      [ "M3.04 0.58L10.77 2.65L8.96 9.42L1.23 7.35Z" , "paper" , "edge" ] , [ "M14.7 21a2.3 2.3 0 1 0 4.6 0a2.3 2.3 0 1 0 -4.6 0Z" , "goldDark" ] , [ "M-14 22H19" , "ink" , "line" ] ] },
    // A worn old boot with seaweed in it.
    boot: { move: [ -5.75 , 6.5 ] , scale: 0.836 , shapes: [
      [ "M-4 -20Q-10 -28 -4 -34Q-1 -27 -4 -20Z" , "green" ] , [ "M1 -20Q8 -28 5 -33Q-1 -27 1 -20Z" , "greenDark" ] , [ "M-10 -21H5L6 -1Q16 1 22 9Q24 17 18 20H-10Z" , "wood" ] ,
      [ "M5 -21L6 -1Q16 1 22 9Q24 17 18 20H8Q15 8 5 -21Z" , "" , "shade" ] , [ "M-11 -21H6V-15H-11Z" , "woodLight" ] , [ "M-10 14H22V21H-10Z" , "woodDark" ] ,
      [ "M-5.46 0.74L1.43 -0.48L2.48 5.43L-4.42 6.65Z" , "paper" , "edge" ] , [ "M6.2 8a1.8 2.2 0 1 0 3.6 0a1.8 2.2 0 1 0 -3.6 0Z" , "black" ] ] },
    // A barbarian behind bars.
    prisoner: { move: [ 0 , -1 ] , scale: 1 , shapes: [
      [ "M-11 4Q-18 -4 -11 -11Q-5 -15 0 -15Q5 -15 11 -11Q18 -4 11 4Z" , "bone" ] , [ "M-12 -7Q-21 -7 -20 -20Q-14 -15 -9 -13Z" , "bone" ] , [ "M12 -7Q21 -7 20 -20Q14 -15 9 -13Z" , "bone" ] ,
      [ "M-11 -10Q0 -18 11 -10V6Q0 14 -11 6Z" , "skin" ] , [ "M-11 3Q0 24 11 3Q12 20 0 24Q-12 20 -11 3Z" , "woodDark" ] , [ "M-5.8 -3a1.8 1.8 0 1 0 3.6 0a1.8 1.8 0 1 0 -3.6 0Z" , "night" ] ,
      [ "M2.2 -3a1.8 1.8 0 1 0 3.6 0a1.8 1.8 0 1 0 -3.6 0Z" , "night" ] , [ "M-17 -22H17V-19.500H-17ZM-17 19.500H17V22H-17Z" , "steelDark" ] ,
      [ "M-14.500 -22H-12.300V22H-14.500ZM-5 -22H-2.800V22H-5ZM2.800 -22H5V22H2.800ZM12.300 -22H14.500V22H12.300Z" , "steelDark" ] ] },

    // ---- fish tokens (T-7.3): the fish are counted ----
    // One fish.
    fish_1: { move: [ 0.5 , 0 ] , scale: 0.979 , shapes: [
      [ "M-23 0a23 23 0 1 0 46 0a23 23 0 1 0 -46 0Z" , "seaDark" ] , [ "M-20.5 0a20.5 20.5 0 1 0 41 0a20.5 20.5 0 1 0 -41 0Z" , "paper" ] ,
      [ "M20.500 0A20.500 20.500 0 0 1 -14.500 14.500A20.500 20.500 0 0 0 20.500 0Z" , "" , "shade" ] ,
      [ "M-14.4 0Q-3.2 -12.8 9.6 -5.6Q15.2 -2.88 16.8 0Q15.2 2.88 9.6 5.6Q-3.2 12.8 -14.4 0Z" , "sea" ] , [ "M-11.2 0L-24 -10.4L-20.8 0L-24 10.4Z" , "seaDark" ] ,
      [ "M-9.6 2.4Q0 11.2 12.8 3.2Q15.2 2.88 16.8 0Q15.2 2.88 9.6 5.6Q-3.2 12.8 -14.4 0Z" , "" , "shade" ] , [ "M6.72 -2.08a2.08 2.08 0 1 0 4.16 0a2.08 2.08 0 1 0 -4.16 0Z" , "paper" ] ] },
    // Two fish.
    fish_2: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-23 0a23 23 0 1 0 46 0a23 23 0 1 0 -46 0Z" , "seaDark" ] , [ "M-20.5 0a20.5 20.5 0 1 0 41 0a20.5 20.5 0 1 0 -41 0Z" , "paper" ] ,
      [ "M20.500 0A20.500 20.500 0 0 1 -14.500 14.500A20.500 20.500 0 0 0 20.500 0Z" , "" , "shade" ] ,
      [ "M-10.35 -8Q-2.3 -17.2 6.9 -12.02Q10.93 -10.07 12.08 -8Q10.93 -5.93 6.9 -3.98Q-2.3 1.2 -10.35 -8Z" , "sea" ] , [ "M-8.05 -8L-17.25 -15.47L-14.95 -8L-17.25 -0.53Z" , "seaDark" ] ,
      [ "M-6.9 -6.27Q0 0.05 9.2 -5.7Q10.93 -5.93 12.08 -8Q10.93 -5.93 6.9 -3.98Q-2.3 1.2 -10.35 -8Z" , "" , "shade" ] ,
      [ "M4.83 -9.49a1.4949999999999999 1.4949999999999999 0 1 0 2.99 0a1.4949999999999999 1.4949999999999999 0 1 0 -2.99 0Z" , "paper" ] ,
      [ "M10.35 8Q2.3 -1.2 -6.9 3.98Q-10.92 5.93 -12.07 8Q-10.92 10.07 -6.9 12.02Q2.3 17.2 10.35 8Z" , "sea" ] , [ "M8.05 8L17.25 0.53L14.95 8L17.25 15.48Z" , "seaDark" ] ,
      [ "M6.9 9.73Q0 16.05 -9.2 10.3Q-10.92 10.07 -12.07 8Q-10.92 10.07 -6.9 12.02Q2.3 17.2 10.35 8Z" , "" , "shade" ] ,
      [ "M-7.82 6.51a1.4949999999999999 1.4949999999999999 0 1 0 2.99 0a1.4949999999999999 1.4949999999999999 0 1 0 -2.99 0Z" , "paper" ] ] },
    // Three fish.
    fish_3: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-23 0a23 23 0 1 0 46 0a23 23 0 1 0 -46 0Z" , "seaDark" ] , [ "M-20.5 0a20.5 20.5 0 1 0 41 0a20.5 20.5 0 1 0 -41 0Z" , "paper" ] ,
      [ "M20.500 0A20.500 20.500 0 0 1 -14.500 14.500A20.500 20.500 0 0 0 20.500 0Z" , "" , "shade" ] ,
      [ "M-8.28 -12.5Q-1.84 -19.86 5.52 -15.72Q8.74 -14.16 9.66 -12.5Q8.74 -10.84 5.52 -9.28Q-1.84 -5.14 -8.28 -12.5Z" , "sea" ] ,
      [ "M-6.44 -12.5L-13.8 -18.48L-11.96 -12.5L-13.8 -6.52Z" , "seaDark" ] ,
      [ "M-5.52 -11.12Q0 -6.06 7.36 -10.66Q8.74 -10.84 9.66 -12.5Q8.74 -10.84 5.52 -9.28Q-1.84 -5.14 -8.28 -12.5Z" , "" , "shade" ] ,
      [ "M3.86 -13.7a1.1960000000000002 1.1960000000000002 0 1 0 2.39 0a1.1960000000000002 1.1960000000000002 0 1 0 -2.39 0Z" , "paper" ] ,
      [ "M8.28 0Q1.84 -7.36 -5.52 -3.22Q-8.74 -1.66 -9.66 0Q-8.74 1.66 -5.52 3.22Q1.84 7.36 8.28 0Z" , "sea" ] , [ "M6.44 0L13.8 -5.98L11.96 0L13.8 5.98Z" , "seaDark" ] ,
      [ "M5.52 1.38Q0 6.44 -7.36 1.84Q-8.74 1.66 -9.66 0Q-8.74 1.66 -5.52 3.22Q1.84 7.36 8.28 0Z" , "" , "shade" ] ,
      [ "M-6.26 -1.2a1.1960000000000002 1.1960000000000002 0 1 0 2.39 0a1.1960000000000002 1.1960000000000002 0 1 0 -2.39 0Z" , "paper" ] ,
      [ "M-8.28 12.5Q-1.84 5.14 5.52 9.28Q8.74 10.84 9.66 12.5Q8.74 14.16 5.52 15.72Q-1.84 19.86 -8.28 12.5Z" , "sea" ] , [ "M-6.44 12.5L-13.8 6.52L-11.96 12.5L-13.8 18.48Z" , "seaDark" ] ,
      [ "M-5.52 13.88Q0 18.94 7.36 14.34Q8.74 14.16 9.66 12.5Q8.74 14.16 5.52 15.72Q-1.84 19.86 -8.28 12.5Z" , "" , "shade" ] ,
      [ "M3.86 11.3a1.1960000000000002 1.1960000000000002 0 1 0 2.39 0a1.1960000000000002 1.1960000000000002 0 1 0 -2.39 0Z" , "paper" ] ] },
    // Back of a fish token: waves, no fish.
    fish_back: { move: [ 0 , 0 ] , scale: 1 , shapes: [
      [ "M-23 0a23 23 0 1 0 46 0a23 23 0 1 0 -46 0Z" , "seaDark" ] , [ "M-20.5 0a20.5 20.5 0 1 0 41 0a20.5 20.5 0 1 0 -41 0Z" , "sea" ] ,
      [ "M20.500 0A20.500 20.500 0 0 1 -14.500 14.500A20.500 20.500 0 0 0 20.500 0Z" , "" , "shade" ] ,
      [ "M-14 -8Q-9 -13 -4 -8T6 -8T14 -8M-14 1Q-9 -4 -4 1T6 1T14 1M-14 10Q-9 5 -4 10T6 10T14 10" , "seaLight" , "line" ] , [ "M7.5 -14a1.5 1.5 0 1 0 3 0a1.5 1.5 0 1 0 -3 0Z" , "seaLight" ] ,
      [ "M-10.2 15a1.2 1.2 0 1 0 2.4 0a1.2 1.2 0 1 0 -2.4 0Z" , "seaLight" ] ] },

    // ---- wagon commodities (T-11.2) ----
    // A hammer crossed with a pair of smith's tongs.
    cargo_tools: { move: [ -2.6 , 0.67 ] , scale: 0.998 , shapes: [
      [ "M2.16 -6.13L5.87 -2.79L-12.86 18.02L-16.58 14.68Z" , "wood" ] , [ "M6.55 -23.71L22.9 -8.99L14.87 -0.07L-1.48 -14.79Z" , "steel" ] ,
      [ "M6.55 -23.71L12.49 -18.36L4.46 -9.44L-1.48 -14.79Z" , "" , "light" ] , [ "M-17.69 -13.67L-15.46 -15.68L-0.45 -4.98L21.41 10.33L18.44 13L0 0Z" , "steelDark" ] ,
      [ "M-11.75 -19.03L-13.98 -17.02L-4.91 -0.97L8.03 22.37L11.01 19.69L0 0Z" , "steel" ] , [ "M-4.88 -2.97a2.2 2.2 0 1 0 4.4 0a2.2 2.2 0 1 0 -4.4 0Z" , "gold" ] ] },
    // A heap of sand with a shovel.
    cargo_sand: { move: [ 1.07 , -5.95 ] , scale: 1.003 , shapes: [
      [ "M-24 22Q-14 22 -9 6Q-4 -12 1 6Q6 22 16 22Z" , "sand" ] , [ "M1 6Q6 22 16 22H4Q2 14 -4 -4Q0 -6 1 6Z" , "" , "shade" ] , [ "M-9 6Q-4 -12 -1 -6Q-5 0 -9 6Z" , "" , "light" ] ,
      [ "M16.02 -7.88L18.74 -6.62L9.44 13.32L6.72 12.05Z" , "woodDark" ] , [ "M4.4 8.76L13.46 12.99L8.33 21.63L3.43 22.66L1.08 18.25Z" , "steel" ] ,
      [ "M14.6 -10.75L21.85 -7.37L20.58 -4.65L13.33 -8.03Z" , "woodDark" ] , [ "M-18.2 16a1.2 1.2 0 1 0 2.4 0a1.2 1.2 0 1 0 -2.4 0Z" , "grainDark" ] ,
      [ "M-13.2 19a1.2 1.2 0 1 0 2.4 0a1.2 1.2 0 1 0 -2.4 0Z" , "grainDark" ] ] },
    // A block of marble.
    cargo_marble: { move: [ 0 , -4 ] , scale: 1.095 , shapes: [
      [ "M-21 -5L0 -15L21 -5L0 5Z" , "marbleLight" ] , [ "M-21 -5L0 5L0 23L-21 13Z" , "marble" ] , [ "M21 -5L0 5L0 23L21 13Z" , "marbleDark" ] ,
      [ "M-14 -7Q-6 -6 -2 -11M-12 8L-6 13M8 12L14 8" , "steel" , "line" ] ] },
    // A glass bottle.
    cargo_glass: { move: [ 0 , 1 ] , scale: 1 , shapes: [
      [ "M-9 22V1Q-9 -5 -4 -9V-19H4V-9Q9 -5 9 1V22Z" , "glass" ] , [ "M4 -9Q9 -5 9 1V22H3V-4Q4 -6 4 -9Z" , "" , "shade" ] , [ "M-7 6V1Q-7 -3 -3 -6V-3Q-5 0 -5 6Z" , "" , "light" ] ,
      [ "M-4.500 -24H4.500V-19H-4.500Z" , "woodLight" ] , [ "M-9 11H9" , "paper" , "line" ] ] },
  },

  // Draws an icon of Art.icons or of this file: Art.paint( ) with this
  // palette added to Art's.
  paint( icon ) {
    return Art.paint.call( Object.assign( Object.create( Art ) , { palette: Object.assign( {} , Art.palette , this.palette ) } ) , icon );
  },

  // An icon for the page, like Art.icon( ).
  icon( name ) { return Art.svg( this.paint( this.icons[ name ] ) , "-26 -26 52 52" , "art-icon" ); },
};
