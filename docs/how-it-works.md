# How it works

```
engine/ (Go → WebAssembly)            web/ (JavaScript)
sculpts drivers, poses them,   ───►   draws them with WebGL2, plays
makes sounds                          the music, handles the buttons
```

`cmd/wasm` connects the two through a global `zany` object. Building avatars and rendering
sound happen in web workers. If those are blocked, the page does it itself, only slower.

## The start

The page opens with a GO button, because browsers only allow sound after a tap. It lights up
once the song is fetched, or after five seconds.

The race start then covers the screen until every driver is built, so it is also the loading
screen. One column of lights goes on every second. They go out after a random hold,
once everybody is ready.

## The avatars

Each driver is a set of distance fields: rounded shapes that blend into each other
(`sdf.go`). `star.go` describes the drivers with numbers for the jaw, nose, hair, beard and so
on. `mesh.go` turns the shapes into triangles and adds soft shading. The more drivers there
are, the lighter each model is.

Suits, flags and faces are painted on a canvas by `web/paint.js`.

## The dance

The routine lasts 16 beats at 105 BPM, about nine seconds, and then repeats.

| File | Role |
|---|---|
| `choreo.go` | The steps: where hands, feet and hips are on each beat |
| `pose.go`, `rig.go` | Turn those into joint angles, and let hair swing along |
| `groove.go` | Each driver's own style: bounce, sway, timing, arm height |
| `marshal.go` | The track marshals and everything they do wrong |

## Formations

`formation()` in `web/app.js` picks a shape, such as a line, arrow, arc or zigzag, or lets
everyone choose a free spot. It only accepts the result if no driver hides another. The camera
then moves until everybody fits, on a wide screen and on a phone.

Flags are handed out after that, starting with the seats the camera can see, so every driver
gets fans in the picture.

## The easter egg

In about three out of ten line-ups, one to three track marshals drop by at some point. They
dance badly on their own, do a line dance arm in arm, or chase each other past.

## The music

The dance follows the clock of whatever is playing:

1. The original song, in SoundCloud's own player. Its terms ask for the player to stay
   visible, hence the thin bar at the bottom.
2. The track from `synth.go`, if SoundCloud can't be reached.
3. Plain time, when the sound is off.

iPhones only play the song after a tap, and only if it was fetched before that tap. So the page
loads SoundCloud's player right away and tries once without sound. The tap on GO unlocks the
song, and from then on it starts by itself for every line-up.

The page loads nothing else from other sites.

## The renderer

`web/gl.js` and `web/shaders.js` draw shadows, wet-asphalt reflections and glow. The track,
grandstand and crowd are calculated in a shader.

## The logo

`web/logo.svg` animates with CSS at the tempo of the song. It stands still for people who
prefer reduced motion. `web/logo.png` is a still version.
