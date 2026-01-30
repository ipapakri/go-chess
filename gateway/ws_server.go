package gateway

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"go-chess/game"
	"go-chess/redisx"

	"github.com/google/uuid"
)

type Server struct {
	address    string
	rdb        *redisx.Client
	router     *game.RouterInMem
	fanout     *Fanout
	rooms      *Rooms
	jwtManager *JWTManager
}

func NewServer(address string, client *redisx.Client, router *game.RouterInMem) *Server {
	rooms := NewRooms()
	fanout := NewFanout(context.Background(), client, rooms)
	return &Server{
		address: address,
		rdb:     client,
		router:  router,
		fanout:  fanout,
		rooms:   rooms,
		jwtManager: NewJWTManager( /*os.Getenv("JWT_SECRET"), os.Getenv("JWT_ISSUER"), os.Getenv("JWT_AUDIENCE")*/
			"secret", "issuer", "audience"),
	}
}

func (s *Server) handleCreateGame(rw http.ResponseWriter, r *http.Request) {
	// Handle CORS preflight
	if r.Method == http.MethodOptions {
		rw.Header().Set("Access-Control-Allow-Origin", "*")
		rw.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		rw.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		rw.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(rw, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Set CORS headers for the actual request
	rw.Header().Set("Access-Control-Allow-Origin", "*")

	// Generate a unique game ID
	gameID := uuid.New().String()

	// Initialize game state in Redis
	ctx := context.Background()
	initialFEN := game.StartingPosition()

	err := s.rdb.HSet(ctx, redisx.KState(gameID), map[string]interface{}{
		"fen":     initialFEN,
		"ply":     0,
		"turn":    "white",
		"whiteMs": 600000, // 10 minutes in milliseconds
		"blackMs": 600000,
	})
	if err != nil {
		log.Printf("Error creating game: %v", err)
		http.Error(rw, "Failed to create game", http.StatusInternalServerError)
		return
	}

	// Set expiration on the game state (e.g., 24 hours)
	_ = s.rdb.Expire(ctx, redisx.KState(gameID), 24*time.Hour)

	// Return the game ID
	response := map[string]string{
		"gameId": gameID,
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusCreated)
	json.NewEncoder(rw).Encode(response)
}

func (s *Server) Run() {
	//Move this to server constructor
	// --- HTTP / WS ---
	http.HandleFunc("/ws", s.handleWS)
	http.HandleFunc("/api/games", s.handleCreateGame)

	log.Println("listening on :8080 (ws at /ws)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
