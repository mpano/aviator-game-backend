package config

import (
	"github.com/joho/godotenv"
	"os"
	"strconv"
)

type Config struct {
	Port                                                                                      string
	DBHost, DBPort, DBUser, DBPass, DBName, DBSSL                                             string
	LobbySeconds, TickMS, HouseEdgeBps, DemoStartingBalanceCents, RevealServerSeedEveryRounds int
}

func Load() *Config {
	_ = godotenv.Load()
	c := &Config{
		Port:   get("PORT", "3000"),
		DBHost: get("DB_HOST", "127.0.0.1"),
		DBPort: get("DB_PORT", "5432"),
		DBUser: get("DB_USER", "postgres"),
		DBPass: get("DB_PASS", "password"),
		DBName: get("DB_NAME", "aviator_demo"),
		DBSSL:  get("DB_SSLMODE", "disable"),
	}
	c.LobbySeconds = atoi(get("LOBBY_SECONDS", "6"))
	c.TickMS = atoi(get("TICK_MS", "80"))
	c.HouseEdgeBps = atoi(get("HOUSE_EDGE_BPS", "100"))
	c.DemoStartingBalanceCents = atoi(get("DEMO_STARTING_BALANCE", "100000"))
	c.RevealServerSeedEveryRounds = atoi(get("REVEAL_SERVER_SEED_EVERY_ROUNDS", "1"))
	return c
}
func get(k, d string) string {
	if v, ok := os.LookupEnv(k); ok {
		return v
	}
	return d
}
func atoi(s string) int { i, _ := strconv.Atoi(s); return i }
