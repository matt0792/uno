package main

type Controller interface {
	Act(m *Match, player int) (Action, bool) // false = still thinking
}

type Human struct{ pending *Action }

func (h *Human) Act(*Match, int) (Action, bool) {
	if h.pending == nil {
		return Action{}, false
	}
	a := *h.pending
	h.pending = nil
	return a, true
}

type Bot struct{ wait int }

func (b *Bot) Act(m *Match, p int) (Action, bool) {
	if b.wait++; b.wait < 40 {
		return Action{}, false
	}
	b.wait = 0
	for _, c := range m.Hands[p] {
		if canPlay(m.Defs, c, m.Top()) {
			return Action{ActionPlay, c}, true
		}
	}
	return Action{Kind: ActionDraw}, true
}
