#!/usr/bin/env bash
# Play bot profiles against each other and report which wins more.
# The profiles are in server/engine/bot_profiles.go; how the arena counts
# is in server/engine/arena.go; what we have learned is in docs/strategy/bot-testing.md.
#
#   scripts/arena.sh                              default vs simple, 1000 games each way, 4 seats
#   scripts/arena.sh -b cities_first              default vs another profile
#   scripts/arena.sh -a ore_grain -b settle_first any two profiles
#   scripts/arena.sh -all                         every profile vs default, with a summary
#   scripts/arena.sh -all -a ore_grain            every profile vs ore_grain
#   scripts/arena.sh -games 5000 -seats 3         more games, another table size
#   scripts/arena.sh -board huge -points 12       house rules
#   scripts/arena.sh -sea islets                  a sea map (the list is in sea_modes.go)
#   scripts/arena.sh -cities                      Cities & Knights; with -sea <map>, at sea
#   scripts/arena.sh -cities -scenario rivers     a scenario, alone or with Cities & Knights
#   scripts/arena.sh -scenario rivers,trains    two scenarios together (pairs.go), or all five (ultimate.go)
#   scripts/arena.sh -seed 1000                   a fresh set of boards
#   scripts/arena.sh -list                        the profiles and what each changes
#
# Each comparison is played both ways round on the same boards: A in one seat
# against B in the rest, then B alone against A. A profile no better than the
# others wins 1/seats of its games alone; the 95% interval shows how much of
# a difference could be luck.
set -euo pipefail
cd "$( dirname "${BASH_SOURCE[0]}" )/.."
args=( -arena.games=1000 )
while (( $# > 0 )); do
	case "$1" in
		-a|-b|-games|-seats|-board|-sea|-scenario|-points|-seed)
			[[ $# -ge 2 ]] || { echo "$1 needs a value" >&2; exit 2; }
			args+=( "-arena.${1#-}=$2" ); shift 2 ;;
		-all|-list|-cities)
			args+=( "-arena.${1#-}" ); shift ;;
		-h|--help)
			sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
		*)
			echo "unknown option $1 (try -h)" >&2; exit 2 ;;
	esac
done
go test ./server/engine -run '^TestArena$' -count=1 -v -timeout 0 -args "${args[@]}" | grep -v -E '^(=== RUN|--- PASS|PASS|ok )'
