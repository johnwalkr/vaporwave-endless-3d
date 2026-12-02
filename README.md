# Vaporwave Endless 3D for iPhone and iPad

> **This is the `ios` branch.** It holds the native iOS app. The Windows program lives on the `main` branch; the two are maintained separately (see "Branches" below).

A native iOS app that generates endless 3D vaporwave and space-travel scenes, each with its own procedurally synthesized soundtrack locked to the visuals. Everything is rendered on the GPU with Metal; every image and every sound is generated in code while it runs, with no assets.

---

## Controls

| Touch | Effect |
|---|---|
| Drag (one finger) | Look around |
| Tap | Shockwave across the floor + a chime in key |
| Double-tap | New scene + new track |
| Touch and hold | Recolour the current vaporwave scene |
| Two-finger drag left / right | Slide sideways |
| Two-finger drag up / down | Tape speed: music and travel speed up or slow down together |
| Pinch | Altitude |
| ⤨ button | New scene + new track |
| ✦ button | Switch between vaporwave and space travel |
| Sliders button | Settings (music, audio mix, render scale, bloom, VHS effects, FPS counter) |

The app runs in landscape. **Render scale** in settings trades sharpness for battery and frame rate: 67% is the default, 100% renders at the screen's full resolution.

### Music settings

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


Settings are saved in the app's Documents folder.

---

## How this was made

Vaporwave Endless 3D was made with AI tools. The code, shaders, build scripts and this README were written by Claude (Anthropic's AI model) working through Claude Code. John Walker's part was direction: he asked for each feature, decided what to keep or change, and tries the builds on his own devices.

The scene, music and camera code is shared Go (the same code as the Windows version); iOS gets it as a static library, and a small Swift app draws it with Metal and plays the audio.

### Architecture

```
            ┌──────────── Song (seeded) ────────────┐
            │ key, tempo, chords, drum/bass/arp/     │
            │ lead patterns, all queryable by beat   │
            └───────┬───────────────────────┬────────┘
                    │                       │
              Synth / Engine           Scene + Frame
        (audio thread, AVAudioEngine)   (kick/snare/melody envelopes
                    │               read at the *heard* beat)
                    │                       │
   playback position ──► beat ──► camera Z, pulses, flashes
                                            │
                           ┌────────────────┴───────────────┐
                     Go: geometry +                 Metal (Swift)
                 shader parameters ───────────► all shading on the GPU
```

**Audio is the clock.** The engine records which song sample went into each output buffer. Every frame, the app subtracts the audio output latency that iOS reports from the samples rendered so far, smooths that against the frame clock, converts it to a beat position, and places the camera there. That's why grid lines, gates and prop rows pass exactly on the beat, and why the tape-speed control (which resamples the audio) slows the visuals by the same amount.

**One renderer, two GPU APIs.** On Windows the GPU renderer is OpenGL; on iOS it is Metal. The Metal shaders (`ios/App/Shaders.metal`) are *generated* from the OpenGL ones in `gl.go` by `MetalShaders()` in `metalparams.go`, and a test fails if they drift apart, so the iPhone shades sky, floor, bloom and VHS effects exactly like the desktop GPU renderer.

### Source files

| File | What it does |
|---|---|
| `song.go`, `synth.go`, `settings.go` | Song generator (eight styles), synthesizer and engine, settings and mix model. Shared with Windows. |
| `scene.go`, `space.go`, `render.go`, `props.go`, `raster.go` | Vaporwave and space scenes, camera, props and the display list of geometry. Shared with Windows. |
| `gl.go` | The OpenGL renderer and its shaders: the source the Metal shaders are generated from. Also packs the shader parameters both renderers use. |
| `mobile.go` | The iOS-facing core: scenes, touch input, the settings menu, audio-synced timing and per-frame render data. |
| `metalparams.go` | Generates `ios/App/Shaders.metal` from the GLSL shaders. |
| `capi/main.go` | The C API (`ve3d_*` functions) that Swift calls, built with `-buildmode=c-archive`. |
| `ios/App/*.swift` | SwiftUI app and HUD, Metal renderer, AVAudioEngine output, touch gestures. |
| `ios/project.yml`, `ios/setup.sh`, `ios/build-go.sh` | Xcode project spec (XcodeGen) and build scripts. |
| `game.go`, `game_draw.go` | Game mode from the Windows version. Not used by the iOS app; kept so shared code merges cleanly. |
| `main_other.go`, `cmd/ve3d-test` | Linux test harness: renders scenes to PNG and audio to WAV, compares the GPU and CPU renderers. |
| `icon.go`, `cmd/icon` | Draws the app icon with the app's own renderer (see below). |

---

## 1.1 MB of app, 4.4 MB of icon

Before it had an icon, the whole iPhone app, as an installable IPA, was **1.1 MB** (1,146,734 bytes, built 2 December 2026 with `scripts/mac-build.sh`). That is smaller than a single photo, for endless 3D scenes with a soundtrack that never repeats. The icon, added afterwards, is a picture, and with it the IPA is **5.6 MB** (5,557,958 bytes, built the same day). So about four fifths of the download is now the icon, and everything that draws the scenes and plays the music is the remaining fifth.

The app itself is that small because it contains almost nothing but code. Everything you see and hear is computed while it runs:

- **No assets, except the icon.** There are no textures, 3D models, audio samples, music files or fonts in the app. Terrain, props, planets, skies and every note of the music are generated from a scene number.
- **Little code.** The shared Go core is about 7,700 lines, the Swift app about 550 lines in four files, and the Metal shaders about 400 lines.
- **Nothing bundled from Apple.** Metal, SwiftUI, the audio engine and the Swift runtime are part of iOS; the app only links to them.
- **One processor type, unused code removed.** The app is built for arm64 only, and the Release build strips symbols and drops code that is never called.
- **Compressed.** An IPA is a zip file. Once installed, the app takes up somewhat more than the download.

### The icon

The icon is the one picture in the app, and the app drew it itself: it is a frame from the same renderer, showing the game's ship flying down a neon valley of palm trees towards a striped sun and a far-off city, with the VHS effects on. It is kept as `ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png`. That one file is 1.3 MB (1,324,921 bytes): the picture of the app is bigger than the whole app was without it. Built into the app, it adds about 4.4 MB. To draw it again, or try another scene (`-h` lists the options):

```sh
go run ./cmd/icon -out ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png
```

**How it was picked.** The icon was chosen from pictures the app drew, in three rounds:

1. Claude rendered 36 random scenes with the ship in view and picked one by eye, then moved the camera up and closer so the ship's shape is clear when the icon is small.
2. John asked to choose for himself. Claude made a numbered sheet of 12 candidates: other scenes, more and less VHS tracking distortion, the ship from further away, and one on the moon's surface. John chose the pink sky, yellow sun and cyan grid, with no tracking distortion.
3. John asked for 12 more in those colours, each with scenery from a different random scene (palm trees or columns, gates of different shapes, plain or striped suns, a city). He chose the one with palm trees, a striped sun and a city on the horizon.

So the icon is the scenery of scene 46 drawn in the colours of scene 11, which are the defaults of `cmd/icon`.

---

## Building the iOS app

You need a Mac with **Xcode 15 or newer**, **Go 1.24 or newer** and **Homebrew**.

```sh
brew install go xcodegen      # once
git clone -b ios https://github.com/johnwalkr/vaporwave-endless-3d.git
cd vaporwave-endless-3d/ios
./setup.sh                    # builds the Go core, generates and opens the Xcode project
```

Then in Xcode:

1. Select the **VaporwaveEndless3D** target → **Signing & Capabilities** → choose your **Team** (a free Apple ID works for your own devices). If the bundle identifier is taken, change it to something unique.
2. Pick your iPhone (or a simulator) as the run destination and press **Run** (⌘R).
3. The first time on a device, allow it under iPhone **Settings → General → VPN & Device Management**.

Xcode re-runs `build-go.sh` before every build, so edits to the Go code are picked up automatically. If you change `project.yml` or add Swift files, run `xcodegen generate` in `ios/` again. The `Generated/` folder, the `.xcodeproj` and `Info.plist` are build outputs and are not committed.

If you change any shader in `gl.go`, regenerate the Metal shaders with `UPDATE_SHADERS=1 go test -run TestMetalShaders .`

### One step: build and install on the iPhone

Once Xcode is signed in to your Apple ID (**Xcode → Settings → Accounts**), the whole thing can be done from Terminal, with the iPhone plugged in and unlocked:

```sh
cd vaporwave-endless-3d
sh scripts/mac-build.sh
```

The script gets the latest code, builds the Go core, generates the Xcode project, builds and signs the app, packs it as `ios/build/VaporwaveEndless3D.ipa` and installs it on the phone. It then says whether each step worked. The full build output goes to `build.log`, and the install result to `install.log`, in the iCloud Drive folder `macos-logs/vaporwave-endless-3d`.

- The phone is found by name, `jphone` by default. For another phone: `VE3D_PHONE="My iPhone" sh scripts/mac-build.sh`
- The signing team is read from the "Apple Development" certificate in the Mac's keychain. To name it yourself: `VE3D_TEAM=ABCDE12345 sh scripts/mac-build.sh`
- An app signed with a free Apple ID stops opening after 7 days. Run the script again to renew it; settings on the phone are kept.

### Automatic builds

Every push builds the Go core for iOS and compiles the app for the simulator on a GitHub macOS runner (`.github/workflows/build.yml`), so compile errors show up in the repository's **Actions** tab.

---

## Branches

- `main`: the Windows program (with game mode).
- `ios`: this app. The shared Go files (`song.go`, `synth.go`, `scene.go`, `space.go`, `render.go`, `props.go`, `raster.go`, `settings.go`, `gl.go`) are the same code with `package vaporwave` instead of `package main`. To bring a music or scene improvement from `main` over, `git merge main` into `ios` (or cherry-pick the commit); conflicts are usually limited to the package line.

## Notes

- Scene and planet names are generated or written for this project. The eight non-solar-system worlds are original designs.

---

*Detailed logs of this work, called AInotes, are kept and are available on request.*
