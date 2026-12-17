#!/usr/bin/env node
// Checks the trade arithmetic in static/js/trade_plan.js without a browser.
// Run on its own: node scripts/check_trade.js
const fs = require( "fs" );
const path = require( "path" );
const vm = require( "vm" );
const assert = require( "assert" );

const source = fs.readFileSync( path.join( __dirname , ".." , "static" , "js" , "trade_plan.js" ) , "utf8" );
const page = {};
vm.createContext( page );
vm.runInContext( source + "\nglobalThis.TradePlan = TradePlan;" , page );
const Plan = page.TradePlan;
const plain = ( value ) => JSON.parse( JSON.stringify( value ) );

let failures = 0;
function check( name , work ) {
  try {
    work();
    console.log( "ok    " + name );
  } catch ( error ) {
    failures += 1;
    console.log( "FAIL  " + name + ": " + error.message );
  }
}
const same = ( got , want ) => assert.deepStrictEqual( plain( got ) , want );

// Wood, brick, wool, grain, ore, as server/engine/state.go has them.
const costs = { road: [ 1 , 1 , 0 , 0 , 0 ] , settlement: [ 1 , 1 , 1 , 1 , 0 ] , city: [ 0 , 0 , 0 , 2 , 3 ] , card: [ 0 , 0 , 1 , 1 , 1 ] };
const full = [ 19 , 19 , 19 , 19 , 19 ];
const four = [ 4 , 4 , 4 , 4 , 4 ];
const items = ( closed ) => Object.keys( costs ).map( ( key ) => ( { key: key , cost: costs[ key ] , open: key !== closed } ) );

check( "short, spare and after" , () => {
  same( Plan.short( costs.city , [ 4 , 0 , 0 , 1 , 3 ] ) , [ 0 , 0 , 0 , 1 , 0 ] );
  same( Plan.spare( costs.city , [ 4 , 0 , 0 , 1 , 4 ] ) , [ 4 , 0 , 0 , 0 , 1 ] );
  same( Plan.after( [ 4 , 0 , 0 , 1 , 3 ] , [ 4 , 0 , 0 , 0 , 0 ] , [ 0 , 0 , 0 , 1 , 0 ] ) , [ 0 , 0 , 0 , 2 , 3 ] );
} );

check( "bank: 4:1 for the missing card" , () => {
  same( Plan.suggestBank( costs.city , [ 4 , 0 , 0 , 1 , 3 ] , four , full ) , { give: [ 4 , 0 , 0 , 0 , 0 ] , get: [ 0 , 0 , 0 , 1 , 0 ] } );
} );
check( "bank: a 2:1 harbor goes before a bigger pile at 3:1" , () => {
  same( Plan.suggestBank( costs.city , [ 6 , 2 , 0 , 1 , 3 ] , [ 3 , 2 , 3 , 3 , 3 ] , full ) , { give: [ 0 , 2 , 0 , 0 , 0 ] , get: [ 0 , 0 , 0 , 1 , 0 ] } );
} );
check( "bank: part of what is missing" , () => {
  same( Plan.suggestBank( costs.city , [ 4 , 0 , 0 , 1 , 1 ] , four , full ) , { give: [ 4 , 0 , 0 , 0 , 0 ] , get: [ 0 , 0 , 0 , 0 , 1 ] } );
} );
check( "bank: nothing when spares fall short, the bank is out, or nothing is missing" , () => {
  assert.strictEqual( Plan.suggestBank( costs.city , [ 3 , 0 , 0 , 1 , 3 ] , four , full ) , null );
  assert.strictEqual( Plan.suggestBank( costs.city , [ 4 , 0 , 0 , 1 , 3 ] , four , [ 9 , 9 , 9 , 0 , 9 ] ) , null );
  assert.strictEqual( Plan.suggestBank( costs.road , [ 9 , 1 , 0 , 0 , 0 ] , four , full ) , null );
} );

check( "players: one spare card for each missing one" , () => {
  same( Plan.suggestPlayers( costs.settlement , [ 3 , 3 , 0 , 0 , 0 ] ) , { give: [ 1 , 1 , 0 , 0 , 0 ] , get: [ 0 , 0 , 1 , 1 , 0 ] } );
} );
check( "players: fewer when little is spare, null when none" , () => {
  same( Plan.suggestPlayers( costs.city , [ 1 , 0 , 0 , 0 , 0 ] ) , { give: [ 1 , 0 , 0 , 0 , 0 ] , get: [ 0 , 0 , 0 , 2 , 3 ] } );
  assert.strictEqual( Plan.suggestPlayers( costs.city , [ 0 , 0 , 0 , 2 , 1 ] ) , null );
  assert.strictEqual( Plan.suggestPlayers( costs.road , [ 5 , 5 , 0 , 0 , 0 ] ) , null );
} );

check( "every hand up to 5 of each: suggestions are legal and keep what the goal needs" , () => {
  const rateSets = [ four , [ 3 , 3 , 3 , 3 , 3 ] , [ 2 , 3 , 3 , 3 , 2 ] , [ 4 , 2 , 4 , 4 , 4 ] ];
  const bank = [ 1 , 0 , 2 , 1 , 19 ];
  for ( let n = 0; n < 6 ** 5; n++ ) {
    const hand = [ 0 , 1 , 2 , 3 , 4 ].map( ( i ) => Math.floor( n / 6 ** i ) % 6 );
    Object.values( costs ).forEach( ( cost ) => {
      const sound = ( trade ) => {
        const after = Plan.after( hand , trade.give , trade.get );
        hand.forEach( ( have , i ) => {
          assert( trade.give[ i ] <= have );
          assert( !( trade.give[ i ] && trade.get[ i ] ) );
          if ( trade.give[ i ] ) assert( after[ i ] >= cost[ i ] );
        } );
        assert( Plan.total( Plan.short( cost , after ) ) < Plan.total( Plan.short( cost , hand ) ) );
      };
      const offer = Plan.suggestPlayers( cost , hand );
      if ( offer ) sound( offer );
      rateSets.forEach( ( rates ) => {
        const trade = Plan.suggestBank( cost , hand , rates , bank );
        if ( !trade ) return;
        sound( trade );
        let credit = 0;
        trade.give.forEach( ( count , i ) => {
          assert.strictEqual( count % rates[ i ] , 0 );
          credit += count / rates[ i ];
          assert( trade.get[ i ] <= bank[ i ] );
        } );
        assert.strictEqual( credit , Plan.total( trade.get ) );
      } );
    } );
  }
} );

check( "default goal: the closest one still missing something" , () => {
  assert.strictEqual( Plan.defaultGoal( items() , [ 4 , 0 , 0 , 1 , 3 ] ) , "city" );
  assert.strictEqual( Plan.defaultGoal( items( "city" ) , [ 4 , 0 , 0 , 1 , 3 ] ) , "card" );
  assert.strictEqual( Plan.defaultGoal( items() , [ 1 , 1 , 0 , 0 , 0 ] ) , "settlement" );
  assert.strictEqual( Plan.defaultGoal( items() , [ 5 , 5 , 5 , 5 , 5 ] ) , null );
} );

if ( failures > 0 ) {
  console.log( failures + " failed" );
  process.exit( 1 );
}
console.log( "all passed" );
