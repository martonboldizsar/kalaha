// Package ws implements an authoritative WebSocket server for online two-player
// Kalaha matches. The server owns the game state; clients only send move intents
// and receive state updates, preventing tampering.
package ws

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kalaha/backend/internal/game"
)

// Client is a single connected player.
type Client struct {
	conn *websocket.Conn
	seat game.Player
	name string
	send chan []byte
	room *Room
}

// Room hosts one game shared by up to two players.
type Room struct {
	id      string
	state   *game.State
	clients map[*Client]struct{}
	mu      sync.Mutex
}

// Hub tracks all active rooms and pairs players into them.
type Hub struct {
	mu       sync.Mutex
	rooms    map[string]*Room
	upgrader websocket.Upgrader
}

// NewHub creates a Hub. allowedOrigin returns true for accepted Origin headers.
func NewHub(allowedOrigin func(r *http.Request) bool) *Hub {
	return &Hub{
		rooms: make(map[string]*Room),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     allowedOrigin,
		},
	}
}

type inbound struct {
	Type string `json:"type"`
	Pit  int    `json:"pit"`
}

type outbound struct {
	Type    string      `json:"type"`
	Seat    int         `json:"seat"`
	State   *game.State `json:"state,omitempty"`
	Message string      `json:"message,omitempty"`
	Players int         `json:"players,omitempty"`
	// Pit is the move that produced State, set only on move broadcasts so
	// clients can animate the sow. nil for initial/sync state messages.
	Pit *int `json:"pit,omitempty"`
	// Names holds the two players' nicknames indexed by seat (0 and 1).
	Names []string `json:"names,omitempty"`
}

// cleanName trims and caps a nickname, falling back to a default for the seat.
func cleanName(raw string, seat game.Player) string {
	name := strings.TrimSpace(raw)
	if r := []rune(name); len(r) > 20 {
		name = string(r[:20])
	}
	if name == "" {
		return fmt.Sprintf("Player %d", int(seat)+1)
	}
	return name
}

// ServeHTTP upgrades the connection and joins the requested room (?room=CODE).
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("room")
	if code == "" {
		http.Error(w, "room query parameter is required", http.StatusBadRequest)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // upgrader already wrote the error
	}

	room := h.joinRoom(code)
	room.mu.Lock()
	if len(room.clients) >= 2 {
		room.mu.Unlock()
		_ = conn.WriteJSON(outbound{Type: "error", Message: "room is full"})
		conn.Close()
		return
	}
	seat := game.Player0
	if len(room.clients) == 1 {
		seat = game.Player1
	}
	c := &Client{conn: conn, seat: seat, name: cleanName(r.URL.Query().Get("name"), seat), send: make(chan []byte, 16), room: room}
	room.clients[c] = struct{}{}
	playerCount := len(room.clients)
	names := room.namesLocked()
	room.mu.Unlock()

	c.sendJSON(outbound{Type: "joined", Seat: int(seat), Players: playerCount, Names: names})
	room.broadcast(outbound{Type: "state", State: room.state, Players: playerCount, Names: names})

	go c.writeLoop()
	c.readLoop(h)
}

func (h *Hub) joinRoom(code string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	room, ok := h.rooms[code]
	if !ok {
		room = &Room{id: code, state: game.New(), clients: make(map[*Client]struct{})}
		h.rooms[code] = room
	}
	return room
}

func (h *Hub) dropRoomIfEmpty(room *Room) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(room.clients) == 0 {
		delete(h.rooms, room.id)
	}
}

// namesLocked returns the two seats' nicknames; the caller must hold r.mu.
func (r *Room) namesLocked() []string {
	names := []string{"", ""}
	for c := range r.clients {
		if int(c.seat) < len(names) {
			names[c.seat] = c.name
		}
	}
	return names
}

func (c *Client) readLoop(h *Hub) {
	defer func() {
		room := c.room
		room.mu.Lock()
		delete(room.clients, c)
		names := room.namesLocked()
		room.mu.Unlock()
		close(c.send)
		c.conn.Close()
		room.broadcast(outbound{Type: "opponent_left", State: room.state, Names: names})
		h.dropRoomIfEmpty(room)
	}()

	c.conn.SetReadLimit(4096)
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var msg inbound
		if err := json.Unmarshal(data, &msg); err != nil {
			c.sendJSON(outbound{Type: "error", Message: "invalid message"})
			continue
		}
		if msg.Type == "move" {
			c.handleMove(msg.Pit)
		}
	}
}

func (c *Client) handleMove(pit int) {
	room := c.room
	room.mu.Lock()
	defer room.mu.Unlock()

	if room.state.Over {
		c.sendJSON(outbound{Type: "error", Message: "game is over"})
		return
	}
	if room.state.Turn != c.seat {
		c.sendJSON(outbound{Type: "error", Message: "not your turn"})
		return
	}
	if _, err := room.state.Apply(pit); err != nil {
		c.sendJSON(outbound{Type: "error", Message: err.Error()})
		return
	}
	played := pit
	room.broadcastLocked(outbound{Type: "state", State: room.state, Players: len(room.clients), Pit: &played, Names: room.namesLocked()})
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendJSON(o outbound) {
	data, err := json.Marshal(o)
	if err != nil {
		log.Printf("ws marshal: %v", err)
		return
	}
	select {
	case c.send <- data:
	default:
	}
}

// broadcast sends a message to every client in the room (locks internally).
func (r *Room) broadcast(o outbound) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.broadcastLocked(o)
}

// broadcastLocked sends to every client; the caller must hold r.mu.
func (r *Room) broadcastLocked(o outbound) {
	data, err := json.Marshal(o)
	if err != nil {
		return
	}
	for c := range r.clients {
		select {
		case c.send <- data:
		default:
		}
	}
}
