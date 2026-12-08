# Showcase video: how I built Vaporwave Endless 3D

A 107-second video for potential employers: what the app does, how it is built, the timeline, how I work with an AI coding agent, and the icon. The footage and music in it are rendered by the app's own code, so everything shown is the real thing.

## Make it

On the Mac (or Linux), from the repository:

```sh
sh video/make-video.sh
```

It needs Go 1.24+, Python 3 with Pillow, ffmpeg, curl and unzip (`brew install go ffmpeg`, then `python3 -m pip install Pillow`). It takes a few minutes and writes:

- `video/build/vaporwave-endless-3d-how-i-built-it.mp4` (high quality, about 115 MB)
- `video/build/vaporwave-endless-3d-how-i-built-it-small.mp4` (for sharing, about 50 MB)

`video/build/` is not committed.

It also ran on Windows (Git Bash) on 8 December 2026. That needed ffmpeg (`winget install Gyan.FFmpeg`), a `python3` that points at `py -3`, a checkout of the `ios` branch (the script reads the icon from `ios/App/Assets.xcassets`), and the line at the top of `gl_stub.go` changed to `//go:build !(linux && cgo)` for the run, then restored.

## How it works

- `video/layers.py` draws every text card as a transparent picture and writes `build/spec.json`: the nine sections, their length, which scene and song each one uses, and when each piece of text fades in. To change the wording or timing, edit this file.
- `cmd/vidclip` reads that spec and renders the footage with the app's CPU renderer and the music with the app's synth, one engine for the whole film. Each frame is placed at the beat being heard, as in the app. It writes one MP4 per section with its text composited, and `music.wav`.
- `make-video.sh` downloads the Inter font once (SIL Open Font License), runs both, joins the sections and adds the music.

Rendering one section only, after changing its text: `go run ./cmd/vidclip video/build/spec.json video/build/clips <section number>`, then run the join steps at the end of the script (or the whole script).

## Facts used in the video

Taken from this README, the iOS README and the AInotes: about 7,700 lines of Go and 550 of Swift; the iPhone app is 1,146,734 bytes without the icon and 5,557,958 bytes with it; the icon PNG is 1,324,921 bytes; the icon was picked from 24 rendered candidates; the dates come from the git history; the token count and cost estimate come from the AInotes usage summary.

## How this was made

The video tooling was written by Claude (Anthropic's AI model) at my request, in a Claude chat session, and added to the repository so the video can be made again from a fresh clone.
