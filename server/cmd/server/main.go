package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pixelrealm/internal/config"
	"pixelrealm/internal/database"
	"pixelrealm/internal/game"
	"pixelrealm/internal/network"
)

func main() {
	log.Println("🎮 PixelRealm Server Starting...")

	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✅ Database connected")

	// Initialize Redis
	redis, err := database.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redis.Close()
	log.Println("✅ Redis connected")

	// Initialize game engine
	gameEngine := game.NewEngine(cfg.Game, db, redis)
	go gameEngine.Run()
	log.Println("✅ Game engine started")

	// Initialize network server
	server := network.NewServer(cfg.Server, gameEngine)
	go server.Start()
	log.Printf("✅ WebSocket server listening on %s:%d", cfg.Server.Host, cfg.Server.Port)

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Println("🛑 Shutting down server...")

	server.Shutdown()
	gameEngine.Shutdown()
	log.Println("👋 Server stopped")
}
