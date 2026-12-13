package room

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/matt0792/uno/game"
)

type inbox struct {
	mu   sync.Mutex
	msgs map[string][]Message
}

func newRoom() (*Room, *inbox) {
	in := &inbox{msgs: map[string][]Message{}}
	r := New(func(userID string, m Message) {
		in.mu.Lock()
		defer in.mu.Unlock()
		in.msgs[userID] = append(in.msgs[userID], m)
	}, 0)
	r.botDelay, r.awayDelay, r.eventDelay = time.Millisecond, time.Millisecond, 0
	return r, in
}

func (in *inbox) take(userID string) []Message {
	in.mu.Lock()
	defer in.mu.Unlock()
	msgs := in.msgs[userID]
	in.msgs[userID] = nil
	return msgs
}

func (in *inbox) waitFor(t *testing.T, userID string, ok func(Message) bool) Message {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, m := range in.take(userID) {
			if ok(m) {
				return m
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%s never got the message", userID)
	return Message{}
}

func TestOnlyTheHostRunsTheLobby(t *testing.T) {
	r, in := newRoom()
	defer r.Close()
	must(t, r.Join("ann", "Ann"))
	must(t, r.Join("bob", "Bob"))

	r.Handle("bob", Request{Kind: RequestAddBot})
	if m := in.take("bob"); m[len(m)-1].Error == "" {
		t.Fatal("a guest added a bot")
	}

	r.Handle("ann", Request{Kind: RequestAddBot})
	lobby := in.take("bob")[0].Lobby
	if len(lobby.Seats) != 3 || !lobby.Seats[2].Bot || lobby.Host != 0 || lobby.You != 1 {
		t.Fatalf("bob sees %+v", lobby)
	}

	r.Leave("ann")
	lobby = in.take("bob")[0].Lobby
	if lobby.Host != 0 || len(lobby.Seats) != 2 {
		t.Fatalf("after the host left bob sees %+v", lobby)
	}
}

func TestStartDealsAndHidesOtherHands(t *testing.T) {
	r, in := newRoom()
	defer r.Close()
	must(t, r.Join("ann", "Ann"))
	must(t, r.Join("bob", "Bob"))
	in.take("ann")

	r.Handle("ann", Request{Kind: RequestStart})
	msgs := in.take("ann")
	if !msgs[0].Lobby.Playing || msgs[1].Table == nil || msgs[1].Table.Deck != 57 {
		t.Fatalf("start sent %+v", msgs)
	}

	mine, hidden := 0, 0
	for _, e := range msgs[2].Events {
		switch {
		case e.Player == 0 && e.Card != game.NoCard:
			mine++
		case e.Player == 1 && e.Card == game.NoCard:
			hidden++
		}
	}
	if mine != StartingCards || hidden != StartingCards {
		t.Fatalf("ann saw %d of her cards and %d hidden ones", mine, hidden)
	}
}

func TestBotsPlayTheirTurns(t *testing.T) {
	r, in := newRoom()
	defer r.Close()
	must(t, r.Join("ann", "Ann"))
	r.Handle("ann", Request{Kind: RequestAddBot})
	r.Handle("ann", Request{Kind: RequestStart})

	r.Handle("ann", Request{Kind: RequestAct, Action: game.Action{Kind: game.ActionDraw}})
	in.waitFor(t, "ann", func(m Message) bool {
		for _, e := range m.Events {
			if e.Player == 1 && e.Kind != game.EventTurn {
				return true
			}
		}
		return false
	})
}

func TestALeaverIsPlayedForAndCanComeBack(t *testing.T) {
	r, in := newRoom()
	defer r.Close()
	must(t, r.Join("ann", "Ann"))
	must(t, r.Join("bob", "Bob"))
	r.Handle("ann", Request{Kind: RequestStart})

	if !r.Leave("bob") {
		t.Fatal("room looks empty with ann still in it")
	}
	r.Handle("ann", Request{Kind: RequestAct, Action: game.Action{Kind: game.ActionDraw}})
	in.waitFor(t, "ann", func(m Message) bool {
		return len(m.Events) > 0 && m.Events[0].Player == 1
	})

	in.take("bob")
	must(t, r.Join("bob", "Bob"))
	in.waitFor(t, "bob", func(m Message) bool { return m.Table != nil && m.Table.You == 1 })

	if err := r.Join("cat", "Cat"); err == nil {
		t.Fatal("a stranger joined mid-game")
	}
}

func TestAGameRunsToTheEnd(t *testing.T) {
	r, _ := newRoom()
	defer r.Close()
	must(t, r.Join("ann", "Ann"))
	r.Handle("ann", Request{Kind: RequestAddBot})
	r.Handle("ann", Request{Kind: RequestAddBot})
	r.Handle("ann", Request{Kind: RequestStart})
	r.Leave("ann")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		done, results := r.match == nil, r.results
		r.mu.Unlock()
		if done {
			if len(results) != 3 {
				t.Fatalf("results %v, want 3 seats", results)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("game never finished")
}

func TestASlowPlayerIsPlayedFor(t *testing.T) {
	r, in := newRoom()
	defer r.Close()
	r.turnTimeout = time.Millisecond
	must(t, r.Join("ann", "Ann"))
	must(t, r.Join("bob", "Bob"))
	r.Handle("ann", Request{Kind: RequestStart})

	in.waitFor(t, "bob", func(m Message) bool {
		return slices.ContainsFunc(m.Events, func(e game.Event) bool { return e.Kind == game.EventTurn })
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
