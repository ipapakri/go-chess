package gateway

import "go-chess/game"

type ClientMsg struct {
	T           string `json:"t"` // "join" | "make_move" | "resync"
	GameID      string `json:"gameId"`
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
	Promotion   string `json:"promotion,omitempty"`
	LastSeenPly int    `json:"lastSeenPly,omitempty"`
	FromXID     string `json:"fromStreamId,omitempty"` // for resync from Redis Stream id
	MsgID       string `json:"msgId,omitempty"`        // idempotency (not fully used here)
	User        string `json:"user,omitempty"`
	Message     string `json:"message,omitempty"` // Add this for chat
}

type StatePayload struct {
	T        string           `json:"t"` // "state" | "diff" | "error"`
	GameID   string           `json:"gameId"`
	Ply      int              `json:"ply"`
	LastMove *Move            `json:"lastMove,omitempty"`
	Turn     string           `json:"turn"`
	Clocks   map[string]int   `json:"clocks"`
	ServerTs int64            `json:"serverTs"`
	Players  *Players         `json:"players,omitempty"`
	YourSide string           `json:"yourSide,omitempty"`
	Status   *game.GameStatus `json:"status,omitempty"`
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
