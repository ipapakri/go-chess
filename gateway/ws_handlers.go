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
	"github.com/redis/go-redis/v9"
)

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

	//var gameID string
	var ps *redis.PubSub
	defer func() {
		if ps != nil {
			_ = ps.Close()
		}
	}()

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

		switch msg.T {
		case "join":
			// Minimal join: record presence and send snapshot
			gameID := msg.GameID
			var yourSide string
			if msg.User != "" {
				// Get current players
				whitePlr, _ := s.rdb.HGet(ctx, redisx.KState(gameID), "white")
				blackPlr, _ := s.rdb.HGet(ctx, redisx.KState(gameID), "black")

				// Assign side: first player is white, second is black
				if whitePlr == "" {
					s.rdb.HSet(ctx, redisx.KState(gameID), "white", msg.User)
					yourSide = "white"
				} else if blackPlr == "" && whitePlr != msg.User {
					s.rdb.HSet(ctx, redisx.KState(gameID), "black", msg.User)
					yourSide = "black"
				} else if whitePlr == msg.User {
					yourSide = "white"
				} else if blackPlr == msg.User {
					yourSide = "black"
				} else {
					yourSide = "spectator"
				}
				_ = s.rdb.SAdd(ctx, redisx.KPresence(gameID), msg.User)
				_ = s.rdb.Expire(ctx, redisx.KPresence(gameID), 10*time.Minute)
			}
			// Lazy subscribe this connection to Pub/Sub for this game
			if ps == nil {
				ps = s.rdb.Subscribe(ctx, redisx.KUpdates(gameID), redisx.KMessages(gameID))
				fmt.Println("ps is nil")
				// Bridge pubsub -> websocket
				go func() {
					ch := ps.Channel()
					for m := range ch {
						// Forward updates to this socket
						_ = c.WriteMessage(websocket.TextMessage, []byte(m.Payload))
					}
				}()
			}
			// Send current snapshot
			st, err := s.loadSnapshot(ctx, gameID)
			if err != nil {
				writeError(c, gameID, "snapshot_error: "+err.Error(), game.StartingPosition())
				continue
			}
			st.YourSide = yourSide
			b, _ := json.Marshal(st)
			_ = c.WriteMessage(websocket.TextMessage, b)

		case "make_move":
			fmt.Println("make_move")
			// Apply move -> write to Streams/Hash -> Publish update
			upd, err := s.applyMove(ctx, msg)
			fmt.Printf("%+v\n", upd)
			if err != nil {
				writeError(c, msg.GameID, "apply_error: "+err.Error(), upd.Status.FEN)
				continue
			}
			// (We don't write to c directly here; the pubsub goroutine will forward it)

			_ = upd // nothing else to do; pub/sub will deliver to all, including self

		case "resync":
			fmt.Println("resync") /*
				// Read from stream starting at msg.FromXID (exclusive) then send a "diff"
				diff, latest, err := loadDiffSince(ctx, msg.GameID, msg.FromXID)
				if err != nil {
					writeError(c, msg.GameID, "resync_error: "+err.Error())
					continue
				}
				resp := map[string]any{
					"t":        "diff",
					"gameId":   msg.GameID,
					"from":     msg.FromXID,
					"messages": diff,
					"latestId": latest,
				}
				b, _ := json.Marshal(resp)
				_ = c.WriteMessage(websocket.TextMessage, b)*/

		case "chat":
			/*fmt.Println("chat")
			s.rdb.XAdd(ctx, &redis.XAddArgs{
				Stream: redisx.KMessages(msg.GameID),
				Values: map[string]interface{}{
					"user":    msg.User,
					"message": msg.Message,
				},
			})*/
			chatPayload := map[string]interface{}{
				"t":       "chat",
				"user":    msg.User,
				"message": msg.Message,
			}
			chatJSON, _ := json.Marshal(chatPayload)
			s.rdb.Publish(ctx, redisx.KMessages(msg.GameID), chatJSON)
			fmt.Printf("%+v\n", chatPayload)
		default:
			writeError(c, msg.GameID, "unknown_message_type", "")
		}
	}
}

func (s Server) loadSnapshot(ctx context.Context, gameID string) (StatePayload, error) {
	m, err := s.rdb.HGetAll(ctx, redisx.KState(gameID))
	if err != nil {
		return StatePayload{T: "state", GameID: gameID}, err
	}
	// Defaults for a new game
	fen := m["fen"]
	if fen == "" {
		fen = game.StartingPosition() // demo; you’d store a real FEN like the initial board
	}
	gameStatus := game.GameStatus{
		FEN: fen,
	}

	ply := atoiDefault(m["ply"], 0)
	turn := m["turn"]
	if turn == "" {
		turn = "white"
	}
	clocks := map[string]int{}
	// demo values if not set
	clocks["whiteMs"] = atoiDefault(m["whiteMs"], 600000)
	clocks["blackMs"] = atoiDefault(m["blackMs"], 600000)

	players := &Players{
		White: m["white"],
		Black: m["black"],
	}

	return StatePayload{
		T:        "state",
		GameID:   gameID,
		Ply:      ply,
		Turn:     turn,
		Clocks:   clocks,
		ServerTs: time.Now().UnixMilli(),
		Players:  players,
		Status:   &gameStatus,
	}, nil
}

func (s Server) applyMove(ctx context.Context, msg ClientMsg) (StatePayload, error) {

	// Load current snapshot
	st, err := s.loadSnapshot(ctx, msg.GameID)
	if err != nil {
		return st, err
	}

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
	st.ServerTs = time.Now().UnixMilli()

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
		"fen":     st.Status.FEN,
		"ply":     st.Ply,
		"turn":    st.Turn,
		"whiteMs": st.Clocks["whiteMs"],
		"blackMs": st.Clocks["blackMs"],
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

	return payload, nil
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
