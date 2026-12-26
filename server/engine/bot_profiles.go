package engine

import (
	sort "sort"
)

// BotProfile is every number and switch a bot's play turns on. The game's
// bots all play DefaultBot; the arena (arena.go) plays the others against it
// to find out whether each idea in theory/bot-testing.md actually wins games.
type BotProfile struct {
	Name string
	// About says in a line what the profile changes, for the arena report.
	About string

	// ResourceWeight is how much a dot of each resource is worth before the
	// board's own scarcity, in tenths (ResourceNames order).
	ResourceWeight Res
	// Scarcity weights a resource up when this board makes little of it:
	// the weight is average share ÷ this resource's share of the board's
	// dots, moved ScarcityStrength percent of the way from 1, then clamped
	// to ScarcityLow..ScarcityHigh (tenths).
	Scarcity         bool
	ScarcityStrength int
	ScarcityLow      int
	ScarcityHigh     int
	// DiversityBonus is added per resource a spot adds that the seat lacks,
	// in dots.
	DiversityBonus int
	// HarborGeneric is a 3:1 harbor's worth, in tenths of a dot.
	HarborGeneric int
	// HarborSpecific is a 2:1 harbor's worth per dot of its resource the seat
	// makes, in tenths of a dot.
	HarborSpecific int
	// CitiesHarbors scales both harbor weights in Cities & Knights, in percent.
	CitiesHarbors int
	// RoadSearchDepth is how many roads ahead a bot looks for a spot.
	RoadSearchDepth int
	// RoadDistancePenalty discounts a far spot: value × 10 / (10 + this × roads).
	RoadDistancePenalty int
	// SettleFirstUntil: with fewer buildings than this, a settlement is
	// wanted before a city.
	SettleFirstUntil int
	// BankTradesPerTurn caps bank trades in one turn; 0 never trades.
	BankTradesPerTurn int
	// SpendOverLimit builds a road rather than end a turn over the discard limit.
	SpendOverLimit bool
	// KnightAlways plays a knight whenever it can; false keeps it for a
	// bandit on its own hex or a Largest Army it can take.
	KnightAlways bool
	// LeaderPower is how hard the bandit leans on the leader: rivals are
	// weighted by public points to this power (0 ignores points).
	LeaderPower int
	// MonopolyPerRival plays monopoly once rivals hold this many cards each on average.
	MonopolyPerRival int
	// MonopolyCards is how many cards a planning bot must expect from it, in tenths.
	MonopolyCards int
	// AcceptOffers lets the bot accept other players' trade offers.
	AcceptOffers bool
	// OffersPerTurn caps the offers a bot makes to players in one turn; 0 never offers.
	OffersPerTurn int
	// OfferShort: it offers toward a goal at most this many cards short.
	OfferShort int
	// OfferFirst asks for what its best goal lacks before building a lesser one.
	OfferFirst bool
	// LeaderMargin: no trades with a player this close to winning.
	LeaderMargin int
	// TollDetour buys a coin for the wagon's tolls when going round them costs
	// this many movement points more; 0 never does.
	TollDetour int

	// Plan weighs builds by what they are worth and how long they take
	// (bot_plan.go) in place of the fixed order.
	Plan bool
	// PlanPoint is what a victory point is worth, in tenths of a dot, and
	// PlanPip the worth of a spot's own value at the start of the game, in
	// percent, falling to nothing as someone nears the win.
	PlanPoint int
	PlanPip   int
	// PlanPatience is the rounds added to every wait, in tenths: more of it
	// favors big builds over quick ones.
	PlanPatience int
	// PlanRoad and PlanRoute are how sure a spot at the end of a road, and the
	// longest road, are to be had, in percent; 0 never goes for the longest.
	PlanRoad  int
	PlanRoute int
	// PlanReach is how many pieces short of the longest road a bot goes for it.
	PlanReach int
	// PlanCard is what a development card is worth beside points and army, in
	// tenths of a dot; PlanArmy how sure the army is, in percent.
	PlanCard int
	PlanArmy int
	// PlanRisk scales saving up over the discard limit, in percent.
	PlanRisk int
	// PlanHold is how strongly a bot saves for the best build rather than do
	// a lesser one now, in percent; 0 builds whatever it can.
	PlanHold int
	// PlanHands judges trades, discards and cards by what the hand is worth to
	// the plans; PlanSecond is how much the second plan counts there, in
	// percent, and PlanGain what a trade must add to be taken, in percent.
	PlanHands  bool
	PlanSecond int
	PlanGain   int
	// Cities & Knights: PlanImprove is what an improvement is worth beside a
	// metropolis, in tenths of a dot; PlanMetropolis how sure that is, and
	// PlanKnights what a knight the defense lacks is worth, in percent of its
	// points and of a point.
	PlanImprove    int
	PlanMetropolis int
	PlanKnights    int
	// PlanMode is what a sea map's own builds are worth to a hand, PlanCrew and
	// PlanShip a crew and a ship in Explorers & Pirates, in percent of a point.
	PlanMode int
	PlanCrew int
	PlanShip int
}

// DefaultBot is how the game's bots play.
var DefaultBot = BotProfile{
	Name: "default" , About: "the bots the game uses" ,
	ResourceWeight: Res{ 10 , 10 , 10 , 10 , 10 } , Scarcity: true , ScarcityStrength: 100 , ScarcityLow: 10 , ScarcityHigh: 13 , DiversityBonus: 3 ,
	HarborGeneric: 15 , HarborSpecific: 6 , CitiesHarbors: 33 , RoadSearchDepth: 4 , RoadDistancePenalty: 4 ,
	SettleFirstUntil: 4 , BankTradesPerTurn: 4 , SpendOverLimit: true , KnightAlways: true ,
	LeaderPower: 2 , MonopolyPerRival: 3 , MonopolyCards: 25 , AcceptOffers: true , OffersPerTurn: 2 , OfferShort: 2 , LeaderMargin: 2 , TollDetour: 2 ,
	Plan: true , PlanPoint: 80 , PlanPip: 100 , PlanPatience: 8 , PlanRoad: 80 , PlanRoute: 30 , PlanReach: 3 , PlanCard: 40 , PlanArmy: 50 , PlanRisk: 80 , PlanHold: 100 ,
	PlanHands: true , PlanSecond: 30 , PlanGain: 20 ,
	PlanImprove: 50 , PlanMetropolis: 60 , PlanKnights: 60 , PlanMode: 150 , PlanCrew: 80 , PlanShip: 80 ,
}

// variant is DefaultBot with change applied.
func variant( name string , about string , change func( p *BotProfile ) ) ( profile BotProfile ) {
	profile = DefaultBot
	profile.Name , profile.About = name , about
	change( &profile )
	return
}

// BotProfiles is every named profile the arena knows.
var BotProfiles = map[ string ]BotProfile{}

func init() {
	for _ , profile := range []BotProfile{
		DefaultBot,
		variant( "simple" , "a naive player: raw dots only, no bank trades, holds knights, ignores who leads" , func( p *BotProfile ) {
			p.ResourceWeight = Res{ 10 , 10 , 10 , 10 , 10 }
			p.Scarcity , p.DiversityBonus , p.HarborGeneric , p.HarborSpecific = false , 0 , 0 , 0
			p.BankTradesPerTurn , p.SpendOverLimit , p.KnightAlways , p.LeaderPower = 0 , false , false , 0
		} ),
		variant( "classic" , "the bots of 2026-12-25: a fixed order of builds" , func( p *BotProfile ) { p.Plan , p.ResourceWeight = false , Res{ 10 , 10 , 7 , 10 , 9 } } ),
		variant( "old_weights" , "wool worth 0.7 of a dot and ore 0.9, as before 2026-12-26" , func( p *BotProfile ) { p.ResourceWeight = Res{ 10 , 10 , 7 , 10 , 9 } } ),
		variant( "ore_grain" , "dots of ore and grain worth more, wood and brick less" , func( p *BotProfile ) { p.ResourceWeight = Res{ 8 , 8 , 7 , 12 , 12 } } ),
		variant( "no_scarcity" , "ignores how much of each resource the board makes" , func( p *BotProfile ) { p.Scarcity = false } ),
		variant( "scarcity_half" , "old clamp 0.6-1.8 at half strength" , func( p *BotProfile ) { p.ScarcityStrength , p.ScarcityLow , p.ScarcityHigh = 50 , 6 , 18 } ),
		variant( "scarcity_quarter" , "old clamp 0.6-1.8 at quarter strength" , func( p *BotProfile ) { p.ScarcityStrength , p.ScarcityLow , p.ScarcityHigh = 25 , 6 , 18 } ),
		variant( "scarcity_mild" , "clamped 0.8-1.3: common resources weighted down a little too" , func( p *BotProfile ) { p.ScarcityLow , p.ScarcityHigh = 8 , 13 } ),
		variant( "scarcity_soft" , "clamped 0.9-1.1" , func( p *BotProfile ) { p.ScarcityLow , p.ScarcityHigh = 9 , 11 } ),
		variant( "old_scarcity" , "the first default: scarcity clamped 0.6-1.8, common resources weighted down" , func( p *BotProfile ) { p.ScarcityLow , p.ScarcityHigh = 6 , 18 } ),
		variant( "no_diversity" , "no bonus for a resource it lacks" , func( p *BotProfile ) { p.DiversityBonus = 0 } ),
		variant( "big_diversity" , "triple the bonus for a resource it lacks" , func( p *BotProfile ) { p.DiversityBonus = 9 } ),
		variant( "no_harbors" , "harbors worth nothing when placing" , func( p *BotProfile ) { p.HarborGeneric , p.HarborSpecific = 0 , 0 } ),
		variant( "harbor_lover" , "harbors worth three times as much" , func( p *BotProfile ) { p.HarborGeneric , p.HarborSpecific = 45 , 18 } ),
		variant( "ck_harbors_full" , "Cities & Knights: harbors worth as much as in the base game" , func( p *BotProfile ) { p.CitiesHarbors = 100 } ),
		variant( "ck_harbors_half" , "Cities & Knights: harbors worth half the base game's" , func( p *BotProfile ) { p.CitiesHarbors = 50 } ),
		variant( "ck_harbors_none" , "Cities & Knights: harbors worth nothing" , func( p *BotProfile ) { p.CitiesHarbors = 0 } ),
		variant( "cities_first" , "a city always before a settlement" , func( p *BotProfile ) { p.SettleFirstUntil = 0 } ),
		variant( "settle_first" , "a settlement always before a city" , func( p *BotProfile ) { p.SettleFirstUntil = 99 } ),
		variant( "no_bank" , "never trades with the bank" , func( p *BotProfile ) { p.BankTradesPerTurn = 0 } ),
		variant( "no_offers" , "never offers a trade to players, though it answers theirs" , func( p *BotProfile ) { p.OffersPerTurn = 0 } ),
		variant( "one_offer" , "one offer a turn" , func( p *BotProfile ) { p.OffersPerTurn = 1 } ),
		variant( "three_offers" , "up to three offers a turn" , func( p *BotProfile ) { p.OffersPerTurn = 3 } ),
		variant( "offer_first" , "offers toward its best goal before building a lesser one" , func( p *BotProfile ) { p.OfferFirst = true } ),
		variant( "offer_last_card" , "offers only for the last card of a goal" , func( p *BotProfile ) { p.OfferShort = 1 } ),
		variant( "no_spend" , "ends a turn over the discard limit without spending" , func( p *BotProfile ) { p.SpendOverLimit = false } ),
		variant( "hold_knights" , "plays a knight only for its own hex or Largest Army" , func( p *BotProfile ) { p.KnightAlways = false } ),
		variant( "blind_robber" , "bandit blocks the most production, whoever leads" , func( p *BotProfile ) { p.LeaderPower = 0 } ),
		variant( "short_roads" , "looks only 2 roads ahead for a spot" , func( p *BotProfile ) { p.RoadSearchDepth = 2 } ),
		variant( "long_roads" , "looks 6 roads ahead, barely discounting distance" , func( p *BotProfile ) { p.RoadSearchDepth , p.RoadDistancePenalty = 6 , 1 } ),
		variant( "no_hands" , "plans its builds but judges cards by need, not by what the hand is worth" , func( p *BotProfile ) { p.PlanHands = false } ),
		variant( "no_saving" , "plans, but builds whatever it can pay for" , func( p *BotProfile ) { p.PlanHold = 0 } ),
		variant( "no_route" , "plans, but never goes for the longest road" , func( p *BotProfile ) { p.PlanRoute = 0 } ),
		variant( "route_lover" , "values the longest road as if it were nearly sure" , func( p *BotProfile ) { p.PlanRoute = 70 } ),
	} {
		BotProfiles[ profile.Name ] = profile
	}
}

// BotProfileNames is every profile name, sorted, default first.
func BotProfileNames() ( names []string ) {
	for name := range BotProfiles {
		if name != DefaultBot.Name { names = append( names , name ) }
	}
	sort.Strings( names )
	names = append( []string{ DefaultBot.Name } , names... )
	return
}
