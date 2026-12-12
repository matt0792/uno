package main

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
	Kind ActionKind
	Card CardID
}

type Event struct {
	Kind   ActionKind
	Player int
	Card   CardID
	Cards  []CardID
}

type Match struct {
	Defs  []Card
	Hands [][]CardID
	Deck  []CardID
	Pile  []CardID
	Turn  int
	Dir   int
}

func NewMatch(defs []Card, players int) *Match {
	m := &Match{Defs: defs, Hands: make([][]CardID, players), Dir: 1}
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

func canPlay(defs []Card, id, top CardID) bool {
	if top == NoCard {
		return true
	}
	c, t := defs[id], defs[top]
	if c.Color == CardColorNone || t.Color == CardColorNone || c.Color == t.Color {
		return true
	}
	return c.CardType == t.CardType && (c.CardType != CardTypeNumber || c.Number == t.Number)
}

const EventReshuffle ActionKind = 100

// refill turns the pile (except its top card) into a new deck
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
	return []Event{{Kind: EventReshuffle, Cards: slices.Clone(m.Deck)}}
}

func (m *Match) draw(p int) []Event {
	events := m.refill()
	if len(m.Deck) == 0 {
		return events
	}
	c := m.Deck[len(m.Deck)-1]
	m.Deck = m.Deck[:len(m.Deck)-1]
	m.Hands[p] = append(m.Hands[p], c)
	return append(events, Event{Kind: ActionDraw, Player: p, Card: c})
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

	var played CardType = CardTypeMisc
	switch a.Kind {
	case ActionPlay:
		i := slices.Index(m.Hands[p], a.Card)
		if i < 0 || !canPlay(m.Defs, a.Card, m.Top()) {
			return nil, errors.New("illegal play")
		}
		m.Hands[p] = slices.Delete(m.Hands[p], i, i+1)
		m.Pile = append(m.Pile, a.Card)
		events = append(events, Event{Kind: ActionPlay, Player: p, Card: a.Card})
		played = m.Defs[a.Card].CardType
	case ActionDraw:
		events = m.draw(p) // nothing to draw means you pass
	default:
		return nil, errors.New("unknown action")
	}

	if played == CardTypeReverse {
		m.Dir = -m.Dir
	}
	next := m.next(p)

	switch {
	case played == CardTypeSkip,
		// with two players, reverse acts as a skip
		played == CardTypeReverse && m.active() == 2 && len(m.Hands[p]) > 0:
		next = m.next(next)
	case played == CardTypeDraw && !m.Over():
		events = append(events, m.draw(next)...)
		events = append(events, m.draw(next)...)
		next = m.next(next) // they also miss their turn
	}

	m.Turn = next
	return append(events, m.refill()...), nil
}
