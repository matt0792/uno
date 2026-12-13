package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matt0792/uno/room"
)

const (
	seatsTop  = 260
	seatRowH  = 60
	lobbyLeft = screenW/2 - 260
)

type LobbyScene struct {
	conn    Conn
	lobby   room.Lobby
	err     string
	ctrl    ScreenController
	buttons []*Button
}

func NewLobbyScene(conn Conn, lobby room.Lobby) *LobbyScene {
	s := &LobbyScene{conn: conn}
	s.setLobby(lobby)
	return s
}

func (s *LobbyScene) setLobby(lobby room.Lobby) {
	s.lobby = lobby
	s.err = ""
	s.ctrl = ScreenController{}
	s.buttons = nil
	if lobby.Host != lobby.You {
		return
	}

	add := func(b *Button) {
		s.buttons = append(s.buttons, b)
		s.ctrl.Add(&b.Clickable)
	}
	for i, seat := range lobby.Seats {
		if seat.Bot {
			add(&Button{
				Clickable: Clickable{X: screenW/2 + 200, Y: seatsTop + float64(i)*seatRowH - 20, W: 60, H: 40, OnClick: func() {
					s.conn.Send(room.Request{Kind: room.RequestRemoveBot, Seat: i})
				}},
				Label: "x",
			})
		}
	}
	if len(lobby.Seats) < room.MaxSeats {
		add(&Button{
			Clickable: Clickable{X: screenW/2 - 230, Y: 760, W: 210, H: 64, OnClick: func() {
				s.conn.Send(room.Request{Kind: room.RequestAddBot})
			}},
			Label: "add bot",
		})
	}
	if len(lobby.Seats) > 1 {
		add(&Button{
			Clickable: Clickable{X: screenW/2 + 20, Y: 760, W: 210, H: 64, OnClick: func() {
				s.conn.Send(room.Request{Kind: room.RequestStart})
			}},
			Label: "start",
		})
	}
}

func (s *LobbyScene) Update() (Scene, error) {
	for {
		m, ok := s.conn.Next()
		if !ok {
			break
		}
		if m.Table != nil {
			return NewGameScene(s.conn, s.lobby, *m.Table), nil
		}
		if m.Lobby != nil {
			s.setLobby(*m.Lobby)
		}
		if m.Error != "" {
			log.Println(m.Error)
			s.err = m.Error
		}
	}
	s.ctrl.Update()
	return nil, nil
}

func (s *LobbyScene) Draw(screen *ebiten.Image) {
	drawText(screen, "UNO", screenW/2, 140, 120, text.AlignCenter)

	for i, seat := range s.lobby.Seats {
		y := seatsTop + float64(i)*seatRowH
		var tags []string
		if i == s.lobby.Host {
			tags = append(tags, "host")
		}
		if seat.Bot {
			tags = append(tags, "bot")
		}
		if i == s.lobby.You {
			tags = append(tags, "you")
		}
		drawText(screen, fmt.Sprintf("%d. %s", i+1, seat.Name), lobbyLeft, y, 36, text.AlignStart)
		drawText(screen, strings.Join(tags, ", "), screenW/2+180, y, 24, text.AlignEnd)
	}

	if len(s.lobby.Results) > 0 {
		var places []string
		for i, name := range s.lobby.Results {
			places = append(places, fmt.Sprintf("%d. %s", i+1, name))
		}
		drawText(screen, "last game  "+strings.Join(places, "  "), screenW/2, 680, 24, text.AlignCenter)
	}

	if s.err != "" {
		drawText(screen, s.err, screenW/2, 880, 24, text.AlignCenter)
	}
	if s.lobby.Host != s.lobby.You {
		drawText(screen, "waiting for the host to start", screenW/2, 792, 28, text.AlignCenter)
	}
	for _, b := range s.buttons {
		b.Draw(screen)
	}
}
