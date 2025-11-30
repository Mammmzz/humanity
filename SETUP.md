# Panduan Setup PixelRealm

## Prasyarat

### Server
- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker & Docker Compose (opsional)

### Client
- Godot 4.2+

---

## Langkah 1: Setup Database

### Opsi A: Menggunakan Docker (Direkomendasikan)

```bash
cd /home/archmam/humanity
docker-compose up -d postgres redis
```

### Opsi B: Install Manual

1. Install PostgreSQL dan Redis
2. Buat database:
```sql
CREATE DATABASE pixelrealm;
CREATE USER pixelrealm WITH PASSWORD 'pixelrealm_secret';
GRANT ALL PRIVILEGES ON DATABASE pixelrealm TO pixelrealm;
```

3. Jalankan migrasi:
```bash
psql -U pixelrealm -d pixelrealm -f server/migrations/001_init.sql
```

---

## Langkah 2: Jalankan Server

```bash
cd /home/archmam/humanity/server

# Download dependencies
go mod download
go mod tidy

# Jalankan server
go run ./cmd/server
```

Server akan berjalan di `ws://localhost:8080/ws`

---

## Langkah 3: Setup Client Godot

1. Buka Godot 4.2+
2. Klik "Import" dan pilih folder `/home/archmam/humanity/client`
3. Buka project
4. Tekan F5 atau klik Play untuk menjalankan

---

## Langkah 4: Testing

1. Jalankan server (pastikan database sudah aktif)
2. Jalankan client dari Godot
3. Masukkan username dan password (akan auto-register jika baru)
4. Masukkan nama world (akan auto-create jika baru)
5. Gunakan:
   - **A/D atau Arrow Keys**: Bergerak
   - **Space atau W**: Lompat
   - **Left Click**: Hancurkan block
   - **Right Click**: Pasang block
   - **Shift + Click**: Background layer
   - **1-0**: Pilih slot hotbar
   - **Enter**: Chat

---

## Struktur Project

```
humanity/
├── client/                 # Godot 4 Client
│   ├── scenes/            # Scene files (.tscn)
│   ├── scripts/           # GDScript files
│   │   ├── autoload/      # Singleton scripts
│   │   ├── player/        # Player logic
│   │   ├── protocol/      # Network protocol
│   │   └── world/         # World rendering
│   └── project.godot
│
├── server/                 # Go Backend
│   ├── cmd/server/        # Entry point
│   ├── internal/
│   │   ├── anticheat/     # Anti-cheat validation
│   │   ├── config/        # Configuration
│   │   ├── database/      # PostgreSQL & Redis
│   │   ├── game/          # Game logic (engine, world, player)
│   │   ├── network/       # WebSocket server
│   │   └── protocol/      # Binary protocol
│   └── migrations/        # SQL migrations
│
├── shared/                 # Dokumentasi protokol
└── docker-compose.yml
```

---

## Konfigurasi

Edit `server/config.yaml` untuk mengubah:
- Port server
- Koneksi database
- Parameter game (ukuran world, kecepatan, dll)
- Pengaturan keamanan

---

## Troubleshooting

### Server tidak bisa connect ke database
- Pastikan PostgreSQL berjalan
- Cek kredensial di `config.yaml`
- Pastikan database `pixelrealm` sudah dibuat

### Client tidak bisa connect ke server
- Pastikan server berjalan di port 8080
- Cek firewall
- Pastikan URL di `network.gd` benar

### World tidak ter-load
- Cek log server untuk error
- Pastikan migrasi database sudah dijalankan

---

## Pengembangan Selanjutnya

### Prioritas Tinggi
1. [ ] Sistem crafting (Essence Fusion)
2. [ ] Texture/sprite untuk blocks
3. [ ] Sound effects
4. [ ] Sistem trading

### Prioritas Menengah
1. [ ] World permissions (lock system)
2. [ ] NPC dan enemies
3. [ ] Quest system
4. [ ] Achievements

### Prioritas Rendah
1. [ ] Particle effects
2. [ ] Weather system
3. [ ] Day/night cycle
4. [ ] Mini-games
