package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/matt0792/uno/game"
	"github.com/matt0792/uno/room"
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

type GameScene struct {
	conn  Conn
	lobby room.Lobby
	you   int
	turn  int
	color game.CardColor
	over  bool
	next  Scene

	turnTimeout time.Duration
	turnStarted time.Time

	ctrl         ScreenController
	hands        []*CardStack
	deck, played CardStack
	seq          Sequence

	wild     game.CardID // awaiting a colour
	picker   ScreenController
	swatches []*Clickable
}

const playHeight = (screenH / 2) - 100

func NewGameScene(conn Conn, lobby room.Lobby, t room.Table) *GameScene {
	g := &GameScene{
		conn:        conn,
		lobby:       lobby,
		you:         t.You,
		turn:        t.Turn,
		color:       t.Color,
		turnTimeout: t.TurnTimeout,
		turnStarted: time.Now(),
		wild:        game.NoCard,
		deck:        CardStack{Pos: Vec2{screenW/2 + 60, playHeight}, FaceDown: true, Mess: 0.01},
		played:      CardStack{Pos: Vec2{screenW/2 - 160, playHeight}, Mess: 0.4},
	}

	for range t.Deck {
		g.deck.Push(NewCardEntity(game.NoCard, g.deck.Pos.x, g.deck.Pos.y))
	}
	for _, id := range t.Pile {
		g.played.Push(NewCardEntity(id, g.played.Pos.x, g.played.Pos.y))
	}

	const cx, cy = screenW / 2, screenH / 2
	const rx, ry = 460, 360
	n := len(t.Counts)
	for i, count := range t.Counts {
		seat := (i - t.You + n) % n
		a := math.Pi/2 + 2*math.Pi*float64(seat)/float64(n)
		hand := &CardStack{
			Pos:      Vec2{cx + rx*math.Cos(a), cy + ry*math.Sin(a)},
			Spread:   true,
			Centered: true,
			FaceDown: seat != 0,
			MaxWidth: 300,
		}
		if seat == 0 {
			hand.MaxWidth = 800
			hand.Lift = 25
		}
		for j := range count {
			id := game.NoCard
			if i == t.You {
				id = t.Hand[j]
			}
			hand.Push(NewCardEntity(id, g.deck.Pos.x, g.deck.Pos.y))
		}
		g.hands = append(g.hands, hand)
	}

	ready := func() bool { return g.turn == g.you && !g.seq.Busy() && !g.over }
	act := func(a game.Action) {
		g.conn.Send(room.Request{Kind: room.RequestAct, Action: a})
	}

	mine := g.hands[g.you]
	mine.OnClick = func() {
		// a card has to be lifted before it's played: hovering lifts it with a mouse, a first tap with touch
		c := mine.CardAt(cursor())
		if c == nil || c != mine.HoveredCard || !ready() {
			return
		}
		if defs[c.ID].CardType == game.CardTypeWild {
			g.wild = c.ID
			return
		}
		act(game.Action{Kind: game.ActionPlay, Card: c.ID})
	}
	g.deck.OnClick = func() {
		if ready() {
			act(game.Action{Kind: game.ActionDraw, Card: game.NoCard})
		}
	}
	g.ctrl.Add(&mine.Clickable)
	g.ctrl.Add(&g.deck.Clickable)

	g.picker.Add(&Clickable{W: screenW, H: screenH, OnClick: func() { g.wild = game.NoCard }})
	w, h := NewCardEntity(game.NoCard, 0, 0).Size()
	for i, c := range game.CardColors {
		swatch := &Clickable{
			X: screenW/2 + (float64(i)-2)*(w+handGap) + handGap/2,
			Y: playHeight,
			W: w,
			H: h,
			OnClick: func() {
				act(game.Action{Kind: game.ActionPlay, Card: g.wild, Color: c})
				g.wild = game.NoCard
			},
		}
		g.swatches = append(g.swatches, swatch)
		g.picker.Add(swatch)
	}

	return g
}

func (g *GameScene) animate(events []game.Event) {
	for _, ev := range events {
		delay := 5
		if ev.Kind == game.EventTurn {
			delay = 0
		}
		g.seq.Add(delay, func() {
			switch ev.Kind {
			case game.EventDraw:
				c := g.deck.Pop()
				c.ID = ev.Card
				g.hands[ev.Player].Push(c)
			case game.EventPlay:
				hand := g.hands[ev.Player]
				c := hand.Top()
				for _, held := range hand.cards {
					if held.ID == ev.Card {
						c = held.CardEntity
					}
				}
				hand.Remove(c)
				c.ID = ev.Card
				g.played.Push(c)
				g.color = ev.Color
			case game.EventReshuffle:
				top := g.played.Pop()
				for g.played.Len() > 0 {
					c := g.played.Pop()
					c.ID = game.NoCard
					g.deck.Push(c)
				}
				g.played.Push(top)
			case game.EventTurn:
				g.turn = ev.Player
				g.turnStarted = time.Now()
				g.wild = game.NoCard
			}
		})
	}
}

func (g *GameScene) Update() (Scene, error) {
	for !g.over {
		m, ok := g.conn.Next()
		if !ok {
			break
		}
		if m.Table != nil {
			return NewGameScene(g.conn, g.lobby, *m.Table), nil
		}
		g.animate(m.Events)
		if m.Lobby != nil {
			lobby := *m.Lobby
			g.lobby = lobby
			if !lobby.Playing {
				g.over = true
				g.seq.Add(90, func() { g.next = NewLobbyScene(g.conn, lobby) })
			}
		}
		if m.Error != "" {
			log.Println(m.Error)
		}
	}

	g.seq.Update()
	if g.next != nil {
		return g.next, nil
	}

	if g.wild != game.NoCard {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.wild = game.NoCard
		}
		g.picker.Update()
	} else {
		g.ctrl.Update()
	}

	g.deck.Update()
	g.played.Update()
	for _, h := range g.hands {
		h.Update()
	}
	return nil, nil
}

func (g *GameScene) Draw(screen *ebiten.Image) {
	g.deck.Draw(screen)
	g.played.Draw(screen)

	if top := g.played.Top(); top != nil && top.ID != game.NoCard && defs[top.ID].CardType == game.CardTypeWild {
		if img, ok := blankCards[g.color]; ok {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(0.5, 0.5)
			op.GeoM.Translate(g.played.Pos.x-90, g.played.Pos.y+40)
			screen.DrawImage(img, op)
		}
	}

	for i, h := range g.hands {
		h.Draw(screen)

		name := g.lobby.Seats[i].Name
		if !g.lobby.Seats[i].Bot && !g.lobby.Seats[i].Connected {
			name += " (away)"
		}
		if i == g.turn && !g.over {
			name = "> " + name + " <"
		}
		if left := g.turnTimeout - time.Since(g.turnStarted); i == g.you && i == g.turn && g.turnTimeout > 0 && left < 10*time.Second {
			name += fmt.Sprintf(" %ds", max(0, int(left.Seconds())))
		}
		y := h.Pos.y + h.H/2 + 28
		if i == g.you {
			y = h.Pos.y - h.H/2 - 28
		}
		drawText(screen, name, h.Pos.x, y, 28, text.AlignCenter)
	}

	if g.wild != game.NoCard {
		vector.FillRect(screen, 0, 0, screenW, screenH, color.RGBA{0, 0, 0, 0xa0}, false)
		drawText(screen, "pick a colour", screenW/2, playHeight-50, 36, text.AlignCenter)
		for i, s := range g.swatches {
			op := &ebiten.DrawImageOptions{}
			lift := 0.0
			if s.Hovered {
				lift = 20
			}
			op.GeoM.Translate(s.X, s.Y-lift)
			screen.DrawImage(blankCards[game.CardColors[i]], op)
		}
	}
}
