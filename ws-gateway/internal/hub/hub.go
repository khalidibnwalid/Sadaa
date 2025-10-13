package hub

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// for now
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	clients     map[*client]byte // permissions
	broadcast   chan []byte
	subscribe   chan *client
	unsubscribe chan *client
	mu          sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		broadcast:   make(chan []byte),
		subscribe:   make(chan *client),
		unsubscribe: make(chan *client),
		clients:     make(map[*client]byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.subscribe:
			h.mu.Lock()
			h.clients[client] = 0
			h.mu.Unlock()
		case client := <-h.unsubscribe:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

// ServeWs handler for websocket requests
func (h *Hub) ServeWs(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	c := &client{hub: h, conn: conn, send: make(chan []byte, 256)}
	h.subscribe <- c // subscribe

	// Allow collection of memory referenced by the caller by doing all work in
	go c.writePump()
	go c.readPump()
}

type HubsManager struct {
	hubs map[string]*Hub
	mu   sync.Mutex
}

func NewHubsManager() *HubsManager {
	return &HubsManager{
		hubs: make(map[string]*Hub),
	}
}

// GetHub returns a hub by name, creating it if it doesn't exist.
func (hm *HubsManager) GetHub(name string) *Hub {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	if h, ok := hm.hubs[name]; ok {
		return h
	}
	h := NewHub()
	hm.hubs[name] = h
	go h.Run()
	return h
}

