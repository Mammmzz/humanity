package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"pixelrealm/internal/config"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(cfg config.DatabaseConfig) (*Postgres, error) {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?pool_max_conns=%d",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.MaxConnections,
	)

	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// Test connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() {
	p.pool.Close()
}

// Player operations
func (p *Postgres) GetPlayerByUsername(ctx context.Context, username string) (*PlayerRecord, error) {
	var player PlayerRecord
	err := p.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, crystal_shards, is_banned
		FROM players WHERE username = $1
	`, username).Scan(&player.ID, &player.Username, &player.PasswordHash, &player.CrystalShards, &player.IsBanned)
	if err != nil {
		return nil, err
	}
	return &player, nil
}

func (p *Postgres) CreatePlayer(ctx context.Context, username, passwordHash string) (uint32, error) {
	var id uint32
	err := p.pool.QueryRow(ctx, `
		INSERT INTO players (username, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`, username, passwordHash).Scan(&id)
	return id, err
}

func (p *Postgres) UpdatePlayerLogin(ctx context.Context, playerID uint32) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE players SET last_login = CURRENT_TIMESTAMP WHERE id = $1
	`, playerID)
	return err
}

// World operations
func (p *Postgres) GetWorldByName(ctx context.Context, name string) (*WorldRecord, error) {
	var world WorldRecord
	err := p.pool.QueryRow(ctx, `
		SELECT id, name, owner_id, width, height, world_data, spawn_x, spawn_y, is_public
		FROM worlds WHERE name = $1
	`, name).Scan(&world.ID, &world.Name, &world.OwnerID, &world.Width, &world.Height,
		&world.WorldData, &world.SpawnX, &world.SpawnY, &world.IsPublic)
	if err != nil {
		return nil, err
	}
	return &world, nil
}

func (p *Postgres) CreateWorld(ctx context.Context, name string, ownerID uint32, width, height int, worldData []byte) (uint32, error) {
	var id uint32
	err := p.pool.QueryRow(ctx, `
		INSERT INTO worlds (name, owner_id, width, height, world_data, spawn_x, spawn_y)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, name, ownerID, width, height, worldData, width/2, height/2).Scan(&id)
	return id, err
}

func (p *Postgres) SaveWorldData(ctx context.Context, worldID uint32, worldData []byte) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE worlds SET world_data = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2
	`, worldData, worldID)
	return err
}

// Inventory operations
func (p *Postgres) GetPlayerInventory(ctx context.Context, playerID uint32) ([]InventorySlot, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT slot_index, block_type_id, quantity
		FROM inventory WHERE player_id = $1 ORDER BY slot_index
	`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []InventorySlot
	for rows.Next() {
		var slot InventorySlot
		if err := rows.Scan(&slot.SlotIndex, &slot.BlockTypeID, &slot.Quantity); err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}
	return slots, nil
}

func (p *Postgres) UpdateInventorySlot(ctx context.Context, playerID uint32, slot InventorySlot) error {
	if slot.Quantity <= 0 {
		_, err := p.pool.Exec(ctx, `
			DELETE FROM inventory WHERE player_id = $1 AND slot_index = $2
		`, playerID, slot.SlotIndex)
		return err
	}

	_, err := p.pool.Exec(ctx, `
		INSERT INTO inventory (player_id, slot_index, block_type_id, quantity)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (player_id, slot_index) DO UPDATE SET
			block_type_id = EXCLUDED.block_type_id,
			quantity = EXCLUDED.quantity
	`, playerID, slot.SlotIndex, slot.BlockTypeID, slot.Quantity)
	return err
}

// Block types
func (p *Postgres) GetAllBlockTypes(ctx context.Context) ([]BlockTypeRecord, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, internal_name, display_name, category, hardness, is_solid, is_background, rarity
		FROM block_types ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []BlockTypeRecord
	for rows.Next() {
		var bt BlockTypeRecord
		if err := rows.Scan(&bt.ID, &bt.InternalName, &bt.DisplayName, &bt.Category,
			&bt.Hardness, &bt.IsSolid, &bt.IsBackground, &bt.Rarity); err != nil {
			return nil, err
		}
		types = append(types, bt)
	}
	return types, nil
}

// Record types
type PlayerRecord struct {
	ID            uint32
	Username      string
	PasswordHash  string
	CrystalShards uint64
	IsBanned      bool
}

type WorldRecord struct {
	ID        uint32
	Name      string
	OwnerID   *uint32
	Width     int
	Height    int
	WorldData []byte
	SpawnX    int
	SpawnY    int
	IsPublic  bool
}

type InventorySlot struct {
	SlotIndex   int
	BlockTypeID uint16
	Quantity    int
}

type BlockTypeRecord struct {
	ID           uint16
	InternalName string
	DisplayName  string
	Category     string
	Hardness     int
	IsSolid      bool
	IsBackground bool
	Rarity       int
}
