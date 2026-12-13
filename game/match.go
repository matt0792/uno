package game

import (
	"errors"
	"math/rand/v2"
	"slices"
)

type CardID int

const NoCard CardID = -1

type ActionKind int

const (
	ActionPlay ActionKind = iota
	ActionDraw
)

type Action struct {
	Kind  ActionKind
	Card  CardID
	Color CardColor // the colour a wild asks for
}

type EventKind int

const (
	EventPlay EventKind = iota
	EventDraw
	EventReshuffle // the pile, except its top card, becomes the deck
	EventTurn
)

type Event struct {
	Kind   EventKind
	Player int
	Card   CardID
	Color  CardColor // the colour to match after a play
}

// For hides the cards another player draws.
func (e Event) For(player int) Event {
	if e.Kind == EventDraw && e.Player != player {
		e.Card = NoCard
	}
	return e
}

type Match struct {
	Defs     []Card
	Hands    [][]CardID
	Deck     []CardID
	Pile     []CardID
	Turn     int
	Dir      int
	Color    CardColor // the colour to match, which a wild sets
	Finished []int     // players in the order they ran out of cards, ending with the loser
}

func NewMatch(defs []Card, players int) *Match {
	m := &Match{Defs: defs, Hands: make([][]CardID, players), Dir: 1, Color: CardColorNone}
	for _, i := range rand.Perm(len(defs)) {
		m.Deck = append(m.Deck, CardID(i))
	}
	return m
}

func (m *Match) Top() CardID {
	if len(m.Pile) == 0 {
		return NoCard
	}
	return m.Pile[len(m.Pile)-1]
}

func (m *Match) canPlay(id CardID) bool {
	top := m.Top()
	if top == NoCard {
		return true
	}
	c, t := m.Defs[id], m.Defs[top]
	if c.CardType == CardTypeWild || c.Color == m.Color {
		return true
	}
	return c.CardType == t.CardType && (c.CardType != CardTypeNumber || c.Number == t.Number)
}

func (m *Match) refill() []Event {
	if len(m.Deck) > 0 || len(m.Pile) < 2 {
		return nil
	}
	last := len(m.Pile) - 1
	m.Deck = slices.Clone(m.Pile[:last])
	m.Pile = []CardID{m.Pile[last]}
	rand.Shuffle(len(m.Deck), func(i, j int) {
		m.Deck[i], m.Deck[j] = m.Deck[j], m.Deck[i]
	})
	return []Event{{Kind: EventReshuffle, Card: NoCard}}
}

func (m *Match) draw(p int) []Event {
	events := m.refill()
	if len(m.Deck) == 0 {
		return events
	}
	c := m.Deck[len(m.Deck)-1]
	m.Deck = m.Deck[:len(m.Deck)-1]
	m.Hands[p] = append(m.Hands[p], c)
	return append(events, Event{Kind: EventDraw, Player: p, Card: c})
}

func (m *Match) Deal(n int) (events []Event) {
	for range n {
		for p := range m.Hands {
			events = append(events, m.draw(p)...)
		}
	}
	return events
}

func (m *Match) active() (n int) {
	for _, h := range m.Hands {
		if len(h) > 0 {
			n++
		}
	}
	return n
}

func (m *Match) Over() bool { return m.active() <= 1 }

func (m *Match) next(p int) int {
	n := len(m.Hands)
	for range n {
		p = (p + m.Dir + n) % n
		if len(m.Hands[p]) > 0 {
			break
		}
	}
	return p
}

func (m *Match) Apply(p int, a Action) (events []Event, err error) {
	if m.Over() || p != m.Turn {
		return nil, errors.New("not your turn")
	}

	effect := CardTypeNumber // drawing has no effect, same as a number card
	switch a.Kind {
	case ActionPlay:
		i := slices.Index(m.Hands[p], a.Card)
		if i < 0 || !m.canPlay(a.Card) {
			return nil, errors.New("illegal play")
		}
		card := m.Defs[a.Card]
		color := card.Color
		if card.CardType == CardTypeWild {
			if !slices.Contains(CardColors, a.Color) {
				return nil, errors.New("a wild needs a colour")
			}
			color = a.Color
		}
		m.Hands[p] = slices.Delete(m.Hands[p], i, i+1)
		m.Pile = append(m.Pile, a.Card)
		m.Color = color
		events = append(events, Event{Kind: EventPlay, Player: p, Card: a.Card, Color: color})
		effect = card.CardType
		if len(m.Hands[p]) == 0 {
			m.Finished = append(m.Finished, p)
		}
	case ActionDraw:
		events = m.draw(p) // nothing to draw means you pass
	default:
		return nil, errors.New("unknown action")
	}

	if effect == CardTypeReverse {
		m.Dir = -m.Dir
	}
	next := m.next(p)

	switch {
	case effect == CardTypeSkip,
		// with two players, reverse acts as a skip
		effect == CardTypeReverse && m.active() == 2 && len(m.Hands[p]) > 0:
		next = m.next(next)
	case effect == CardTypeDraw && !m.Over():
		events = append(events, m.draw(next)...)
		events = append(events, m.draw(next)...)
		next = m.next(next) // they also miss their turn
	}

	m.Turn = next
	events = append(events, m.refill()...)

	if m.Over() {
		for i, h := range m.Hands {
			if len(h) > 0 {
				m.Finished = append(m.Finished, i)
			}
		}
		return events, nil
	}
	return append(events, Event{Kind: EventTurn, Player: next, Card: NoCard}), nil
}
