package network

import (
	"context"
	"fmt"
	"log"

	"pixelrealm/internal/game"
	"pixelrealm/internal/protocol"
)

// Simple password hashing (for production, use bcrypt)
func hashPassword(password string) string {
	// Simple hash for demo - in production use bcrypt
	hash := uint64(0)
	for _, c := range password {
		hash = hash*31 + uint64(c)
	}
	return fmt.Sprintf("%x", hash)
}

func checkPassword(hash, password string) bool {
	return hash == hashPassword(password)
}

// handleLogin processes login request
func (c *Client) handleLogin(data []byte) {
	pr := protocol.NewPacketReader(data)
	var req protocol.LoginRequest
	if err := req.Decode(pr); err != nil {
		c.Send(protocol.EncodeLoginResponse(false, 0, "", 0, protocol.ErrorInvalidLogin))
		return
	}

	// Validate username
	if len(req.Username) < 3 || len(req.Username) > 20 {
		c.Send(protocol.EncodeLoginResponse(false, 0, "", 0, protocol.ErrorInvalidLogin))
		return
	}

	ctx := context.Background()
	
	// Try to get existing player
	playerRecord, err := c.engine.GetDB().GetPlayerByUsername(ctx, req.Username)
	
	if err != nil {
		// Player doesn't exist, create new account
		hashedPwd := hashPassword(req.Password)

		playerID, err := c.engine.GetDB().CreatePlayer(ctx, req.Username, hashedPwd)
		if err != nil {
			log.Printf("Failed to create player: %v", err)
			c.Send(protocol.EncodeLoginResponse(false, 0, "", 0, protocol.ErrorInvalidLogin))
			return
		}

		c.player = game.NewPlayer(playerID, req.Username)
		c.player.CrystalShards = 100 // Starting currency

		// Give starter items
		c.player.Inventory.AddItem(1, 50)  // 50 dirt
		c.player.Inventory.AddItem(4, 20)  // 20 wood
		c.player.Inventory.AddItem(18, 10) // 10 torches

		log.Printf("New player registered: %s (ID: %d)", req.Username, playerID)
	} else {
		// Verify password
		if !checkPassword(playerRecord.PasswordHash, req.Password) {
			c.Send(protocol.EncodeLoginResponse(false, 0, "", 0, protocol.ErrorInvalidLogin))
			return
		}

		if playerRecord.IsBanned {
			c.Send(protocol.EncodeLoginResponse(false, 0, "", 0, protocol.ErrorNoPermission))
			return
		}

		c.player = game.NewPlayer(playerRecord.ID, playerRecord.Username)
		c.player.CrystalShards = playerRecord.CrystalShards

		// Load inventory from database
		slots, _ := c.engine.GetDB().GetPlayerInventory(ctx, playerRecord.ID)
		for _, slot := range slots {
			c.player.Inventory.AddItem(slot.BlockTypeID, slot.Quantity)
		}

		c.engine.GetDB().UpdatePlayerLogin(ctx, playerRecord.ID)
		log.Printf("Player logged in: %s (ID: %d)", req.Username, playerRecord.ID)
	}

	// Register player
	c.engine.RegisterPlayer(c.player)
	c.server.RegisterClient(c.player.ID, c)

	// Send success response
	c.Send(protocol.EncodeLoginResponse(true, c.player.ID, c.player.Username, c.player.CrystalShards, 0))
}

// handleJoinWorld processes world join request
func (c *Client) handleJoinWorld(data []byte) {
	if c.player == nil {
		c.Send(protocol.EncodeError(protocol.ErrorInvalidAction, "Not logged in"))
		return
	}

	pr := protocol.NewPacketReader(data)
	var req protocol.JoinWorldRequest
	if err := req.Decode(pr); err != nil {
		c.Send(protocol.EncodeError(protocol.ErrorInvalidAction, "Invalid request"))
		return
	}

	// Validate world name
	if len(req.WorldName) < 1 || len(req.WorldName) > 24 {
		c.Send(protocol.EncodeError(protocol.ErrorWorldNotFound, "Invalid world name"))
		return
	}

	// Leave current world if any
	if c.player.CurrentWorldID != 0 {
		c.handleLeaveWorld()
	}

	// Get or create world
	world, err := c.engine.GetOrCreateWorld(req.WorldName, c.player.ID)
	if err != nil {
		log.Printf("Failed to get/create world: %v", err)
		c.Send(protocol.EncodeError(protocol.ErrorWorldNotFound, "Failed to load world"))
		return
	}

	// Add player to world
	world.AddPlayer(c.player)

	// Send world data
	worldData, err := world.Serialize()
	if err != nil {
		log.Printf("Failed to serialize world: %v", err)
		c.Send(protocol.EncodeError(protocol.ErrorWorldNotFound, "Failed to load world"))
		return
	}

	c.Send(protocol.EncodeWorldData(
		world.ID,
		world.Name,
		int32(world.Width),
		int32(world.Height),
		int32(world.SpawnX),
		int32(world.SpawnY),
		worldData,
	))

	// Notify other players
	x, y := c.player.GetPosition()
	c.server.BroadcastToWorld(world.ID, protocol.EncodePlayerJoined(c.player.ID, c.player.Username, x, y), c.player.ID)

	// Send existing players to this client
	for _, p := range world.GetPlayers() {
		if p.ID != c.player.ID {
			px, py := p.GetPosition()
			c.Send(protocol.EncodePlayerJoined(p.ID, p.Username, px, py))
		}
	}

	log.Printf("Player %s joined world %s", c.player.Username, world.Name)
}

// handleLeaveWorld processes world leave
func (c *Client) handleLeaveWorld() {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	world := c.engine.GetWorld(c.player.CurrentWorldID)
	if world != nil {
		world.RemovePlayer(c.player.ID)
		c.server.BroadcastToWorld(world.ID, protocol.EncodePlayerLeft(c.player.ID), c.player.ID)
	}

	c.player.CurrentWorldID = 0
}

// handlePlayerInput processes player movement input
func (c *Client) handlePlayerInput(data []byte) {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	pr := protocol.NewPacketReader(data)
	var msg protocol.PlayerInputMessage
	if err := msg.Decode(pr); err != nil {
		return
	}

	// Validate input values
	if msg.MoveX < -1 || msg.MoveX > 1 || msg.MoveY < -1 || msg.MoveY > 1 {
		return
	}

	// Update player input state (server will process in game tick)
	c.player.SetInput(msg.MoveX, msg.MoveY, msg.Jumping, msg.Sequence)

	// Anti-cheat: validate client-reported position
	// Server position is authoritative, but we track discrepancies
	serverX, serverY := c.player.GetPosition()
	dx := abs32(msg.PositionX - serverX)
	dy := abs32(msg.PositionY - serverY)

	// If client position deviates too much, increase suspicion
	if dx > 100 || dy > 100 {
		c.player.SuspicionScore++
		if c.player.SuspicionScore > 10 {
			log.Printf("Player %s has high suspicion score: %d", c.player.Username, c.player.SuspicionScore)
		}
	}
}

// handlePlaceBlock processes block placement
func (c *Client) handlePlaceBlock(data []byte) {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	pr := protocol.NewPacketReader(data)
	var msg protocol.PlaceBlockMessage
	if err := msg.Decode(pr); err != nil {
		return
	}

	world := c.engine.GetWorld(c.player.CurrentWorldID)
	if world == nil {
		return
	}

	// Server-side validation and placement
	if c.engine.PlaceBlock(c.player, world, int(msg.X), int(msg.Y), msg.BlockTypeID, msg.IsBackground) {
		// Broadcast block update to all players in world
		c.server.BroadcastToWorld(world.ID, protocol.EncodeBlockUpdate(msg.X, msg.Y, msg.BlockTypeID, msg.IsBackground), 0)
		log.Printf("Player %s placed block %d at (%d, %d)", c.player.Username, msg.BlockTypeID, msg.X, msg.Y)
	}
}

// handleBreakBlock processes block breaking
func (c *Client) handleBreakBlock(data []byte) {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	pr := protocol.NewPacketReader(data)
	var msg protocol.BreakBlockMessage
	if err := msg.Decode(pr); err != nil {
		return
	}

	world := c.engine.GetWorld(c.player.CurrentWorldID)
	if world == nil {
		return
	}

	// Server-side validation and breaking
	if _, ok := c.engine.BreakBlock(c.player, world, int(msg.X), int(msg.Y), msg.IsBackground); ok {
		// Broadcast block update (air = 0)
		c.server.BroadcastToWorld(world.ID, protocol.EncodeBlockUpdate(msg.X, msg.Y, 0, msg.IsBackground), 0)
		log.Printf("Player %s broke block at (%d, %d)", c.player.Username, msg.X, msg.Y)
	}
}

// handleChat processes chat messages
func (c *Client) handleChat(data []byte) {
	if c.player == nil || c.player.CurrentWorldID == 0 {
		return
	}

	pr := protocol.NewPacketReader(data)
	var msg protocol.ChatMessage
	if err := msg.Decode(pr); err != nil {
		return
	}

	// Validate message
	if len(msg.Message) < 1 || len(msg.Message) > 200 {
		return
	}

	// Broadcast to world
	c.server.BroadcastToWorld(c.player.CurrentWorldID, 
		protocol.EncodeChatMessage(c.player.ID, c.player.Username, msg.Message), 0)
}

// handlePing responds to ping
func (c *Client) handlePing(data []byte) {
	pr := protocol.NewPacketReader(data)
	timestamp, _ := pr.ReadUint32()
	c.Send(protocol.EncodePong(timestamp))
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
