// Command readmeclip renders the short looping clip for the README: a few
// scenes of the app, drawn by the app's own CPU renderer, written as numbered
// PNG frames (frame-0000.png, ...). make-clip.py turns them into the GIF.
//
//	go run ./cmd/readmeclip -out frames
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"

	vaporwave "vaporwave-endless-3d"
)

type shot struct {
	seed  uint32
	space int // -1: a vaporwave scene; 0 or more: a space destination
	song  uint32
	style int
	yaw   float64
}

func main() {
	out := flag.String("out", "frames", "folder for the PNG frames")
	w := flag.Int("w", 640, "frame width")
	h := flag.Int("h", 360, "frame height")
	fps := flag.Int("fps", 15, "frames per second")
	secs := flag.Float64("secs", 3, "seconds per scene")
	flag.Parse()
	os.MkdirAll(*out, 0o755)

	shots := []shot{
		{seed: 0x873EA447, space: -1, song: 3, style: 0, yaw: 0.25},
		{seed: 11, space: -1, song: 7, style: 0, yaw: 0.3},
		{seed: 46, space: -1, song: 12, style: 0, yaw: 0.25},
		{seed: 5, space: 3, song: 21, style: 0, yaw: 0.2},
	}

	e := vaporwave.NewEngine()
	st := vaporwave.DefaultSettings()
	e.SetMix(st.Mix())
	fx := st.FX()
	rd := &vaporwave.Rd{FX: &fx}
	pix := make([]uint32, *w**h)
	img := image.NewRGBA(image.Rect(0, 0, *w, *h))
	spf := vaporwave.SR / *fps
	n := int(math.Round(*secs * float64(*fps)))
	frameNo := 0

	for si, s := range shots {
		var sc *vaporwave.Scene
		if s.space >= 0 {
			sc = vaporwave.NewSpaceScene(s.seed+100, s.space)
		} else {
			sc = vaporwave.NewScene(s.seed)
		}
		song := vaporwave.NewSongOpts(s.song, vaporwave.SongOpts{Style: s.style, Drums: 2, Tempo: 1, Mood: 0, Melody: 2})
		e.NewSong(song)
		sc.Song = song
		pl := &vaporwave.Player{H: sc.CamH}
		for k := 0; k < n; k++ {
			buf := make([]int16, spf*2)
			e.Fill(buf)
			t := float64(k) / float64(*fps)
			beat := e.BeatAt(float64(frameNo*spf) + 0.5*float64(spf))
			pl.Yaw = float32(s.yaw * math.Sin(t*0.9+float64(si)))
			pl.Pitch = float32(0.03 * math.Sin(t*0.6))
			fr := vaporwave.MakeFrame(sc, pl, beat, t+float64(si)*10, t, uint32(frameNo))
			rd.Render(sc, &fr, *w, *h, pix)
			for j, p := range pix {
				img.Pix[4*j], img.Pix[4*j+1], img.Pix[4*j+2], img.Pix[4*j+3] = byte(p>>16), byte(p>>8), byte(p), 255
			}
			f, err := os.Create(filepath.Join(*out, fmt.Sprintf("frame-%04d.png", frameNo)))
			if err != nil {
				panic(err)
			}
			png.Encode(f, img)
			f.Close()
			frameNo++
		}
	}
	fmt.Println(frameNo, "frames in", *out)
}
