package game

import (
	"errors"
	"fmt"
	"strings"

	"github.com/corentings/chess/v2"
)

// GameStatus represents the current game state
type GameStatus struct {
	FEN         string `json:"fen"`
	IsInCheck   bool   `json:"isInCheck"`
	IsCheckmate bool   `json:"isCheckmate"`
	IsStalemate bool   `json:"isStalemate"`
	IsDraw      bool   `json:"isDraw"`
	Outcome     string `json:"outcome"` // "1-0", "0-1", "1/2-1/2", or ""
	Method      string `json:"method"`  // "Checkmate", "Stalemate", "Draw", etc.
	GameOver    bool   `json:"gameOver"`
}

//func Update

func ApplyMove(fen, from, to, promo string) (*GameStatus, error) {
	pos := new(chess.Position)
	if err := pos.UnmarshalText([]byte(fen)); err != nil {
		return nil, fmt.Errorf("invalid fen: %w", err)
	}

	move, err := validateMove(pos, from, to, promo)
	if err != nil {
		return nil, err
	}

	newPos := pos.Update(move)
	gameStatus, err := getGameStatus(newPos, move)
	if err != nil {
		return nil, err
	}

	return &gameStatus, nil
}

func getGameStatus(pos *chess.Position, move *chess.Move) (GameStatus, error) {
	gameStatus := GameStatus{}

	positionStatus := pos.Status()

	gameStatus.FEN = pos.String()
	gameStatus.IsInCheck = move.HasTag(chess.Check)
	gameStatus.IsCheckmate = positionStatus == chess.Checkmate
	gameStatus.IsStalemate = positionStatus == chess.Stalemate
	gameStatus.IsDraw = positionStatus == chess.Stalemate // add other conditions
	gameStatus.GameOver = gameStatus.IsCheckmate || gameStatus.IsStalemate || gameStatus.IsDraw
	if gameStatus.GameOver && pos.Turn() == chess.Black {
		gameStatus.Outcome = "1-0"
	} else if gameStatus.GameOver && pos.Turn() == chess.White {
		gameStatus.Outcome = "0-1"
	} else if gameStatus.GameOver && gameStatus.IsDraw {
		gameStatus.Outcome = "1/2-1/2"
	} else {
		gameStatus.Outcome = "in_progress"
	}

	return gameStatus, nil
}

func StartingPosition() string {
	return chess.StartingPosition().String()
}

func validateMove(pos *chess.Position, fromStr, toStr, promoStr string) (*chess.Move, error) {
	from := strings.ToLower(strings.TrimSpace(fromStr))
	to := strings.ToLower(strings.TrimSpace(toStr))
	//promo := strings.ToLower(strings.TrimSpace(promoStr)) // "", "q","r","b","n"

	// Find matching legal moves
	var move chess.Move
	fmt.Printf("from: %s, to: %s\n", from, to)
	for _, m := range pos.ValidMoves() {
		fmt.Printf("%+v\n", m)
		if m.S1().String() != from || m.S2().String() != to {
			continue
		}
		// Promotion filtering (Promo() is PieceType)
		/*if promo != "" {
			if pieceTypeToPromoLetter(m.Promo()) != promo {
				continue
			}
		}*/
		move = m
	}

	if move.S1() == move.S2() {
		fmt.Println("Invalid move")
		return nil, errors.New("invalid move")
	}

	return &move, nil
}

/*
func ApplyMoveFEN(fen, from, to, promo string) (string, error) {
	// Parse FEN -> Position (Position.UnmarshalText assumes FEN)
	pos := new(chess.Position)
	if err := pos.UnmarshalText([]byte(fen)); err != nil {
		return "", fmt.Errorf("invalid fen: %w", err)
	}

	from = strings.ToLower(strings.TrimSpace(from))
	to = strings.ToLower(strings.TrimSpace(to))
	promo = strings.ToLower(strings.TrimSpace(promo)) // "", "q","r","b","n"

	// Find matching legal moves
	var matches []chess.Move
	for _, m := range pos.ValidMoves() {
		if m.S1().String() != from || m.S2().String() != to {
			continue
		}
		// Promotion filtering (Promo() is PieceType)
		if promo != "" {
			if pieceTypeToPromoLetter(m.Promo()) != promo {
				continue
			}
		}
		matches = append(matches, m)
	}

	if len(matches) == 0 {
		return "", errors.New("illegal move for this FEN (or missing/incorrect promotion)")
	}
	if len(matches) > 1 {
		// Usually only happens on promotions when promo wasn't specified.
		var opts []string
		for _, m := range matches {
			opts = append(opts, from+to+pieceTypeToPromoLetter(m.Promo()))
		}
		return "", fmt.Errorf("ambiguous move; specify promotion. Options: %v", opts)
	}

	// Apply (Update is not validated, but we used a validated move from ValidMoves)
	newPos := pos.Update(&matches[0])
	return newPos.String(), nil
}*/
