# Strategy

How to play well, and what the computer players do about it. These are working
documents: when a bot rule changes, or a self-play test shows a rule helps or
hurts, update the section here.

| File | Covers |
|---|---|
| [01-base.md](01-base.md) | Base game theory, and how the bots use it |
| [03-cities-and-knights.md](03-cities-and-knights.md) | Cities & Knights: the bots' play and results |
| [bot-testing.md](bot-testing.md) | Published bot research, how to run the arena, base game results |

A file has the same name as its rules in [../spec/](../spec/README.md) and is
added when the bots' play of that expansion has been worked out or tested.
Bots already play Seafarers, Traders & Barbarians and Explorers & Pirates, but
their weights there have not been written up.

Results for one expansion go in its file; results for the base game and
anything about the method go in `bot-testing.md`. Ideas still to try are in
the Bots section of [TODO.md](../../TODO.md).
