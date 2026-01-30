package gateway

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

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

	ctx := context.Background()
	gameID := uuid.New().String()
	err := s.router.ActorFor(gameID).CreateGame(ctx, gameID)
	if err != nil {
		http.Error(rw, "Failed to create game", http.StatusInternalServerError)
		return
	}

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
