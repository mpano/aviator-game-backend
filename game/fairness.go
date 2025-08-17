package game

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"strconv"
)

func Sha256Hex(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func newServerSeed() (string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
func hexToFloat52(h string) float64 {
	if len(h) < 13 {
		return 0.5
	}
	v, _ := new(big.Int).SetString(h[:13], 16)
	den := new(big.Int).Lsh(big.NewInt(1), 52)
	n := new(big.Rat).SetFrac(v, den)
	f, _ := n.Float64()
	return f
}
func CrashPoint(serverSeed, clientSeed string, nonce, bps int) float64 {
	h := Sha256Hex(fmt.Sprintf("%s:%s:%d", serverSeed, clientSeed, nonce))
	r := hexToFloat52(h)
	raw := math.Max(1.0, 1/(1-r))
	edge := float64(10000-bps) / 10000
	val := math.Floor(raw*edge*100) / 100
	if val < 1.0 {
		return 1.0
	}
	return val
}
func VerifyCrashPoint(serverSeed, clientSeed, nonceStr string, bps int) (float64, error) {
	n, err := strconv.Atoi(nonceStr)
	if err != nil {
		return 0, err
	}
	return CrashPoint(serverSeed, clientSeed, n, bps), nil
}
func NewSeeds(clientSeed string, nonce int, bps int, reveal bool) (hash string, seedPtr *string, crash float64, err error) {
	s, err := newServerSeed()
	if err != nil {
		return "", nil, 0, err
	}
	hash = Sha256Hex(s)
	crash = CrashPoint(s, clientSeed, nonce, bps)
	if reveal {
		return hash, &s, crash, nil
	}
	return hash, nil, crash, nil
}
