package game

import (
	"aviator-backend/models"
	"github.com/gofrs/uuid"
	"sync"
	"time"
)

type Phase string

const (
	PhaseLobby   Phase = "LOBBY"
	PhaseTakeoff       = "TAKEOFF"
	PhaseCrash         = "CRASH"
	PhaseSettled       = "SETTLED"
)

type EngineState struct {
	mu                sync.RWMutex
	Phase             Phase
	LobbyEndsAt       time.Time
	TakeoffStartedAt  time.Time
	CurrentMultiplier float64
	CurrentRoundID    uuid.UUID
	CurrentNonce      int
	ServerSeedHash    string
	ServerSeed        *string
	CrashPoint        float64
}

func (s *EngineState) snapshot() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]any{
		"phase":            s.Phase,
		"lobbyRemainingMs": max(0, s.LobbyEndsAt.Sub(time.Now()).Milliseconds()),
		"multiplier":       s.CurrentMultiplier,
		"round": map[string]any{
			"id":             s.CurrentRoundID.String(),
			"nonce":          s.CurrentNonce,
			"serverSeedHash": s.ServerSeedHash,
			"serverSeed":     s.ServerSeed,
			"crashPoint":     s.CrashPoint,
			"status":         string(models.RoundStatus(s.Phase)),
		},
	}
}
func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
