# Settlers

A web server for playing the hex-island trading game with friends or computer
players: the base game for 2-6 players, with Seafarers, Cities & Knights,
Traders & Barbarians and Explorers & Pirates. Written in Go, with a JSON API
and MCP tools.

New to the game? Read about the original board game on
[BoardGameGeek](https://boardgamegeek.com/boardgame/13/catan), or see whether it
suits your group on [BoardMatch](https://boardmatch.app/en/game/13).

BoardGameGeek lists 105 expansions for it (December 2026). Four are the big ones,
and all four are playable here. The rest are player extensions, scenarios, maps
and accessories, and 14 are fan-made or third-party. [EXPANSIONS.md](EXPANSIONS.md)
sorts and explains them all.

```bash
scripts/run.sh       # build and run from this checkout
scripts/login.sh     # print the owner's login link
docker/run.sh        # run in Docker, for anything long-lived
```

One server can hold several instances, each a separate set of accounts and data.
The owner can let instances play together (Instances > **Plays with**): their
players then share tables, chat, direct messages and the list of people, while
accounts, settings and admins stay each instance's own.

Settings are in `config/config.yaml`, created on first run;
`config/config.example.yaml` explains each one.

| Folder | What |
|---|---|
| `server/` | The Go code; the game itself is `server/engine/` |
| `static/` | The browser side |
| `config/` | Settings, UI text (`language.yaml`) and the generated API reference |
| `scripts/`, `docker/` | Building, running, checking |
| [docs/](docs/README.md) | Rules spec, rulebook links, and what is pushed or kept local |
| [theory/](theory/README.md) | How to play each expansion well, what the bots do, and their test results |
| `local/` | Never pushed: the official rulebooks and their transcriptions |

What is still to build: [TODO.md](TODO.md). Where it stands: [STATUS.md](STATUS.md).
