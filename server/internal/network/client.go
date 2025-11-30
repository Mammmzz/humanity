package network

import (
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"pixelrealm/internal/game"
	"pixelrealm/internal/protocol"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 65536
)

// Client represents a connected player
type Client struct {
	mu sync.Mutex

	conn   *websocket.Conn
	server *Server
	engine *game.Engine

	player  *game.Player
	sendCh  chan []byte
	closeCh chan struct{}
	closed  bool
}

func NewClient(conn *websocket.Conn, server *Server, engine *game.Engine) *Client {
	return &Client{
		conn:    conn,
		server:  server,
		engine:  engine,
		sendCh:  make(chan []byte, 256),
		closeCh: make(chan struct{}),
	}
}

// ReadPump reads messages from the WebSocket connection
func (c *Client) ReadPump() {
	defer func() {
		c.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			return
		}

		c.handleMessage(data)
	}
}

// WritePump writes messages to the WebSocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	stateTicker := time.NewTicker(50 * time.Millisecond) // 20 Hz state updates
	defer func() {
		ticker.Stop()
		stateTicker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case <-c.closeCh:
			return
		case data := <-c.sendCh:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
				return
			}
		case <-stateTicker.C:
			c.sendPlayerStates()
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Send queues a message to be sent
func (c *Client) Send(data []byte) {
	select {
	case c.sendCh <- data:
	default:
		// Channel full, drop message
		log.Printf("Send channel full for player %d", c.getPlayerID())
	}
}

// Close closes the client connection
func (c *Client) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()

	close(c.closeCh)

	if c.player != nil {
		// Remove from world
		world := c.engine.GetWorld(c.player.CurrentWorldID)
		if world != nil {
			world.RemovePlayer(c.player.ID)
			// Notify other players
			c.server.BroadcastToWorld(world.ID, protocol.EncodePlayerLeft(c.player.ID), c.player.ID)
		}
		c.engine.UnregisterPlayer(c.player.ID)
		c.server.UnregisterClient(c.player.ID)
		log.Printf("Player disconnected: %s", c.player.Username)
	}

	c.conn.Close()
}

// handleMessage processes incoming packets
func (c *Client) handleMessage(data []byte) {
	if len(data) < 3 {
		return
	}

	packet, err := protocol.Decode(data)
	if err != nil {
		log.Printf("Failed to decode packet: %v", err)
		return
	}

	switch packet.Type {
	case protocol.PacketLogin:
		c.handleLogin(packet.Data)
	case protocol.PacketJoinWorld:
		c.handleJoinWorld(packet.Data)
	case protocol.PacketLeaveWorld:
		c.handleLeaveWorld()
	case protocol.PacketPlayerInput:
		c.handlePlayerInput(packet.Data)
	case protocol.PacketPlaceBlock:
		c.handlePlaceBlock(packet.Data)
	case protocol.PacketBreakBlock:
		c.handleBreakBlock(packet.Data)
	case protocol.PacketChat:
		c.handleChat(packet.Data)
	case protocol.PacketPing:
		c.handlePing(packet.Data)
	}
}

// sendPlayerStates sends position updates for all players in the same world
func (c *Client) sendPlayerStates() {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	world := c.engine.GetWorld(c.player.CurrentWorldID)
	if world == nil {
		return
	}

	for _, player := range world.GetPlayers() {
		x, y := player.GetPosition()
		vx, vy := player.GetVelocity()
		_, _, _, seq := player.GetInput()
		c.Send(protocol.EncodePlayerState(player.ID, x, y, vx, vy, seq))
	}
}

func (c *Client) getPlayerID() uint32 {
	if c.player != nil {
		return c.player.ID
	}
	return 0
}
