# Settlers

A web server for playing the hex-island trading game with friends or computer
players: the base game for 2-6 players, with Seafarers, Cities & Knights,
Traders & Barbarians and Explorers & Pirates. Written in Go, with a JSON API
and MCP tools.

```bash
scripts/run.sh       # build and run from this checkout
scripts/login.sh     # print the owner's login link
docker/run.sh        # run in Docker, for anything long-lived
```

Settings are in `config/config.yaml`, created on first run;
`config/config.example.yaml` explains each one.

| Folder | What |
|---|---|
| `server/` | The Go code; the game itself is `server/engine/` |
| `static/` | The browser side |
| `config/` | Settings, UI text (`language.yaml`) and the generated API reference |
| `scripts/`, `docker/` | Building, running, checking |
| [docs/](docs/README.md) | Rules spec, bot strategy, rulebook links, and what is pushed or kept local |
| `local/` | Never pushed: the official rulebooks and their transcriptions |

What is still to build: [TODO.md](TODO.md).
