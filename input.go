package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The pointer follows whichever of the mouse or a touch moved last.
var (
	mousePos   Vec2
	touchPos   Vec2
	usingTouch bool
	tapped     bool
)

func updateInput() {
	mx, my := ebiten.CursorPosition()
	if mouse := (Vec2{float64(mx), float64(my)}); mouse != mousePos {
		mousePos, usingTouch = mouse, false
	}
	tapped = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if tapped {
		usingTouch = false
	}

	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		tx, ty := ebiten.TouchPosition(ids[0])
		touchPos, usingTouch, tapped = Vec2{float64(tx), float64(ty)}, true, true
	}
}

func cursor() Vec2 {
	if usingTouch {
		return touchPos
	}
	return mousePos
}
