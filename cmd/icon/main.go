// Command icon renders the app icon: the game's ship over terrain with the VHS look.
// The defaults are the picture the app uses; the flags are for trying others.
//
//	go run ./cmd/icon -out ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	vaporwave "vaporwave-endless-3d"
)

func main() {
	o := vaporwave.IconOpts{}
	out := flag.String("out", "icon-1024.png", "PNG file to write")
	size := flag.Int("size", 1024, "width and height in pixels")
	seed := flag.Uint("seed", 46, "scene seed: picks the scenery (palms, gates, sun, city)")
	colors := flag.Uint("colors", 11, "take the colours from this scene seed (0: the scene's own)")
	flag.BoolVar(&o.Valley, "valley", true, "always fly through a valley with mountains either side")
	flag.IntVar(&o.Space, "space", -1, "space world index (-1: vaporwave scene)")
	x := flag.Float64("x", 0, "ship x")
	y := flag.Float64("y", 2, "ship height")
	vx := flag.Float64("vx", 3, "ship sideways speed (banks the ship)")
	vy := flag.Float64("vy", 7, "ship vertical speed (pitches the ship)")
	flag.Float64Var(&o.Dist, "dist", 300, "distance flown")
	flag.Float64Var(&o.Beat, "beat", 9.1, "music position in beats")
	flag.Float64Var(&o.Close, "close", 1.8, "moves the camera this much nearer the ship")
	camUp := flag.Float64("camup", 0.3, "raises the camera")
	look := flag.Float64("look", -0.05, "tilts the camera up (radians)")
	kick := flag.Float64("kick", 1, "drum hit 0..1: engine glow and trail length")
	glitch := flag.Float64("glitch", 0, "extra VHS tracking glitch 0..1")
	grain := flag.Float64("grain", 0.4, "film grain 0..1 (grain makes the PNG much bigger)")
	flag.IntVar(&o.VHS, "vhs", 2, "VHS effects level 0-2")
	flag.IntVar(&o.Bloom, "bloom", 100, "bloom percent")
	flag.Parse()
	o.Seed, o.Colors = uint32(*seed), uint32(*colors)
	o.X, o.Y, o.VX, o.VY, o.Glitch = float32(*x), float32(*y), float32(*vx), float32(*vy), float32(*glitch)
	o.CamUp, o.Look, o.Kick, o.Grain = float32(*camUp), float32(*look), float32(*kick), float32(*grain)

	pix := vaporwave.RenderIcon(*size, o)
	img := image.NewRGBA(image.Rect(0, 0, *size, *size))
	for i, p := range pix {
		img.SetRGBA(i%*size, i / *size, color.RGBA{uint8(p >> 16), uint8(p >> 8), uint8(p), 255})
	}
	f, err := os.Create(*out)
	if err == nil {
		err = png.Encode(f, img)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "icon:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
}
