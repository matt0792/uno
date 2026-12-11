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
