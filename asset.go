package main

import (
	"bytes"
	"embed"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var assets embed.FS

var cards map[string]Card

func loadImage(path string) *ebiten.Image {
	b, err := assets.ReadFile(path)
	if err != nil {
		panic(err)
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(img)
}

func readAssets() {
	items, _ := assets.ReadDir("assets")
	for _, item := range items {
		if !item.IsDir() {
			parseCard(item.Name())
		}
	}
}

func parseCard(path string) Card {
	trimmed := strings.TrimSuffix(path, ".png")
	parts := strings.Split(trimmed, "_")
	color := parseCardColor(parts)
	cardType := parseCardType(parts)
	num := 0
	if cardType == CardTypeNumber {
		num = parseCardNumber(parts)
	}
	img := loadImage(path)

	return Card{}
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
