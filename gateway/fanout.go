package gateway

import (
	"context"
	"fmt"
	"go-chess/redisx"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type Fanout struct {
	rdb   *redisx.Client
	ctx   context.Context
	rooms *Rooms

	mu            sync.Mutex
	subscriptions map[string]*redis.PubSub
}

func NewFanout(ctx context.Context, rdb *redisx.Client, rooms *Rooms) *Fanout {
	return &Fanout{
		ctx:           ctx,
		rdb:           rdb,
		rooms:         rooms,
		subscriptions: make(map[string]*redis.PubSub),
	}
}

func (f *Fanout) SubscribeToGame(gameID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, ok := f.subscriptions[gameID]; ok {
		return nil
	}

	ps := f.rdb.Subscribe(f.ctx, redisx.KUpdates(gameID), redisx.KMessages(gameID))
	f.subscriptions[gameID] = ps

	go f.fanoutToRoom(gameID, ps)

	fmt.Println("Started fanout for game %s", gameID)
	return nil
}

func (f *Fanout) fanoutToRoom(gameID string, pubSub *redis.PubSub) {
	defer f.cleanup(gameID, pubSub)

	ch := pubSub.Channel()
	for m := range ch {
		connections := f.rooms.GetConnections(gameID)
		for _, conn := range connections {
			go func(conn *websocket.Conn) {
				err := conn.WriteMessage(websocket.TextMessage, []byte(m.Payload))
				if err != nil {
					fmt.Printf("Error writing message to connection: %s", err)
				}
			}(conn)
		}

		if len(connections) == 0 {
			fmt.Printf("No connections found for game %s, closing pubsub", gameID)
			return
		}
	}

}

func (f *Fanout) cleanup(gameID string, pubSub *redis.PubSub) {
	f.mu.Lock()
	defer f.mu.Unlock()

	pubSub.Close()
	delete(f.subscriptions, gameID)
	fmt.Printf("Cleaned up fanout for game %s", gameID)
}

func (f *Fanout) UnsubscribeFromGame(gameID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ps, ok := f.subscriptions[gameID]; ok {
		ps.Close()
		delete(f.subscriptions, gameID)
	}
	return nil
}

// ensurePubSub sets up the pubsub subscription if not already done
/*func (wsc *wsConnection) ensurePubSub(gameID string) error {
	if wsc.pubSub != nil {
		return nil
	}

	wsc.pubSub = wsc.server.rdb.Subscribe(wsc.ctx, redisx.KUpdates(gameID), redisx.KMessages(gameID))
	fmt.Println("ps is nil")

	// Bridge pubsub -> websocket
	go wsc.bridgePubSubToWebSocket()

	return nil
}

// bridgePubSubToWebSocket forwards pubsub messages to the websocket connection
func (wsc *wsConnection) bridgePubSubToWebSocket() {
	ch := wsc.pubSub.Channel()
	for m := range ch {
		// Forward updates to this socket
		_ = wsc.conn.WriteMessage(websocket.TextMessage, []byte(m.Payload))
	}
}

// broadcastSnapshot loads and broadcasts the current game state to all clients
func (wsc *wsConnection) broadcastSnapshot(gameID string) error {
	broadcastSt, err := wsc.server.loadSnapshot(wsc.ctx, gameID)
	if err != nil {
		return err
	}
	broadcastSt.YourSide = "" // Don't include YourSide in broadcast
	broadcastB, _ := json.Marshal(broadcastSt)
	return wsc.server.rdb.Publish(wsc.ctx, redisx.KUpdates(gameID), broadcastB)
}*/
