"""Turns the PNG frames from cmd/readmeclip into the looping clip for the README.

    go run ./cmd/readmeclip -out frames
    python3 cmd/readmeclip/make-clip.py frames docs/screenshots/clip.webp

Needs Pillow. The clip is an animated WebP, not a GIF: the app's film grain made
the GIF 12 to 24 MB, against 4 MB for the WebP.
"""
import glob
import sys

from PIL import Image

src, dest = sys.argv[1], sys.argv[2]
fps = float(sys.argv[3]) if len(sys.argv) > 3 else 15
files = sorted(glob.glob(src + "/frame-*.png"))
frames = [Image.open(f).convert("RGB") for f in files]
frames[0].save(dest, save_all=True, append_images=frames[1:], duration=round(1000 / fps), loop=0, quality=55, method=6)
print(len(frames), "frames ->", dest)
