package main

import "github.com/hajimehoshi/ebiten/v2"

type Scene interface {
	Update() (next Scene, err error)
	Draw(screen *ebiten.Image)
}

type CardTestScene struct {
	ctrl      ScreenController
	deck      CardStack
	discard   CardStack
	deckClick Clickable
}

func NewCardTestScene(cards []Card) *CardTestScene {
	s := &CardTestScene{
		deck:    CardStack{Pos: Vec2{50, 50}, FaceDown: true},
		discard: CardStack{Pos: Vec2{50, 50}, Mess: 0.4},
	}

	for _, card := range cards {
		s.deck.Push(NewCardEntity(card, s.deck.Pos.x, s.deck.Pos.y))
	}
	s.deck.Shuffle()

	if s.deck.Len() == 0 {
		return s
	}

	w, h := s.deck.cards[0].Size()
	s.discard.Pos.x += w + 40

	s.deckClick = Clickable{X: s.deck.Pos.x, Y: s.deck.Pos.y, W: w, H: h}
	s.deckClick.OnClick = func() {
		if c := s.deck.Pop(); c != nil {
			s.discard.Push(c)
		}
	}
	s.ctrl.Add(&s.deckClick)

	return s
}

func (s *CardTestScene) Update() (next Scene, err error) {
	s.ctrl.Update()
	s.deck.Update()
	s.discard.Update()
	return nil, nil
}

func (s *CardTestScene) Draw(screen *ebiten.Image) {
	s.deck.Draw(screen)
	s.discard.Draw(screen)
}
