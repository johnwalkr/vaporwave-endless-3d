"""Draws the video's text overlay layers (transparent PNGs, 1920x1080) and
writes build/spec.json, which cmd/vidclip reads. Run by make-video.sh."""
import json, os
from PIL import Image, ImageDraw, ImageFont, ImageFilter

W, H = 1920, 1080
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
BUILD = os.path.join(HERE, "build")
OUT = os.path.join(BUILD, "layers")
os.makedirs(OUT, exist_ok=True)
FD = os.path.join(BUILD, "fonts") + "/"
def F(name, size): return ImageFont.truetype(FD + name, size)
BOLD = lambda s: F("InterDisplay-Bold.otf", s)
SEMI = lambda s: F("Inter-SemiBold.otf", s)
REG = lambda s: F("Inter-Regular.otf", s)
MED = lambda s: F("Inter-Medium.otf", s)

CYAN = (110, 245, 255, 255)
PINK = (255, 110, 210, 255)
WHITE = (255, 255, 255, 255)
SOFT = (225, 225, 240, 255)
DIM = (185, 185, 205, 255)

def new(): return Image.new("RGBA", (W, H), (0, 0, 0, 0))

def text(img, xy, s, font, fill=WHITE, shadow=True, spacing=0, anchor="la"):
    if shadow:
        sh = new()
        d = ImageDraw.Draw(sh)
        d.text((xy[0], xy[1] + 3), s, font=font, fill=(0, 0, 0, 200), anchor=anchor)
        sh = sh.filter(ImageFilter.GaussianBlur(6))
        img.alpha_composite(sh)
    ImageDraw.Draw(img).text(xy, s, font=font, fill=fill, anchor=anchor)

def spaced(s, n=1): return (" " * n).join(s)

def save(img, name):
    p = f"{OUT}/{name}.png"
    img.save(p)
    return p

def shade(alpha=150, grad=False):
    """Darkening panel over the footage."""
    img = new()
    if grad:  # bottom gradient for lower thirds
        g = Image.new("L", (1, H))
        for y in range(H):
            t = max(0, (y - H * 0.45) / (H * 0.55))
            g.putpixel((0, y), int(alpha * t ** 1.3))
        img.putalpha(g.resize((W, H)))
        return img
    img.paste((8, 4, 24, alpha), (0, 0, W, H))
    return img

def lower_third(label, title, body, name):
    a = shade(220, grad=True)
    b = new()
    text(b, (120, 790), label, SEMI(26), CYAN)
    text(b, (120, 830), title, BOLD(68))
    c = new()
    y = 925
    for line in body:
        text(c, (120, y), line, REG(36), SOFT)
        y += 50
    return [(save(a, name + "_a"), 0.0), (save(b, name + "_b"), 0.3), (save(c, name + "_c"), 0.9)]

def box(d, x, y, w, h, title, sub, col):
    d.rounded_rectangle((x, y, x + w, y + h), 18, fill=(15, 8, 40, 215), outline=col, width=3)
    d.text((x + w / 2, y + 46), title, font=SEMI(38), fill=WHITE, anchor="mm")
    d.text((x + w / 2, y + 96), sub, font=REG(28), fill=DIM, anchor="mm")

# ---- Facts shown in the video. Update these when the code changes (see VIDEO-BRIEF.md). ----
GO_LINES = "~7,600"          # Go lines in the shared core
SWIFT_LINES = "~550"         # Swift lines in ios/App
APP_NO_ICON = 1_146_734      # bytes, IPA from scripts/mac-build.sh before the icon was added
APP_WITH_ICON = 5_557_958    # bytes, IPA with the icon
ICON_PNG = 1_324_921         # bytes, ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png
WINDOWS_EXE = 2_659_328      # bytes, main branch (285f4df) as built by CI with the command (go build -ldflags="-s -w -H windowsgui")
ICON_CANDIDATES = 24         # icons rendered for me to choose from
def mb(b): return f"{b / 1e6:.1f} MB"

sections = []
def sec(dur, scene, song, layers, yaw=0.12, game=None):
    """layers: (png, fade-in time) or (png, fade-in time, fade-out time)."""
    d = dict(dur=dur, seed=scene[0], space=scene[1], song=song, yaw=yaw,
             layers=[dict(png=l[0], t=l[1], out=(l[2] if len(l) > 2 else 0)) for l in layers])
    if game: d["game"] = game
    sections.append(d)

# A — title
a1 = shade(90)
t = new()
text(t, (W / 2, 420), spaced("VAPORWAVE ENDLESS 3D"), BOLD(96), WHITE, anchor="mm")
s = new()
text(s, (W / 2, 545), "An iPhone app I built by directing an AI coding agent", MED(44), SOFT, anchor="mm")
s2 = new()
text(s2, (W / 2, 620), "Also on Windows, and as a Meta Quest VR page (not yet tried on a headset)", REG(32), CYAN, anchor="mm")
sec(7, (45, -1), dict(seed=45, style=7), [(save(a1, "A_a"), 0), (save(t, "A_t"), 0.4), (save(s, "A_s"), 1.4), (save(s2, "A_s2"), 2.4)], yaw=0.08)

# B, C, D — what it does
sec(7, (41, -1), "keep", lower_third("WHAT IT DOES", "Endless scenes, every one generated",
    ["No images, no sound files: every pixel and every note is made in code while it runs."], "B"))
sec(7, (44, -1), dict(seed=44, style=1), lower_third("THE MUSIC", "8 music styles, synthesized live",
    ["Vaporwave, smooth jazz, metal, lo-fi hip hop and more.", "The camera moves on the beat you are actually hearing."], "C"))
sec(7, (2, 2), dict(seed=102, style=0), lower_third("TWO MODES", "Neon valleys and deep space",
    ["Tap for a new world and a new song. Drag to look around."], "D"), yaw=0.05)

# K — Windows game mode, filmed from the game itself (autopilot), then ideas for next
k = lower_third("WINDOWS VERSION: GAME MODE", "Fly through the rings until the music hits 250 BPM",
    ["Every ring changes the world and the song, and the tempo keeps climbing.",
     "At 250 BPM everything explodes, then you play notes into the music."], "K")
k = [(p, t, 6.2) for p, t in k]
k1 = new(); d = ImageDraw.Draw(k1)
d.rounded_rectangle((980, 560, 1820, 960), 18, fill=(15, 8, 40, 225), outline=PINK, width=3)
text(k1, (1020, 590), "WHERE IT COULD GO NEXT", SEMI(26), PINK, shadow=False)
for i, l in enumerate(["Game mode on iPhone: steer by touch or tilt", "Fly it in VR on Meta Quest",
                       "Share the song you made in create mode", "Online high scores"]):
    d.ellipse((1020, 660 + i * 70, 1034, 674 + i * 70), fill=CYAN)
    text(k1, (1055, 648 + i * 70), l, REG(32), SOFT, shadow=False)
sec(12, (0, -1), "keep", k + [(save(k1, "K_next"), 6.6)], game=dict(seed=46, style=7, warm=45))

# E — architecture
e0 = shade(175)
e1 = new(); text(e1, (120, 110), "HOW IT IS BUILT", SEMI(28), CYAN); text(e1, (120, 150), "One core, three platforms", BOLD(72))
e2 = new(); d = ImageDraw.Draw(e2)
box(d, 610, 290, 700, 140, "Shared core in Go", f"scenes · music synth · camera · {GO_LINES} lines", PINK)
e3 = new(); d = ImageDraw.Draw(e3)
for x in (410, 960, 1510):
    d.line((960, 430, x, 520), fill=(255, 255, 255, 140), width=3)
box(d, 150, 520, 520, 140, "Windows", "OpenGL renderer", CYAN)
box(d, 700, 520, 520, 140, "iPhone", f"Swift + Metal · {SWIFT_LINES} lines", CYAN)
box(d, 1250, 520, 520, 140, "Meta Quest", "WebAssembly + WebXR", CYAN)
notes = [
    "Metal shaders are generated from the OpenGL ones, and a test fails if they ever drift apart.",
    "The audio is the clock: every frame, the camera is placed at the beat that is being heard.",
    f"No images or sound files are bundled: the iPhone app itself is just {mb(APP_NO_ICON)}.",
]
nl = []
for i, n in enumerate(notes):
    im = new(); d = ImageDraw.Draw(im)
    d.ellipse((150, 760 + i * 70, 166, 776 + i * 70), fill=PINK)
    text(im, (190, 750 + i * 70), n, REG(34), SOFT)
    nl.append((save(im, f"E_n{i}"), 4.5 + i * 2.2))
sec(14, (43, -1), dict(seed=43, style=6), [(save(e0, "E_0"), 0), (save(e1, "E_1"), 0.3), (save(e2, "E_2"), 1.2), (save(e3, "E_3"), 2.4)] + nl)

# F — timeline
f0 = shade(175)
f1 = new(); text(f1, (120, 110), "TIMELINE", SEMI(28), CYAN); text(f1, (120, 150), "22 days, three platforms", BOLD(72))
rows = [
    ("16 Nov", "Windows program, automatic builds on GitHub, a game mode,", "and the native iPhone app: all on the first day"),
    ("23 Nov", "Meta Quest version for the headset's browser (WebXR),", "built and checked in a desktop browser, not yet on a headset"),
    ("29 Nov", "Head-look controls to try VR ideas on a normal screen", None),
    ("2 Dec", "One-command build and install from my Mac to my iPhone,", "and an app icon drawn by the app's own renderer"),
    ("7-8 Dec", "One README for all three versions: requirements, block diagram,", "how each is tested, real screenshots and a looping clip"),
]
fl = []
y = 330
for i, (dt, l1, l2) in enumerate(rows):
    im = new(); d = ImageDraw.Draw(im)
    d.ellipse((150, y + 14, 178, y + 42), fill=PINK if i in (0, 4) else CYAN)
    if i < len(rows) - 1:
        d.line((164, y + 44, 164, y + 119), fill=(255, 255, 255, 110), width=3)
    text(im, (215, y), dt, SEMI(40), WHITE)
    text(im, (420, y + 2), l1, REG(36), SOFT)
    if l2: text(im, (420, y + 52), l2, REG(36), SOFT)
    fl.append((save(im, f"F_r{i}"), 1.2 + i * 2.0))
    y += 125
sec(12, (42, -1), "keep", [(save(f0, "F_0"), 0), (save(f1, "F_1"), 0.3)] + fl)

# G — working with AI
g0 = shade(185)
g1 = new(); text(g1, (120, 110), "HOW I WORK WITH AI", SEMI(28), CYAN); text(g1, (120, 150), "I direct. The agent writes the code.", BOLD(72))
g2 = new(); d = ImageDraw.Draw(g2)
d.rounded_rectangle((120, 290, 930, 530), 18, fill=(15, 8, 40, 215), outline=PINK, width=3)
text(g2, (155, 315), "Me", SEMI(40), PINK, shadow=False)
for i, l in enumerate(["Decide what to build and set the rules", "Test on my real iPhone, PC and Mac", "Make the calls: design, trade-offs, icon"]):
    text(g2, (155, 380 + i * 44), l, REG(32), SOFT, shadow=False)
g3 = new(); d = ImageDraw.Draw(g3)
d.rounded_rectangle((990, 290, 1800, 530), 18, fill=(15, 8, 40, 215), outline=CYAN, width=3)
text(g3, (1025, 315), "Claude Code (AI agent)", SEMI(40), CYAN, shadow=False)
for i, l in enumerate(["Writes the Go, Swift, Metal and JavaScript", "Writes and runs the tests", "Commits, documents, explains"]):
    text(g3, (1025, 380 + i * 44), l, REG(32), SOFT, shadow=False)
gnotes = [
    "Checks I can trust: GPU and CPU renderers compared, shaders kept in sync, every push built by CI",
    "Every session logged: what I asked, what was done, and what was not checked yet",
    "Claims measured, not guessed: e.g. the app size, re-measured after the icon was added",
]
gl = []
for i, n in enumerate(gnotes):
    im = new(); d = ImageDraw.Draw(im)
    d.ellipse((150, 590 + i * 75, 166, 606 + i * 75), fill=CYAN)
    text(im, (190, 580 + i * 75), n, REG(34), SOFT)
    gl.append((save(im, f"G_n{i}"), 5.0 + i * 2.2))
g4 = new(); text(g4, (120, 845), "AI usage for the whole project: ~45 million tokens, about €27 at API list prices (estimate)", REG(28), DIM)
sec(15, (1, 1), "keep", [(save(g0, "G_0"), 0), (save(g1, "G_1"), 0.3), (save(g2, "G_2"), 1.3), (save(g3, "G_3"), 2.6)] + gl + [(save(g4, "G_4"), 12.0)], yaw=0.05)

# H — icon
h0 = shade(150)
icon = Image.open(os.path.join(ROOT, "ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png")).convert("RGBA").resize((420, 420), Image.LANCZOS)
m = Image.new("L", (420, 420), 0); ImageDraw.Draw(m).rounded_rectangle((0, 0, 419, 419), 92, fill=255)
icon.putalpha(m)
h1 = new()
sh = new(); ImageDraw.Draw(sh).rounded_rectangle((200, 340, 620, 760), 92, fill=(0, 0, 0, 180)); sh = sh.filter(ImageFilter.GaussianBlur(24))
h1.alpha_composite(sh); h1.alpha_composite(icon, (200, 330))
h2 = new()
text(h2, (720, 380), "THE ICON", SEMI(28), CYAN)
text(h2, (720, 420), "Drawn by the app itself", BOLD(72))
h3 = new()
for i, l in enumerate(["It is a real frame from the game's renderer: the ship,", "a neon valley, palm trees and VHS grain.", f"I picked it from {ICON_CANDIDATES} rendered candidates."]):
    text(h3, (720, 530 + i * 52), l, REG(38), SOFT)
sec(8, (40, -1), dict(seed=40, style=7), [(save(h0, "H_0"), 0), (save(h1, "H_1"), 0.3), (save(h2, "H_2"), 0.8), (save(h3, "H_3"), 1.6)])

# S — the sizes, with the icon bigger than the app
s0 = shade(185)
s1 = new(); text(s1, (120, 110), "THE SIZE", SEMI(28), CYAN); text(s1, (120, 150), "The app is smaller than its own icon", BOLD(72))
rows = [
    ("iPhone app, without the icon", APP_NO_ICON, CYAN, None),
    ("Its icon, as one PNG file", ICON_PNG, PINK, "bigger than the whole app!"),
    ("iPhone app with the icon", APP_WITH_ICON, PINK, f"{APP_WITH_ICON / APP_NO_ICON:.1f}× the app alone"),
    ("Windows exe, game mode included", WINDOWS_EXE, CYAN, None),
]
top = max(r[1] for r in rows)
sl = []
for i, (label, b, col, tag) in enumerate(rows):
    im = new(); d = ImageDraw.Draw(im)
    y = 320 + i * 140
    text(im, (120, y), label, MED(34), SOFT)
    w = int(1150 * b / top)
    d.rounded_rectangle((120, y + 52, 120 + w, y + 104), 10, fill=col)
    text(im, (140 + w, y + 46), mb(b), BOLD(52), WHITE)
    if tag:
        tw = d.textlength(mb(b), font=BOLD(52))
        text(im, (170 + w + tw, y + 58), tag, SEMI(34), col)
    sl.append((save(im, f"S_r{i}"), 1.0 + i * 1.7))
s2 = new(); text(s2, (120, 900), "Measured: the iPhone app files from my Mac build script, and the Windows exe built with the same command as CI.", REG(28), DIM)
sec(11, (41, -1), dict(seed=48, style=4), [(save(s0, "S_0"), 0), (save(s1, "S_1"), 0.3)] + sl + [(save(s2, "S_2"), 8.0)])

# I — outro
i0 = shade(110)
i1 = new(); text(i1, (W / 2, 430), spaced("VAPORWAVE ENDLESS 3D"), BOLD(84), WHITE, anchor="mm")
i2 = new(); text(i2, (W / 2, 530), "github.com/johnwalkr/vaporwave-endless-3d", MED(44), CYAN, anchor="mm")
i3 = new(); text(i3, (W / 2, 610), "Built with Claude Code. Directed, tested and shipped by me.", REG(36), SOFT, anchor="mm")
sec(7, (47, -1), "keep", [(save(i0, "I_0"), 0), (save(i1, "I_1"), 0.3), (save(i2, "I_2"), 1.0), (save(i3, "I_3"), 1.8)], yaw=0.08)

json.dump(dict(sections=sections), open(os.path.join(BUILD, "spec.json"), "w"), indent=1)
print("total", sum(s["dur"] for s in sections), "s")
