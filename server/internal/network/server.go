package network

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"pixelrealm/internal/config"
	"pixelrealm/internal/game"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// Server handles WebSocket connections
type Server struct {
	mu sync.RWMutex

	cfg    config.ServerConfig
	engine *game.Engine

	clients    map[uint32]*Client
	httpServer *http.Server
}

func NewServer(cfg config.ServerConfig, engine *game.Engine) *Server {
	return &Server{
		cfg:     cfg,
		engine:  engine,
		clients: make(map[uint32]*Client),
	}
}

// Start begins listening for connections
func (s *Server) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWebSocket)
	mux.HandleFunc("/health", s.handleHealth)

	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}
}

// Shutdown gracefully stops the server
func (s *Server) Shutdown() {
	s.mu.Lock()
	for _, client := range s.clients {
		client.Close()
	}
	s.mu.Unlock()

	if s.httpServer != nil {
		s.httpServer.Close()
	}
}

// handleWebSocket upgrades HTTP to WebSocket
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := NewClient(conn, s, s.engine)
	go client.ReadPump()
	go client.WritePump()

	log.Printf("New connection from %s", conn.RemoteAddr())
}

// handleHealth returns server health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// RegisterClient adds a client after successful login
func (s *Server) RegisterClient(playerID uint32, client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Kick existing session if any
	if existing, ok := s.clients[playerID]; ok {
		existing.Close()
	}

	s.clients[playerID] = client
}

// UnregisterClient removes a client
func (s *Server) UnregisterClient(playerID uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, playerID)
}

// GetClient gets a client by player ID
func (s *Server) GetClient(playerID uint32) *Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.clients[playerID]
}

// BroadcastToWorld sends a message to all players in a world
func (s *Server) BroadcastToWorld(worldID uint32, data []byte, excludePlayerID uint32) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for playerID, client := range s.clients {
		if playerID == excludePlayerID {
			continue
		}
		if client.player != nil && client.player.CurrentWorldID == worldID {
			client.Send(data)
		}
	}
}

// BroadcastToAll sends a message to all connected clients
func (s *Server) BroadcastToAll(data []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		client.Send(data)
	}
}
