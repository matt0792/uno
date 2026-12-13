package game

import (
	"slices"
	"testing"
)

var defs = StandardDeck()

func id(t *testing.T, c Card) CardID {
	t.Helper()
	i := slices.Index(defs, c)
	if i < 0 {
		t.Fatalf("no card %+v", c)
	}
	return CardID(i)
}

// rigged builds a match where each player holds exactly the given cards and
// everything else is in the deck.
func rigged(t *testing.T, top Card, hands ...[]Card) *Match {
	t.Helper()
	m := &Match{Defs: defs, Hands: make([][]CardID, len(hands)), Dir: 1}
	used := map[CardID]bool{}
	for p, h := range hands {
		for _, c := range h {
			m.Hands[p] = append(m.Hands[p], id(t, c))
			used[id(t, c)] = true
		}
	}
	m.Pile = []CardID{id(t, top)}
	m.Color = top.Color
	used[id(t, top)] = true
	for i := range defs {
		if !used[CardID(i)] {
			m.Deck = append(m.Deck, CardID(i))
		}
	}
	return m
}

var (
	red3     = Card{Color: CardColorRed, CardType: CardTypeNumber, Number: 3}
	red5     = Card{Color: CardColorRed, CardType: CardTypeNumber, Number: 5}
	green3   = Card{Color: CardColorGreen, CardType: CardTypeNumber, Number: 3}
	green7   = Card{Color: CardColorGreen, CardType: CardTypeNumber, Number: 7}
	yellow1  = Card{Color: CardColorYellow, CardType: CardTypeNumber, Number: 1}
	redDraw  = Card{Color: CardColorRed, CardType: CardTypeDraw}
	redSkip  = Card{Color: CardColorRed, CardType: CardTypeSkip}
	redRev   = Card{Color: CardColorRed, CardType: CardTypeReverse}
	wildCard = Card{Color: CardColorNone, CardType: CardTypeWild}
)

func TestStandardDeckMatchesTheAssets(t *testing.T) {
	if len(defs) != 57 {
		t.Fatalf("got %d cards, want 57", len(defs))
	}
}

func TestPlayMatchesColourOrNumber(t *testing.T) {
	m := rigged(t, red3, []Card{green3, green7, red5}, []Card{yellow1})

	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, green7)}); err == nil {
		t.Fatal("green 7 on red 3 was allowed")
	}
	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, green3)}); err != nil {
		t.Fatalf("green 3 on red 3: %v", err)
	}
	if m.Color != CardColorGreen || m.Turn != 1 {
		t.Fatalf("colour %s turn %d, want green and 1", m.Color, m.Turn)
	}
}

func TestWildSetsTheColourToMatch(t *testing.T) {
	m := rigged(t, red3, []Card{wildCard, red5}, []Card{green7, yellow1})

	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, wildCard)}); err == nil {
		t.Fatal("wild without a colour was allowed")
	}
	events, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, wildCard), Color: CardColorYellow})
	if err != nil {
		t.Fatal(err)
	}
	if events[0].Color != CardColorYellow {
		t.Fatalf("play event colour %s, want yellow", events[0].Color)
	}
	if _, err := m.Apply(1, Action{Kind: ActionPlay, Card: id(t, green7)}); err == nil {
		t.Fatal("green on a yellow wild was allowed")
	}
	if _, err := m.Apply(1, Action{Kind: ActionPlay, Card: id(t, yellow1)}); err != nil {
		t.Fatalf("yellow on a yellow wild: %v", err)
	}
}

func TestDrawTwoFeedsTheNextPlayerAndSkipsThem(t *testing.T) {
	m := rigged(t, red3, []Card{redDraw, red5}, []Card{green7}, []Card{yellow1})

	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, redDraw)}); err != nil {
		t.Fatal(err)
	}
	if len(m.Hands[1]) != 3 || m.Turn != 2 {
		t.Fatalf("player 1 holds %d, turn %d; want 3 and 2", len(m.Hands[1]), m.Turn)
	}
}

func TestSkipAndTwoPlayerReverse(t *testing.T) {
	m := rigged(t, red3, []Card{redSkip, red5}, []Card{green7}, []Card{yellow1})
	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, redSkip)}); err != nil {
		t.Fatal(err)
	}
	if m.Turn != 2 {
		t.Fatalf("turn %d after skip, want 2", m.Turn)
	}

	m = rigged(t, red3, []Card{redRev, red5}, []Card{green7})
	if _, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, redRev)}); err != nil {
		t.Fatal(err)
	}
	if m.Turn != 0 {
		t.Fatalf("turn %d after two-player reverse, want 0", m.Turn)
	}
}

func TestFinishingOrderEndsWithTheLoser(t *testing.T) {
	m := rigged(t, red3, []Card{red5}, []Card{green7, yellow1}, []Card{green3})

	events, err := m.Apply(0, Action{Kind: ActionPlay, Card: id(t, red5)})
	if err != nil {
		t.Fatal(err)
	}
	if last := events[len(events)-1]; last.Kind != EventTurn || last.Player != 1 {
		t.Fatalf("last event %+v, want player 1's turn", last)
	}

	m.Turn = 2
	m.Color = CardColorGreen
	events, err = m.Apply(2, Action{Kind: ActionPlay, Card: id(t, green3)})
	if err != nil {
		t.Fatal(err)
	}
	if !m.Over() || !slices.Equal(m.Finished, []int{0, 2, 1}) {
		t.Fatalf("over %v finished %v, want true [0 2 1]", m.Over(), m.Finished)
	}
	if events[len(events)-1].Kind == EventTurn {
		t.Fatal("a finished match announced a next turn")
	}
}

func TestOthersDrawsAreHidden(t *testing.T) {
	e := Event{Kind: EventDraw, Player: 1, Card: 4}
	if e.For(1).Card != 4 || e.For(0).Card != NoCard {
		t.Fatalf("drawer sees %d, others see %d", e.For(1).Card, e.For(0).Card)
	}
	play := Event{Kind: EventPlay, Player: 1, Card: 4}
	if play.For(0).Card != 4 {
		t.Fatal("a play was hidden")
	}
}

func TestBotGamesKeepEveryCard(t *testing.T) {
	for game := range 200 {
		players := 2 + game%5
		m := NewMatch(defs, players)
		m.Deal(7)

		for move := 0; move < 5000 && !m.Over(); move++ {
			p := m.Turn
			if _, err := m.Apply(p, BotMove(m, p)); err != nil {
				t.Fatalf("game %d move %d: bot made an illegal move: %v", game, move, err)
			}
			held := len(m.Deck) + len(m.Pile)
			for _, h := range m.Hands {
				held += len(h)
			}
			if held != len(defs) {
				t.Fatalf("game %d move %d: %d cards in play, want %d", game, move, held, len(defs))
			}
		}
		if m.Over() && len(m.Finished) != players {
			t.Fatalf("game %d: finished %v for %d players", game, m.Finished, players)
		}
	}
}
