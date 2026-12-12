package main

import (
	"math"

	"github.com/google/uuid"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type step struct {
	delay int
	fn    func()
}

type Sequence struct {
	steps []step
}

func (q *Sequence) Add(delay int, fn func()) {
	q.steps = append(q.steps, step{delay, fn})
}

func (q *Sequence) Busy() bool { return len(q.steps) > 0 }

func (q *Sequence) Update() {
	if !q.Busy() {
		return
	}
	if q.steps[0].delay > 0 {
		q.steps[0].delay--
		return
	}
	fn := q.steps[0].fn
	q.steps = q.steps[1:]
	fn()
}

type Player struct {
	ID    string
	Bot   bool
	Cards CardStack
}

func (p *Player) GetID() string {
	return p.ID
}

type GameSettings struct {
	StartingCards int
}

type GameScene struct {
	ctrl         ScreenController
	settings     GameSettings
	players      []*Player
	deck, played CardStack
	seq          Sequence

	match    *Match
	brains   []Controller
	human    Human
	entities []*CardEntity
}

const playHeight = (screenH / 2) - 100

func NewGameScene(players int) *GameScene {
	g := &GameScene{
		settings: GameSettings{StartingCards: 7},
		players:  []*Player{},
		deck:     CardStack{Pos: Vec2{screenW/2 + 60, playHeight}, FaceDown: true, Mess: 0.01},
		played:   CardStack{Pos: Vec2{screenW/2 - 160, playHeight}, Mess: 0.4},
		match:    NewMatch(cards, players),
	}

	for range players {
		g.players = append(g.players, &Player{
			ID:    uuid.NewString(),
			Cards: CardStack{Pos: Vec2{0, 0}, Spread: true, MaxWidth: screenW - 100}})
	}

	ids := map[*CardEntity]CardID{}
	for i, c := range cards {
		e := NewCardEntity(c, g.deck.Pos.x, g.deck.Pos.y)
		g.entities = append(g.entities, e)
		ids[e] = CardID(i)
		g.deck.Push(e)
	}

	// gross
	g.brains = []Controller{&g.human}
	for range g.players[1:] {
		g.brains = append(g.brains, &Bot{})
	}

	submit := func(a Action) {
		if g.match.Turn == 0 && !g.seq.Busy() {
			g.human.pending = &a
		}
	}
	hand := &g.players[0].Cards
	hand.OnClick = func() {
		if c := hand.HoveredCard; c != nil {
			submit(Action{ActionPlay, ids[c]})
		}
	}
	g.deck.OnClick = func() { submit(Action{Kind: ActionDraw}) }
	g.ctrl.Add(&hand.Clickable)
	g.ctrl.Add(&g.deck.Clickable)

	g.LayoutPlayers(0)
	g.animate(g.match.Deal(g.settings.StartingCards))
	return g
}

func (g *GameScene) restart() {
	g.seq = Sequence{}
	g.human.pending = nil

	total := g.played.Len()

	// hands -> discard
	for _, p := range g.players {
		for range p.Cards.Len() {
			g.seq.Add(2, func() { g.played.Push(p.Cards.Pop()) })
			total++
		}
	}

	// discard -> deck
	for range total {
		g.seq.Add(0, func() { g.deck.Push(g.played.Pop()) })
	}

	g.match = NewMatch(g.match.Defs, len(g.players))
	g.HandOutCards()
}

func (g *GameScene) animate(events []Event) {
	for _, ev := range events {
		g.seq.Add(5, func() {
			c, hand := g.entities[ev.Card], &g.players[ev.Player].Cards
			switch ev.Kind {
			case ActionDraw:
				g.deck.Remove(c)
				hand.Push(c)
			case ActionPlay:
				hand.Remove(c)
				g.played.Push(c)
			case EventReshuffle:
				for _, id := range ev.Cards {
					g.played.Remove(g.entities[id])
					g.deck.Push(g.entities[id])
				}
			}

		})
	}
}

func (g *GameScene) Update() (next Scene, err error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.restart()
		return nil, nil
	}

	g.seq.Update()
	g.ctrl.Update()

	if g.match.Over() {
		g.restart()
		return
	}

	if !g.seq.Busy() && !g.match.Over() {
		p := g.match.Turn
		if a, ok := g.brains[p].Act(g.match, p); ok {
			if events, err := g.match.Apply(p, a); err == nil {
				g.animate(events)
			}
		}
	}

	g.deck.Update()
	g.played.Update()
	for _, p := range g.players {
		p.Cards.Update()
	}

	return nil, nil
}

func (g *GameScene) Draw(screen *ebiten.Image) {
	g.deck.Draw(screen)
	g.played.Draw(screen)
	for _, p := range g.players {
		p.Cards.Draw(screen)
	}
}

func (g *GameScene) HandOutCards() {
	g.animate(g.match.Deal(g.settings.StartingCards))
}

func (g *GameScene) LayoutPlayers(local int) {
	const cx, cy = screenW / 2, screenH / 2
	const rx, ry = 460, 360

	n := len(g.players)
	for i, p := range g.players {
		seat := (i - local + n) % n
		a := math.Pi/2 + 2*math.Pi*float64(seat)/float64(n)

		p.Cards.Pos = Vec2{cx + rx*math.Cos(a), cy + ry*math.Sin(a)}
		p.Cards.Spread = true
		p.Cards.Centered = true
		p.Cards.FaceDown = seat != 0
		p.Cards.MaxWidth = 300
		if seat == 0 {
			p.Cards.MaxWidth = 800
			p.Cards.Lift = 25
		}
	}
}
