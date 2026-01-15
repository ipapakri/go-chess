package store

import "go-chess/redisx"

type Store struct {
	rdb *redisx.Client // this should become an interface
}

func New(rdb *redisx.Client) *Store { return &Store{rdb: rdb} }
