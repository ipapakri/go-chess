package gateway

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Rooms struct {
	mu    sync.RWMutex
	rooms map[string]map[*websocket.Conn]bool
}

func NewRooms() *Rooms {
	return &Rooms{rooms: make(map[string]map[*websocket.Conn]bool)}
}

func (r *Rooms) Join(gameID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.rooms[gameID]; !ok {
		r.rooms[gameID] = make(map[*websocket.Conn]bool)
	}
	r.rooms[gameID][conn] = true
}

func (r *Rooms) Leave(gameID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rooms[gameID], conn)
	if len(r.rooms[gameID]) == 0 {
		delete(r.rooms, gameID)
	}
}

func (r *Rooms) GetConnections(gameID string) []*websocket.Conn {
	r.mu.RLock()
	defer r.mu.RUnlock()

	connections := make([]*websocket.Conn, 0, len(r.rooms[gameID]))
	for conn := range r.rooms[gameID] {
		connections = append(connections, conn)
	}
	return connections
}

func (r *Rooms) IsEmpty(gameID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.rooms[gameID]) == 0
}
