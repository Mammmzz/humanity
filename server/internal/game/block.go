package game

// BlockType represents a type of block in the game
type BlockType struct {
	ID           uint16
	InternalName string
	DisplayName  string
	Category     string
	Hardness     int  // Hits required to break
	IsSolid      bool // Can player collide with it
	IsBackground bool // Is it a background layer block
	Rarity       int  // 1-5, affects drop rates and crafting
}

// Block represents a single block in the world
type Block struct {
	TypeID       uint16
	Damage       uint8 // Current damage (hits taken)
	PlacedBy     uint32 // Player ID who placed it (0 = world gen)
}

// BlockRegistry holds all block type definitions
type BlockRegistry struct {
	types map[uint16]*BlockType
	byName map[string]*BlockType
}

func NewBlockRegistry() *BlockRegistry {
	return &BlockRegistry{
		types:  make(map[uint16]*BlockType),
		byName: make(map[string]*BlockType),
	}
}

func (br *BlockRegistry) Register(bt *BlockType) {
	br.types[bt.ID] = bt
	br.byName[bt.InternalName] = bt
}

func (br *BlockRegistry) GetByID(id uint16) *BlockType {
	return br.types[id]
}

func (br *BlockRegistry) GetByName(name string) *BlockType {
	return br.byName[name]
}

// Default block types - loaded from database but defined here as fallback
func (br *BlockRegistry) LoadDefaults() {
	defaults := []*BlockType{
		{ID: 0, InternalName: "air", DisplayName: "Udara", Category: "special", Hardness: 0, IsSolid: false},
		{ID: 1, InternalName: "dirt", DisplayName: "Tanah", Category: "natural", Hardness: 1, IsSolid: true, Rarity: 1},
		{ID: 2, InternalName: "stone", DisplayName: "Batu", Category: "natural", Hardness: 3, IsSolid: true, Rarity: 1},
		{ID: 3, InternalName: "grass", DisplayName: "Rumput", Category: "natural", Hardness: 1, IsSolid: true, Rarity: 1},
		{ID: 4, InternalName: "wood", DisplayName: "Kayu", Category: "natural", Hardness: 2, IsSolid: true, Rarity: 1},
		{ID: 5, InternalName: "leaves", DisplayName: "Daun", Category: "natural", Hardness: 1, IsSolid: false, Rarity: 1},
		{ID: 6, InternalName: "sand", DisplayName: "Pasir", Category: "natural", Hardness: 1, IsSolid: true, Rarity: 1},
		{ID: 7, InternalName: "water", DisplayName: "Air", Category: "liquid", Hardness: 0, IsSolid: false, Rarity: 1},
		{ID: 8, InternalName: "lava", DisplayName: "Lava", Category: "liquid", Hardness: 0, IsSolid: false, Rarity: 2},
		{ID: 9, InternalName: "brick", DisplayName: "Bata", Category: "building", Hardness: 4, IsSolid: true, Rarity: 1},
		{ID: 10, InternalName: "glass", DisplayName: "Kaca", Category: "building", Hardness: 1, IsSolid: true, Rarity: 2},
		{ID: 11, InternalName: "iron_ore", DisplayName: "Bijih Besi", Category: "ore", Hardness: 5, IsSolid: true, Rarity: 2},
		{ID: 12, InternalName: "gold_ore", DisplayName: "Bijih Emas", Category: "ore", Hardness: 6, IsSolid: true, Rarity: 3},
		{ID: 13, InternalName: "crystal_ore", DisplayName: "Bijih Kristal", Category: "ore", Hardness: 8, IsSolid: true, Rarity: 4},
		{ID: 14, InternalName: "bedrock", DisplayName: "Batuan Dasar", Category: "special", Hardness: 255, IsSolid: true, Rarity: 5},
		{ID: 15, InternalName: "portal_frame", DisplayName: "Bingkai Portal", Category: "special", Hardness: 10, IsSolid: true, Rarity: 5},
		{ID: 16, InternalName: "essence_altar", DisplayName: "Altar Esensi", Category: "crafting", Hardness: 5, IsSolid: true, Rarity: 4},
		{ID: 17, InternalName: "storage_chest", DisplayName: "Peti Penyimpanan", Category: "interactive", Hardness: 3, IsSolid: true, Rarity: 2},
		{ID: 18, InternalName: "torch", DisplayName: "Obor", Category: "light", Hardness: 1, IsSolid: false, Rarity: 1},
		{ID: 19, InternalName: "crystal_lamp", DisplayName: "Lampu Kristal", Category: "light", Hardness: 2, IsSolid: false, Rarity: 3},
		{ID: 20, InternalName: "sign", DisplayName: "Papan Tanda", Category: "interactive", Hardness: 1, IsSolid: false, Rarity: 1},
	}

	for _, bt := range defaults {
		br.Register(bt)
	}
}

// IsBreakable checks if a block can be broken
func (bt *BlockType) IsBreakable() bool {
	return bt.Hardness > 0 && bt.Hardness < 255
}

// GetDrops returns what items drop when this block is broken
func (bt *BlockType) GetDrops() []ItemDrop {
	// Default: drop 1 of the same block
	if bt.ID == 0 { // Air
		return nil
	}
	return []ItemDrop{{BlockTypeID: bt.ID, Quantity: 1, Chance: 1.0}}
}

type ItemDrop struct {
	BlockTypeID uint16
	Quantity    int
	Chance      float32 // 0.0 - 1.0
}
