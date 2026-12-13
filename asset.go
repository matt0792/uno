package main

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matt0792/uno/game"
	"golang.org/x/image/font/gofont/gomonobold"
)

//go:embed assets/*.png
var assets embed.FS

var defs = game.StandardDeck()

var (
	cardFaces   []*ebiten.Image // indexed by game.CardID
	cardBackImg *ebiten.Image
	blankCards  = map[game.CardColor]*ebiten.Image{} // shown when picking a wild's colour
	fontSource  *text.GoTextFaceSource
)

const cardScale = 4.0

func loadImage(path string) *ebiten.Image {
	b, err := assets.ReadFile("assets/" + path)
	if err != nil {
		panic(err)
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	src := ebiten.NewImageFromImage(img)

	size := src.Bounds()
	dst := ebiten.NewImage(
		int(float64(size.Dx())*cardScale),
		int(float64(size.Dy())*cardScale),
	)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(cardScale, cardScale)
	op.Filter = ebiten.FilterNearest
	dst.DrawImage(src, op)

	return dst
}

func LoadAssets() {
	cardBackImg = loadImage("color_back.png")

	for _, c := range defs {
		name := map[game.CardType]string{
			game.CardTypeNumber:  strconv.Itoa(c.Number),
			game.CardTypeDraw:    "draw",
			game.CardTypeEmpty:   "empty",
			game.CardTypeReverse: "reverse",
			game.CardTypeSkip:    "skip",
		}[c.CardType]
		path := "color_" + string(c.Color) + "_" + name + ".png"
		if c.CardType == game.CardTypeWild {
			path = "color_wild.png"
		}

		img := loadImage(path)
		cardFaces = append(cardFaces, img)
		if c.CardType == game.CardTypeEmpty {
			blankCards[c.Color] = img
		}
	}

	var err error
	fontSource, err = text.NewGoTextFaceSource(bytes.NewReader(gomonobold.TTF))
	if err != nil {
		panic(err)
	}
}

func drawText(screen *ebiten.Image, s string, x, y, size float64, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	text.Draw(screen, s, &text.GoTextFace{Source: fontSource, Size: size}, op)
}
