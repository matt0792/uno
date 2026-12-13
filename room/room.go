// Package room runs a match for players and bots, with no networking.
package room

import (
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/matt0792/uno/game"
)

const (
	MaxSeats      = 6 // 57 cards, 7 each
	StartingCards = 7
	TurnTimeout   = 30 * time.Second
)

var botNames = []string{"Pip", "Moss", "Wren", "Clover", "Sorrel", "Juniper"}

type Seat struct {
	Name      string
	Bot       bool
	UserID    string `json:"-"`
	Connected bool
}

type Lobby struct {
	Seats   []Seat
	Host    int // -1 if nobody is connected
	You     int
	Playing bool
	Results []string
}

type Table struct {
	You    int
	Hand   []game.CardID
	Counts []int
	Pile   []game.CardID
	Deck   int
	Turn   int
	Dir    int
	Color  game.CardColor

	TurnTimeout time.Duration // 0 means no limit
}

type Message struct {
	Lobby  *Lobby
	Table  *Table
	Events []game.Event
	Error  string
}

type RequestKind int

const (
	RequestAct RequestKind = iota
	RequestAddBot
	RequestRemoveBot
	RequestStart
)

type Request struct {
	Kind   RequestKind
	Action game.Action
	Seat   int
}

type Room struct {
	mu      sync.Mutex
	send    func(userID string, m Message)
	seats   []Seat
	host    string
	match   *game.Match
	results []string

	timer *time.Timer
	gen   int // lets a timer that already fired see it's stale

	botDelay    time.Duration
	awayDelay   time.Duration
	turnTimeout time.Duration
	eventDelay  time.Duration // time for clients to animate each event
}

// send is called with the room locked, so it must not block. After
// turnTimeout a bot plays for whoever's turn it is; 0 waits forever.
func New(send func(userID string, m Message), turnTimeout time.Duration) *Room {
	return &Room{
		send:        send,
		botDelay:    700 * time.Millisecond,
		awayDelay:   5 * time.Second,
		turnTimeout: turnTimeout,
		eventDelay:  90 * time.Millisecond,
	}
}

func (r *Room) Join(userID, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	seat := r.seatOf(userID)
	if seat >= 0 {
		r.seats[seat].Connected = true
		r.seats[seat].Name = name
	} else {
		if r.match != nil {
			return errors.New("game in progress")
		}
		if len(r.seats) >= MaxSeats {
			return errors.New("room is full")
		}
		seat = len(r.seats)
		r.seats = append(r.seats, Seat{Name: name, UserID: userID, Connected: true})
	}
	if r.host == "" {
		r.host = userID
	}

	r.broadcastLobby()
	if r.match != nil {
		r.send(userID, Message{Table: r.table(seat)})
		r.schedule(0)
	}
	return nil
}

func (r *Room) Leave(userID string) (occupied bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if seat := r.seatOf(userID); seat >= 0 {
		if r.match == nil {
			r.seats = slices.Delete(r.seats, seat, seat+1)
		} else {
			r.seats[seat].Connected = false
			r.schedule(0)
		}
	}

	if r.host == userID {
		r.host = ""
		for _, s := range r.seats {
			if !s.Bot && s.Connected {
				r.host = s.UserID
				break
			}
		}
	}

	r.broadcastLobby()
	return r.host != ""
}

func (r *Room) Handle(userID string, req Request) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.handle(userID, req); err != nil {
		r.send(userID, Message{Error: err.Error()})
	}
}

func (r *Room) Summary() Lobby {
	r.mu.Lock()
	defer r.mu.Unlock()

	return Lobby{
		Seats:   slices.Clone(r.seats),
		Host:    r.seatOf(r.host),
		You:     -1,
		Playing: r.match != nil,
	}
}

func (r *Room) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.match = nil
	r.schedule(0)
}

func (r *Room) handle(userID string, req Request) error {
	seat := r.seatOf(userID)
	if seat < 0 {
		return errors.New("not in this room")
	}
	if req.Kind == RequestAct {
		if r.match == nil {
			return errors.New("no game in progress")
		}
		return r.apply(seat, req.Action)
	}

	if userID != r.host {
		return errors.New("only the host can do that")
	}
	if r.match != nil {
		return errors.New("game in progress")
	}

	switch req.Kind {
	case RequestAddBot:
		if len(r.seats) >= MaxSeats {
			return errors.New("room is full")
		}
		name := botNames[slices.IndexFunc(botNames, func(n string) bool {
			return !slices.ContainsFunc(r.seats, func(s Seat) bool { return s.Bot && s.Name == n })
		})]
		r.seats = append(r.seats, Seat{Name: name, Bot: true})
	case RequestRemoveBot:
		if req.Seat < 0 || req.Seat >= len(r.seats) || !r.seats[req.Seat].Bot {
			return errors.New("no bot in that seat")
		}
		r.seats = slices.Delete(r.seats, req.Seat, req.Seat+1)
	case RequestStart:
		if len(r.seats) < 2 {
			return errors.New("need at least two players")
		}
		r.match = game.NewMatch(game.StandardDeck(), len(r.seats))
		r.results = nil
		r.broadcastLobby()
		for i, s := range r.seats {
			if !s.Bot && s.Connected {
				r.send(s.UserID, Message{Table: r.table(i)})
			}
		}
		events := r.match.Deal(StartingCards)
		r.broadcastEvents(events)
		r.schedule(len(events))
		return nil
	default:
		return errors.New("unknown request")
	}

	r.broadcastLobby()
	return nil
}

func (r *Room) apply(seat int, a game.Action) error {
	events, err := r.match.Apply(seat, a)
	if err != nil {
		return err
	}
	r.broadcastEvents(events)

	if r.match.Over() {
		r.results = nil
		for _, seat := range r.match.Finished {
			r.results = append(r.results, r.seats[seat].Name)
		}
		r.match = nil
		r.broadcastLobby()
	}
	r.schedule(len(events))
	return nil
}

func (r *Room) schedule(events int) {
	if r.timer != nil {
		r.timer.Stop()
	}
	r.gen++
	if r.match == nil {
		return
	}

	var wait time.Duration
	switch s := r.seats[r.match.Turn]; {
	case s.Bot:
		wait = r.botDelay
	case !s.Connected:
		wait = r.awayDelay
	case r.turnTimeout > 0:
		wait = r.turnTimeout
	default:
		return
	}

	gen := r.gen
	r.timer = time.AfterFunc(wait+time.Duration(events)*r.eventDelay, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.gen != gen || r.match == nil {
			return
		}
		p := r.match.Turn
		_ = r.apply(p, game.BotMove(r.match, p))
	})
}

func (r *Room) seatOf(userID string) int {
	return slices.IndexFunc(r.seats, func(s Seat) bool { return !s.Bot && s.UserID == userID })
}

func (r *Room) broadcastLobby() {
	host := r.seatOf(r.host)
	for i, s := range r.seats {
		if s.Bot || !s.Connected {
			continue
		}
		r.send(s.UserID, Message{Lobby: &Lobby{
			Seats:   slices.Clone(r.seats),
			Host:    host,
			You:     i,
			Playing: r.match != nil,
			Results: slices.Clone(r.results),
		}})
	}
}

func (r *Room) broadcastEvents(events []game.Event) {
	for i, s := range r.seats {
		if s.Bot || !s.Connected {
			continue
		}
		seen := make([]game.Event, len(events))
		for j, e := range events {
			seen[j] = e.For(i)
		}
		r.send(s.UserID, Message{Events: seen})
	}
}

func (r *Room) table(seat int) *Table {
	m := r.match
	t := &Table{
		You:   seat,
		Hand:  slices.Clone(m.Hands[seat]),
		Pile:  slices.Clone(m.Pile),
		Deck:  len(m.Deck),
		Turn:  m.Turn,
		Dir:   m.Dir,
		Color: m.Color,

		TurnTimeout: r.turnTimeout,
	}
	for _, h := range m.Hands {
		t.Counts = append(t.Counts, len(h))
	}
	return t
}
