package chessx

import (
	"errors"
	"fmt"
	"strings"

	"github.com/corentings/chess/v2"
)

func ValidateMove(pos *chess.Position, fromStr, toStr, promoStr string) (*chess.Move, error) {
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

func StartingPosition() string {
	return chess.StartingPosition().String()
}
