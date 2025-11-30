package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"pixelrealm/internal/config"
)

type Redis struct {
	client *redis.Client
}

func NewRedis(cfg config.RedisConfig) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("unable to connect to Redis: %w", err)
	}

	return &Redis{client: client}, nil
}

func (r *Redis) Close() {
	r.client.Close()
}

// Session management
func (r *Redis) SetSession(ctx context.Context, sessionID string, playerID uint32, ttl time.Duration) error {
	return r.client.Set(ctx, fmt.Sprintf("session:%s", sessionID), playerID, ttl).Err()
}

func (r *Redis) GetSession(ctx context.Context, sessionID string) (uint32, error) {
	val, err := r.client.Get(ctx, fmt.Sprintf("session:%s", sessionID)).Uint64()
	if err != nil {
		return 0, err
	}
	return uint32(val), nil
}

func (r *Redis) DeleteSession(ctx context.Context, sessionID string) error {
	return r.client.Del(ctx, fmt.Sprintf("session:%s", sessionID)).Err()
}

// Rate limiting
func (r *Redis) CheckRateLimit(ctx context.Context, playerID uint32, limit int, window time.Duration) (bool, error) {
	key := fmt.Sprintf("ratelimit:%d", playerID)
	
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}

	if count == 1 {
		r.client.Expire(ctx, key, window)
	}

	return count <= int64(limit), nil
}

// World state cache
func (r *Redis) CacheWorldState(ctx context.Context, worldID uint32, data []byte, ttl time.Duration) error {
	return r.client.Set(ctx, fmt.Sprintf("world:%d", worldID), data, ttl).Err()
}

func (r *Redis) GetCachedWorldState(ctx context.Context, worldID uint32) ([]byte, error) {
	return r.client.Get(ctx, fmt.Sprintf("world:%d", worldID)).Bytes()
}

func (r *Redis) InvalidateWorldCache(ctx context.Context, worldID uint32) error {
	return r.client.Del(ctx, fmt.Sprintf("world:%d", worldID)).Err()
}

// Player online status
func (r *Redis) SetPlayerOnline(ctx context.Context, playerID uint32, worldID uint32) error {
	return r.client.HSet(ctx, "players:online", fmt.Sprintf("%d", playerID), worldID).Err()
}

func (r *Redis) SetPlayerOffline(ctx context.Context, playerID uint32) error {
	return r.client.HDel(ctx, "players:online", fmt.Sprintf("%d", playerID)).Err()
}

func (r *Redis) GetOnlinePlayersInWorld(ctx context.Context, worldID uint32) ([]uint32, error) {
	all, err := r.client.HGetAll(ctx, "players:online").Result()
	if err != nil {
		return nil, err
	}

	var players []uint32
	for playerIDStr, wIDStr := range all {
		var pID, wID uint32
		fmt.Sscanf(playerIDStr, "%d", &pID)
		fmt.Sscanf(wIDStr, "%d", &wID)
		if wID == worldID {
			players = append(players, pID)
		}
	}
	return players, nil
}

// Action throttling (anti-cheat)
func (r *Redis) RecordAction(ctx context.Context, playerID uint32, action string) (int64, error) {
	key := fmt.Sprintf("actions:%d:%s", playerID, action)
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		r.client.Expire(ctx, key, time.Second)
	}
	return count, nil
}
