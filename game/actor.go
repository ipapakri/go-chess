package game

import "context"

type Actor interface {
	ApplyMove(ctx context.Context, in Move) (*GameState, error)
	JoinGame(ctx context.Context, gameID string, user string) (yourSide string, gameState *GameState, err error)
	StartGame(ctx context.Context, gameID string) error
	CreateGame(ctx context.Context, gameID string) error
	// Add more: OfferDraw, Resign, Pause, ResyncSince, etc.
}

type SnapshotStore interface {
	LoadSnapshot(ctx context.Context, gameID string) (*GameState, error)
	SaveSnapshot(ctx context.Context, gameID string, state *GameState) error

	AddPresence(ctx context.Context, gameID string, user string) error
	GetPlayers(ctx context.Context, gameID string) (white, black string, err error)
	SetPlayer(ctx context.Context, gameID, side, user string) error
	// Add other methods if needed by game logic

	AppendMoveToStream(ctx context.Context, gameID string, move *Move, state *GameState) error

	CreateGame(ctx context.Context, gameID string) error
}

type Publisher interface {
	PublishEvent(ctx context.Context, channel string, event interface{}) error
}

type Router interface {
	ActorFor(gameID string) Actor
}
