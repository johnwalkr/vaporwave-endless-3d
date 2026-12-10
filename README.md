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

**You are reading the README on the `ios` branch.** This top part, down to the block diagram, is the same on all three branches. Below it, each branch's README has that version's controls, how it works and how to build it.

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

## How it works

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

The script gets the latest code, builds the Go core, generates the Xcode project, builds and signs the app and packs it as `ios/build/VaporwaveEndless3D.ipa`. It then asks you to unlock the phone and press Enter, installs the app, and asks again if that fails. It says whether each step worked. The full build output goes to `build.log`, and the install result to `install.log`, in the iCloud Drive folder `macos-logs/vaporwave-endless-3d`.

- When the app is already built from the same source, the build is skipped and the script goes straight to installing. It still builds when the signature has 2 days or less left. To build anyway: `VE3D_REBUILD=1 sh scripts/mac-build.sh`
- The phone is found by name, `jphone` by default. For another phone: `VE3D_PHONE="My iPhone" sh scripts/mac-build.sh`
- The signing team is read from the "Apple Development" certificate in the Mac's keychain. To name it yourself: `VE3D_TEAM=ABCDE12345 sh scripts/mac-build.sh`
- An app signed with a free Apple ID stops opening after 7 days. Run the script again to renew it; settings on the phone are kept.

### Automatic builds

Every push builds the Go core for iOS and compiles the app for the simulator on a GitHub macOS runner (`.github/workflows/build.yml`), so compile errors show up in the repository's **Actions** tab.

## Branches

- `main`: the Windows program (with game mode).
- `ios`: this app. The shared Go files (`song.go`, `synth.go`, `scene.go`, `space.go`, `render.go`, `props.go`, `raster.go`, `settings.go`, `gl.go`) are the same code with `package vaporwave` instead of `package main`. To bring a music or scene improvement from `main` over, `git merge main` into `ios` (or cherry-pick the commit); conflicts are usually limited to the package line.
- `quest`: the Meta Quest version. It was started from this branch and still carries the `ios/` folder so that merges stay simple.

## How this is tested

The automated checks run with two commands: `go test -run 'TestMetalShaders|TestMobileFacade' .` and `sh tests/mac-build-test.sh`

| Check | What it is | What it shows | Kept in the project? |
| :- | :- | :- | :- |
| `TestMetalShaders` | Generates the Metal shaders from the OpenGL ones again and compares them with `ios/App/Shaders.metal` | That the committed Metal shaders match the OpenGL ones they come from. It does not show that they compile or look right on a phone. | Yes |
| `TestMobileFacade` | Drives the part of the Go core that the app calls (`mobile.go`) without a screen | That the frame data, the geometry, the audio level and the on-screen text it produces are sane (right sizes, nothing empty, no clipping). It does not look at the picture or listen to the sound. | Yes |
| Automatic build | On every push, GitHub Actions runs `go vet` and the two tests above, builds the Go core for iOS and compiles the app for the simulator on a macOS runner | That the Go and Swift code compiles and the two tests pass. The app is not started, so it does not show that it works. | Yes |
| `tests/mac-build-test.sh` | Runs the build script in a throwaway folder with stand-ins for Xcode, Go and the phone | When the script builds, when it skips the build, and that it asks for the phone to be unlocked and tries again. It does not build or install anything, so it does not show that the real Mac tools behave as the stand-ins do. It is run by hand, not by the automatic build. Last run by Claude on Windows on 10 December 2026. | Yes |
| By hand | I build with `scripts/mac-build.sh` on my Mac and use the app on my iPhone | On 2 December 2026 the app, with its new icon, was installed and ran on my iPhone. That was a look at the running app, not a check of each control. | No |

The Swift code and the build script were written by the AI on machines that cannot compile or run them. They count as working only because of the simulator build and my run on the phone above. The unlock prompt and the build skipping were added on 10 December 2026. I have since run both on my Mac and they worked (10 December 2026).

## How this was made

Vaporwave Endless 3D was made with AI tools. The code, shaders, build scripts and this README were written by Claude (Anthropic's AI model) working through Claude Code. My part was direction: I asked for each feature, decided what to keep or change, and try the builds on my own devices. I picked the app icon myself from pictures the app drew (see "The icon" above).

## Notes

- Scene and planet names are generated or written for this project. The eight non-solar-system worlds are original designs.
- `video/` and `cmd/vidclip` make a 107 second showcase video of the project from the app's own renderer and synth (`sh video/make-video.sh`; needs Go, Python with Pillow, ffmpeg, curl and unzip). The finished video is not in the repository. See `video/README.md`.

---

*Detailed logs of this work, called AInotes, are kept and are available on request.*
