# Video brief: "How I built Vaporwave Endless 3D"

**For Claude.** When I give you this file (or ask for "the video" in this repo), make an updated version of my showcase video. The code may have changed since the last one: refresh the facts, keep the style. It does not need to match the old video frame for frame.

## Who it is for

Potential employers. It should show that I can build real software by directing an AI coding agent well: clear goals, real devices, tests and honest measurements. I am the one deciding and checking; the agent writes the code. Never overstate: no feature, number or claim that the repo, its READMEs or the AInotes do not support.

## How to make it

1. Clone this repository (`ios` branch has the iPhone app and this `video/` folder; `main` has the Windows program; `quest` the Meta Quest version).
2. Refresh the facts (next section) at the top of `video/layers.py`, and any wording that is no longer true.
3. Run `sh video/make-video.sh`. It needs Go 1.24+, Python 3 with Pillow, ffmpeg, curl and unzip, and takes a few minutes. It writes `video/build/vaporwave-endless-3d-how-i-built-it.mp4` and a smaller `-small.mp4` for sharing.
4. Before sending it, look at a few frames from every section (text fits, nothing overlaps, readable on the footage).
5. Say clearly where the work was done (your cloud workspace or my PC), and commit changes to `video/` and `cmd/vidclip/` on the `ios` branch only when I ask.

## Facts to refresh, and where they come from

| Fact | Source |
| --- | --- |
| Lines of Go in the shared core | Count the root `*.go` files on `ios` (not tests). |
| Lines of Swift | Count `ios/App/*.swift`. |
| iPhone app size, without and with the icon | The IPA from `scripts/mac-build.sh` on my Mac (its `build.log` in iCloud Drive `macos-logs/vaporwave-endless-3d`), or the iOS README. Ask me if there is a newer build. |
| Icon file size | `ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png`. |
| Windows exe size | Build `main` with the CI command: `GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui"`. |
| Timeline | `git log --all` dates and the AInote `AInotes/2026-11-16_VaporwaveEndless3D.md`. |
| AI usage and cost | The usage summary at the end of that AInote. |
| Features (scenes, music styles, game mode, VR) | The READMEs on each branch. |

## What the video contains (keep this order unless I ask otherwise)

1. **Title** over live footage: name of the app, "an iPhone app I built by directing an AI coding agent", also on Windows and Quest.
2. **What it does**, three short scenes: everything generated (no assets); 8 music styles synthesized live and locked to the beat; neon valleys and deep space.
3. **Windows game mode**, filmed from the game itself, then a short "where it could go next" list (ideas, clearly labelled as ideas).
4. **How it is built**: one Go core, three platforms (Windows OpenGL, iPhone Swift + Metal, Quest WebAssembly + WebXR); generated Metal shaders with a sync test; audio as the clock.
5. **Timeline** from the git history.
6. **How I work with AI**: what I do, what the agent does; tests, CI, logged sessions, measured claims; AI usage and its estimated cost.
7. **The icon**: a frame from the app's own renderer, picked from rendered candidates.
8. **The sizes**, as a big bar chart with emphasis: the icon PNG is bigger than the whole iPhone app without it; the app with the icon is several times the app alone; the Windows exe for comparison.
9. **Outro**: app name, repo link, "built with Claude Code, directed, tested and shipped by me".

## Style

- 1920x1080, 30 fps, about 1.5 to 2 minutes.
- All footage and music come from the app's own renderer and synth (`cmd/vidclip`), never stock material.
- Inter font; white text, cyan labels, pink accents; dark translucent cards over the footage; short sentences; one idea per card; text fades in a piece at a time.

## Things I have asked for so far

- Big emphasis on the app being smaller than its own icon, and on the app with the icon being much bigger than the app alone.
- Show both the Windows and the iPhone sizes.
- Show the Windows game mode, with future possibilities.
- Make it repeatable from this repo.
