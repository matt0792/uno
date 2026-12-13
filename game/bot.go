package game

// BotMove plays the first card it can, keeping a wild for when nothing else
// fits, and draws when it has nothing.
func BotMove(m *Match, p int) Action {
	wild := NoCard
	for _, c := range m.Hands[p] {
		if !m.canPlay(c) {
			continue
		}
		if m.Defs[c].CardType != CardTypeWild {
			return Action{Kind: ActionPlay, Card: c}
		}
		wild = c
	}
	if wild == NoCard {
		return Action{Kind: ActionDraw, Card: NoCard}
	}

	held := map[CardColor]int{}
	for _, c := range m.Hands[p] {
		held[m.Defs[c].Color]++
	}
	best := CardColors[0]
	for _, color := range CardColors {
		if held[color] > held[best] {
			best = color
		}
	}
	return Action{Kind: ActionPlay, Card: wild, Color: best}
}
