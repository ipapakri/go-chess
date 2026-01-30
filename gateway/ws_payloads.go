package gateway

import "go-chess/game"

type Base struct {
	T      string `json:"t"`
	GameID string `json:"gameId"`
}

type ClientMsg struct {
	Base
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
	Promotion   string `json:"promotion,omitempty"`
	LastSeenPly int    `json:"lastSeenPly,omitempty"`
	FromXID     string `json:"fromStreamId,omitempty"` // for resync from Redis Stream id
	MsgID       string `json:"msgId,omitempty"`        // idempotency (not fully used here)
	User        string `json:"user,omitempty"`
	Message     string `json:"message,omitempty"` // Add this for chat
	Token       string `json:"token,omitempty"`
}

type JoinResponse struct {
	Base
	YourSide  string          `json:"yourSide"`
	Players   *Players        `json:"players,omitempty"`
	GameState *game.GameState `json:"gameState,omitempty"`
	Token     string          `json:"token,omitempty"`
}

type MoveResponse struct {
	Base
	LastMove  *game.Move      `json:"lastMove,omitempty"`
	Players   *Players        `json:"players,omitempty"`
	YourSide  string          `json:"yourSide,omitempty"`
	GameState *game.GameState `json:"gameState,omitempty"`
}

type ErrorResponse struct {
	Base
	Error     string          `json:"error"`
	Detail    string          `json:"detail,omitempty"`
	GameState *game.GameState `json:"gameState,omitempty"`
}

type ChatResponse struct {
	Base
	User    string `json:"user"`
	Message string `json:"message"`
}

type StatePayload struct {
	T         string          `json:"t"` // "state" | "diff" | "error"`
	GameID    string          `json:"gameId"`
	LastMove  *game.Move      `json:"lastMove,omitempty"`
	Players   *Players        `json:"players,omitempty"`
	YourSide  string          `json:"yourSide,omitempty"`
	GameState *game.GameState `json:"gameState,omitempty"`
}

type Players struct {
	White string `json:"white,omitempty"`
	Black string `json:"black,omitempty"`
}
