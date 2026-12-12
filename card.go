package main

import "github.com/hajimehoshi/ebiten/v2"

type CardColor string

const (
	CardColorGreen  CardColor = "green"
	CardColorPurple CardColor = "purple"
	CardColorRed    CardColor = "red"
	CardColorYellow CardColor = "yellow"
	CardColorNone   CardColor = "none"
)

var CardColors = []CardColor{
	CardColorGreen,
	CardColorPurple,
	CardColorRed,
	CardColorYellow,
}

type CardType int

const (
	CardTypeNumber CardType = iota
	CardTypeDraw
	CardTypeEmpty
	CardTypeReverse
	CardTypeSkip
	CardTypeMisc
)

type Card struct {
	Img      *ebiten.Image
	Color    CardColor
	CardType CardType
	Number   int // 0 if CardType != numbe
}

type CardEntity struct {
	Clickable
	Card    Card
	Angle   Trans1
	Flipped bool
	Pos     Trans2
}

func NewCardEntity(card Card, x, y float64) *CardEntity {
	return &CardEntity{
		Pos:   NewTrans2(x, y, 0.15),
		Card:  card,
		Angle: Trans1{Rate: 0.15},
	}
}

func (c *CardEntity) Draw(screen *ebiten.Image) {
	w, h := c.Size()

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Rotate(c.Angle.Current)
	op.GeoM.Translate(c.Pos.Current.x+w/2, c.Pos.Current.y+h/2)

	if c.Flipped {
		screen.DrawImage(cardBackImg, op)
	} else {
		screen.DrawImage(c.Card.Img, op)
	}
}

func (c *CardEntity) Size() (w, h float64) {
	if c.Card.Img == nil {
		return 0, 0
	}
	b := c.Card.Img.Bounds()
	return float64(b.Dx()), float64(b.Dy())
}

func (c *CardEntity) Update() {
	c.Angle.Update()
	c.Pos.Update()
}
