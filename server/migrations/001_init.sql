-- PixelRealm Database Schema
-- Initial migration

-- Players table
CREATE TABLE IF NOT EXISTS players (
    id SERIAL PRIMARY KEY,
    username VARCHAR(32) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE,
    crystal_shards BIGINT DEFAULT 0,  -- Original currency
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP,
    is_banned BOOLEAN DEFAULT FALSE,
    ban_reason TEXT
);

-- Player stats
CREATE TABLE IF NOT EXISTS player_stats (
    player_id INTEGER PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    blocks_placed BIGINT DEFAULT 0,
    blocks_broken BIGINT DEFAULT 0,
    play_time_seconds BIGINT DEFAULT 0,
    worlds_created INTEGER DEFAULT 0
);

-- Worlds table
CREATE TABLE IF NOT EXISTS worlds (
    id SERIAL PRIMARY KEY,
    name VARCHAR(32) UNIQUE NOT NULL,
    owner_id INTEGER REFERENCES players(id),
    width INTEGER NOT NULL DEFAULT 100,
    height INTEGER NOT NULL DEFAULT 60,
    world_data BYTEA,  -- Compressed block data
    spawn_x INTEGER DEFAULT 50,
    spawn_y INTEGER DEFAULT 30,
    is_public BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Block definitions (item registry)
CREATE TABLE IF NOT EXISTS block_types (
    id SERIAL PRIMARY KEY,
    internal_name VARCHAR(64) UNIQUE NOT NULL,
    display_name VARCHAR(64) NOT NULL,
    category VARCHAR(32) NOT NULL,
    hardness INTEGER DEFAULT 1,  -- Hits to break
    is_solid BOOLEAN DEFAULT TRUE,
    is_background BOOLEAN DEFAULT FALSE,
    rarity INTEGER DEFAULT 1,  -- 1=common, 5=legendary
    texture_id INTEGER DEFAULT 0,
    properties JSONB DEFAULT '{}'
);

-- Player inventory
CREATE TABLE IF NOT EXISTS inventory (
    id SERIAL PRIMARY KEY,
    player_id INTEGER REFERENCES players(id) ON DELETE CASCADE,
    block_type_id INTEGER REFERENCES block_types(id),
    quantity INTEGER DEFAULT 1,
    slot_index INTEGER,
    UNIQUE(player_id, slot_index)
);

-- World access permissions
CREATE TABLE IF NOT EXISTS world_access (
    world_id INTEGER REFERENCES worlds(id) ON DELETE CASCADE,
    player_id INTEGER REFERENCES players(id) ON DELETE CASCADE,
    access_level INTEGER DEFAULT 1,  -- 1=visit, 2=build, 3=admin
    PRIMARY KEY (world_id, player_id)
);

-- Insert default block types
INSERT INTO block_types (internal_name, display_name, category, hardness, is_solid, rarity, texture_id) VALUES
('dirt', 'Tanah', 'natural', 1, true, 1, 0),
('stone', 'Batu', 'natural', 3, true, 1, 1),
('grass', 'Rumput', 'natural', 1, true, 1, 2),
('wood', 'Kayu', 'natural', 2, true, 1, 3),
('leaves', 'Daun', 'natural', 1, false, 1, 4),
('sand', 'Pasir', 'natural', 1, true, 1, 5),
('water', 'Air', 'liquid', 0, false, 1, 6),
('lava', 'Lava', 'liquid', 0, false, 2, 7),
('brick', 'Bata', 'building', 4, true, 1, 8),
('glass', 'Kaca', 'building', 1, true, 2, 9),
('iron_ore', 'Bijih Besi', 'ore', 5, true, 2, 10),
('gold_ore', 'Bijih Emas', 'ore', 6, true, 3, 11),
('crystal_ore', 'Bijih Kristal', 'ore', 8, true, 4, 12),
('bedrock', 'Batuan Dasar', 'special', 255, true, 5, 13),
('portal_frame', 'Bingkai Portal', 'special', 10, true, 5, 14),
('essence_altar', 'Altar Esensi', 'crafting', 5, true, 4, 15),
('storage_chest', 'Peti Penyimpanan', 'interactive', 3, true, 2, 16),
('torch', 'Obor', 'light', 1, false, 1, 17),
('crystal_lamp', 'Lampu Kristal', 'light', 2, false, 3, 18),
('sign', 'Papan Tanda', 'interactive', 1, false, 1, 19);

-- Indexes for performance
CREATE INDEX idx_worlds_owner ON worlds(owner_id);
CREATE INDEX idx_inventory_player ON inventory(player_id);
CREATE INDEX idx_world_access_player ON world_access(player_id);
