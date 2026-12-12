package main

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var assets embed.FS

var cards []Card

var cardBackImg *ebiten.Image

func GetCardAsset(color CardColor, cardType CardType, num int) (Card, bool) {
	for _, c := range cards {
		if c.Color == color && c.CardType == cardType && c.Number == num {
			return c, true
		}
	}

	var zero Card
	return zero, false
}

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
	items, _ := assets.ReadDir("assets")
	for _, item := range items {
		if !item.IsDir() {
			card, ok := parseCard(item.Name())
			if ok {
				cards = append(cards, card)
			}
		}
	}
}

func parseCard(path string) (Card, bool) {
	trimmed := strings.TrimSuffix(path, ".png")

	if trimmed == "color_back" {
		cardBackImg = loadImage(path)
		var zero Card
		return zero, false
	}

	parts := strings.Split(trimmed, "_")
	color := parseCardColor(parts)
	cardType := parseCardType(parts)
	num := 0
	if cardType == CardTypeNumber {
		num = parseCardNumber(parts)
	}
	img := loadImage(path)

	return Card{
		Img:      img,
		Color:    color,
		CardType: cardType,
		Number:   num,
	}, true
}

func parseCardType(parts []string) CardType {
	if len(parts) >= 3 {
		// number ?
		_, err := strconv.Atoi(parts[2])
		if err == nil {
			return CardTypeNumber
		}

		switch parts[2] {
		case "draw":
			return CardTypeDraw
		case "empty":
			return CardTypeEmpty
		case "reverse":
			return CardTypeReverse
		case "skip":
			return CardTypeSkip
		}
	}

	return CardTypeMisc
}

func parseCardNumber(parts []string) int {
	num, err := strconv.Atoi(parts[2])
	if err != nil {
		panic(err)
	}

	return num
}

func parseCardColor(parts []string) CardColor {
	for _, c := range CardColors {
		if parts[1] == string(c) {
			return c
		}
	}
	return CardColorNone
}
