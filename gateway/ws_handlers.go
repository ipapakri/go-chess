package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"go-chess/game"
	"go-chess/redisx"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

type wsConnection struct {
	conn   *websocket.Conn
	server *Server
	ctx    context.Context
}

func (s *Server) handleWS(rw http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true }, // dev only
	}
	c, err := upgrader.Upgrade(rw, r, nil)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	defer c.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	wsc := &wsConnection{
		conn:   c,
		server: s,
		ctx:    ctx,
	}

	// Reader loop
	for {
		_, data, err := c.ReadMessage()
		if err != nil {
			log.Println("ws read:", err)
			return
		}
		var msg ClientMsg
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Println("bad json:", err)
			continue
		}

		fmt.Printf("%+v\n", msg)

		if err := wsc.handleMessage(msg); err != nil {
			log.Println("error handling message:", err)
			continue
		}
	}
}

func (wsc *wsConnection) handleMessage(msg ClientMsg) error {

	switch msg.T {
	case "join":
		return wsc.handleJoin(msg)
	case "make_move":
		return wsc.handleMakeMove(msg)
	case "resync":
		return wsc.handleResync(msg)
	case "chat":
		return wsc.handleChat(msg)
	}

	return nil
}

func (wsc *wsConnection) handleJoin(msg ClientMsg) error {
	gameID := msg.GameID
	var yourSide string
	var gameState *game.GameState
	var err error

	actor := wsc.server.router.ActorFor(gameID)
	if msg.User != "" {
		if yourSide, gameState, err = actor.JoinGame(wsc.ctx, gameID, msg.User); err != nil {
			return err
		}
	}

	wsc.server.rooms.Join(gameID, wsc.conn)
	if err := wsc.server.fanout.SubscribeToGame(gameID); err != nil {
		return err
	}

	role := "player"
	if yourSide == "spectator" {
		role = "spectator"
	}
	token, err := wsc.server.jwtManager.GenerateToken(msg.User, gameID, yourSide, role, 24*time.Hour)
	if err != nil {
		log.Printf("Failed to generate JWT: %v", err)
		writeError(wsc.conn, gameID, "jwt_error: "+err.Error(), "")
		return err
	}

	// Send current snapshot
	joinResponse := JoinResponse{
		Base: Base{
			T:      "join_response",
			GameID: gameID,
		},
		YourSide:  yourSide,
		Token:     token,
		GameState: gameState,
	}
	b, _ := json.Marshal(joinResponse)
	_ = wsc.conn.WriteMessage(websocket.TextMessage, b)

	/*if err := wsc.broadcastSnapshot(gameID); err != nil {
		log.Println("broadcast error:", err)
	}*/

	//white, black, _ := wsc.server.loadPlayers(wsc.ctx, gameID)

	// Create and publish state payload
	statePayload := StatePayload{
		Base: Base{
			T:      "state",
			GameID: gameID,
		},
		GameState: gameState,
	}
	payloadBytes, _ := json.Marshal(statePayload)
	_ = wsc.server.rdb.Publish(wsc.ctx, redisx.KUpdates(gameID), payloadBytes)
	return nil
}

func (wsc *wsConnection) handleMakeMove(msg ClientMsg) error {
	gameID := msg.GameID
	actor := wsc.server.router.ActorFor(gameID)
	mv := &game.Move{From: msg.From, To: msg.To, Promotion: msg.Promotion, By: msg.User}
	gameState, err := actor.ApplyMove(wsc.ctx, *mv)
	if err != nil {
		writeError(wsc.conn, gameID, "apply_error: "+err.Error(), "")
		return err
	}

	statePayload := StatePayload{
		Base: Base{
			T:      "state",
			GameID: gameID,
		},
		GameState: gameState,
	}
	payloadBytes, _ := json.Marshal(statePayload)
	_ = wsc.server.rdb.Publish(wsc.ctx, redisx.KUpdates(gameID), payloadBytes)
	return nil
}

func (wsc *wsConnection) handleResync(msg ClientMsg) error {
	_ = msg
	return nil
}

func (wsc *wsConnection) handleChat(msg ClientMsg) error {
	chatPayload := map[string]interface{}{
		"t":       "chat",
		"user":    msg.User,
		"message": msg.Message,
	}
	chatJSON, _ := json.Marshal(chatPayload)
	wsc.server.rdb.Publish(wsc.ctx, redisx.KMessages(msg.GameID), chatJSON)
	return nil
}

func (s Server) applyMove(ctx context.Context, msg ClientMsg) (StatePayload, error) {
	/*
		// Load current snapshot
		st, err := s.loadSnapshot(ctx, msg.GameID)
		if err != nil {
			return st, err
		}

		// Prevent moves if game is already over
		if st.Status.GameOver {
			return st, fmt.Errorf("game is already over")
		}

		// Calculate time elapsed since last move and deduct from current player's clock
		nowMs := time.Now().UnixMilli()
		lastMoveTs := st.ServerTs
		elapsedMs := int(nowMs - lastMoveTs)

		// Deduct time from the player who is currently moving (before turn swap)
		var movedPlayerClock string
		if st.Turn == "white" {
			movedPlayerClock = "whiteMs"
		} else {
			movedPlayerClock = "blackMs"
		}

		remainingTime := st.Clocks[movedPlayerClock] - elapsedMs
		if remainingTime <= 0 {
			// Time expired - player loses, mark game as over
			st.Clocks[movedPlayerClock] = 0
			st.Status.GameOver = true
			st.Status.Method = "Time"

			// Set outcome based on who ran out of time
			if st.Turn == "white" {
				st.Status.Outcome = "0-1" // Black wins
			} else {
				st.Status.Outcome = "1-0" // White wins
			}

			st.ServerTs = nowMs

			// Save game over state to Redis
			err := s.rdb.HSet(ctx, redisx.KState(msg.GameID), map[string]interface{}{
				"fen":      st.Status.FEN,
				"ply":      st.Ply,
				"turn":     st.Turn,
				"whiteMs":  st.Clocks["whiteMs"],
				"blackMs":  st.Clocks["blackMs"],
				"serverTs": st.ServerTs,
				"gameOver": true,
				"outcome":  st.Status.Outcome,
				"method":   st.Status.Method,
			})
			if err != nil {
				return st, err
			}

			// Broadcast game over to all clients
			payload := StatePayload{
				T:        "state",
				GameID:   msg.GameID,
				Ply:      st.Ply,
				Turn:     st.Turn,
				Clocks:   st.Clocks,
				ServerTs: st.ServerTs,
				Players:  st.Players,
				Status:   st.Status,
			}
			b, _ := json.Marshal(payload)
			_ = s.rdb.Publish(ctx, redisx.KUpdates(msg.GameID), b)

			return st, fmt.Errorf("time expired for %s", st.Turn)
		}
		st.Clocks[movedPlayerClock] = remainingTime

		// Naive FEN update placeholder (use real FEN from rules engine in production)
		gameStatus, err := game.ApplyMove(st.Status.FEN, msg.From, msg.To, msg.Promotion)
		fmt.Printf("%+v\n", gameStatus)
		if err != nil {
			log.Println("Move validation error:", err)
			return st, err
		}

		st.Status = gameStatus

		// Increment ply + naive turn swap
		st.Ply++
		if st.Turn == "white" {
			st.Turn = "black"
		} else {
			st.Turn = "white"
		}

		mv := &Move{From: msg.From, To: msg.To, Promotion: msg.Promotion, By: msg.User}
		st.LastMove = mv
		st.ServerTs = nowMs

		// 1) Append to Redis Stream (history for resync)
		values := map[string]interface{}{
			"ply":   st.Ply,
			"from":  msg.From,
			"to":    msg.To,
			"promo": msg.Promotion,
			"by":    msg.User,
			"fen":   st.Status.FEN,
			"turn":  st.Turn,
		}
		_, err = s.rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: redisx.KMoves(msg.GameID),
			Values: values,
			MaxLen: 5000,
			Approx: true,
		})
		if err != nil {
			return st, err
		}

		// 2) Update snapshot (Hash)
		fmt.Println(st.Status.FEN)
		err = s.rdb.HSet(ctx, redisx.KState(msg.GameID), map[string]interface{}{
			"fen":      st.Status.FEN,
			"ply":      st.Ply,
			"turn":     st.Turn,
			"whiteMs":  st.Clocks["whiteMs"],
			"blackMs":  st.Clocks["blackMs"],
			"serverTs": st.ServerTs,
		})
		if err != nil {
			return st, err
		}

		// 3) Publish compact update (Pub/Sub -> WS fanout)
		payload := StatePayload{
			T:        "state",
			GameID:   msg.GameID,
			Ply:      st.Ply,
			LastMove: mv,
			Turn:     st.Turn,
			Clocks:   st.Clocks,
			ServerTs: st.ServerTs,
			Players:  st.Players,
			Status:   gameStatus,
		}
		b, _ := json.Marshal(payload)
		if err := s.rdb.Publish(ctx, redisx.KUpdates(msg.GameID), b); err != nil {
			return st, err
		}

		return payload, nil*/
	return StatePayload{}, nil
}

func writeError(c *websocket.Conn, gameID, msg, fen string) {
	_ = c.WriteMessage(websocket.TextMessage, []byte(`{"t":"error","gameId":"`+gameID+`","detail":"`+msg+`","status":{"fen":"`+fen+`"}}`))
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

func derefOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
