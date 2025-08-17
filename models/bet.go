package models

import (
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"time"
)

type BetStatus string

const (
	BetPlaced    BetStatus = "PLACED"
	BetCashedOut           = "CASHED_OUT"
	BetLost                = "LOST"
	BetCancelled           = "CANCELLED"
)

type Bet struct {
	ID                    uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID                uuid.UUID `gorm:"type:uuid;index"`
	RoundID               uuid.UUID `gorm:"type:uuid;index"`
	AmountCents           int
	CashoutMultiplier     *float64
	AutoCashoutMultiplier *float64
	Status                BetStatus `gorm:"index"`
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (b *Bet) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID, err = uuid.NewV4()
	}
	return
}
