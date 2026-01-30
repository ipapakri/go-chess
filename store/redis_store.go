package store

import (
	"context"
	"go-chess/game"
	"go-chess/redisx"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	rdb *redisx.Client
}

func NewRedisStore(rdb *redisx.Client) *RedisStore {
	return &RedisStore{rdb: rdb}
}

func (s *RedisStore) LoadSnapshot(ctx context.Context, gameID string) (*game.GameState, error) {
	m, err := s.rdb.HGetAll(ctx, redisx.KState(gameID))
	if err != nil {
		return nil, err
	}

	// Defaults for a new game
	fen := m["fen"]
	if fen == "" {
		fen = game.StartingPosition()
	}

	// Get game state from FEN
	gameState, err := game.GetStatusFromFEN(fen)
	if err != nil {
		return nil, err
	}

	// Populate additional fields from Redis
	gameState.Ply = atoiDefault(m["ply"], 0)
	gameState.Turn = m["turn"]
	if gameState.Turn == "" {
		gameState.Turn = "white"
	}

	// Initialize clocks
	gameState.Clocks = map[string]int64{
		"whiteMs": int64(atoiDefault(m["whiteMs"], 600000)),
		"blackMs": int64(atoiDefault(m["blackMs"], 600000)),
	}

	// Load serverTs from Redis
	gameState.ServerTs = int64(atoiDefault(m["serverTs"], 0))

	// Check if game is over
	if m["gameOver"] == "true" || m["gameOver"] == "1" {
		gameState.GameCondition.GameOver = true
		gameState.GameCondition.Outcome = m["outcome"]
		gameState.GameCondition.Method = m["method"]
	}

	return gameState, nil
}

func (s *RedisStore) SaveSnapshot(ctx context.Context, gameID string, state *game.GameState) error {
	fields := map[string]interface{}{
		"fen":      state.FEN,
		"ply":      state.Ply,
		"turn":     state.Turn,
		"whiteMs":  state.Clocks["whiteMs"],
		"blackMs":  state.Clocks["blackMs"],
		"serverTs": state.ServerTs,
		"gameOver": state.GameCondition.GameOver,
		"outcome":  state.GameCondition.Outcome,
		"method":   state.GameCondition.Method,
	}

	return s.rdb.HSet(ctx, redisx.KState(gameID), fields)
}

func (s *RedisStore) AppendMoveToStream(ctx context.Context, gameID string, move *game.Move, state *game.GameState) error {
	values := map[string]interface{}{
		"ply":   state.Ply,
		"from":  move.From,
		"to":    move.To,
		"promo": move.Promotion,
		"by":    move.By,
		"fen":   state.FEN,
		"turn":  state.Turn,
	}
	_, err := s.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: redisx.KMoves(gameID),
		Values: values,
		MaxLen: 5000,
		Approx: true,
	})
	return err
}

func (s *RedisStore) AddPresence(ctx context.Context, gameID string, user string) error {
	if err := s.rdb.SAdd(ctx, redisx.KPresence(gameID), user); err != nil {
		return err
	}
	return s.rdb.Expire(ctx, redisx.KPresence(gameID), 10*time.Minute)
}

func (s *RedisStore) GetPlayers(ctx context.Context, gameID string) (white, black string, err error) {
	white, err = s.rdb.HGet(ctx, redisx.KState(gameID), "white")
	if err != nil && err != redis.Nil {
		return "", "", err
	}
	black, err = s.rdb.HGet(ctx, redisx.KState(gameID), "black")
	if err != nil && err != redis.Nil {
		return "", "", err
	}
	return white, black, nil
}

func (s *RedisStore) SetPlayer(ctx context.Context, gameID, side, user string) error {
	return s.rdb.HSet(ctx, redisx.KState(gameID), side, user)
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
