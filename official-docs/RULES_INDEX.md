# CATAN Rules Index

All links point to official PDFs on catan.com, collected from
https://www.catan.com/understand-catan/game-rules (checked 2026-12-04).

The **2025 edition** files (CN30xx) are the current printings. The archive
sections hold the 2020-2024 rulebooks, which include the long almanacs and
scenario write-ups that some newer booklets shortened.

## Local copies

The core rulebooks, all combination sheets and the scenario packs (62 PDFs, about 367 MB) are
downloaded into [rules/](rules/):

| Folder | Contents |
|---|---|
| [rules/01-base](rules/01-base) | CATAN 2025 rulebook and 5-6 rules; `archive/` holds the 2020 rules & almanac and 2022 5-6 rules |
| [rules/02-seafarers](rules/02-seafarers) | Seafarers 2025 rulebook and 5-6 rules; `archive/` holds the 2021 and 2023 rules & scenarios |
| [rules/03-cities-and-knights](rules/03-cities-and-knights) | Cities & Knights 2025 rulebook and 5-6 rules; `archive/` holds the 2020 rules & almanac and 2023 5-6 rules |
| [rules/04-traders-and-barbarians](rules/04-traders-and-barbarians) | Traders & Barbarians 2025 rulebook and 5-6 rules; `archive/` holds the 2020 editions |
| [rules/05-explorers-and-pirates](rules/05-explorers-and-pirates) | Explorers & Pirates 2025 rulebook, missions and 5-6 rules; `archive/` holds the 2020 and 2022 editions |
| [rules/06-combinations](rules/06-combinations) | Official sheets for combining expansions. Prefixes: `TB-` (T&B scenarios with each other), `TB+Seafarers`, `TB+CK`, `EP+`, `Seafarers+CK` (3D edition rules and appendix) |
| [rules/07-scenario-packs](rules/07-scenario-packs) | Scenario packs and variants for the base board; `archive/` holds the first edition of Helpers |

Spin-offs, the other games and the fan translations below are links only.

### Markdown copies

The 16 PDFs added on 2026-12-18 (`07-scenario-packs` and `Seafarers+CK-3D-*`)
are converted by software: `extract-pages.sh` makes the page images, then
`pdf-to-md.py` writes `md/<Name>.md` with each page's image and text. Those files
say `method: automatic`; check the page image for tables and text on artwork.
Seven of them (25th Anniversary, both Helpers, Legend of
the Conquerors, both Soccer Fever files, Treasures) are read by OCR, because the
publisher's PDFs do not permit copying text. Each OCR page is read twice and
merged. Those seven were compared with their page images on 2026-12-18; the
corrections are in `official-docs/rules/tools/ocr-fixes.tsv` (local only) and
`pdf-to-md.py` applies them on every run. Still image-only: board maps, the
Conquerors index and filled-in Chronicle examples (pages 3, 5, 31), and the
Soccer Fever league sheet pairings.

The 46 core and combination PDFs have a hand-checked Markdown transcription in an
`md/` folder beside each PDF, for
example `official-docs/rules/01-base/md/CATAN-2025-Rulebook.md` (archive PDFs:
`official-docs/rules/<folder>/archive/md/`). Each file keeps the booklet's section order and
wording, marks every PDF page with `<!-- page N -->`, and describes boards and
illustrations in `> **Figure:**` blocks (setup maps as row-by-row hex tables).
Positions marked "approximate", and `Note (conversion)` lines, flag what could
not be read exactly; check those against the PDF. How they were made and the
conventions: [docs/RULES_MARKDOWN_PLAN.md](../docs/RULES_MARKDOWN_PLAN.md).
`python3 -I official-docs/rules/tools/md_check.py PDF MD` re-checks a file against its PDF.

Each rulebook also has a version with pictures in `md-images/` (same text,
with cropped images of its maps and rule diagrams inserted after their
descriptions). The images live in `images/<Name>/` beside it, listed with
their crop boxes in `images/<Name>/manifest.json`; 353 images in all. Rebuild
every image version with `python3 -I official-docs/rules/tools/figures.py build`. Sheets
with no diagrams get a plain copy, so both versions exist for every file.

Like the PDFs, the `official-docs/rules/` folder (Markdown included) is gitignored and stays
local.

### Fetching the PDFs and the committed spec

[fetch-rulebooks.sh](fetch-rulebooks.sh) downloads all 62 PDFs above into `official-docs/rules/` from these
links, so a fresh clone can rebuild the folder. The committed rules reference
is [spec/](../spec/README.md): our own description of the rules for the engine,
one file per game, with rule ids.

## Core game and the four big expansions (current, 2025 edition)

| Game | 3-4 players | 5-6 player extension |
|---|---|---|
| CATAN (base game) | [Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3081%20CATAN%E2%80%93The%20Game%20Rulebook%20secure%20%281%29.pdf) | [5-6 Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3082%20CATAN%20%E2%80%93%205-6%20Rulebook%202025%20reduced.pdf) |
| Seafarers | [Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3083%20CATAN%E2%80%93Seafarers%20Rulebook%202025%20secured%20reduced.pdf) | [5-6 Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3084%20CATAN%20%E2%80%93%20Seafarers_%205-6%20Player_%20Rulebook.pdf) |
| Cities & Knights | [Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3087%20CATAN%E2%80%93Cities%26Knights_%20Rulebook.pdf) | [5-6 Rulebook](https://www.catan.com/sites/default/files/2025-03/CN3088%20CATAN%E2%80%93Cities%20%26%20Knights%205-6_%20Rulebook.pdf) |
| Traders & Barbarians | [Rulebook](https://www.catan.com/sites/default/files/2025-04/CN3089%20CATAN%20%E2%80%93%20T%26B%20Rulebook.pdf) | [5-6 Rulebook](https://www.catan.com/sites/default/files/2025-04/CN3090%20CATAN%20%E2%80%93%20T%26B%205-6%20Expansion%20Rulebook.pdf) |
| Explorers & Pirates | [Rulebook](https://www.catan.com/sites/default/files/2025-04/CN3085%20CATAN%20%E2%80%93%20E%26P%20Rulebook.pdf), [Missions](https://www.catan.com/sites/default/files/2025-04/CN3085%20CATAN%20%E2%80%93%20E%26P%20Missions.pdf) | [5-6 Rules](https://www.catan.com/sites/default/files/2025-04/CN3086%20CATAN%20%E2%80%93%20E%26P%205-6%20Expansion%20Rules.pdf) |

## Same games, previous editions (archive)

### Editions before 2025

| Game | 3-4 players | 5-6 players |
|---|---|---|
| CATAN | [Rules & Almanac (2020)](https://www.catan.com/sites/default/files/2021-06/catan_base_rules_2020_200707.pdf) | [5-6 Rules (2022)](https://www.catan.com/sites/default/files/2024-03/Catan%20Game%205-6%20Rules%202022%20240313.pdf) |
| Seafarers | [Rules & Scenarios (2021)](https://www.catan.com/sites/default/files/2021-06/catan-seafarers_2021_rule_book_201201.pdf) | [5-6 Rules & Scenarios (2023)](https://www.catan.com/sites/default/files/2024-03/Catan%20Seafarers%205-6%202023%20Rules%20220313.pdf) |
| Cities & Knights | [Rules & Almanac (2020)](https://www.catan.com/sites/default/files/2021-06/catan_c_k_2020_rule_book_200708.pdf) | [5-6 Rules (2023)](https://www.catan.com/sites/default/files/2024-03/Catan%20C%26K%205-6%202023%20Rules%20240313.pdf) |
| Traders & Barbarians | [Rules (2020)](https://www.catan.com/sites/default/files/2021-06/catan-t_b_2020_rule_book_200820.pdf) | [5-6 Rules (2020)](https://www.catan.com/sites/default/files/2024-03/Catan%20T%26B%205-6%202020%20Rules%20240313.pdf) |
| Explorers & Pirates | [Rules (2020)](https://www.catan.com/sites/default/files/2021-06/catan_e_p_2020_merged_200707.pdf) | [5-6 Rules (2022)](https://www.catan.com/sites/default/files/2024-03/Catan%20E%26P%205-6%202022%20Rules%20240313.pdf) |

### Editions before 2023 (5-6 player only)

- [CATAN 5-6](https://www.catan.com/sites/default/files/2021-08/catan_5-6_basegame_rules.pdf)
- [Seafarers 5-6](https://www.catan.com/sites/default/files/2021-08/catan_seafarers_5-6_2020_rules.pdf)
- [Cities & Knights 5-6](https://www.catan.com/sites/default/files/2021-08/catan_c_k_5-6_2020_rules.pdf)
- [Traders & Barbarians 5-6](https://www.catan.com/sites/default/files/2021-08/catan_t_b_5-6_2020_rules_200820.pdf)
- [Explorers & Pirates 5-6](https://www.catan.com/sites/default/files/2021-08/catan_e_p_5-6_2020_rules.pdf)

## Combining expansions (official combination sheets)

### Traders & Barbarians scenarios combined with each other
- [Barbarian Attack + T&B](https://www.catan.com/sites/default/files/2025-07/Barbarian%20Attack%20-%20Traders%20and%20Barbarians.pdf)
- [The Caravans + Barbarian Attack](https://www.catan.com/sites/default/files/2025-07/The%20Caravans%20-%20Barbarian%20Attack.pdf)
- [The Caravans + T&B](https://www.catan.com/sites/default/files/2025-07/The%20Caravans%20-%20Traders%20and%20Barbarians.pdf)
- [Fishermen + Barbarian Attack](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20Barbarian%20Attack.pdf)
- [Fishermen + The Caravans](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20The%20Caravans.pdf)
- [Fishermen + Rivers](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20The%20Rivers%20of%20Catan.pdf)
- [Fishermen + T&B](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20Traders%20and%20Barbarians.pdf)
- [Rivers + Barbarian Attack](https://www.catan.com/sites/default/files/2025-07/The%20Rivers%20of%20Catan%20-%20Barbarian%20Attack.pdf)
- [Rivers + The Caravans](https://www.catan.com/sites/default/files/2025-07/The%20Rivers%20of%20Catan%20-%20The%20Caravans.pdf)
- [Rivers + T&B](https://www.catan.com/sites/default/files/2025-07/The%20Rivers%20of%20Catan%20-%20Traders%20and%20Barbarians.pdf)
- [Traders & Barbarians Ultimate](https://www.catan.com/sites/default/files/2025-07/Traders%20%26%20Barbarians%20Ultimate_new.pdf)

### Traders & Barbarians + Seafarers
- [Barbarian Attack + Seafarers](https://www.catan.com/sites/default/files/2025-07/Barbarian%20Attack%20-%20Seafarers.pdf)
- [The Caravans + Seafarers](https://www.catan.com/sites/default/files/2025-07/The%20Caravans%20-%20Seafarers.pdf)
- [Fishermen + Seafarers](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20Seafarers.pdf)
- [Rivers + Seafarers](https://www.catan.com/sites/default/files/2025-07/The%20Rivers%20of%20Catan%20-%20Seafarers.pdf)
- [T&B + Seafarers](https://www.catan.com/sites/default/files/2025-07/Traders%20and%20Barbarians%20-%20Seafarers.pdf)

### Traders & Barbarians + Cities & Knights
- [Barbarian Attack + C&K](https://www.catan.com/sites/default/files/2025-07/Barbarian%20Attack%20-%20Cities%20and%20Knights.pdf)
- [CATAN for Two + C&K](https://www.catan.com/sites/default/files/2025-07/Catan%20for%202%20-%20Cities%20and%20Knights.pdf)
- [The Caravans + C&K](https://www.catan.com/sites/default/files/2025-07/The%20Caravans%20-%20Cities%20and%20Knights.pdf)
- [Fishermen + C&K](https://www.catan.com/sites/default/files/2025-07/The%20Fishermen%20of%20Catan%20-%20Cities%20and%20Knights.pdf)
- [Rivers + C&K](https://www.catan.com/sites/default/files/2025-07/The%20Rivers%20of%20Catan%20-%20Cities%20and%20Knights.pdf)
- [T&B + C&K](https://www.catan.com/sites/default/files/2025-07/Traders%20and%20Barbarians%20-%20Cities%20and%20Knights.pdf)

### Seafarers + Cities & Knights
- [3D edition rules](https://www.catan.com/sites/default/files/2024-01/Rules_3D_Seafarers_Cities%26Knights.pdf), [appendix](https://www.catan.com/sites/default/files/2024-01/Appendix_3D_Seafarers_Cities%26Knights.pdf)

### Explorers & Pirates combinations
- [E&P + Seafarers](https://www.catan.com/sites/default/files/2025-08/CATAN%20-%20E%20%26%20P%20combination%20with%20Seafareres%20_old.pdf)
- [E&P + Cities & Knights](https://www.catan.com/sites/default/files/2025-08/ExplorersPirates%20w%20CnK_0.pdf)
- [E&P + Traders & Barbarians](https://www.catan.com/sites/default/files/2025-08/CATAN%20-%20E%20%26%20P%20combination%20with%20T%26B%20_old.pdf)

## Scenario packs and variants (played on the base game)

- [Treasures, Dragons & Adventurers](https://www.catan.com/sites/default/files/2021-08/Treasure%20Dragons%20and%20Adventurers%20Rulebook_210107-sm.pdf)
- [Legend of the Sea Robbers](https://www.catan.com/sites/default/files/2021-06/catan-searobbers_rule_book_171009s_0.pdf)
- [Legend of the Conquerors](https://www.catan.com/sites/default/files/2024-06/Legend%20of%20the%20Conquerers%20Rule%20Book%20210112.pdf)
- [The Helpers (2nd ed.)](https://www.catan.com/sites/default/files/2023-02/Helpers_Rules.pdf), [Helpers of CATAN (1st ed.)](https://www.catan.com/sites/default/files/2021-07/helpers_of_catan_rules_190228.pdf)
- [Frenemies](https://www.catan.com/sites/default/files/2021-07/catan_frenemies_rules_093012s.pdf)
- [Oil Springs](https://www.catan.com/sites/default/files/2021-08/catan_oilsprings_rules.pdf)
- [The Fishermen of CATAN](https://www.catan.com/sites/default/files/2021-08/fishermen_rules_122806.pdf)
- [Crop Trust (rules & almanac)](https://www.catan.com/sites/default/files/2021-06/catan-crop_trust_rulesalmanaceng_180705xs.pdf)
- [Atlantis: Scenarios & Variants (German)](https://www.catan.com/sites/default/files/2021-07/rzregel_atlantis_hg.pdf)
- [Soccer Fever](https://www.catan.com/sites/default/files/2024-05/Rules_Soccer%20Fever.pdf), [league sheet](https://www.catan.com/sites/default/files/2024-03/CATAN%20Soccer%20Fever%20ENG%20League%20Sheet.pdf)
- [Easter Bunny scenario (print & play)](https://www.catan.com/sites/default/files/2021-08/200409_catan-scenario_easter_bunny.pdf)
- [25th Anniversary Edition rules & almanac](https://www.catan.com/sites/default/files/2021-07/catan-25th-rules_eng-200313.pdf)

### Unofficial translations and leads

For packs with no official English rulebook. These are fan work on other
sites, so `fetch-rulebooks.sh` does not download them. BoardGameGeek is behind
a bot check: open its pages in a browser. Its files were seen in search
results only, not opened.

- Atlantis, English, by Whaleyland: [BoardGameGeek game page](https://boardgamegeek.com/boardgame/21046/die-siedler-von-catan-atlantis-szenarien-and-varia), [Scribd copy](https://www.scribd.com/document/826469639/Catan-Atlantis-Rules-En)
- The Great Wall (Historical Scenarios II), English, by Rick Heli: [web page](http://spotlightongames.com/rules/greatwall.html)
- Troy & the Great Wall (Historical Scenarios II), English files: [BoardGameGeek game page](https://boardgamegeek.com/boardgame/1361/die-siedler-von-catan-historische-szenarien-ii)
- Alexander & Cheops (Historical Scenarios I): [BoardGameGeek game page](https://boardgamegeek.com/boardgame/306/die-siedler-von-catan-historische-szenarien) (English files), [Italian PDF](https://www.goblins.net/files/downloads/Coloni%20di%20Catan%20Cheops%20%26%20Alexandros%20-%20ITArules.pdf)
- The Game Book / The Play Book: [BoardGameGeek game page](https://boardgamegeek.com/boardgame/1137/die-siedler-von-catan-das-buch-zum-spielen) (no English file confirmed)

## Related standalone CATAN games

**Rivals for CATAN (2 players):** [Rules](https://www.catan.com/sites/default/files/2021-06/rivals_for_catan_rules_200309.pdf), [Cards](https://www.catan.com/sites/default/files/2021-06/rfc-cards.pdf), [Turn overview](https://www.catan.com/sites/default/files/2021-06/rfc_turn_overview.pdf), [Tips](https://www.catan.com/sites/default/files/2021-06/rfc-playing-tips.pdf), [Deluxe rules](https://www.catan.com/sites/default/files/2021-08/rivals_deluxe_rules_200203.pdf);
Age of Darkness: [Rules](https://www.catan.com/sites/default/files/2021-06/rivals-aod-rules-eng_200415.pdf), [Cards](https://www.catan.com/sites/default/files/2021-06/rfc-aod-cards.pdf), [Tips](https://www.catan.com/sites/default/files/2021-06/age-of-darkness_playing-tips.pdf);
Age of Enlightenment: [Rules](https://www.catan.com/sites/default/files/2021-06/rivals-aoe-rules-eng_200421.pdf), [Cards](https://www.catan.com/sites/default/files/2021-06/rfc-aoe-cards.pdf), [Tips](https://www.catan.com/sites/default/files/2021-06/age-of-enlightenment_playing-tips.pdf);
Tournament decks: [Expansion](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_expansions-deck.pdf), [New Shores](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_heading-for-new-shores_deck.pdf), [Wisdom](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_hunger-for-wisdom_deck.pdf), [Maritime Trade](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_maritime_trade-deck.pdf), [Prosperity](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_prosperity-for-the-poor_deck.pdf), [University](https://www.catan.com/sites/default/files/2021-08/rfc_tournament_university-deck.pdf), [Heroes](https://www.catan.com/sites/default/files/2021-08/heroes.pdf).

**Starfarers:** [Rules](https://www.catan.com/sites/default/files/2021-06/catan_starfarers_rulebook_eng_190823s_0_0.pdf), [5-6 rules](https://www.catan.com/sites/default/files/2021-07/catan_starfarers_5-6_rules_200618.pdf), [Almanac](https://www.catan.com/sites/default/files/2021-06/catan_starfarers_almanac_eng_190823s_0.pdf), [New Encounters](https://www.catan.com/sites/default/files/2023-05/CN3007%20CATAN%20%E2%80%93%20Starfarers%20New%20Encounters%20Rules.pdf), [Starfarers Duel](https://www.catan.com/sites/default/files/2024-01/CN3011%20SF%20Duel%20Rulebook%20Web.pdf) + [errata](https://www.catan.com/sites/default/files/inline-files/ERRATA%20TEMPORARY%20FIX%20SHEET_0.pdf); old edition [rules](https://www.catan.com/sites/default/files/2021-08/starfarers_4p_rules_v4-0.pdf), [almanac](https://www.catan.com/sites/default/files/2021-08/starfarers_24p_almanac_v4-0.pdf).

**Card Game (legacy):** [Base rules & almanac](https://www.catan.com/sites/default/files/2021-08/soccg_base_rules_0422406_lorez.pdf), [Expansion pack](https://www.catan.com/sites/default/files/2021-08/soccg_exp_rules_0.pdf), [Artisans & Benefactors rules](https://www.catan.com/sites/default/files/2021-08/aab_rulesonly_040909_0.pdf), [A&B almanac](https://www.catan.com/sites/default/files/2021-08/soccg_aab_almanac_071709_0.pdf).

**On the go:** [Dice Game](https://www.catan.com/sites/default/files/2021-07/catan_dice_game_rules_170522s.pdf) ([score sheet](https://www.catan.com/sites/default/files/2021-07/catan_dice_game_sheets_170522.pdf), [Extra](https://www.catan.com/sites/default/files/2021-07/catan-dice-game-extra.pdf), [Plus map](https://www.catan.com/sites/default/files/2021-07/catan-dicegame_plus.pdf)), [On the Road](https://www.catan.com/sites/default/files/2026-02/CN3143%20CATAN%20%E2%80%93%20On%20the%20Road%20Rulebook_4Web.pdf), [Struggle for CATAN](https://www.catan.com/sites/default/files/2021-07/struggle_for_catan_tuckbox_rules_160612s.pdf) ([turn overview](https://www.catan.com/sites/default/files/2021-07/struggle-f-c_turnoverview.pdf)), [Traveler](https://www.catan.com/sites/default/files/2021-07/catan_traveler_english_rules_2021_201130.pdf).

**Spin-offs:** [New Energies](https://www.catan.com/sites/default/files/2024-04/CN3207%20New%20Energies%20rules%20240409_secure.pdf), [Dawn of Humankind](https://www.catan.com/sites/default/files/2023-01/Rules_DoH.pdf), [Rise of the Inkas](https://www.catan.com/sites/default/files/2021-06/catan_inkas_rules_eng_180531xs.pdf) ([almanac](https://www.catan.com/sites/default/files/2021-06/catan_inkas_almanac_eng_180531xs.pdf)), A Game of Thrones CATAN ([rules](https://www.catan.com/sites/default/files/2021-06/agot_base_rules_2018.pdf), [reference](https://www.catan.com/sites/default/files/2021-06/agot_rules_ref_2018.pdf), [5-6](https://www.catan.com/sites/default/files/2021-07/agot_catan_5-6_rules_180425.pdf), [errata/FAQ](https://www.catan.com/sites/default/files/2021-06/agot-catan_errata_faq_171214s.pdf)), [Settlers of America](https://www.catan.com/sites/default/files/2021-06/catan_soa_rules_eng_180705_0.pdf), [Family Edition](https://www.catan.com/sites/default/files/2021-06/catan-family-rules-overview.pdf), [Star Trek CATAN](https://www.catan.com/sites/default/files/2021-07/star_trek_catan_2nd_ed_180827.pdf), [Geographies: Germany](https://www.catan.com/sites/default/files/2021-08/catan_germany_rules_111908.pdf), Ancient Egypt ([rules](https://www.catan.com/sites/default/files/2021-08/catan_egypt_rule_book_eng.pdf), [almanac](https://www.catan.com/sites/default/files/2021-08/catan_egypt_almanac_eng.pdf)), [Candamir](https://www.catan.com/sites/default/files/2021-08/candamir_rules.pdf), [Elasund](https://www.catan.com/sites/default/files/2021-08/elasund_rules.pdf), [Struggle for Rome](https://www.catan.com/sites/default/files/2021-08/catan-rome_rules_092306.pdf), [Merchants of Europe](https://www.catan.com/sites/default/files/2021-08/catan_moe_rules_090612s.pdf), [Starship CATAN](https://www.catan.com/sites/default/files/2021-08/starship_catan_rules.pdf).

**Junior:** [CATAN Junior 1st ed.](https://www.catan.com/sites/default/files/2026-03/catan_junior_rules_1stEd_260316s.pdf), [2nd ed.](https://www.catan.com/sites/default/files/2026-03/catan_junior_rules_2ndEd_2600316.pdf), [Kids of Catan](https://www.catan.com/sites/default/files/2021-08/kids_catan_rules_v3.pdf).
