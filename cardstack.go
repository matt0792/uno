package main

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

type stackedCard struct {
	*CardEntity
	tilt   float64
	jitter Vec2
}

type CardStack struct {
	Clickable
	Pos         Vec2
	FaceDown    bool
	Mess        float64
	Spread      bool
	MaxWidth    float64
	cards       []stackedCard
	Centered    bool
	Lift        float64
	HoveredCard *CardEntity

	origin Vec2
	step   float64
}

func newStackedCard(c *CardEntity) stackedCard {
	return stackedCard{
		CardEntity: c,
		tilt:       rand.Float64()*2 - 1,
		jitter:     Vec2{rand.Float64()*2 - 1, rand.Float64()*2 - 1},
	}
}

func (s *CardStack) Push(c *CardEntity) {
	s.cards = append(s.cards, newStackedCard(c))
}

func (s *CardStack) PushBottom(c *CardEntity) {
	s.cards = slices.Insert(s.cards, 0, newStackedCard(c))
}

func (s *CardStack) Pop() *CardEntity {
	if len(s.cards) == 0 {
		return nil
	}
	top := s.cards[len(s.cards)-1]
	s.cards = s.cards[:len(s.cards)-1]
	return top.CardEntity
}

func (s *CardStack) Len() int { return len(s.cards) }

func (s *CardStack) Shuffle() {
	rand.Shuffle(len(s.cards), func(i, j int) {
		s.cards[i], s.cards[j] = s.cards[j], s.cards[i]
	})
}

const maxShift = 100
const handGap = 10

func (s *CardStack) Update() {
	var w, h, step float64
	n := len(s.cards)
	if n > 0 {
		w, h = s.cards[0].Size()
	}

	if s.Spread && n > 1 {
		step = w + handGap
		if s.MaxWidth > 0 {
			step = min(step, (s.MaxWidth-w)/float64(n-1))
		}
	}

	s.X, s.Y = s.Pos.x, s.Pos.y
	s.W, s.H = w+step*float64(max(0, n-1)), h

	origin := s.Pos
	if s.Centered {
		origin.x -= s.W / 2
		origin.y -= s.H / 2
	}
	s.X, s.Y = origin.x, origin.y-s.Lift
	s.H = h + s.Lift

	s.origin, s.step = origin, step

	s.HoveredCard = nil
	if s.Lift > 0 {
		s.HoveredCard = s.CardAt(cursor())
	}

	for i, c := range s.cards {
		c.Flipped = s.FaceDown
		dest := Vec2{
			x: origin.x + float64(i)*step + c.jitter.x*s.Mess*maxShift,
			y: origin.y + c.jitter.y*s.Mess*maxShift,
		}
		if c.CardEntity == s.HoveredCard {
			dest.y -= s.Lift
		}
		c.Pos.SetDest(dest)
		c.Angle.Desired = c.tilt * s.Mess * math.Pi
		c.Update()
	}
}

func (s *CardStack) CardAt(p Vec2) *CardEntity {
	var hit *CardEntity
	for i, c := range s.cards {
		w, h := c.Size()
		left := s.origin.x + float64(i)*s.step
		if p.x >= left && p.x < left+w && p.y >= s.origin.y-s.Lift && p.y < s.origin.y+h {
			hit = c.CardEntity // later cards are on top, so they win
		}
	}
	return hit
}

func (s *CardStack) Draw(screen *ebiten.Image) {
	for _, c := range s.cards {
		c.Draw(screen)
	}
}

func (s *CardStack) Remove(card *CardEntity) bool {
	i := slices.IndexFunc(s.cards, func(c stackedCard) bool {
		return c.CardEntity == card
	})
	if i < 0 {
		return false
	}
	s.cards = slices.Delete(s.cards, i, i+1)
	return true
}

func (s *CardStack) Top() *CardEntity {
	if len(s.cards) == 0 {
		return nil
	}
	return s.cards[len(s.cards)-1].CardEntity
}
