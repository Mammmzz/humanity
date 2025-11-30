package game

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand"
	"sync"
)

// World represents a game world with blocks and players
type World struct {
	mu sync.RWMutex

	ID      uint32
	Name    string
	OwnerID uint32
	Width   int
	Height  int
	SpawnX  int
	SpawnY  int

	// Block data: [y][x] for foreground, separate array for background
	Foreground [][]Block
	Background [][]Block

	// Players currently in this world
	Players map[uint32]*Player

	// Dirty flag for saving
	IsDirty bool
}

func NewWorld(id uint32, name string, width, height int) *World {
	w := &World{
		ID:         id,
		Name:       name,
		Width:      width,
		Height:     height,
		SpawnX:     width / 2,
		SpawnY:     height / 2,
		Foreground: make([][]Block, height),
		Background: make([][]Block, height),
		Players:    make(map[uint32]*Player),
	}

	for y := 0; y < height; y++ {
		w.Foreground[y] = make([]Block, width)
		w.Background[y] = make([]Block, width)
	}

	return w
}

// Generate creates a procedurally generated world
func (w *World) Generate(seed int64) {
	w.mu.Lock()
	defer w.mu.Unlock()

	rng := rand.New(rand.NewSource(seed))

	// Ground level with some variation
	groundLevel := w.Height / 2

	for x := 0; x < w.Width; x++ {
		// Simple terrain height variation
		variation := rng.Intn(5) - 2
		localGround := groundLevel + variation

		for y := 0; y < w.Height; y++ {
			if y < localGround-10 {
				// Sky - air
				w.Foreground[y][x] = Block{TypeID: 0}
			} else if y == localGround-10 {
				// Grass layer
				w.Foreground[y][x] = Block{TypeID: 3} // grass
			} else if y < localGround {
				// Dirt layer
				w.Foreground[y][x] = Block{TypeID: 1} // dirt
			} else if y < w.Height-1 {
				// Stone layer with ores
				if rng.Float32() < 0.02 {
					w.Foreground[y][x] = Block{TypeID: 11} // iron ore
				} else if rng.Float32() < 0.01 {
					w.Foreground[y][x] = Block{TypeID: 12} // gold ore
				} else if rng.Float32() < 0.005 {
					w.Foreground[y][x] = Block{TypeID: 13} // crystal ore
				} else {
					w.Foreground[y][x] = Block{TypeID: 2} // stone
				}
			} else {
				// Bedrock at bottom
				w.Foreground[y][x] = Block{TypeID: 14} // bedrock
			}

			// Background - dirt/stone behind everything
			if y >= localGround-10 {
				w.Background[y][x] = Block{TypeID: 1} // dirt background
			}
		}
	}

	// Set spawn point above ground
	w.SpawnX = w.Width / 2
	w.SpawnY = groundLevel - 12

	w.IsDirty = true
}

// GetBlock returns the block at position (thread-safe)
func (w *World) GetBlock(x, y int, isBackground bool) Block {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
		return Block{TypeID: 0}
	}

	if isBackground {
		return w.Background[y][x]
	}
	return w.Foreground[y][x]
}

// SetBlock sets a block at position (thread-safe)
func (w *World) SetBlock(x, y int, block Block, isBackground bool) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	if x < 0 || x >= w.Width || y < 0 || y >= w.Height {
		return false
	}

	if isBackground {
		w.Background[y][x] = block
	} else {
		w.Foreground[y][x] = block
	}
	w.IsDirty = true
	return true
}

// AddPlayer adds a player to the world
func (w *World) AddPlayer(player *Player) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Players[player.ID] = player
	player.CurrentWorldID = w.ID
	player.X = float32(w.SpawnX * 32) // Convert to pixel position
	player.Y = float32(w.SpawnY * 32)
}

// RemovePlayer removes a player from the world
func (w *World) RemovePlayer(playerID uint32) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.Players, playerID)
}

// GetPlayers returns all players in the world
func (w *World) GetPlayers() []*Player {
	w.mu.RLock()
	defer w.mu.RUnlock()
	players := make([]*Player, 0, len(w.Players))
	for _, p := range w.Players {
		players = append(players, p)
	}
	return players
}

// Serialize compresses world data for storage/transmission
func (w *World) Serialize() ([]byte, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// Format: [foreground blocks][background blocks]
	// Each block: 2 bytes (TypeID) + 1 byte (Damage)
	dataSize := w.Width * w.Height * 3 * 2 // 3 bytes per block, 2 layers
	data := make([]byte, dataSize)

	idx := 0
	// Foreground
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			block := w.Foreground[y][x]
			data[idx] = byte(block.TypeID & 0xFF)
			data[idx+1] = byte(block.TypeID >> 8)
			data[idx+2] = block.Damage
			idx += 3
		}
	}
	// Background
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			block := w.Background[y][x]
			data[idx] = byte(block.TypeID & 0xFF)
			data[idx+1] = byte(block.TypeID >> 8)
			data[idx+2] = block.Damage
			idx += 3
		}
	}

	// Compress with gzip
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Deserialize loads world data from compressed bytes
func (w *World) Deserialize(compressed []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Decompress
	gz, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	defer gz.Close()

	data, err := io.ReadAll(gz)
	if err != nil {
		return err
	}

	idx := 0
	// Foreground
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			if idx+2 >= len(data) {
				break
			}
			w.Foreground[y][x] = Block{
				TypeID: uint16(data[idx]) | uint16(data[idx+1])<<8,
				Damage: data[idx+2],
			}
			idx += 3
		}
	}
	// Background
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			if idx+2 >= len(data) {
				break
			}
			w.Background[y][x] = Block{
				TypeID: uint16(data[idx]) | uint16(data[idx+1])<<8,
				Damage: data[idx+2],
			}
			idx += 3
		}
	}

	return nil
}

// IsSolid checks if a position has a solid block
func (w *World) IsSolid(x, y int) bool {
	block := w.GetBlock(x, y, false)
	// Would need block registry to check, for now assume non-zero is solid
	return block.TypeID != 0 && block.TypeID != 7 && block.TypeID != 8 // Not air, water, lava
}

// GetSpawnPosition returns spawn point in pixel coordinates
func (w *World) GetSpawnPosition() (float32, float32) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return float32(w.SpawnX * 32), float32(w.SpawnY * 32)
}
