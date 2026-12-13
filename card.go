package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/uno/game"
)

// CardEntity is a card on screen. Its ID is game.NoCard while nobody here
// can see its face, like the deck or another player's hand.
type CardEntity struct {
	ID      game.CardID
	Angle   Trans1
	Flipped bool
	Pos     Trans2
}

func NewCardEntity(id game.CardID, x, y float64) *CardEntity {
	return &CardEntity{
		ID:    id,
		Pos:   NewTrans2(x, y, 0.15),
		Angle: Trans1{Rate: 0.15},
	}
}

func (c *CardEntity) Draw(screen *ebiten.Image) {
	w, h := c.Size()

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Rotate(c.Angle.Current)
	op.GeoM.Translate(c.Pos.Current.x+w/2, c.Pos.Current.y+h/2)

	if c.Flipped || c.ID == game.NoCard {
		screen.DrawImage(cardBackImg, op)
	} else {
		screen.DrawImage(cardFaces[c.ID], op)
	}
}

func (c *CardEntity) Size() (w, h float64) {
	b := cardBackImg.Bounds()
	return float64(b.Dx()), float64(b.Dy())
}

func (c *CardEntity) Update() {
	c.Angle.Update()
	c.Pos.Update()
}
