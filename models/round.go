package models

import (
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"time"
)

type RoundStatus string

const (
	RoundLobby   RoundStatus = "LOBBY"
	RoundTakeoff             = "TAKEOFF"
	RoundCrash               = "CRASH"
	RoundSettled             = "SETTLED"
)

type Round struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	Nonce          int
	ServerSeed     *string
	ServerSeedHash string
	ClientSeed     string
	CrashPoint     float64
	Status         RoundStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (r *Round) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID, err = uuid.NewV4()
	}
	return
}
