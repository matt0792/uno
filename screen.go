package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Clickable struct {
	X, Y, W, H float64
	Hovered    bool
	OnClick    func() // optional
}

func (c *Clickable) Contains(x, y float64) bool {
	return x >= c.X && x < c.X+c.W && y >= c.Y && y < c.Y+c.H
}

type ScreenController struct {
	items []*Clickable
}

func (sc *ScreenController) Add(c *Clickable) {
	sc.items = append(sc.items, c)
}

func (sc *ScreenController) Update() {
	mx, my := ebiten.CursorPosition()

	var hit *Clickable
	for i := len(sc.items) - 1; i >= 0; i-- {
		sc.items[i].Hovered = false
		if hit == nil && sc.items[i].Contains(float64(mx), float64(my)) {
			hit = sc.items[i]
			hit.Hovered = true
		}
	}

	if hit != nil && hit.OnClick != nil && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		hit.OnClick()
	}
}

type Button struct {
	Clickable
	Label string
}

func (b *Button) Draw(screen *ebiten.Image) {
	fill := color.RGBA{0x30, 0x30, 0x48, 0xff}
	if b.Hovered {
		fill = color.RGBA{0x50, 0x50, 0x78, 0xff}
	}
	vector.FillRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), fill, false)
	drawText(screen, b.Label, b.X+b.W/2, b.Y+b.H/2, 28, text.AlignCenter)
}
