package game

import (
	"sync"
)

type RouterInMem struct {
	mu     sync.RWMutex
	actors map[string]*actorImpl
	store  SnapshotStore
}

func NewRouterInMem(store SnapshotStore) *RouterInMem {
	return &RouterInMem{actors: make(map[string]*actorImpl), store: store}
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
	a = newActor(gameID, r.store)
	r.actors[gameID] = a
	return a
}
