// Command vidclip renders the footage for the showcase video: one MP4 per
// section with its text layers composited, plus one WAV for the whole film.
// The music engine is the app's own; frames are placed at the beat being heard.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"

	vaporwave "vaporwave-endless-3d"
)

type Layer struct {
	Png string  `json:"png"`
	T   float64 `json:"t"`   // fade-in time within the section
	Out float64 `json:"out"` // fade-out time (0: at the end of the section)
}
type Section struct {
	Dur   float64         `json:"dur"`
	Seed  uint32          `json:"seed"`
	Space int             `json:"space"`
	Song  json.RawMessage `json:"song"`
	Yaw   float64         `json:"yaw"`
	Game  *struct {
		Seed  uint32  `json:"seed"`
		Style int     `json:"style"`
		Warm  float64 `json:"warm"` // seconds of play simulated before filming starts
	} `json:"game"`
	Layers []Layer `json:"layers"`
}

const W, H, FPS = 1920, 1080, 30

func main() {
	var spec struct{ Sections []Section }
	b, _ := os.ReadFile(os.Args[1])
	json.Unmarshal(b, &spec)
	out := os.Args[2]
	only := -1
	if len(os.Args) > 3 {
		only, _ = strconv.Atoi(os.Args[3])
	}

	e := vaporwave.NewEngine()
	st := vaporwave.DefaultSettings()
	e.SetMix(st.Mix())
	fx := st.FX()
	rd := &vaporwave.Rd{FX: &fx}
	pix := make([]uint32, W*H)
	rgb := make([]byte, W*H*3)
	var audio []int16
	var song *vaporwave.Song
	spf := vaporwave.SR / FPS
	frameNo := 0
	prevGame := false

	for si, s := range spec.Sections {
		var sc *vaporwave.Scene
		var g *vaporwave.Game
		var ge *vaporwave.Engine
		if s.Game != nil {
			ge = vaporwave.NewEngine()
			ge.SetMix(st.Mix())
			g = vaporwave.NewGame(ge, s.Game.Seed, s.Game.Style, 0)
			for t := 0.0; t < s.Game.Warm; t += 1.0 / 60 {
				ge.Fill(make([]int16, 2*735))
				g.Update(1.0/60, autopilot(g))
			}
			fadeOut(audio)
		} else if s.Space >= 0 {
			sc = vaporwave.NewSpaceScene(s.Seed+100, s.Space)
		} else {
			sc = vaporwave.NewScene(s.Seed)
		}
		if g == nil && string(s.Song) != `"keep"` {
			var o struct {
				Seed  uint32
				Style int
			}
			json.Unmarshal(s.Song, &o)
			song = vaporwave.NewSongOpts(o.Seed, vaporwave.SongOpts{Style: o.Style, Drums: 2, Tempo: 1, Mood: 0, Melody: 2})
			e.NewSong(song)
		}
		if sc != nil {
			sc.Song = song
		}
		gameStart := len(audio)
		n := int(math.Round(s.Dur * FPS))

		var ff *exec.Cmd
		var pipe interface {
			Write([]byte) (int, error)
			Close() error
		}
		render := only < 0 || only == si
		if render {
			args := []string{"-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", fmt.Sprintf("%dx%d", W, H), "-r", strconv.Itoa(FPS), "-i", "-"}
			filt := ""
			prev := "0:v"
			for li, l := range s.Layers {
				args = append(args, "-i", l.Png)
				fo := s.Dur - 0.6
				if l.Out > 0 {
					fo = l.Out
				}
				fin := ""
				if l.T > 0 || si > 0 {
					fin = fmt.Sprintf("fade=in:st=%.2f:d=0.5:alpha=1,", l.T)
				}
				if si == len(spec.Sections)-1 {
					fo = s.Dur // the last section's text stays to the end
				}
				filt += fmt.Sprintf("[%d:v]format=rgba,loop=-1:1,trim=duration=%.3f,setpts=N/%d/TB,%sfade=out:st=%.2f:d=0.5:alpha=1[l%d];[%s][l%d]overlay=format=auto[v%d];",
					li+1, s.Dur, FPS, fin, fo, li, prev, li, li)
				prev = fmt.Sprintf("v%d", li)
			}
			// a short dip to black at section boundaries
			filt += fmt.Sprintf("[%s]fade=in:st=0:d=0.25,fade=out:st=%.2f:d=0.25", prev, s.Dur-0.25)
			if si == 0 {
				filt = filt[:len(filt)-len(fmt.Sprintf("[%s]fade=in:st=0:d=0.25,fade=out:st=%.2f:d=0.25", prev, s.Dur-0.25))] +
					fmt.Sprintf("[%s]fade=in:st=0:d=1.0,fade=out:st=%.2f:d=0.25", prev, s.Dur-0.25)
			}
			if si == len(spec.Sections)-1 {
				filt = filt[:len(filt)-len(fmt.Sprintf("[%s]fade=in:st=0:d=0.25,fade=out:st=%.2f:d=0.25", prev, s.Dur-0.25))] +
					fmt.Sprintf("[%s]fade=in:st=0:d=0.25,fade=out:st=%.2f:d=1.2", prev, s.Dur-1.2)
			}
			filt += ",format=yuv420p[out]"
			tmp := fmt.Sprintf("%s/s%02d.tmp.mp4", out, si)
			args = append(args, "-filter_complex", filt, "-map", "[out]", "-c:v", "libx264", "-crf", "18", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-r", strconv.Itoa(FPS), tmp)
			ff = exec.Command("ffmpeg", args...)
			ff.Stderr = os.Stderr
			p, _ := ff.StdinPipe()
			pipe = p
			if err := ff.Start(); err != nil {
				panic(err)
			}
		}

		var pl *vaporwave.Player
		if sc != nil {
			pl = &vaporwave.Player{H: sc.CamH}
		}
		for k := 0; k < n; k++ {
			if g != nil {
				for sub := 0; sub < 2; sub++ {
					buf := make([]int16, spf)
					ge.Fill(buf)
					audio = append(audio, buf...)
					g.Update(1.0/60, autopilot(g))
				}
				if !render {
					frameNo++
					continue
				}
				fr := g.MakeFrame(ge.BeatAt(float64(ge.OutTotal())-1), g.T, uint32(frameNo))
				rd.Render(g.Sc, &fr, W, H, pix)
				for j, p := range pix {
					rgb[3*j], rgb[3*j+1], rgb[3*j+2] = byte(p>>16), byte(p>>8), byte(p)
				}
				pipe.Write(rgb)
				frameNo++
				continue
			}
			buf := make([]int16, spf*2)
			e.Fill(buf)
			audio = append(audio, buf...)
			if !render {
				frameNo++
				continue
			}
			t := float64(k) / FPS
			beat := e.BeatAt(float64(frameNo*spf) + 0.5*float64(spf))
			pl.Yaw = float32(s.Yaw * math.Sin(t*0.45+float64(si)))
			pl.Pitch = float32(0.03 * math.Sin(t*0.3))
			age := t
			if si == 0 {
				age = 5 // no glitch on the very first frames
			}
			fr := vaporwave.MakeFrame(sc, pl, beat, t+float64(si)*10, age, uint32(frameNo))
			rd.Render(sc, &fr, W, H, pix)
			for j, p := range pix {
				rgb[3*j], rgb[3*j+1], rgb[3*j+2] = byte(p>>16), byte(p>>8), byte(p)
			}
			pipe.Write(rgb)
			frameNo++
		}
		if g != nil {
			fadeIn(audio[gameStart:])
			fadeOut(audio)
		} else if prevGame {
			fadeIn(audio[gameStart:])
		}
		prevGame = g != nil
		if render {
			pipe.Close()
			if err := ff.Wait(); err != nil {
				panic(err)
			}
			os.Rename(fmt.Sprintf("%s/s%02d.tmp.mp4", out, si), fmt.Sprintf("%s/s%02d.mp4", out, si))
			fmt.Println("section", si, "done")
		}
	}
	wf, _ := os.Create(out + "/music.wav")
	hdr := make([]byte, 44)
	copy(hdr, "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:], uint32(36+len(audio)*2))
	copy(hdr[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(hdr[16:], 16)
	binary.LittleEndian.PutUint16(hdr[20:], 1)
	binary.LittleEndian.PutUint16(hdr[22:], 2)
	binary.LittleEndian.PutUint32(hdr[24:], vaporwave.SR)
	binary.LittleEndian.PutUint32(hdr[28:], vaporwave.SR*4)
	binary.LittleEndian.PutUint16(hdr[32:], 4)
	binary.LittleEndian.PutUint16(hdr[34:], 16)
	copy(hdr[36:], "data")
	binary.LittleEndian.PutUint32(hdr[40:], uint32(len(audio)*2))
	wf.Write(hdr)
	binary.Write(wf, binary.LittleEndian, audio)
	wf.Close()
}

// autopilot steers the ship toward the next ring, as the test harness does.
func autopilot(g *vaporwave.Game) vaporwave.GameInput {
	in := vaporwave.GameInput{}
	for i := range g.Rings {
		r := &g.Rings[i]
		if r.State == 0 && r.Z > g.ShipZ() {
			in.DX = clampf((r.X-g.X)*0.5, -1, 1)
			in.DY = clampf((r.Y-g.Y)*0.5, -1, 1)
			break
		}
	}
	return in
}

func clampf(x, lo, hi float32) float32 { return max(lo, min(hi, x)) }

const edge = vaporwave.SR / 8 // 125 ms ramps where the game's audio starts and stops

func fadeOut(a []int16) {
	n := min(len(a)/2, edge)
	for i := 0; i < n; i++ {
		k := float64(i) / float64(n)
		j := len(a) - 2*(i+1)
		a[j] = int16(float64(a[j]) * k)
		a[j+1] = int16(float64(a[j+1]) * k)
	}
}

func fadeIn(a []int16) {
	n := min(len(a)/2, edge)
	for i := 0; i < n; i++ {
		k := float64(i) / float64(n)
		a[2*i] = int16(float64(a[2*i]) * k)
		a[2*i+1] = int16(float64(a[2*i+1]) * k)
	}
}
