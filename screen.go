package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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
