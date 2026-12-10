# Vaporwave Endless 3D

Vaporwave Endless 3D generates endless 3D vaporwave and space-travel scenes, each with its own synthesized soundtrack locked to the visuals, as a Windows program, an iPhone app and a Meta Quest VR web page.

## Summary

Every picture and every sound is computed while it runs: there are no textures, models, samples or music files. Ask for a new scene and you get new scenery, new colours and a new track that has never been played before. It is for anyone who wants an endless retro music video that never repeats.

There are three versions. They share one core, written in Go, and each lives on its own branch of this repository:

| Version | Branch | What it is | How to get it |
| :- | :- | :- | :- |
| Windows | [`main`](../../tree/main) | A single exe of about 2.5 MB, with a GPU and a CPU renderer and a game mode | Download it from the latest run under **Actions**, or build it with Go |
| iPhone and iPad | [`ios`](../../tree/ios) | A native app drawn with Metal, with touch controls | Build and install it from a Mac with `sh scripts/mac-build.sh` |
| Meta Quest | [`quest`](../../tree/quest) | A WebXR page for the Meta Quest Browser, which also plays in a desktop browser | Build it with `web/build.sh`. The public link, <https://johnwalkr.github.io/vaporwave-endless-3d/>, does not work yet (bug #1) |

**You are reading the README on the `main` branch.** This top part, down to the block diagram, is the same on all three branches. Below it, each branch's README has that version's controls, how it works and how to build it.

A 12 second loop of the app (four scenes, with the VHS look). It was rendered frame by frame by the app's own renderer, not recorded from a screen, and it has no sound:

![A 12 second loop of four scenes: a neon grid with a triangle gate, a cyan valley with a yellow sun, palm trees and a striped sun over a checkerboard, and a black hole in space](docs/screenshots/clip.webp)

The Windows program, with the head-look test buttons at the bottom right:

![The Windows program showing a neon grid, columns and a triangle gate under a night sky](docs/screenshots/windows.png)

Game mode in the Windows program:

![Game mode in the Windows program: a ship flying towards a hexagonal ring over a cyan grid](docs/screenshots/windows-game.png)

The Quest version in a desktop browser, in its two-eye test view (`?eyetest`). This is not a capture from a headset:

![The Quest web page drawing the same scene once for each eye, side by side](docs/screenshots/quest-eyetest.png)

The iPhone app, running:

![The iPhone app showing a lavender neon valley with palm trees, a pale sun and the three round buttons](docs/screenshots/iphone.png)

## Status

The Windows program and the iPhone app work; the Quest version builds but has not been tried on a headset, and its web link returns 404 (bug #1).

| Version | Where it stands |
| :- | :- |
| Windows | Works. I ran the build of 29 November 2026 on my PC. Its `-selftest` option used to crash part-way (bug #4); that is fixed, and the exe built by CI runs it to the end (8 December 2026). |
| iPhone and iPad | Works. Built on my Mac and installed on my iPhone on 2 December 2026. Signed with a free Apple ID, so it has to be reinstalled every 7 days. |
| Meta Quest | Built on every push and checked in a desktop browser only. Not yet tried on a headset. GitHub Pages is not switched on, so the public link returns 404 (bug #1). |

## Requirements

What this project must do. "Shall" means it must be done; "should" means it is preferred and is done where feasible.

How this list works:

- Each requirement is one row: a tick (✓) when I agree it has been checked in the built project, a Δ when I agree it is only partly met, or a D when it is deprecated (no longer wanted); blank while it has not been checked yet; the requirement, with its number and up to two hashtags for sorting; the rationale, which is why the requirement was made; and the rationale for the tick or D, which is how and when it was checked (and, for a Δ, what is still missing), or why and when it was deprecated.
- The numbers are fixed once given. New requirements are added at the end with the next number. A requirement that is no longer wanted is deprecated: its text is struck through and it is marked D, with the reason and date in its last column, not removed or renumbered.
- The first table counts the requirements in each state. It is updated whenever a requirement is added or its state changes.
- The list covers all three versions and is the same on every branch. The hashtags `#windows`, `#ios` and `#quest` mark requirements for one version only.
- This list was drafted on 8 December 2026 from what the project already does. I gave the rationales the same day. R016 and R017 were ticked on 10 December 2026.

| State | Mark | Requirements |
| :- | :-: | -: |
| Checked | ✓ | 2 |
| Partly met | Δ | 0 |
| Not checked yet | blank | 15 |
| Deprecated | D | 0 |
| **Total** | | **17** |

| Tick | Requirement | Rationale | Rationale for tick or D |
| :-: | :- | :- | :- |
|  | **R001** Every version shall generate endless 3D vaporwave scenes and space-travel scenes, and shall give a new scene with a new track when asked. #scenes | I like the vaporwave look and sound and wanted my own endless version of it. |  |
|  | **R002** Each scene shall have its own generated soundtrack, and the picture shall move in time with the music as it is heard. #music #sync | Picture and music that move together feel like one thing: a music video, not a screensaver with a radio on. |  |
|  | **R003** Every picture and sound shall be generated in code while it runs, with no bundled assets other than an app icon. #size | I wanted the whole thing to be a very small download. |  |
|  | **R004** The music style, drums, tempo, mood and melody shall be selectable in a settings menu, and the settings shall be kept between runs. #music #settings | I want to pick the kind of music to suit my mood, and not set it again every time. |  |
|  | **R005** The Windows version shall be a single exe with no installer, no runtime and no dependencies outside the Go standard library. #windows #size | I want to download one file and run it, with nothing to install. It is also a demo, and I do not expect anyone trying it to want to install it. |  |
|  | **R006** The Windows version shall draw on the GPU with OpenGL and shall fall back to its CPU renderer when it cannot. #windows | To have both renderers, so that they can be compared. |  |
|  | **R007** The Windows version shall have a game mode: flying a ship through rings that change the world and the music. #windows #game | It is a precursor to developing a game. |  |
|  | **R008** The Windows version shall have buttons that turn the view 30 degrees up, down, left and right. #windows #vr | To test the concept of a VR headset. |  |
|  | **R009** The head-look buttons shall latch: one press turns the view and it stays turned until the button is pressed again. #windows #vr | A head stays turned, so a view that stays turned is more like a headset. |  |
|  | **R010** The iPhone version shall be a native app for iPhone and iPad with touch controls. #ios | To show people: it is easier to show on a phone than on a PC. |  |
|  | **R011** One command on the Mac shall build, sign and install the iPhone app, and shall write its logs to my iCloud Drive. #ios #build | The app had stopped opening on my phone, and I wanted one step to put it back, like the script in my jrink-counter project. |  |
|  | **R012** The iPhone app's icon shall show the game's ship with terrain and the VHS look. #ios #icon | The icon should look like the app, so the app drew it itself. |  |
|  | **R013** The Quest version shall run in the Meta Quest Browser in VR, with head tracking and controllers and nothing to install. #quest #vr | I wanted to be inside the scenes and look around, not watch them on a flat screen. |  |
|  | **R014** The Quest version shall be reachable at a public web link that is updated on every push. #quest | It is a demo. It will become a sideloaded app later. |  |
|  | **R015** Every push shall be built automatically for the version on its branch, so that compile errors show up without my building it. #build | To catch mistakes early: the AI writes code it cannot always compile, and an automatic build shows at once if something broke. |  |
| ✓ | **R016** The Mac build script shall ask for the iPhone to be unlocked at the point where it installs the app. #ios #build | The build takes minutes and the phone locks in the meantime, so I can walk away and be told when to unlock it. | 10 December 2026: I ran the script on my Mac; it asked me to unlock the phone, and the app installed. |
| ✓ | **R017** The Mac build script shall skip the build when the app is already built from the same source. #ios #build | When only the install failed, I want to try it again without building again. | 10 December 2026: I ran it again on my Mac without changing anything, and it skipped the build. |

## Block diagram

Each app or program in this project is one box, with its major functions inside it. The arrows show which apps talk to each other and what passes between them. The shared Go core is compiled into each of the three apps; it is drawn once.

```mermaid
flowchart LR
    subgraph CORE["Shared Go core, compiled into every version"]
        C1["Song generator"]
        C2["Synthesizer and audio engine"]
        C3["Scenes, camera and props"]
        C4["Display list of geometry and shader parameters"]
        C1 --> C2
        C1 --> C3
        C3 --> C4
    end
    subgraph WIN["Windows program (main branch)"]
        W1["Window, keyboard and mouse, settings menu"]
        W2["OpenGL renderer"]
        W3["CPU renderer"]
        W4["Sound output (waveOut)"]
        W5["Game mode"]
    end
    subgraph IOS["iPhone app (ios branch)"]
        I1["SwiftUI screens and touch gestures"]
        I2["Metal renderer"]
        I3["Sound output (AVAudioEngine)"]
    end
    subgraph WEB["Quest web page (quest branch)"]
        Q1["WebXR session and controllers"]
        Q2["WebGL 2 renderer"]
        Q3["Sound output (AudioWorklet)"]
        Q4["Desktop browser fallback"]
    end
    HEAD["Meta Quest headset: displays, speakers, tracking, controllers"]
    MAC["scripts/mac-build.sh on my Mac: build, sign, install"]
    subgraph CI["GitHub Actions, on every push"]
        K1["Build the Windows exe"]
        K2["Compile the iPhone app for the simulator"]
        K3["Build the web page"]
    end
    PAGES[("GitHub Pages, not switched on yet")]

    CORE -- "geometry, shader parameters, audio samples" --> WIN
    CORE -- "the same, through a C library" --> IOS
    CORE -- "the same, as WebAssembly" --> WEB
    HEAD -- "eye poses and controller input" --> Q1
    Q2 -- "one picture per eye" --> HEAD
    Q3 -- "sound" --> HEAD
    MAC -- "signed app, over USB" --> IOS
    K1 -- "exe to download" --> WIN
    K3 -- "built page" --> PAGES
    PAGES -- "the page, opened in a browser" --> WEB
```

## Controls

| Input | Effect |
|---|---|
| Enter | **Game mode** (see below) |
| Tab | New scene + new track |
| Space | Switch between vaporwave and space travel |
| W / S (or ↑ / ↓) | Tape speed: music and travel slow down or speed up together |
| A / D (or ← / →) | Strafe |
| Mouse | Look around |
| Left click | Shockwave on the floor + a chime in key |
| Right click | Recolour the current vaporwave scene |
| Mouse wheel | Altitude |
| O or F1 | Settings menu (audio + video) |
| G | GPU renderer on/off |
| F / F11 / Alt+Enter | Fullscreen |
| F2 | FPS counter on/off (frame rate, frame time, render resolution) |
| R / M / P / H | Reset / mute / screenshot / help |
| Esc | Quit |

Command-line options: `-cpu` forces the software renderer, and `-selftest` runs a short automated pass that writes `vaporwave-endless-3d_selftest.txt` and screenshots next to the exe.

### Game mode (Enter)

You fly a spacecraft (WASD or arrow keys) through neon rings. There is no objective, score to beat or boss.

1. **Flight.** Every ring you pass makes one small change to the world (colours, the sun, the floor, props, gates) and pushes the tempo up. Along the way the drums and melody build up and the style shifts. The tempo also creeps upward on its own, so things get more intense whether or not you hit rings.
2. **Boom.** When the music reaches 250 BPM, everything explodes.
3. **Chill.** 30 seconds of calm, floating in a nebula.
4. **Create.** From now on, every action makes music and changes the level:
   - **WASD** each play a note (W/S jump up/down, A/D step) that is quantised to the beat and recorded into a two-bar loop, and leave a glowing crystal in the world.
   - **Rings** add drums, switch style and, every fourth ring, move you to a new world.
   - **Click** for new chords and colours, **Space** to drop the drums in or out, **mouse wheel** for tempo, **Backspace** to clear your loop.

Press Enter again to leave the game.

### Music settings (in the settings menu)

| Setting | Options |
|---|---|
| Style | Auto (random per scene), Vaporwave, Smooth jazz, Soft rock, Metal, Pop, Future funk, Lo-fi hip hop, Synthwave |
| Drums | Off, Chill, Normal, Busy (ghost notes, 16th hats, fills every 4 bars), Intense (double-time kicks, crashes, fills every 2 bars, no breakdowns) |
| Tempo | Slower (−18%), Normal, Faster (+18%), on top of each style's own tempo range |
| Mood | Auto, Bright (major), Dark (minor) |
| Melody | Off, Sparse, Normal, Busy |

Changing any of these remixes the current track immediately; "New track for this scene" rolls a fresh song with the same settings. Every style keeps the vaporwave core: detuned chorus pads, tape wobble, reverb and echo, vinyl crackle and slowed-down tempos. On top of that, each style has its own drum kit and groove, bass instrument, chord instrument and lead sound:

| Style | Groove | Bass | Chords | Lead |
|---|---|---|---|---|
| Vaporwave | laid-back, half-time options | sub bass | lush pads + arpeggios | FM bell / soft saw / sine |
| Smooth jazz | swung ride cymbal, brushes, feathered kick | walking upright bass | Rhodes comping (ii–V–I, 9ths, 13ths) | sax |
| Soft rock | backbeat, crashes | picked saw bass | distorted double-tracked power chords | overdriven guitar |
| Metal | gallops and double-kick, tight snare | low saw bass | heavily distorted palm-muted chugs | shred guitar (harmonic minor) |
| Pop | four-on-the-floor, claps | octave bounce | plucked chord stabs, add9 chords | square pluck |
| Future funk | four-on-the-floor, open-hat offbeats, light 16th swing | slap bass | chopped filter pads + stabs | bell / pluck |
| Lo-fi hip hop | swung boom-bap | long sub notes | Rhodes chords | soft sine / bell |
| Synthwave | gated-reverb snare | driving 8th-note synth bass | 16th arpeggiator + big pads | saw lead |

Settings are saved to `vaporwave-endless-3d_settings.ini` next to the exe (or `%APPDATA%\Vaporwave Endless 3D\` if that folder isn't writable).

## How it works

The program is written in Go against the raw Win32 API through Go's `syscall` package, so it has **no dependencies outside the Go standard library** and needs no C compiler for Windows.

### Architecture

```
            ┌──────────── Song (seeded) ────────────┐
            │ key, tempo, chords, drum/bass/arp/     │
            │ lead patterns, all queryable by beat   │
            └───────┬───────────────────────┬────────┘
                    │                       │
              Synth / Engine           Scene + Frame
        (audio thread, waveOut)   (kick/snare/melody envelopes
                    │               read at the *heard* beat)
                    │                       │
   playback position ──► beat ──► camera Z, pulses, flashes
                                            │
                           ┌────────────────┴───────────────┐
                     CPU renderer                     GPU renderer
                 (software rasterizer)              (OpenGL 3.3)
```

**Audio is the clock.** The engine records which song sample went into each output buffer. Every frame, the program asks Windows how far playback has actually got (`waveOutGetPosition`), converts that to a beat position, and places the camera there. That's why grid lines, gates and prop rows pass exactly on the beat, and why the tape-speed control (which resamples the audio) slows the visuals by the same amount.

### Source files

| File | What it does |
|---|---|
| `song.go` | Deterministic, style-aware song generator: eight styles, each with its own tempo range, chord progressions (7ths through 13ths), drum grooves with swing, bass lines (including walking bass), chord comping and lead instrument; drum intensity, tempo, mood and melody-density options; fills, crashes and breakdowns. Exposes per-beat envelopes so visuals can react. |
| `synth.go` | The synthesizer: detuned PolyBLEP saw pads (optionally chopped), FM Rhodes, plucks and bells, four bass instruments (sub, upright, filtered saw, slap), double-tracked distorted guitar, mono leads (saw, sine, sax, overdriven guitar, square pluck), three kicks, four snares (incl. brushes and gated reverb), clap, hats, ride and crash from an inharmonic oscillator bank, ping-pong delay, Freeverb-style reverb, tape hiss and vinyl crackle, sidechain ducking. `Engine` handles variable-speed playback, wow/flutter, cross-fades between songs, and the sample→beat map. |
| `settings.go` | Saved settings, audio presets, the mix model and post-processing (FX) settings. |
| `scene.go` | Vaporwave scene generator: 10 base palettes with hue variation, 4 floor types, sun/moon/stars, skyline backdrops, prop avenues, neon gates. Also the player and per-frame state. |
| `game.go`, `game_draw.go` | Game mode: flight, rings, the 250 BPM explosion, the chill phase and create mode; the ship, rings, debris and note crystals. |
| `space.go` | Space-travel mode: deep space, black holes (accretion disc, swallow, wormhole), all eight solar-system planets and eight original worlds, plus rocks, pines, ice spikes and towers. |
| `raster.go` | Software rasterizer: triangles and antialiased lines recorded as a display list, then drawn in parallel row bands; HDR framebuffer; bloom, chromatic aberration, scanlines, tracking bar, grain and VHS glitches. In GPU mode the same code records vertices instead. |
| `render.go` | Camera, per-pixel sky and floor shading (grid, checkerboard, water reflections, valley), backdrops, terrain. |
| `props.go` | Palms, marble columns, crystals, wireframe spheres and cubes, Windows-95 panels, neon gates. |
| `gl.go` | GPU renderer: sky/floor and all post-processing as GLSL shaders, with geometry from the shared display list. Every GL call goes through integer/pointer arguments only, so the same code runs via `syscall` on Windows and via a small cgo trampoline in Linux tests. |
| `gl_windows.go` | OpenGL context creation (WGL) in a child window, VSync, function loading. |
| `main_windows.go` | The Windows program: window, input, settings menu, HUD (GDI text), audio devices and latency, renderer switching, screenshots, self-test. |
| `main_other.go` | Non-Windows test harness: renders scenes to PNG and audio to WAV, prints timing and audio statistics, and compares the GPU renderer against the CPU renderer. |
| `gl_cgo_linux.go`, `gl_stub.go`, `hud_gl_test.go` | Headless OpenGL (Mesa/EGL) backend and tests for the harness. |

## Compiling for Windows

You need **Go 1.24 or newer** (<https://go.dev/dl/>). No C compiler, SDK or extra packages are required.

### On Windows

```bat
cd vaporwave-endless-3d
go build -ldflags="-s -w -H windowsgui" -o vaporwave-endless-3d.exe .
```

### From Linux or macOS (cross-compile)

```sh
cd vaporwave-endless-3d
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o vaporwave-endless-3d.exe .
```

For Windows on ARM, use `GOARCH=arm64`.

Build flags:

- `-H windowsgui` makes it a GUI program (no console window). Leave it out if you want a console for debugging output.
- `-s -w` strips debug symbols, roughly halving the file size.

Requirements at runtime: Windows 7 or newer, 64-bit. GPU mode needs an OpenGL 3.3 driver (any GPU from about 2010 onward); without one, the program falls back to the CPU renderer.

### Automatic builds

Every push to GitHub builds the Windows exe with GitHub Actions (`.github/workflows/build.yml`). To download it, open the repository's **Actions** tab, click the latest run, and get `vaporwave-endless-3d-windows` under **Artifacts**.

## How this is tested

The automated checks are in the project folder and run with one command on Linux: `go test .`

| Check | What it is | What it shows | Kept in the project? |
| :- | :- | :- | :- |
| Test harness | `main_other.go`, a Linux program that renders scenes to PNG and audio to WAV, and compares the GPU renderer with the CPU renderer pixel by pixel | That the scenes, the music and both renderers produce sensible output. It was run when the first version was written (figures below) and has not been run again for later changes. It does not cover the Windows window, input or sound output. | Yes |
| `go test .` | Unit tests, including one that checks the menu overlay is drawn the right way up in the GPU renderer | The same limits as the harness: Linux only, and not run again for later changes. | Yes |
| Automatic build | GitHub Actions runs `go vet` and builds the exe on every push | That the code compiles for Windows. It does not show that the program works. | Yes |
| `-selftest` | The exe drives itself for a few seconds, and writes a log and screenshots next to itself | Claude ran it on my PC on 8 December 2026, with the exe built by CI after the fix (91de012): it ran to the end and wrote the log and five screenshots, which show the CPU renderer, the GPU renderer, the menu, the CPU renderer again and game mode. Before the fix it crashed at the game step, because it picked the wrong menu item (bug #4). It shows the program starts, switches renderers, opens the menu and starts the game without crashing. It does not check that the pictures are right (someone has to look at the screenshots) or the sound. | Yes |
| By hand | I run the exe on my PC | The build of 29 November 2026 with the latching head-look buttons: I ran it and it looked right. Nothing else was checked by hand on that day. | No |

Figures from when the first version was written, on Linux:

- **Visuals:** the harness rendered still frames of every scene type, which were inspected for errors. The software renderer ran at about 11–25 ms per 800×600 frame on two cores.
- **GPU renderer:** run headlessly on Mesa's llvmpipe and compared pixel by pixel against the CPU renderer across 28 scenes. The average difference was about 2.5/255, mostly film grain, and at most 0.05% of pixels differed by more than 40/255.
- **Audio:** each preset was rendered to WAV and measured for peak level, clipping, spectral brightness and stereo width. The synth used about 2% of one core.

The Windows screenshots in the summary were saved by the program itself (the P key) on my PC on 8 December 2026.

```sh
go build -o ve3d_test .
./ve3d_test -seed 1 -n 4 -out /tmp/frames             # render 4 vaporwave scenes to PNG
./ve3d_test -space -seed 0 -n 20 -out /tmp/space      # all 20 space destinations
./ve3d_test -seed 5 -n 1 -audio 30 -preset 2          # 30 s of audio with the Mallsoft preset -> WAV
./ve3d_test -gpu -seed 1 -n 8                         # compare GPU vs CPU (needs cgo + Mesa EGL)
go test .                                              # unit tests
```

## How this was made

Vaporwave Endless 3D was made with AI tools. The code and this README were written by Claude (Anthropic's AI model): the first version in a single conversation, in which it was built and tested on Linux and cross-compiled for Windows, and later changes through Claude Code. My part was direction: I asked for each feature, decided what to keep or change, and try the builds on my own PC.

## Notes

- Scene and planet names are generated or written for this project. The eight non-solar-system worlds are original designs.
- Screenshots (P) are saved next to the exe as `vaporwave-endless-3d_<seed>_<n>.png`.
- If the program crashes, it writes `vaporwave-endless-3d_crash.txt` next to the exe.

---

*Detailed logs of this work, called AInotes, are kept and are available on request.*
