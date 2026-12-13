package game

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
	CardTypeWild
)

type Card struct {
	Color    CardColor
	CardType CardType
	Number   int // 0 unless CardType is CardTypeNumber
}

// StandardDeck is every card in the game. A CardID is an index into it.
func StandardDeck() []Card {
	var deck []Card
	for _, color := range CardColors {
		for n := range 10 {
			deck = append(deck, Card{Color: color, CardType: CardTypeNumber, Number: n})
		}
		for _, t := range []CardType{CardTypeDraw, CardTypeEmpty, CardTypeReverse, CardTypeSkip} {
			deck = append(deck, Card{Color: color, CardType: t})
		}
	}
	return append(deck, Card{Color: CardColorNone, CardType: CardTypeWild})
}
