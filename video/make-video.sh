#!/bin/sh
# Makes the showcase video "How I built Vaporwave Endless 3D" (1920x1080, 30 fps, about 107 s).
# Footage and music come from the app's own renderer and synth (cmd/vidclip); the text
# overlays are drawn by video/layers.py. Run from anywhere on macOS or Linux:
#
#   sh video/make-video.sh
#
# Needs: Go 1.24+, Python 3 with Pillow, ffmpeg, curl and unzip.
#   macOS: brew install go ffmpeg && python3 -m pip install Pillow
# Output: video/build/vaporwave-endless-3d-how-i-built-it.mp4 (and a smaller -small.mp4)
set -eu
cd "$(dirname "$0")/.."
B=video/build
mkdir -p "$B/fonts" "$B/clips"

for t in go python3 ffmpeg curl unzip; do
  command -v $t >/dev/null || { echo "Missing: $t (see the top of this script)"; exit 1; }
done
python3 -c "import PIL" 2>/dev/null || { echo "Missing: Pillow (python3 -m pip install Pillow)"; exit 1; }

# Inter font (SIL Open Font License), downloaded once, not committed.
if [ ! -f "$B/fonts/Inter-Regular.otf" ]; then
  echo "Downloading the Inter font..."
  curl -sSL -o "$B/fonts/inter.zip" https://github.com/rsms/inter/releases/download/v4.0/Inter-4.0.zip
  unzip -o -j -q "$B/fonts/inter.zip" extras/otf/Inter-Regular.otf extras/otf/Inter-Medium.otf \
    extras/otf/Inter-SemiBold.otf extras/otf/InterDisplay-Bold.otf LICENSE.txt -d "$B/fonts"
fi

echo "Drawing text layers..."
python3 video/layers.py

echo "Rendering footage and music (a few minutes)..."
go run ./cmd/vidclip "$B/spec.json" "$B/clips"

echo "Joining..."
n=$(python3 -c "import json;print(len(json.load(open('$B/spec.json'))['sections']))")
: > "$B/clips/list.txt"
i=0
while [ $i -lt "$n" ]; do printf "file 's%02d.mp4'\n" $i >> "$B/clips/list.txt"; i=$((i+1)); done
ffmpeg -y -loglevel error -f concat -safe 0 -i "$B/clips/list.txt" -c copy "$B/clips/video.mp4"
dur=$(python3 -c "import json;print(sum(s['dur'] for s in json.load(open('$B/spec.json'))['sections']))")
out="$B/vaporwave-endless-3d-how-i-built-it.mp4"
ffmpeg -y -loglevel error -i "$B/clips/video.mp4" -i "$B/clips/music.wav" -map 0:v -map 1:a -c:v copy \
  -af "loudnorm=I=-16:TP=-1.5,afade=t=in:d=1,afade=t=out:st=$(python3 -c "print($dur-1.5)"):d=1.5" \
  -c:a aac -b:a 192k -shortest -movflags +faststart "$out"
ffmpeg -y -loglevel error -i "$out" -c:v libx264 -crf 23 -preset veryfast -c:a copy -movflags +faststart \
  "$B/vaporwave-endless-3d-how-i-built-it-small.mp4"
echo "Done: $out"
