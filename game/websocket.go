package game

import (
	"aviator-backend/db"
	"aviator-backend/models"
	"encoding/json"
	"github.com/gofrs/uuid"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
	"net/http"
	"sync"
)

var upgrader = websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 1024, CheckOrigin: func(r *http.Request) bool { return true }}

type Client struct {
	conn   *websocket.Conn
	send   chan []byte
	userID uuid.UUID
}
type Hub struct {
	mu         sync.RWMutex
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

var hub = &Hub{clients: map[*Client]bool{}, broadcast: make(chan []byte, 256), register: make(chan *Client, 64), unregister: make(chan *Client, 64)}

func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			h.mu.Unlock()
		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
				_ = c.conn.Close()
			}
			h.mu.Unlock()
		case m := <-h.broadcast:
			h.mu.RLock()
			for c := range h.clients {
				select {
				case c.send <- m:
				default:
					close(c.send)
					delete(h.clients, c)
					_ = c.conn.Close()
				}
			}
			h.mu.RUnlock()
		}
	}
}
func init() { go hub.run() }

func ServeWs(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	username := r.URL.Query().Get("username")
	if username == "" {
		username = "guest"
	}
	var user models.User
	tx := db.DB.Where("username = ?", username).First(&user)
	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			user = models.User{Username: username, BalanceCents: cfg.DemoStartingBalanceCents}
			db.DB.Create(&user)
		} else {
			_ = conn.Close()
			return
		}
	}
	c := &Client{conn: conn, send: make(chan []byte, 256), userID: user.ID}
	hub.register <- c
	c.sendJSON("user:me", map[string]any{"id": user.ID, "username": user.Username, "balanceCents": user.BalanceCents})
	c.sendJSON("round:state", engineState.snapshot())
	if b, _ := betsSnapshot(); b != nil {
		c.sendJSON("bets:update", b)
	}
	go c.writePump()
	go c.readPump()
}
func (c *Client) writePump() {
	for m := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, m); err != nil {
			break
		}
	}
	hub.unregister <- c
}
func (c *Client) readPump() {
	defer func() { hub.unregister <- c }()
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var pkt struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(data, &pkt); err != nil {
			continue
		}
		switch pkt.Type {
		case "bet:place":
			var p struct {
				AmountCents           int      `json:"amountCents"`
				AutoCashoutMultiplier *float64 `json:"autoCashoutMultiplier"`
			}
			if err := json.Unmarshal(pkt.Data, &p); err != nil {
				c.sendJSON("bet:error", map[string]any{"message": "invalid payload"})
				continue
			}
			if err := placeBet(c.userID, p.AmountCents, p.AutoCashoutMultiplier); err != nil {
				c.sendJSON("bet:error", map[string]any{"message": err.Error()})
			} else {
				c.sendJSON("bet:ok", map[string]any{"ok": true})
				broadcastBetsUpdate()
			}
		case "cashout:now":
			var p struct {
				BetID *string `json:"betId"`
			}
			_ = json.Unmarshal(pkt.Data, &p)
			if res, err := requestCashout(c.userID, p.BetID); err != nil {
				c.sendJSON("cashout:error", map[string]any{"message": err.Error()})
			} else if res == nil {
				c.sendJSON("cashout:error", map[string]any{"message": "No active bet to cash out"})
			} else {
				c.sendJSON("cashout:ok", res)
				broadcastBetsUpdate()
			}
		}
	}
}
func (c *Client) sendJSON(t string, v any) {
	b, _ := json.Marshal(map[string]any{"type": t, "data": v})
	select {
	case c.send <- b:
	default:
	}
}
func broadcastJSON(t string, v any) {
	b, _ := json.Marshal(map[string]any{"type": t, "data": v})
	hub.broadcast <- b
}
