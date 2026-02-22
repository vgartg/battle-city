# Battle City

The 1985 NES tank game, rebuilt from scratch in Go with [Ebitengine](https://ebitengine.org). You drive a small yellow tank, twenty enemies want your eagle, and most of the walls are made of bricks that don't last. It has all 35 original stages, 15 of my own after them, and it runs in a browser, so a phone will do.

**Play in the browser: https://vgartg.github.io/battle-city/**

![Stage 8](docs/screenshots/gameplay.png)

| | |
|---|---|
| ![Title screen](docs/screenshots/title.png) | ![Two players on stage 1](docs/screenshots/coop.png) |
| ![Boss tank on stage 50](docs/screenshots/boss.png) | ![Stage editor](docs/screenshots/editor.png) |

![Touch controls on a phone](docs/screenshots/phone.png)

## What's in it

- 50 stages. 1-35 follow the original maps, 36-50 are new, with mixed waves. A boss tank with 8 hit points and three barrels shows up on 45, 48 and 50
- Bricks break in 4 pixel pieces, ice slides, trees hide you, water stops tanks but not bullets
- Four enemy types and all six power-ups: star, grenade, helmet, shovel, clock and an extra tank
- Two players on one keyboard, two gamepads or one phone lying on the table
- Survival: endless waves, a boss every fifth one, a top ten
- A stage editor with five slots, test play and JSON export
- All sprites and sounds are made by code in `tools/` and `internal/audio/synth`, nothing is taken from the ROM

Some things differ from the cartridge on purpose. Fast and Power tanks take two and three hits, holding fire keeps shooting, and there is music during the battle (turn it off in the settings if that's a crime to you).

## Controls

| | Player 1 | Player 2 |
|---|---|---|
| Drive | Arrows | WASD |
| Fire | Space or J | F |
| Pause | Enter | |
| Menu | Esc | |

Playing alone you can use either set. The sets can be swapped in the settings. Gamepads work too, the first one goes to player 1. F11 is fullscreen on desktop.

On a phone there is a cross on the left, a red fire button on the right and a pause button. For two players each side of the screen gets its own cross and button. Sideways is better, upright works. Menus are tapped directly.

In the editor: arrows or mouse move the cursor, Space or click paints, Q and E change the brush, B switches between 8 and 16 pixel blocks, Enter opens the menu.

## Build

You need Go 1.27 or newer. On Linux also the usual [Ebitengine packages](https://ebitengine.org/en/documents/install.html).

```sh
go run ./cmd/game              # play
go run ./cmd/game -start 36    # jump to a stage
go test ./...                  # a bot plays through all 50 stages, takes a few seconds

GOOS=js GOARCH=wasm go build -o web/game.wasm ./cmd/wasm   # just the wasm
./web/build.sh                                             # whole page in dist/web
```

Ready builds for Linux, Windows and macOS are on the [releases page](https://github.com/vgartg/battle-city/releases).

Serve `dist/web` with anything, for example `python3 -m http.server -d dist/web`.

Progress is kept in `save/save.json`, or in local storage in the browser.

## Stage format

Stages are drawn as text in `levels/ascii`, 26 by 26 letters of 8x8 pixels:

```
number: 37
name: ice rink
enemies: 2 basic, 2 power, 2 armor, 2 fast

..........................
..@@------------------@@..
```

`#` brick, `@` steel, `~` water, `%` trees, `-` ice, `.` nothing, `E` the eagle. `spawns:` and `start:` lines are optional, both take pairs like `12,0 24,0 0,0`.

`go run ./tools/levelc` turns them into `levels/level_NN.json`, which is what the game reads. The JSON has `number`, `name`, `terrain`, `tiles`, `enemies`, `spawns` and `player_start`. Files with a missing base, blocked spawns or odd letters are refused. To try your own set without rebuilding, run with `-levels some/dir`.

## Credits

Battle City was made by Namco. This is a fan project with its own art and sound, not connected to them in any way. The maps of the original stages were checked against [feichao93/battle-city](https://github.com/feichao93/battle-city) and [krystiankaluzny/Tanks](https://github.com/krystiankaluzny/Tanks).

MIT, see [LICENSE](LICENSE).
