<p align="center"><img src="web/logo.svg" width="180" alt="Zany Grid logo: two dancing track marshals"></p>
<h1 align="center">Zany Grid</h1>
<p align="center">The Formula 1 drivers of 2026 dance the Zany on the start grid, in WebAssembly.</p>
<p align="center"><b><a href="https://f1-drivers-dancing.pages.dev">f1-drivers-dancing.pages.dev</a></b></p>

<p align="center"><a href="https://f1-drivers-dancing.pages.dev"><img src="assets/screenshot.webp" alt="Six drivers dancing in front of a grandstand full of flags"></a></p>

Press GO. Five red lights, a random hold, lights out, and two to four drivers start dancing.
Every refresh brings another line-up in another formation.

- **25 drivers:** sculpted as 3D avatars by the code itself; there are no model files
- **One routine, 25 styles:** everybody follows the same steps in their own way
- **A relay:** after every second round the next drivers come on, each with their own silly walk,
  and take over while the song plays on. Not everybody leaves voluntarily
- **A live crowd:** it waves the flags of the drivers on the grid and throws confetti
- **Music:** the original song from SoundCloud, or a built-in track when that can't play
- **No dependencies:** plain Go and JavaScript, not a single package
- **Track marshals:** you have already met them above. They drop by every minute, and they have
  not rehearsed
- **A firefighter:** once a minute, at the very back, with somersaults, cartwheels, a headspin, the
  macarena and a walk like an Egyptian, all on the beat

## Run it

You need [Go](https://go.dev/dl/) 1.24 or newer and a browser with WebGL2.

```sh
./build.sh
go run ./cmd/serve
```

Open <http://127.0.0.1:8795>. To get everything in one HTML file that works without a
server, also run `go run ./cmd/bundle`. It writes `dist/zany-grid.html`.

## Controls

| | |
|---|---|
| **GO** or <kbd>Space</kbd> | Start |
| **New drivers** or <kbd>Space</kbd> | Another line-up |
| Speaker button or <kbd>S</kbd> | Sound on or off |

The GO button is there because browsers block sound until your first tap or click.

Add these to the address to choose for yourself:

| Example | Result |
|---|---|
| `?d=VERSTAPPEN,HAMILTON` | These drivers, without a relay |
| `?n=25` | This many drivers, up to the whole grid |
| `?t=4.1` | Frozen at this second of the dance |
| `?r=1` | The next drivers after this many rounds; normally 2, about 18 seconds |
| `?m=group` | The marshals right away (`solo`, `group` or `chase`; `0` for never) |
| `?f=1` | The firefighter right away (`?f=salto` for one trick, `0` for never) |

## Documentation

- [How it works](docs/how-it-works.md): the avatars, the dance, the music and the renderer
- [Publishing](docs/deploy.md): GitHub Actions, Cloudflare Pages and your own domain

## Development

```sh
go test ./engine
```

Run `./build.sh` again after changing Go code. For changes in `web/`, a refresh is enough.

## Credits and license

The code is available under the [MIT license](LICENSE). `build.sh` copies `wasm_exec.js` from
your Go installation (BSD license).

This is a fan project, not affiliated with or endorsed by Formula 1, the teams, the drivers,
Epic Games or SoundCloud. The avatars are caricatures. Names, trademarks, the dance and the
song belong to their owners, and the license doesn't cover them. The song isn't in this
repository: it streams from SoundCloud's own player.
