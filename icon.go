//go:build !ios

package vaporwave

// IconOpts chooses the picture RenderIcon draws.
type IconOpts struct {
	Seed   uint32  // scene seed
	Space  int     // -1: vaporwave scene; otherwise a space world index
	Colors uint32  // take the colours from this scene seed instead (0: the scene's own)
	Valley bool    // always fly through a valley with mountains either side
	X, Y   float32 // ship position (sideways, height)
	VX, VY float32 // ship motion: banks and pitches the ship
	Dist   float64 // distance flown
	Beat   float64 // music position (drives the beat-synced motion)
	Close  float64 // moves the camera this much nearer the ship
	CamUp  float32 // raises the camera
	Look   float32 // tilts the camera up (radians)
	Kick   float32 // drum hit 0..1: engine glow and trail length
	Glitch float32 // extra VHS tracking glitch, 0..1
	Grain  float32 // film grain 0..1 (grain makes the PNG much bigger)
	VHS    int     // VHS effects level 0-2
	Bloom  int     // bloom percent
}

// RenderIcon draws the game's ship flying over the scene's terrain with the
// VHS effects, as a size x size picture (0x00RRGGBB per pixel). The app icon
// is made from it by cmd/icon.
func RenderIcon(size int, o IconOpts) []uint32 {
	g := NewGame(NewEngine(), o.Seed, -1, 0)
	if o.Space >= 0 {
		g.setScene(NewSpaceScene(o.Seed+100, o.Space))
	}
	if o.Valley {
		g.Sc.FloorType = FloorValley
	}
	if o.Colors != 0 {
		g.Sc.P = NewScene(o.Colors).P
		g.Sc.setTerrCols()
	}
	g.X, g.Y, g.VX, g.VY, g.Dist = o.X, o.Y, o.VX, o.VY, o.Dist
	g.T, g.SceneStart = 60, 0
	fr := g.MakeFrame(o.Beat, 5, 77)
	fr.CamZ += o.Close
	fr.H += o.CamUp
	fr.Pitch_ += o.Look
	fr.Kick = o.Kick
	fr.Glitch = max(fr.Glitch, o.Glitch)
	st := DefaultSettings()
	st.VHS, st.Bloom = o.VHS, o.Bloom
	fx := st.FX()
	fx.Grain *= o.Grain
	rd := &Rd{FX: &fx}
	pix := make([]uint32, size*size)
	rd.Render(g.Sc, &fr, size, size, pix)
	return pix
}
