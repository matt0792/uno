package main

import (
	"sync"

	"github.com/matt0792/uno/room"
)

type Conn interface {
	Send(room.Request)
	Next() (room.Message, bool)
}

const localUser = "local"

type LocalConn struct {
	room  *room.Room
	mu    sync.Mutex
	inbox []room.Message
}

func NewLocalConn(bots int) *LocalConn {
	c := &LocalConn{}
	c.room = room.New(func(_ string, m room.Message) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.inbox = append(c.inbox, m)
	}, 0)
	if err := c.room.Join(localUser, "You"); err != nil {
		panic(err)
	}
	for range bots {
		c.Send(room.Request{Kind: room.RequestAddBot})
	}
	return c
}

func (c *LocalConn) Send(req room.Request) { c.room.Handle(localUser, req) }

func (c *LocalConn) Next() (room.Message, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.inbox) == 0 {
		return room.Message{}, false
	}
	m := c.inbox[0]
	c.inbox = c.inbox[1:]
	return m, true
}
