package game

import (
	"fmt"
	"go-chess/chessx"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
)

// func Update
func ApplyMove(fen, from, to, promo string) (*GameState, error) {
	pos := new(chess.Position)
	if err := pos.UnmarshalText([]byte(fen)); err != nil {
		return nil, fmt.Errorf("invalid fen: %w", err)
	}

	move, err := chessx.ValidateMove(pos, from, to, promo)
	if err != nil {
		return nil, err
	}

	newPos := pos.Update(move)
	gameState, err := getGameState(newPos, move)
	if err != nil {
		return nil, err
	}

	return &gameState, nil
}

func getGameState(pos *chess.Position, move *chess.Move) (GameState, error) {
	gameState := GameState{}

	gameState.FEN = pos.String()
	gameState.Ply = pos.Ply()
	gameState.Turn = pos.Turn().String()
	//gameState.Clocks = pos.Clocks()
	gameState.ServerTs = time.Now().UnixMilli()
	gameState.CapturedPieces = calculateCapturedPieces(pos)
	gameCondition, err := getGameCondition(pos, move)
	if err != nil {
		return GameState{}, err
	}
	gameState.GameCondition = gameCondition
	return gameState, nil
}

func getGameCondition(pos *chess.Position, move *chess.Move) (GameCondition, error) {
	gameStatus := GameCondition{}

	positionStatus := pos.Status()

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

// calculateCapturedPieces compares current position with starting position to determine captured pieces
func calculateCapturedPieces(pos *chess.Position) *CapturedPieces {
	// Starting material count
	startingPieces := map[chess.PieceType]int{
		chess.Pawn:   8,
		chess.Knight: 2,
		chess.Bishop: 2,
		chess.Rook:   2,
		chess.Queen:  1,
	}

	// Count current pieces on board
	whitePieces := make(map[chess.PieceType]int)
	blackPieces := make(map[chess.PieceType]int)

	board := pos.Board()
	for sq := chess.A1; sq <= chess.H8; sq++ {
		piece := board.Piece(sq)
		if piece != chess.NoPiece {
			pieceType := piece.Type()
			pieceColor := piece.Color()

			if pieceType != chess.King { // Don't count kings
				if pieceColor == chess.White {
					whitePieces[pieceType]++
				} else {
					blackPieces[pieceType]++
				}
			}
		}
	}

	captured := &CapturedPieces{
		White: []string{}, // pieces captured BY white (black pieces)
		Black: []string{}, // pieces captured BY black (white pieces)
	}

	// Calculate captured black pieces (captured by white)
	for pieceType, startCount := range startingPieces {
		currentCount := blackPieces[pieceType]
		capturedCount := startCount - currentCount
		for range capturedCount {
			captured.White = append(captured.White, pieceTypeToString(pieceType, chess.Black))
		}
	}

	// Calculate captured white pieces (captured by black)
	for pieceType, startCount := range startingPieces {
		currentCount := whitePieces[pieceType]
		capturedCount := startCount - currentCount
		for range capturedCount {
			captured.Black = append(captured.Black, pieceTypeToString(pieceType, chess.White))
		}
	}

	return captured
}

// pieceTypeToString converts a piece type to its string representation for display
func pieceTypeToString(pt chess.PieceType, color chess.Color) string {
	// Map piece types to their symbols (using lowercase for black, uppercase for white)
	pieceMap := map[chess.PieceType]string{
		chess.Pawn:   "p",
		chess.Knight: "n",
		chess.Bishop: "b",
		chess.Rook:   "r",
		chess.Queen:  "q",
	}

	symbol := pieceMap[pt]
	if color == chess.White {
		symbol = strings.ToUpper(symbol)
	}
	return symbol
}

func StartingPosition() string {
	return chess.StartingPosition().String()
}

// GetStatusFromFEN creates a GameStatus from a FEN string without making a move
func GetStatusFromFEN(fen string) (*GameState, error) {
	pos := new(chess.Position)
	if err := pos.UnmarshalText([]byte(fen)); err != nil {
		return nil, fmt.Errorf("invalid fen: %w", err)
	}

	gameState := GameState{
		FEN:            fen,
		CapturedPieces: calculateCapturedPieces(pos),
		ServerTs:       time.Now().UnixMilli(),
	}

	return &gameState, nil
}
