package game

import (
	"go-chess/redisx"
	"sync"
)

type RouterInMem struct {
	mu        sync.RWMutex
	actors    map[string]*actorImpl
	store     *SnapshotStore
	publisher *redisx.Publisher
}

func NewRouterInMem(store *SnapshotStore, publisher *redisx.Publisher) *RouterInMem {
	return &RouterInMem{actors: make(map[string]*actorImpl), store: store, publisher: publisher}
}

func (r *RouterInMem) ActorFor(gameID string) Actor {
	r.mu.RLock()
	a := r.actors[gameID]
	r.mu.RUnlock()
	if a != nil {
		return a
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if a = r.actors[gameID]; a != nil {
		return a
	}
	a = newActor(gameID, r.store, r.publisher)
	r.actors[gameID] = a
	return a
}
