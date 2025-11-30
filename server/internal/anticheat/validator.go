package anticheat

import (
	"sync"
	"time"

	"pixelrealm/internal/game"
)

// Validator handles anti-cheat checks
type Validator struct {
	mu sync.RWMutex

	// Configuration
	maxActionsPerSecond int
	positionTolerance   float32
	maxSpeed            float32

	// Player tracking
	playerActions map[uint32]*PlayerActionTracker
}

type PlayerActionTracker struct {
	LastActionTime   time.Time
	ActionCount      int
	LastPositions    []Position
	SuspicionScore   int
	ViolationCount   int
	LastViolation    time.Time
}

type Position struct {
	X, Y      float32
	Timestamp time.Time
}

func NewValidator(maxActions int, posTolerance, maxSpeed float32) *Validator {
	return &Validator{
		maxActionsPerSecond: maxActions,
		positionTolerance:   posTolerance,
		maxSpeed:            maxSpeed,
		playerActions:       make(map[uint32]*PlayerActionTracker),
	}
}

// ValidateAction checks if an action is allowed (rate limiting)
func (v *Validator) ValidateAction(playerID uint32) bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	tracker := v.getOrCreateTracker(playerID)
	now := time.Now()

	// Reset counter if more than 1 second has passed
	if now.Sub(tracker.LastActionTime) > time.Second {
		tracker.ActionCount = 0
	}

	tracker.ActionCount++
	tracker.LastActionTime = now

	if tracker.ActionCount > v.maxActionsPerSecond {
		tracker.ViolationCount++
		tracker.LastViolation = now
		return false
	}

	return true
}

// ValidateMovement checks if player movement is legitimate
func (v *Validator) ValidateMovement(player *game.Player, reportedX, reportedY float32) ValidationResult {
	v.mu.Lock()
	defer v.mu.Unlock()

	tracker := v.getOrCreateTracker(player.ID)
	now := time.Now()

	serverX, serverY := player.GetPosition()

	// Calculate deviation from server position
	dx := abs32(reportedX - serverX)
	dy := abs32(reportedY - serverY)

	result := ValidationResult{
		Valid:     true,
		Corrected: false,
	}

	// Check position tolerance
	if dx > v.positionTolerance*32 || dy > v.positionTolerance*32 {
		tracker.SuspicionScore++
		result.SuspicionIncrease = 1

		// If too far off, force correction
		if dx > v.positionTolerance*64 || dy > v.positionTolerance*64 {
			result.Corrected = true
			result.CorrectedX = serverX
			result.CorrectedY = serverY
		}
	}

	// Check speed (if we have previous positions)
	if len(tracker.LastPositions) > 0 {
		lastPos := tracker.LastPositions[len(tracker.LastPositions)-1]
		dt := now.Sub(lastPos.Timestamp).Seconds()
		if dt > 0 {
			speed := distance(reportedX, reportedY, lastPos.X, lastPos.Y) / float32(dt)
			if speed > v.maxSpeed*32 { // maxSpeed is in tiles/sec
				tracker.SuspicionScore += 2
				result.SuspicionIncrease += 2
				result.SpeedViolation = true
			}
		}
	}

	// Record position
	tracker.LastPositions = append(tracker.LastPositions, Position{
		X:         reportedX,
		Y:         reportedY,
		Timestamp: now,
	})

	// Keep only last 10 positions
	if len(tracker.LastPositions) > 10 {
		tracker.LastPositions = tracker.LastPositions[1:]
	}

	// Check if player should be flagged
	if tracker.SuspicionScore > 50 {
		result.ShouldFlag = true
	}

	// Decay suspicion over time
	if now.Sub(tracker.LastViolation) > 30*time.Second && tracker.SuspicionScore > 0 {
		tracker.SuspicionScore--
	}

	return result
}

// ValidateBlockAction checks if a block action is valid
func (v *Validator) ValidateBlockAction(player *game.Player, blockX, blockY int, maxReach int) bool {
	px, py := player.GetPosition()
	playerTileX := int(px / 32)
	playerTileY := int(py / 32)

	// Check reach distance
	dx := abs(blockX - playerTileX)
	dy := abs(blockY - playerTileY)

	if dx > maxReach || dy > maxReach {
		return false
	}

	return true
}

// GetPlayerSuspicion returns the suspicion score for a player
func (v *Validator) GetPlayerSuspicion(playerID uint32) int {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if tracker, ok := v.playerActions[playerID]; ok {
		return tracker.SuspicionScore
	}
	return 0
}

// ResetPlayer clears tracking data for a player
func (v *Validator) ResetPlayer(playerID uint32) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.playerActions, playerID)
}

func (v *Validator) getOrCreateTracker(playerID uint32) *PlayerActionTracker {
	if tracker, ok := v.playerActions[playerID]; ok {
		return tracker
	}
	tracker := &PlayerActionTracker{
		LastActionTime: time.Now(),
		LastPositions:  make([]Position, 0, 10),
	}
	v.playerActions[playerID] = tracker
	return tracker
}

type ValidationResult struct {
	Valid             bool
	Corrected         bool
	CorrectedX        float32
	CorrectedY        float32
	SuspicionIncrease int
	SpeedViolation    bool
	ShouldFlag        bool
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func distance(x1, y1, x2, y2 float32) float32 {
	dx := x2 - x1
	dy := y2 - y1
	return sqrt32(dx*dx + dy*dy)
}

func sqrt32(x float32) float32 {
	// Simple Newton-Raphson approximation
	if x <= 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}
