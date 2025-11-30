# PixelRealm - 2D Multiplayer Sandbox Game

A fully original 2D multiplayer sandbox game with persistent worlds, crafting, and building mechanics.

## Tech Stack

- **Client**: Godot 4 (GDScript)
- **Server**: Go 1.21+
- **Database**: PostgreSQL 15+
- **Cache**: Redis 7+
- **Protocol**: WebSocket + Binary Messages

## Project Structure

```
humanity/
├── client/          # Godot 4 game client
├── server/          # Go backend server
├── shared/          # Shared protocol documentation
└── docker-compose.yml
```

## Quick Start

### Prerequisites
- Godot 4.2+
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15+
- Redis 7+

### Server Setup

```bash
# Start database services
docker-compose up -d postgres redis

# Run server
cd server
go mod download
go run cmd/server/main.go
```

### Client Setup

1. Open Godot 4
2. Import project from `client/` folder
3. Run the project

## Game Features

- **Persistent Worlds**: All worlds saved server-side
- **Block System**: Place, break, and interact with blocks
- **Crafting**: Original crafting mechanics (Essence Fusion)
- **Currency**: Crystal Shards (original currency)
- **Multiplayer**: Real-time synchronization

## Architecture

- **Authoritative Server**: All game logic runs server-side
- **Client as Renderer**: Client only renders and sends inputs
- **Binary Protocol**: Compact, efficient networking
- **Anti-Cheat**: Server-side validation for all actions

## License

Proprietary - All Rights Reserved
