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

**You are reading the README on the `quest` branch.** This top part, down to the block diagram, is the same on all three branches. Below it, each branch's README has that version's controls, how it works and how to build it.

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

![A chart of the requirements over time: from none on 16 November 2026 to 17 on 10 December 2026, of which 2 are checked and 15 are not checked yet](docs/requirements-chart.svg)

The chart is drawn by a script from every committed version of this README. The script is shared by all my projects and is not kept in this repo. Its total is the requirements still wanted: a deprecated requirement leaves the total and is counted on a line of its own.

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

## VR controls

| Controller | Effect |
|---|---|
| Look around | Head tracking (you can look behind you too) |
| Trigger | New scene + new track |
| A or X | Switch between vaporwave and space travel |
| B or Y | Recolour the current vaporwave scene |
| Grip | Shockwave across the floor + a chime in key |
| Thumbstick left / right | Slide sideways |
| Thumbstick up / down | Tape speed: music and travel speed up or slow down together |

Settings (music style, audio mix, render scale, bloom) are on the 2D page: press **Settings** before entering VR or after leaving it (press the Meta button and choose to exit). They are saved in the browser. VHS scanlines and grain are switched off in VR because noise that differs between your eyes is uncomfortable.

If you are prone to motion sickness: the scene moves forward constantly. Pull the thumbstick down to slow the tape to 40%, and take breaks.

Desktop browser controls: drag to look, click for a shockwave, double-click or Tab for a new scene, Space for space travel, C to recolour, W/S tape speed, A/D slide, O for settings.

## How the Quest version works

- `cmd/webxr`: the Go core (scenes, music, camera) compiled to WebAssembly. It exposes a small `ve3d` API to JavaScript; vertices, shader parameters and audio stay in Go memory and JavaScript reads them in place.
- `render.go` `EyeView`: in VR each eye's tracked orientation, position and (asymmetric) field of view replace the scripted camera, and the geometry is prepared once per eye. A 1.6 m eye height is matched to the scene's normal camera height.
- `webgl.go`: the OpenGL renderer's shaders converted to WebGL 2 (GLSL ES 3.00), so the headset draws sky, floor, bloom and tone exactly like the desktop GPU renderer.
- `web/main.js`: WebGL 2 passes, the WebXR session and controllers, an AudioWorklet that plays the Go synth with about 120 ms of buffering (the visuals subtract that latency to stay on the beat), and the desktop fallback.
- Testing: rendered in headless Chrome, including a fake stereo headset (`?eyetest`, optionally `&yaw=3.1&roll=0.3`) with lopsided fields of view to check that per-pixel shading and geometry line up in each eye.

### Inside the Quest version

A closer view of the Quest box in the block diagram above.

```mermaid
flowchart LR
    subgraph GO["Go core, compiled to WebAssembly (cmd/webxr)"]
        G1["Song generator"]
        G2["Synthesizer"]
        G3["Scenes, camera and props"]
        G4["EyeView: geometry for each eye"]
        G5["ve3d API for JavaScript"]
        G1 --> G2
        G1 --> G3
        G3 --> G4
        G4 --> G5
        G2 --> G5
    end
    subgraph JS["web/main.js, in the browser"]
        J1["WebGL 2 passes, with the shaders from webgl.go"]
        J2["WebXR session and controllers"]
        J3["AudioWorklet that plays the synth"]
        J4["Desktop fallback, without a headset"]
    end
    HEAD["Meta Quest headset: displays, speakers, tracking, controllers"]
    subgraph CI["GitHub Actions, on every push to this branch"]
        K1["Build the site with web/build.sh"]
        K2["Publish it to the gh-pages branch"]
        K1 --> K2
    end
    PAGES[("GitHub Pages")]

    HEAD -- "eye poses, fields of view, controller input" --> J2
    J2 -- "eye poses and input" --> G5
    G5 -- "vertices and shader parameters, read in place" --> J1
    G5 -- "audio samples, read in place" --> J3
    J1 -- "one picture per eye" --> HEAD
    J3 -- "sound, about 120 ms buffered" --> HEAD
    K2 -- "built site" --> PAGES
    PAGES -- "the page, opened in the Meta Quest Browser" --> JS
```

### Building

```sh
web/build.sh                       # needs Go 1.24+; writes web/dist
cd web/dist && python3 -m http.server 8000   # then open http://localhost:8000
```

WebXR needs HTTPS (or localhost), so to try a local build on the headset use the published page or forward the port with `adb reverse tcp:8000 tcp:8000`. Every push to the `quest` branch builds the site with GitHub Actions and publishes it to the `gh-pages` branch, which GitHub Pages serves.

## How this is tested

The automated checks run with these commands: `go vet ./...`, `GOOS=js GOARCH=wasm go vet ./cmd/webxr` and `go test -run 'TestMobileFacade|TestMetalShaders' .`

| Check | What it is | What it shows | Kept in the project? |
| :- | :- | :- | :- |
| `TestMobileFacade` | Drives the part of the Go core that the web page calls (`mobile.go`) without a screen | That the frame data, the geometry, the audio level and the on-screen text it produces are sane (right sizes, nothing empty, no clipping). It does not look at the picture or listen to the sound. | Yes |
| `TestMetalShaders` | A check carried over from the iPhone branch: the Metal shaders still match the OpenGL ones | Nothing about the Quest version itself; it keeps the shared code in step. | Yes |
| Automatic build | On every push, GitHub Actions runs the commands above and builds the web page with `web/build.sh` | That the code compiles to WebAssembly and the tests pass. The page is not opened. | Yes |
| In a browser | The built page is loaded in headless Chrome, as the normal page (`?autostart`) and as a fake stereo headset (`?eyetest`, optionally `&yaw=3.1&roll=0.3`) with lopsided fields of view | That the page starts, draws a scene, and that shading and geometry line up in each eye. Last done on 8 December 2026, for the screenshot in the summary. Headless Chrome runs it at about one frame a second, so this says nothing about speed or sound. | The test views are; the pictures are not |
| On a headset | Opening the page in the Meta Quest Browser and entering VR | Not done yet. WebXR, head tracking, the controllers and comfort are untested, so the VR part is a best guess until it has been tried. | No |

## How this was made

Vaporwave Endless 3D was made with AI tools. The code, shaders, build scripts and this README were written by Claude (Anthropic's AI model) working through Claude Code. My part was direction: I asked for each feature and decided what to keep or change. I have not yet tried this version on a headset.

## Notes

- Scene and planet names are generated or written for this project. The eight non-solar-system worlds are original designs.
- The 12 second clip in the summary is made with `cmd/readmeclip` (it renders the frames with the app's own renderer) and `cmd/readmeclip/make-clip.py` (it joins them into `docs/screenshots/clip.webp`; needs Pillow). It is an animated WebP because the app's film grain made a GIF 12 to 24 MB, against 4 MB.
- `video/` and `cmd/vidclip` make a 107 second showcase video of the project from the app's own renderer and synth (`sh video/make-video.sh`; needs Go, Python with Pillow, ffmpeg, curl and unzip, and the icon from the `ios` branch). The finished video is not in the repository. See `video/README.md`.
- This branch was started from the `ios` branch and still carries the `ios/` and `capi/` folders and `metalparams.go`, so that merges stay simple. The iPhone app is built from the `ios` branch, not from here.

---

*Detailed logs of this work, called AInotes, are kept and are available on request.*
