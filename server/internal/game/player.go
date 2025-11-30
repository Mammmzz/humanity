package game

import (
	"sync"
	"time"
)

// Player represents a connected player in the game
type Player struct {
	mu sync.RWMutex

	// Identity
	ID       uint32
	Username string

	// Position & Physics
	X, Y       float32
	VelX, VelY float32
	OnGround   bool

	// Input state
	InputX, InputY int8
	Jumping        bool
	LastSequence   uint32

	// Inventory
	Inventory *Inventory
	HeldSlot  int

	// State
	CurrentWorldID uint32
	CrystalShards  uint64

	// Anti-cheat
	LastActionTime  time.Time
	ActionCount     int
	LastPositionX   float32
	LastPositionY   float32
	SuspicionScore  int
}

func NewPlayer(id uint32, username string) *Player {
	return &Player{
		ID:             id,
		Username:       username,
		Inventory:      NewInventory(40), // 40 slots
		LastActionTime: time.Now(),
	}
}

// SetPosition updates player position (thread-safe)
func (p *Player) SetPosition(x, y float32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.LastPositionX = p.X
	p.LastPositionY = p.Y
	p.X = x
	p.Y = y
}

// GetPosition returns current position (thread-safe)
func (p *Player) GetPosition() (float32, float32) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.X, p.Y
}

// SetVelocity updates player velocity
func (p *Player) SetVelocity(vx, vy float32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.VelX = vx
	p.VelY = vy
}

// GetVelocity returns current velocity
func (p *Player) GetVelocity() (float32, float32) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.VelX, p.VelY
}

// SetInput updates player input state
func (p *Player) SetInput(inputX, inputY int8, jumping bool, sequence uint32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.InputX = inputX
	p.InputY = inputY
	p.Jumping = jumping
	p.LastSequence = sequence
}

// GetInput returns current input state
func (p *Player) GetInput() (int8, int8, bool, uint32) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.InputX, p.InputY, p.Jumping, p.LastSequence
}

// Inventory represents player's item storage
type Inventory struct {
	mu    sync.RWMutex
	Slots []InventorySlot
}

type InventorySlot struct {
	BlockTypeID uint16
	Quantity    int
}

func NewInventory(size int) *Inventory {
	return &Inventory{
		Slots: make([]InventorySlot, size),
	}
}

// AddItem adds items to inventory, returns remaining count if inventory full
func (inv *Inventory) AddItem(blockTypeID uint16, quantity int) int {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	remaining := quantity

	// First, try to stack with existing slots
	for i := range inv.Slots {
		if inv.Slots[i].BlockTypeID == blockTypeID && inv.Slots[i].Quantity < 999 {
			canAdd := 999 - inv.Slots[i].Quantity
			if canAdd >= remaining {
				inv.Slots[i].Quantity += remaining
				return 0
			}
			inv.Slots[i].Quantity = 999
			remaining -= canAdd
		}
	}

	// Then, find empty slots
	for i := range inv.Slots {
		if inv.Slots[i].Quantity == 0 {
			if remaining <= 999 {
				inv.Slots[i].BlockTypeID = blockTypeID
				inv.Slots[i].Quantity = remaining
				return 0
			}
			inv.Slots[i].BlockTypeID = blockTypeID
			inv.Slots[i].Quantity = 999
			remaining -= 999
		}
	}

	return remaining
}

// RemoveItem removes items from inventory, returns true if successful
func (inv *Inventory) RemoveItem(blockTypeID uint16, quantity int) bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	// Count total available
	total := 0
	for _, slot := range inv.Slots {
		if slot.BlockTypeID == blockTypeID {
			total += slot.Quantity
		}
	}

	if total < quantity {
		return false
	}

	// Remove items
	remaining := quantity
	for i := range inv.Slots {
		if inv.Slots[i].BlockTypeID == blockTypeID {
			if inv.Slots[i].Quantity >= remaining {
				inv.Slots[i].Quantity -= remaining
				if inv.Slots[i].Quantity == 0 {
					inv.Slots[i].BlockTypeID = 0
				}
				return true
			}
			remaining -= inv.Slots[i].Quantity
			inv.Slots[i].Quantity = 0
			inv.Slots[i].BlockTypeID = 0
		}
	}

	return true
}

// HasItem checks if player has enough of an item
func (inv *Inventory) HasItem(blockTypeID uint16, quantity int) bool {
	inv.mu.RLock()
	defer inv.mu.RUnlock()

	total := 0
	for _, slot := range inv.Slots {
		if slot.BlockTypeID == blockTypeID {
			total += slot.Quantity
		}
	}
	return total >= quantity
}

// GetSlot returns a copy of a slot
func (inv *Inventory) GetSlot(index int) InventorySlot {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	if index < 0 || index >= len(inv.Slots) {
		return InventorySlot{}
	}
	return inv.Slots[index]
}
