package main

import (
	_ "embed"
	"flag"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/matt0792/uno/room"
)

const (
	screenW, screenH = 640 * 2, 480 * 2
)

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
		offscreen: ebiten.NewImage(screenW, screenH),
		shader:    sh,
		crtAmount: 0.5,
	}
}

func (g *Game) Update() error {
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
	g.offscreen.Clear()
	g.s.Draw(g.offscreen)

	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = g.offscreen
	op.Uniforms = map[string]any{
		"Time":      float32(g.frames) / 60,
		"Intensity": float32(g.crtAmount),
	}
	screen.DrawRectShader(screenW, screenH, g.shader, op)

	if g.showCRTInfo {
		ebitenutil.DebugPrint(screen, fmt.Sprintf("CRT: %.2f", g.crtAmount))
	}
}

func (g *Game) Layout(_, _ int) (int, int) { return screenW, screenH }

func main() {
	LoadAssets()

	ebiten.SetWindowSize(screenW, screenH)
	// ebiten.SetWindowTitle("")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetScreenFilterEnabled(false)

	join := flag.String("join", "", "websocket URL of an online room; plays offline against bots without one")
	flag.Parse()

	var conn Conn = NewLocalConn(3)
	if *join != "" {
		conn = DialSocket(*join)
	}
	s := NewLobbyScene(conn, room.Lobby{})

	g := NewGame(s)

	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
}
