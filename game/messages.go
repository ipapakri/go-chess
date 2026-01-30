package game

// CapturedPieces represents pieces captured by each side
type CapturedPieces struct {
	White []string `json:"white"` // pieces captured by white (black pieces)
	Black []string `json:"black"` // pieces captured by black (white pieces)
}

// GameStatus represents the current game state
type GameCondition struct {
	IsInCheck   bool   `json:"isInCheck"`
	IsCheckmate bool   `json:"isCheckmate"`
	IsStalemate bool   `json:"isStalemate"`
	IsDraw      bool   `json:"isDraw"`
	Outcome     string `json:"outcome"` // "1-0", "0-1", "1/2-1/2", or ""
	Method      string `json:"method"`  // "Checkmate", "Stalemate", "Draw", etc.
	GameOver    bool   `json:"gameOver"`
	Status      string `json:"status"` // "active", "completed", "aborted", etc.
}

type GameState struct {
	FEN            string           `json:"fen"`
	GameCondition  GameCondition    `json:"gameCondition"`
	CapturedPieces *CapturedPieces  `json:"capturedPieces,omitempty"`
	ServerTs       int64            `json:"serverTs"`
	Clocks         map[string]int64 `json:"clocks"`
	Ply            int              `json:"ply"`
	Turn           string           `json:"turn"`
	Players        *Players         `json:"players,omitempty"`
}

type Players struct {
	White string `json:"white,omitempty"`
	Black string `json:"black,omitempty"`
}

type Move struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Promotion string `json:"promotion,omitempty"`
	By        string `json:"by,omitempty"`
}
