// The arithmetic behind the trade screens (js/table.js): what a build still
// needs, what can be spared for it, and a trade that brings it closer. Every
// hand, cost and trade is a list of counts in resource order. No page code, so
// scripts/check_trade.js can run it alone.
const TradePlan = {
  total( counts ) { return counts.reduce( ( a , b ) => a + b , 0 ); },

  // What hand lacks of cost.
  short( cost , hand ) {
    return cost.map( ( n , i ) => Math.max( 0 , n - ( hand[ i ] || 0 ) ) );
  },

  // What hand has beyond cost.
  spare( cost , hand ) {
    return cost.map( ( n , i ) => Math.max( 0 , ( hand[ i ] || 0 ) - n ) );
  },

  after( hand , give , get ) {
    return hand.map( ( n , i ) => n - give[ i ] + get[ i ] );
  },

  covers( hand , cost ) {
    return this.total( this.short( cost , hand ) ) === 0;
  },

  // A bank trade toward cost: whole sets of spare cards, cheapest rate first
  // and then the most plentiful, for missing cards the bank has. It may cover
  // only part of what is missing; null when it can't get a single card.
  suggestBank( cost , hand , rates , bank ) {
    const missing = this.short( cost , hand );
    const spare = this.spare( cost , hand );
    const give = hand.map( () => 0 );
    const get = hand.map( () => 0 );
    for ( ;; ) {
      let from = -1;
      spare.forEach( ( n , i ) => {
        if ( n < rates[ i ] ) return;
        if ( from < 0 || rates[ i ] < rates[ from ] || ( rates[ i ] === rates[ from ] && n > spare[ from ] ) ) from = i;
      } );
      let to = -1;
      missing.forEach( ( n , i ) => {
        if ( n > 0 && bank[ i ] > get[ i ] && ( to < 0 || n > missing[ to ] ) ) to = i;
      } );
      if ( from < 0 || to < 0 ) break;
      spare[ from ] -= rates[ from ];
      give[ from ] += rates[ from ];
      missing[ to ] -= 1;
      get[ to ] += 1;
    }
    return this.total( get ) ? { give: give , get: get } : null;
  },

  // An offer to the players toward cost: everything missing, for as many
  // spare cards, the most plentiful first. Null when nothing is missing or
  // nothing is spare.
  suggestPlayers( cost , hand ) {
    const get = this.short( cost , hand );
    const spare = this.spare( cost , hand );
    const give = hand.map( () => 0 );
    for ( let n = this.total( get ); n > 0; n-- ) {
      const most = spare.indexOf( Math.max( ...spare ) );
      if ( spare[ most ] <= 0 ) break;
      spare[ most ] -= 1;
      give[ most ] += 1;
    }
    return this.total( give ) ? { give: give , get: get } : null;
  },

  // The goal to start on: of { key , cost , open }, the open one missing the
  // fewest cards but at least one. Ties go to the earlier in goalOrder.
  goalOrder: [ "city" , "settlement" , "science" , "trade" , "politics" , "card" , "ship" , "knight" , "activate" , "road" , "wall" ],
  defaultGoal( items , hand ) {
    let best = null;
    let fewest = Infinity;
    this.goalOrder.forEach( ( key ) => {
      const item = items.find( ( one ) => one.key === key );
      if ( !item || !item.open ) return;
      const missing = this.total( this.short( item.cost , hand ) );
      if ( missing > 0 && missing < fewest ) {
        fewest = missing;
        best = key;
      }
    } );
    return best;
  },
};
