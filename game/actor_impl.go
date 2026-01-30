package game

import (
	"context"
	"fmt"
	"time"
)

type actorImpl struct {
	gameID string
	Store  SnapshotStore
	NowMs  func() int64
}

func newActor(gameID string, store SnapshotStore) *actorImpl {
	actorImpl := &actorImpl{gameID: gameID, Store: store}
	if actorImpl.NowMs == nil {
		actorImpl.NowMs = func() int64 { return time.Now().UnixMilli() }
	}
	return actorImpl
}

func (a *actorImpl) ApplyMove(ctx context.Context, in Move) (*GameState, error) {
	// Load current game state
	currentState, err := a.Store.LoadSnapshot(ctx, a.gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to load snapshot: %w", err)
	}

	// Prevent moves if game is already over
	if currentState.GameCondition.GameOver {
		return nil, fmt.Errorf("game is already over")
	}

	// Calculate time elapsed and update clocks
	nowMs := a.NowMs()
	lastMoveTs := currentState.ServerTs

	// Only deduct time if serverTs is set (game has started with both players)
	if lastMoveTs > 0 {
		elapsedMs := nowMs - lastMoveTs

		// Determine which player's clock to deduct from
		var currentPlayerClock string
		if currentState.Turn == "w" {
			currentPlayerClock = "whiteMs"
		} else {
			currentPlayerClock = "blackMs"
		}

		remainingTime := currentState.Clocks[currentPlayerClock] - elapsedMs
		if remainingTime <= 0 {
			// Time expired - player loses
			currentState.Clocks[currentPlayerClock] = 0
			currentState.GameCondition.GameOver = true
			currentState.GameCondition.Method = "Time"

			// Set outcome based on who ran out of time
			if currentState.Turn == "w" {
				currentState.GameCondition.Outcome = "0-1" // Black wins
			} else {
				currentState.GameCondition.Outcome = "1-0" // White wins
			}

			currentState.ServerTs = nowMs

			// Save game over state
			if err := a.Store.SaveSnapshot(ctx, a.gameID, currentState); err != nil {
				return nil, fmt.Errorf("failed to save timeout state: %w", err)
			}

			return currentState, fmt.Errorf("time expired for %s", currentState.Turn)
		}
		currentState.Clocks[currentPlayerClock] = remainingTime
	}

	// Apply the chess move
	newGameState, err := ApplyMove(currentState.FEN, in.From, in.To, in.Promotion)
	if err != nil {
		return nil, fmt.Errorf("invalid move: %w", err)
	}

	// Preserve clocks and update state
	newGameState.Clocks = currentState.Clocks
	newGameState.ServerTs = nowMs

	// Save the updated state
	if err := a.Store.SaveSnapshot(ctx, a.gameID, newGameState); err != nil {
		return nil, fmt.Errorf("failed to save snapshot: %w", err)
	}

	return newGameState, nil
}

func (a *actorImpl) JoinGame(ctx context.Context, gameID string, user string) (yourSide string, gameState *GameState, err error) {
	// Get current players
	whitePlr, blackPlr, err := a.Store.GetPlayers(ctx, gameID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get players: %w", err)
	}

	// Assign side: first player is white, second is black
	if whitePlr == "" {
		if err := a.Store.AddPresence(ctx, gameID, user); err != nil {
			return "", nil, fmt.Errorf("failed to add presence: %w", err)
		}

		if err := a.Store.SetPlayer(ctx, gameID, "white", user); err != nil {
			return "", nil, fmt.Errorf("failed to set player: %w", err)
		}
		yourSide = "w"
	} else if blackPlr == "" && whitePlr != user {
		if err := a.Store.AddPresence(ctx, gameID, user); err != nil {
			return "", nil, fmt.Errorf("failed to add presence: %w", err)
		}

		if err := a.Store.SetPlayer(ctx, gameID, "black", user); err != nil {
			return "", nil, fmt.Errorf("failed to set player: %w", err)
		}
		yourSide = "b"

		gameState, err := a.Store.LoadSnapshot(ctx, gameID)
		if err != nil {
			return "", nil, fmt.Errorf("failed to load snapshot: %w", err)
		}

		nowMs := a.NowMs()
		gameState.ServerTs = nowMs
		gameState.GameCondition.Status = "started"

		if err := a.Store.SaveSnapshot(ctx, gameID, gameState); err != nil {
			return "", nil, fmt.Errorf("failed to save snapshot: %w", err)
		}

		return yourSide, gameState, nil
	} else if whitePlr == user {
		yourSide = "w"
	} else if blackPlr == user {
		yourSide = "b"
	} else {
		yourSide = "spectator"
	}

	gameState, err = a.Store.LoadSnapshot(ctx, gameID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to load snapshot: %w", err)
	}

	return yourSide, gameState, nil
}

func (a *actorImpl) StartGame(ctx context.Context, gameID string) error {
	// Get current players
	whitePlr, blackPlr, err := a.Store.GetPlayers(ctx, gameID)
	if err != nil {
		return fmt.Errorf("failed to get players: %w", err)
	}

	// Only start if both players are present
	if whitePlr == "" || blackPlr == "" {
		return fmt.Errorf("cannot start game: need both players")
	}

	// Load current game state
	gameState, err := a.Store.LoadSnapshot(ctx, gameID)
	if err != nil {
		return fmt.Errorf("failed to load snapshot: %w", err)
	}

	// Initialize server timestamp to start the clocks
	nowMs := a.NowMs()
	gameState.ServerTs = nowMs

	// Save the updated state
	if err := a.Store.SaveSnapshot(ctx, gameID, gameState); err != nil {
		return fmt.Errorf("failed to save snapshot: %w", err)
	}

	return nil
}

func (a *actorImpl) CreateGame(ctx context.Context, gameID string) error {

	err := a.Store.CreateGame(ctx, gameID)
	if err != nil {
		return fmt.Errorf("failed to create game: %w", err)
	}

	return nil
}
