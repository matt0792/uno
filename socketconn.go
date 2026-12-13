package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/matt0792/uno/room"
)

const reconnectDelay = 2 * time.Second

// SocketConn plays in a room on a server. It redials whenever the connection
// drops, and the room answers a reconnect with everything needed to carry on.
type SocketConn struct {
	url string

	mu    sync.Mutex
	conn  *websocket.Conn
	inbox []room.Message
}

func DialSocket(url string) *SocketConn {
	s := &SocketConn{url: url}
	go s.run()
	return s
}

func (s *SocketConn) run() {
	for {
		conn, _, err := websocket.Dial(context.Background(), s.url, nil)
		if err != nil {
			log.Println("connecting to room:", err)
			time.Sleep(reconnectDelay)
			continue
		}
		conn.SetReadLimit(1 << 20)
		s.mu.Lock()
		s.conn = conn
		s.mu.Unlock()

		var first room.Message
		for got := 0; ; got++ {
			var m room.Message
			if err := wsjson.Read(context.Background(), conn, &m); err != nil {
				log.Println("lost the room:", err)
				break
			}
			if got == 0 {
				first = m
			}
			s.mu.Lock()
			s.inbox = append(s.inbox, m)
			s.mu.Unlock()
		}

		s.mu.Lock()
		s.conn = nil
		s.mu.Unlock()
		conn.CloseNow()
		if first.Error != "" {
			return // turned away, like a game already in progress, so trying again won't help
		}
		time.Sleep(reconnectDelay)
	}
}

// Send drops the request while disconnected; the player just clicks again.
func (s *SocketConn) Send(req room.Request) {
	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()
	if conn == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, conn, req); err != nil {
		log.Println("sending to room:", err)
	}
}

func (s *SocketConn) Next() (room.Message, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.inbox) == 0 {
		return room.Message{}, false
	}
	m := s.inbox[0]
	s.inbox = s.inbox[1:]
	return m, true
}
