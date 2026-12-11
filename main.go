package main

import (
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenW, screenH = 640 * 2, 480 * 2
)

type Scene interface {
	Update() (next Scene, err error)
	Draw(screen *ebiten.Image)
}

type Game struct {
	s Scene
}

func NewGame(s Scene) *Game {
	return &Game{s}
}

func (g *Game) Update() error {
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
	g.s.Draw(screen)
}

func (g *Game) Layout(_, _ int) (int, int) { return screenW, screenH }

func main() {
	readAssets()
	os.Exit(0)

	ebiten.SetWindowSize(1280, 960)
	// ebiten.SetWindowTitle("")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetScreenFilterEnabled(false)

	g := NewGame(nil)

	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
}
