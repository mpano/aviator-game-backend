package game

import (
	"aviator-backend/config"
	"aviator-backend/db"
	"aviator-backend/models"
	"errors"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"sync"
	"time"
)

var cfg *config.Config
var engineState = &EngineState{}
var once sync.Once

func Init(c *config.Config) { cfg = c }
func RunEngine() {
	once.Do(func() {
		if cfg == nil {
			panic("Init before RunEngine")
		}
		go loop()
	})
}

func loop() {
	nonce := 0
	for {
		nonce++
		startLobby(nonce)
		beginTakeoff()
		time.Sleep(1500 * time.Millisecond)
	}
}

func startLobby(nonce int) {
	reveal := cfg.RevealServerSeedEveryRounds > 0
	h, s, crash, err := NewSeeds("demo-client", nonce, cfg.HouseEdgeBps, reveal)
	if err != nil {
		panic(err)
	}
	r := models.Round{Nonce: nonce, ServerSeed: s, ServerSeedHash: h, ClientSeed: "demo-client", CrashPoint: crash, Status: models.RoundLobby}
	if err := db.DB.Create(&r).Error; err != nil {
		panic(err)
	}

	engineState.mu.Lock()
	engineState.Phase = PhaseLobby
	engineState.LobbyEndsAt = time.Now().Add(time.Duration(cfg.LobbySeconds) * time.Second)
	engineState.CurrentMultiplier = 1.0
	engineState.CurrentRoundID = r.ID
	engineState.CurrentNonce = r.Nonce
	engineState.ServerSeedHash = r.ServerSeedHash
	engineState.ServerSeed = r.ServerSeed
	engineState.CrashPoint = r.CrashPoint
	engineState.mu.Unlock()

	broadcastJSON("round:state", engineState.snapshot())
	time.Sleep(time.Duration(cfg.LobbySeconds) * time.Second)
}

func beginTakeoff() {
	db.DB.Model(&models.Round{}).Where("id = ?", engineState.CurrentRoundID).Update("status", models.RoundTakeoff)
	engineState.mu.Lock()
	engineState.Phase = PhaseTakeoff
	engineState.TakeoffStartedAt = time.Now()
	engineState.mu.Unlock()
	broadcastJSON("round:state", engineState.snapshot())
	ticker := time.NewTicker(time.Duration(cfg.TickMS) * time.Millisecond)
	defer ticker.Stop()
	for {
		<-ticker.C
		if takeoffTick() {
			break
		}
	}
}

func takeoffTick() bool {
	engineState.mu.Lock()
	defer engineState.mu.Unlock()
	if engineState.Phase != PhaseTakeoff {
		return true
	}
	elapsed := time.Since(engineState.TakeoffStartedAt).Milliseconds()
	engineState.CurrentMultiplier = math.Max(1.0, math.Pow(1.0018, float64(elapsed)))
	go autoCashoutAt(engineState.CurrentMultiplier)
	broadcastJSON("round:multiplier", map[string]any{"multiplier": engineState.CurrentMultiplier})
	if engineState.CurrentMultiplier >= engineState.CrashPoint {
		go crashNow(engineState.CurrentMultiplier)
		return true
	}
	return false
}

func crashNow(at float64) {
	engineState.mu.Lock()
	engineState.Phase = PhaseCrash
	engineState.mu.Unlock()
	db.DB.Model(&models.Round{}).Where("id=?", engineState.CurrentRoundID).Update("status", models.RoundCrash)
	broadcastJSON("crash", map[string]any{"at": at})
	settleBets()
	engineState.mu.Lock()
	engineState.Phase = PhaseSettled
	engineState.mu.Unlock()
	broadcastJSON("round:state", engineState.snapshot())
	broadcastHistoryUpdate()
}

func autoCashoutAt(multiplier float64) {
	var bets []models.Bet
	if err := db.DB.Where("round_id = ? AND status = ?", engineState.CurrentRoundID, models.BetPlaced).Find(&bets).Error; err != nil {
		return
	}
	for _, b := range bets {
		if b.AutoCashoutMultiplier != nil && multiplier >= *b.AutoCashoutMultiplier {
			_ = cashout(&b, multiplier)
		}
	}
}

func placeBet(userID uuid.UUID, amountCents int, auto *float64) error {
	engineState.mu.RLock()
	phase := engineState.Phase
	roundID := engineState.CurrentRoundID
	engineState.mu.RUnlock()
	if phase != PhaseLobby {
		return errors.New("betting closed")
	}
	if amountCents <= 0 {
		return errors.New("invalid amount")
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		// Use Clause with FOR UPDATE to lock the row
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		if user.BalanceCents < amountCents {
			return errors.New("insufficient balance")
		}
		if err := tx.Model(&models.User{}).Where("id = ?", userID).Update("balance_cents", gorm.Expr("balance_cents - ?", amountCents)).Error; err != nil {
			return err
		}
		bet := models.Bet{UserID: userID, RoundID: roundID, AmountCents: amountCents, AutoCashoutMultiplier: auto, Status: models.BetPlaced}
		return tx.Create(&bet).Error
	})
}

func requestCashout(userID uuid.UUID, betID *string) (map[string]any, error) {
	engineState.mu.RLock()
	if engineState.Phase != PhaseTakeoff {
		engineState.mu.RUnlock()
		return nil, errors.New("not in takeoff")
	}
	roundID := engineState.CurrentRoundID
	curr := engineState.CurrentMultiplier
	engineState.mu.RUnlock()
	var bet models.Bet
	q := db.DB.Where("round_id=? AND user_id=? AND status=?", roundID, userID, models.BetPlaced)
	if betID != nil {
		q = q.Where("id=?", *betID)
	}
	if err := q.Order("created_at desc").First(&bet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	if err := cashout(&bet, curr); err != nil {
		return nil, err
	}
	at := math.Floor(curr*100) / 100
	payout := int(math.Floor(float64(bet.AmountCents) * at))
	return map[string]any{"betId": bet.ID, "payoutCents": payout, "at": at}, nil
}

func cashout(bet *models.Bet, multiplier float64) error {
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&models.Bet{}, "id=? AND status=?", bet.ID, models.BetPlaced).Error; err != nil {
			return err
		}
		val := math.Floor(multiplier*100) / 100
		if err := tx.Model(&models.Bet{}).Where("id=?", bet.ID).Updates(map[string]any{"status": models.BetCashedOut, "cashout_multiplier": val}).Error; err != nil {
			return err
		}
		payout := int(math.Floor(float64(bet.AmountCents) * val))
		return tx.Model(&models.User{}).Where("id=?", bet.UserID).Update("balance_cents", gorm.Expr("balance_cents + ?", payout)).Error
	})
}

func settleBets() {
	roundID := engineState.CurrentRoundID
	db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Bet{}).Where("round_id=? AND status=?", roundID, models.BetPlaced).Update("status", models.BetLost).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Round{}).Where("id=?", roundID).Update("status", models.RoundSettled).Error; err != nil {
			return err
		}
		return nil
	})
	broadcastBetsUpdate()
}

func betsSnapshot() ([]map[string]any, error) {
	roundID := engineState.CurrentRoundID
	var rows []models.Bet
	if err := db.DB.Where("round_id=?", roundID).Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id": r.ID, "roundId": r.RoundID, "amountCents": r.AmountCents,
			"status": r.Status, "cashoutMultiplier": r.CashoutMultiplier,
			"autoCashoutMultiplier": r.AutoCashoutMultiplier, "userId": r.UserID,
		})
	}
	return out, nil
}

func broadcastBetsUpdate() {
	if snap, err := betsSnapshot(); err == nil {
		broadcastJSON("bets:update", snap)
	}
}

func broadcastHistoryUpdate() {
	var items []models.Round
	db.DB.Order("created_at desc").Limit(20).Find(&items)
	h := make([]map[string]any, 0, len(items))
	for _, i := range items {
		h = append(h, map[string]any{"nonce": i.Nonce, "crashPoint": i.CrashPoint})
	}
	broadcastJSON("history:update", h)
}
