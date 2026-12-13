package main

import (
	_ "embed"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/matt0792/uno/room"
)

const (
	landscapeW, landscapeH = 1280, 960
	portraitW              = 720
)

// Set by Layout: a fixed landscape screen, or a narrower one for tall windows like phones.
var screenW, screenH float64 = landscapeW, landscapeH

//go:embed crt.kage
var crtKage []byte

type Game struct {
	s Scene

	offscreen *ebiten.Image
	shader    *ebiten.Shader
	frames    int

	crtAmount   float64
	showCRTInfo bool
}

func NewGame(s Scene) *Game {
	sh, err := ebiten.NewShader(crtKage)
	if err != nil {
		panic(err)
	}
	return &Game{
		s:         s,
		offscreen: ebiten.NewImage(landscapeW, landscapeH),
		shader:    sh,
		crtAmount: 0.5,
	}
}

func (g *Game) Update() error {
	updateInput()
	g.frames++

	if inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft) {
		g.crtAmount -= 0.05
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBracketRight) {
		g.crtAmount += 0.05
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackslash) {
		g.showCRTInfo = !g.showCRTInfo
	}
	g.crtAmount = max(0, min(1, g.crtAmount))

	next, err := g.s.Update()
	if err != nil {
		return err
	}
	if next != nil {
		g.s = next
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.offscreen.Bounds() != screen.Bounds() {
		g.offscreen.Deallocate()
		g.offscreen = ebiten.NewImage(screen.Bounds().Dx(), screen.Bounds().Dy())
	}
	g.offscreen.Clear()
	g.s.Draw(g.offscreen)

	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = g.offscreen
	op.Uniforms = map[string]any{
		"Time":      float32(g.frames) / 60,
		"Intensity": float32(g.crtAmount),
	}
	screen.DrawRectShader(screen.Bounds().Dx(), screen.Bounds().Dy(), g.shader, op)

	if g.showCRTInfo {
		ebitenutil.DebugPrint(screen, fmt.Sprintf("CRT: %.2f", g.crtAmount))
	}
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	w, h := landscapeW, landscapeH
	if outsideH*2 > outsideW*3 {
		w, h = portraitW, min(max(portraitW*outsideH/outsideW, 1200), 1600)
	}
	screenW, screenH = float64(w), float64(h)
	return w, h
}

func main() {
	LoadAssets()

	ebiten.SetWindowSize(landscapeW, landscapeH)
	// ebiten.SetWindowTitle("")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetScreenFilterEnabled(false)

	var conn Conn = NewLocalConn(3)
	if url := joinURL(); url != "" {
		conn = DialSocket(url)
	}
	s := NewLobbyScene(conn, room.Lobby{})

	g := NewGame(s)

	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
}
