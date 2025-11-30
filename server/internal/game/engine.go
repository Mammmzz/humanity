package game

import (
	"context"
	"log"
	"sync"
	"time"

	"pixelrealm/internal/config"
	"pixelrealm/internal/database"
)

const (
	TileSize     = 32
	MaxReachDist = 5 // Blocks
)

// Engine is the main game logic handler
type Engine struct {
	mu sync.RWMutex

	cfg    config.GameConfig
	db     *database.Postgres
	redis  *database.Redis

	// Game state
	worlds   map[uint32]*World
	worldsByName map[string]*World
	players  map[uint32]*Player
	blockRegistry *BlockRegistry

	// Channels
	stopCh chan struct{}

	// Tick rate
	tickRate time.Duration
}

func NewEngine(cfg config.GameConfig, db *database.Postgres, redis *database.Redis) *Engine {
	e := &Engine{
		cfg:          cfg,
		db:           db,
		redis:        redis,
		worlds:       make(map[uint32]*World),
		worldsByName: make(map[string]*World),
		players:      make(map[uint32]*Player),
		blockRegistry: NewBlockRegistry(),
		stopCh:       make(chan struct{}),
		tickRate:     time.Second / 20, // 20 ticks per second
	}

	e.blockRegistry.LoadDefaults()
	return e
}

// Run starts the game loop
func (e *Engine) Run() {
	ticker := time.NewTicker(e.tickRate)
	defer ticker.Stop()

	saveTicker := time.NewTicker(30 * time.Second) // Auto-save every 30s
	defer saveTicker.Stop()

	for {
		select {
		case <-e.stopCh:
			e.saveAllWorlds()
			return
		case <-ticker.C:
			e.tick()
		case <-saveTicker.C:
			e.saveAllWorlds()
		}
	}
}

// tick processes one game tick
func (e *Engine) tick() {
	e.mu.RLock()
	worlds := make([]*World, 0, len(e.worlds))
	for _, w := range e.worlds {
		worlds = append(worlds, w)
	}
	e.mu.RUnlock()

	dt := float32(e.tickRate.Seconds())

	for _, world := range worlds {
		e.updateWorld(world, dt)
	}
}

// updateWorld updates all players in a world
func (e *Engine) updateWorld(world *World, dt float32) {
	players := world.GetPlayers()

	for _, player := range players {
		e.updatePlayer(player, world, dt)
	}
}

// updatePlayer applies physics to a player
func (e *Engine) updatePlayer(player *Player, world *World, dt float32) {
	inputX, _, jumping, _ := player.GetInput()
	x, y := player.GetPosition()
	vx, vy := player.GetVelocity()

	// Horizontal movement
	targetVX := float32(inputX) * float32(e.cfg.PlayerSpeed) * TileSize
	vx = lerp(vx, targetVX, 0.2)

	// Gravity
	vy += float32(e.cfg.Gravity) * dt * TileSize

	// Jump
	if jumping && player.OnGround {
		vy = -float32(e.cfg.JumpForce) * TileSize
		player.OnGround = false
	}

	// Apply velocity
	newX := x + vx*dt
	newY := y + vy*dt

	// Collision detection
	newX, vx = e.resolveHorizontalCollision(world, newX, y, vx)
	newY, vy, player.OnGround = e.resolveVerticalCollision(world, newX, newY, vy)

	// Clamp to world bounds
	newX = clamp(newX, 0, float32((world.Width-1)*TileSize))
	newY = clamp(newY, 0, float32((world.Height-1)*TileSize))

	player.SetPosition(newX, newY)
	player.SetVelocity(vx, vy)
}

// resolveHorizontalCollision handles X-axis collision
func (e *Engine) resolveHorizontalCollision(world *World, x, y, vx float32) (float32, float32) {
	tileX := int(x / TileSize)
	tileY := int(y / TileSize)

	// Check tiles player would occupy
	if vx > 0 {
		if world.IsSolid(tileX+1, tileY) || world.IsSolid(tileX+1, tileY+1) {
			x = float32(tileX * TileSize)
			vx = 0
		}
	} else if vx < 0 {
		if world.IsSolid(tileX-1, tileY) || world.IsSolid(tileX-1, tileY+1) {
			x = float32(tileX * TileSize)
			vx = 0
		}
	}

	return x, vx
}

// resolveVerticalCollision handles Y-axis collision
func (e *Engine) resolveVerticalCollision(world *World, x, y, vy float32) (float32, float32, bool) {
	tileX := int(x / TileSize)
	tileY := int(y / TileSize)
	onGround := false

	if vy > 0 {
		// Falling - check below
		if world.IsSolid(tileX, tileY+2) {
			y = float32((tileY+1) * TileSize)
			vy = 0
			onGround = true
		}
	} else if vy < 0 {
		// Jumping - check above
		if world.IsSolid(tileX, tileY-1) {
			y = float32(tileY * TileSize)
			vy = 0
		}
	}

	return y, vy, onGround
}

// Shutdown stops the engine
func (e *Engine) Shutdown() {
	close(e.stopCh)
}

// GetOrCreateWorld gets a world by name, creating if needed
func (e *Engine) GetOrCreateWorld(name string, ownerID uint32) (*World, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check memory cache
	if world, ok := e.worldsByName[name]; ok {
		return world, nil
	}

	// Try to load from database
	ctx := context.Background()
	record, err := e.db.GetWorldByName(ctx, name)
	if err == nil && record != nil {
		world := NewWorld(record.ID, record.Name, record.Width, record.Height)
		world.SpawnX = record.SpawnX
		world.SpawnY = record.SpawnY
		if record.OwnerID != nil {
			world.OwnerID = *record.OwnerID
		}
		if record.WorldData != nil {
			world.Deserialize(record.WorldData)
		}
		e.worlds[world.ID] = world
		e.worldsByName[name] = world
		return world, nil
	}

	// Create new world
	world := NewWorld(0, name, e.cfg.WorldWidth, e.cfg.WorldHeight)
	world.OwnerID = ownerID
	world.Generate(time.Now().UnixNano())

	// Save to database
	worldData, _ := world.Serialize()
	worldID, err := e.db.CreateWorld(ctx, name, ownerID, world.Width, world.Height, worldData)
	if err != nil {
		return nil, err
	}
	world.ID = worldID

	e.worlds[worldID] = world
	e.worldsByName[name] = world

	log.Printf("Created new world: %s (ID: %d)", name, worldID)
	return world, nil
}

// GetWorld gets a world by ID
func (e *Engine) GetWorld(id uint32) *World {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.worlds[id]
}

// RegisterPlayer adds a player to the engine
func (e *Engine) RegisterPlayer(player *Player) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.players[player.ID] = player
}

// UnregisterPlayer removes a player from the engine
func (e *Engine) UnregisterPlayer(playerID uint32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.players, playerID)
}

// GetPlayer gets a player by ID
func (e *Engine) GetPlayer(id uint32) *Player {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.players[id]
}

// GetBlockRegistry returns the block registry
func (e *Engine) GetBlockRegistry() *BlockRegistry {
	return e.blockRegistry
}

// GetDB returns the database connection
func (e *Engine) GetDB() *database.Postgres {
	return e.db
}

// GetRedis returns the Redis connection
func (e *Engine) GetRedis() *database.Redis {
	return e.redis
}

// PlaceBlock handles block placement with validation
func (e *Engine) PlaceBlock(player *Player, world *World, x, y int, blockTypeID uint16, isBackground bool) bool {
	// Validate block type exists
	blockType := e.blockRegistry.GetByID(blockTypeID)
	if blockType == nil {
		return false
	}

	// Check player has the block in inventory
	if !player.Inventory.HasItem(blockTypeID, 1) {
		return false
	}

	// Check position is within reach
	px, py := player.GetPosition()
	playerTileX := int(px / TileSize)
	playerTileY := int(py / TileSize)
	if abs(x-playerTileX) > MaxReachDist || abs(y-playerTileY) > MaxReachDist {
		return false
	}

	// Check target position is empty
	existing := world.GetBlock(x, y, isBackground)
	if existing.TypeID != 0 {
		return false
	}

	// Place the block
	block := Block{
		TypeID:   blockTypeID,
		PlacedBy: player.ID,
	}
	if !world.SetBlock(x, y, block, isBackground) {
		return false
	}

	// Remove from inventory
	player.Inventory.RemoveItem(blockTypeID, 1)

	return true
}

// BreakBlock handles block breaking with validation
func (e *Engine) BreakBlock(player *Player, world *World, x, y int, isBackground bool) (uint16, bool) {
	// Check position is within reach
	px, py := player.GetPosition()
	playerTileX := int(px / TileSize)
	playerTileY := int(py / TileSize)
	if abs(x-playerTileX) > MaxReachDist || abs(y-playerTileY) > MaxReachDist {
		return 0, false
	}

	// Get existing block
	existing := world.GetBlock(x, y, isBackground)
	if existing.TypeID == 0 {
		return 0, false
	}

	// Check if breakable
	blockType := e.blockRegistry.GetByID(existing.TypeID)
	if blockType == nil || !blockType.IsBreakable() {
		return 0, false
	}

	// Break the block
	droppedTypeID := existing.TypeID
	world.SetBlock(x, y, Block{TypeID: 0}, isBackground)

	// Add to inventory
	player.Inventory.AddItem(droppedTypeID, 1)

	return droppedTypeID, true
}

// saveAllWorlds saves all dirty worlds to database
func (e *Engine) saveAllWorlds() {
	e.mu.RLock()
	worlds := make([]*World, 0)
	for _, w := range e.worlds {
		if w.IsDirty {
			worlds = append(worlds, w)
		}
	}
	e.mu.RUnlock()

	ctx := context.Background()
	for _, world := range worlds {
		data, err := world.Serialize()
		if err != nil {
			log.Printf("Failed to serialize world %s: %v", world.Name, err)
			continue
		}
		if err := e.db.SaveWorldData(ctx, world.ID, data); err != nil {
			log.Printf("Failed to save world %s: %v", world.Name, err)
			continue
		}
		world.IsDirty = false
		log.Printf("Saved world: %s", world.Name)
	}
}

// Helper functions
func lerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

func clamp(v, min, max float32) float32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
