#!/usr/bin/env bash
# Download the official rulebook PDFs into local/rulebooks/.
#
# The rulebooks are the publisher's copyrighted files, so they are not kept
# in this repository (local/ is gitignored). This script
# fetches them from the publisher's own site into the layout the project
# expects, so a fresh clone can rebuild the local reference folder.
#
#   scripts/rulebooks/fetch-rulebooks.sh            download every missing file
#   scripts/rulebooks/fetch-rulebooks.sh --force    download every file again
#   scripts/rulebooks/fetch-rulebooks.sh --check    download nothing: ask the
#                                               server for each file's size
#                                               and compare it with the copy
#   scripts/rulebooks/fetch-rulebooks.sh --list     print the path and URL table
#   scripts/rulebooks/fetch-rulebooks.sh seafarers  only entries whose path
#                                               contains "seafarers" (any
#                                               option combines with filters)
#
# Run it from anywhere; paths are relative to the repository root.
# Source list: docs/rulebooks/index.md (the publisher's links).

set -u

ROOT="$( cd "$( dirname "$0" )/../.." && pwd )"
DEST="${ROOT}/local/rulebooks"
BASE="https://www.catan.com/sites/default/files"
BASE_DE="https://www.catan.de/sites/default/files"

MODE="missing"
FILTERS=()
for arg in "$@"; do
	case "$arg" in
		--force) MODE="force" ;;
		--check) MODE="check" ;;
		--list)  MODE="list" ;;
		-h|--help) sed -n '2,19p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
		-*) echo "unknown option: $arg" >&2; exit 2 ;;
		*) FILTERS+=( "$arg" ) ;;
	esac
done

command -v curl >/dev/null || { echo "curl is required" >&2; exit 1; }

# local path (under local/rulebooks/) | URL path (under $BASE, already percent-encoded)
# A URL path starting with "de:" is on the German site ($BASE_DE) instead.
SOURCES='
01-base/CATAN-2025-Rulebook.pdf|2025-03/CN3081%20CATAN%E2%80%93The%20Game%20Rulebook%20secure%20%281%29.pdf
01-base/CATAN-2025-5-6-Rulebook.pdf|2025-03/CN3082%20CATAN%20%E2%80%93%205-6%20Rulebook%202025%20reduced.pdf
01-base/archive/CATAN-2020-Rules-and-Almanac.pdf|2021-06/catan_base_rules_2020_200707.pdf
01-base/archive/CATAN-2022-5-6-Rules.pdf|2024-03/Catan%20Game%205-6%20Rules%202022%20240313.pdf
02-seafarers/Seafarers-2025-Rulebook.pdf|2025-03/CN3083%20CATAN%E2%80%93Seafarers%20Rulebook%202025%20secured%20reduced.pdf
02-seafarers/Seafarers-2025-5-6-Rulebook.pdf|2025-03/CN3084%20CATAN%20%E2%80%93%20Seafarers_%205-6%20Player_%20Rulebook.pdf
02-seafarers/archive/Seafarers-2021-Rules-and-Scenarios.pdf|2021-06/catan-seafarers_2021_rule_book_201201.pdf
02-seafarers/archive/Seafarers-2023-5-6-Rules-and-Scenarios.pdf|2024-03/Catan%20Seafarers%205-6%202023%20Rules%20220313.pdf
03-cities-and-knights/Cities-and-Knights-2025-Rulebook.pdf|2025-03/CN3087%20CATAN%E2%80%93Cities%26Knights_%20Rulebook.pdf
03-cities-and-knights/Cities-and-Knights-2025-5-6-Rulebook.pdf|2025-03/CN3088%20CATAN%E2%80%93Cities%20%26%20Knights%205-6_%20Rulebook.pdf
03-cities-and-knights/archive/Cities-and-Knights-2020-Rules-and-Almanac.pdf|2021-06/catan_c_k_2020_rule_book_200708.pdf
03-cities-and-knights/archive/Cities-and-Knights-2023-5-6-Rules.pdf|2024-03/Catan%20C%26K%205-6%202023%20Rules%20240313.pdf
04-traders-and-barbarians/Traders-and-Barbarians-2025-Rulebook.pdf|2025-04/CN3089%20CATAN%20%E2%80%93%20T%26B%20Rulebook.pdf
04-traders-and-barbarians/Traders-and-Barbarians-2025-5-6-Rulebook.pdf|2025-04/CN3090%20CATAN%20%E2%80%93%20T%26B%205-6%20Expansion%20Rulebook.pdf
04-traders-and-barbarians/archive/Traders-and-Barbarians-2020-Rules.pdf|2021-06/catan-t_b_2020_rule_book_200820.pdf
04-traders-and-barbarians/archive/Traders-and-Barbarians-2020-5-6-Rules.pdf|2024-03/Catan%20T%26B%205-6%202020%20Rules%20240313.pdf
05-explorers-and-pirates/Explorers-and-Pirates-2025-Rulebook.pdf|2025-04/CN3085%20CATAN%20%E2%80%93%20E%26P%20Rulebook.pdf
05-explorers-and-pirates/Explorers-and-Pirates-2025-Missions.pdf|2025-04/CN3085%20CATAN%20%E2%80%93%20E%26P%20Missions.pdf
05-explorers-and-pirates/Explorers-and-Pirates-2025-5-6-Rules.pdf|2025-04/CN3086%20CATAN%20%E2%80%93%20E%26P%205-6%20Expansion%20Rules.pdf
05-explorers-and-pirates/archive/Explorers-and-Pirates-2020-Rules.pdf|2021-06/catan_e_p_2020_merged_200707.pdf
05-explorers-and-pirates/archive/Explorers-and-Pirates-2022-5-6-Rules.pdf|2024-03/Catan%20E%26P%205-6%202022%20Rules%20240313.pdf
06-combinations/TB-Barbarian-Attack+TB.pdf|2025-07/Barbarian%20Attack%20-%20Traders%20and%20Barbarians.pdf
06-combinations/TB-Caravans+Barbarian-Attack.pdf|2025-07/The%20Caravans%20-%20Barbarian%20Attack.pdf
06-combinations/TB-Caravans+TB.pdf|2025-07/The%20Caravans%20-%20Traders%20and%20Barbarians.pdf
06-combinations/TB-Fishermen+Barbarian-Attack.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20Barbarian%20Attack.pdf
06-combinations/TB-Fishermen+Caravans.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20The%20Caravans.pdf
06-combinations/TB-Fishermen+Rivers.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20The%20Rivers%20of%20Catan.pdf
06-combinations/TB-Fishermen+TB.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20Traders%20and%20Barbarians.pdf
06-combinations/TB-Rivers+Barbarian-Attack.pdf|2025-07/The%20Rivers%20of%20Catan%20-%20Barbarian%20Attack.pdf
06-combinations/TB-Rivers+Caravans.pdf|2025-07/The%20Rivers%20of%20Catan%20-%20The%20Caravans.pdf
06-combinations/TB-Rivers+TB.pdf|2025-07/The%20Rivers%20of%20Catan%20-%20Traders%20and%20Barbarians.pdf
06-combinations/TB-Ultimate.pdf|2025-07/Traders%20%26%20Barbarians%20Ultimate_new.pdf
06-combinations/TB+Seafarers-Barbarian-Attack.pdf|2025-07/Barbarian%20Attack%20-%20Seafarers.pdf
06-combinations/TB+Seafarers-Caravans.pdf|2025-07/The%20Caravans%20-%20Seafarers.pdf
06-combinations/TB+Seafarers-Fishermen.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20Seafarers.pdf
06-combinations/TB+Seafarers-Rivers.pdf|2025-07/The%20Rivers%20of%20Catan%20-%20Seafarers.pdf
06-combinations/TB+Seafarers.pdf|2025-07/Traders%20and%20Barbarians%20-%20Seafarers.pdf
06-combinations/TB+CK-Barbarian-Attack.pdf|2025-07/Barbarian%20Attack%20-%20Cities%20and%20Knights.pdf
06-combinations/TB+CK-Catan-for-Two.pdf|2025-07/Catan%20for%202%20-%20Cities%20and%20Knights.pdf
06-combinations/TB+CK-Caravans.pdf|2025-07/The%20Caravans%20-%20Cities%20and%20Knights.pdf
06-combinations/TB+CK-Fishermen.pdf|2025-07/The%20Fishermen%20of%20Catan%20-%20Cities%20and%20Knights.pdf
06-combinations/TB+CK-Rivers.pdf|2025-07/The%20Rivers%20of%20Catan%20-%20Cities%20and%20Knights.pdf
06-combinations/TB+CK.pdf|2025-07/Traders%20and%20Barbarians%20-%20Cities%20and%20Knights.pdf
06-combinations/EP+Seafarers.pdf|2025-08/CATAN%20-%20E%20%26%20P%20combination%20with%20Seafareres%20_old.pdf
06-combinations/EP+CK.pdf|2025-08/ExplorersPirates%20w%20CnK_0.pdf
06-combinations/EP+TB.pdf|2025-08/CATAN%20-%20E%20%26%20P%20combination%20with%20T%26B%20_old.pdf
06-combinations/Seafarers+CK-3D-Rules.pdf|2024-01/Rules_3D_Seafarers_Cities%26Knights.pdf
06-combinations/Seafarers+CK-3D-Appendix.pdf|2024-01/Appendix_3D_Seafarers_Cities%26Knights.pdf
07-scenario-packs/Oil-Springs.pdf|2021-08/catan_oilsprings_rules.pdf
07-scenario-packs/Frenemies.pdf|2021-07/catan_frenemies_rules_093012s.pdf
07-scenario-packs/Helpers-2nd-Edition.pdf|2023-02/Helpers_Rules.pdf
07-scenario-packs/archive/Helpers-of-Catan-1st-Edition.pdf|2021-07/helpers_of_catan_rules_190228.pdf
07-scenario-packs/Treasures-Dragons-and-Adventurers.pdf|2021-08/Treasure%20Dragons%20and%20Adventurers%20Rulebook_210107-sm.pdf
07-scenario-packs/Legend-of-the-Sea-Robbers.pdf|2021-06/catan-searobbers_rule_book_171009s_0.pdf
07-scenario-packs/Legend-of-the-Conquerors.pdf|2024-06/Legend%20of%20the%20Conquerers%20Rule%20Book%20210112.pdf
07-scenario-packs/Crop-Trust-Rules-and-Almanac.pdf|2021-06/catan-crop_trust_rulesalmanaceng_180705xs.pdf
07-scenario-packs/Fishermen-of-Catan-Original.pdf|2021-08/fishermen_rules_122806.pdf
07-scenario-packs/Soccer-Fever.pdf|2024-05/Rules_Soccer%20Fever.pdf
07-scenario-packs/Soccer-Fever-League-Sheet.pdf|2024-03/CATAN%20Soccer%20Fever%20ENG%20League%20Sheet.pdf
07-scenario-packs/Easter-Bunny.pdf|2021-08/200409_catan-scenario_easter_bunny.pdf
07-scenario-packs/25th-Anniversary-Rules-and-Almanac.pdf|2021-07/catan-25th-rules_eng-200313.pdf
07-scenario-packs/Atlantis-German.pdf|2021-07/rzregel_atlantis_hg.pdf
07-scenario-packs/We-Stay-Home-German.pdf|de:2021-07/20200415_catan_wirbleibenzuhause_final.pdf
07-scenario-packs/Catanimals-German.pdf|de:2021-07/CATAN_catanimals_Spielregel.pdf
07-scenario-packs/Seafarers-Anniversary-Colonies-German.pdf|de:2021-07/CATAN_seefahrerjubilaeum_Spielregel.pdf
07-scenario-packs/Great-Caravan-German.pdf|de:2021-07/CATAN_Karawane_Spielregel.pdf
07-scenario-packs/Chocolate-Market-German.pdf|de:2021-07/CATAN_schokoladenmarkt_spielregel.pdf
07-scenario-packs/Plush-Robbers-German.pdf|de:2021-07/spielregel_stoffraeuber.pdf
07-scenario-packs/Big-Game-Event-Kit-German.pdf|de:2021-06/440015_catan_biggame_kit_manual_160829_de.pdf
'

wanted() {
	[ ${#FILTERS[@]} -eq 0 ] && return 0
	local f lower
	lower="$( printf '%s' "$1" | tr 'A-Z' 'a-z' )"
	for f in "${FILTERS[@]}"; do
		case "$lower" in *"$( printf '%s' "$f" | tr 'A-Z' 'a-z' )"*) return 0 ;; esac
	done
	return 1
}

local_size() {
	wc -c < "$1" | tr -d ' '
}

total=0; fetched=0; skipped=0; failed=0
while IFS='|' read -r path urlpath; do
	[ -z "$path" ] && continue
	wanted "$path" || continue
	total=$(( total + 1 ))
	case "$urlpath" in
		de:*) url="${BASE_DE}/${urlpath#de:}" ;;
		*)    url="${BASE}/${urlpath}" ;;
	esac
	file="${DEST}/${path}"

	case "$MODE" in
	list)
		printf '%s\t%s\n' "$path" "$url"
		;;
	check)
		remote="$( curl -sfIL --retry 2 "$url" | tr -d '\r' \
			| awk 'tolower($1)=="content-length:" { n=$2 } END { print n }' )"
		if [ -z "$remote" ]; then
			printf 'FAIL   %s (no response)\n' "$path"; failed=$(( failed + 1 )); continue
		fi
		if [ -f "$file" ]; then
			have="$( local_size "$file" )"
			if [ "$have" = "$remote" ]; then
				printf 'same   %s (%s bytes)\n' "$path" "$remote"
			else
				printf 'DIFF   %s (local %s, server %s bytes)\n' "$path" "$have" "$remote"
			fi
		else
			printf 'absent %s (server %s bytes)\n' "$path" "$remote"
		fi
		;;
	missing|force)
		if [ "$MODE" = "missing" ] && [ -s "$file" ]; then
			skipped=$(( skipped + 1 )); continue
		fi
		mkdir -p "$( dirname "$file" )"
		tmp="${file}.part"
		printf 'fetch  %s\n' "$path"
		if curl -fL --retry 3 --silent --show-error -o "$tmp" "$url" \
			&& [ "$( head -c 4 "$tmp" )" = "%PDF" ]; then
			mv "$tmp" "$file"; fetched=$(( fetched + 1 ))
		else
			rm -f "$tmp"; failed=$(( failed + 1 ))
			printf 'FAIL   %s\n       %s\n' "$path" "$url" >&2
		fi
		;;
	esac
done <<EOF
$SOURCES
EOF

case "$MODE" in
	list) ;;
	check) echo "checked ${total}, failed ${failed}" ;;
	*) echo "downloaded ${fetched}, already present ${skipped}, failed ${failed} (of ${total})" ;;
esac
[ "$failed" -eq 0 ]
