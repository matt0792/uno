package main

import "github.com/hajimehoshi/ebiten/v2"

type Scene interface {
	Update() (next Scene, err error)
	Draw(screen *ebiten.Image)
}
