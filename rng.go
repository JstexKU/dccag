package main

import (
	"math/rand"
	"time"
)

// rng — единый источник случайности игры.
// По умолчанию сидируется временем; флаг -seed делает генерацию воспроизводимой.
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// seedRNG заменяет генератор на детерминированный с указанным зерном.
func seedRNG(seed int64) {
	rng = rand.New(rand.NewSource(seed))
}

// newSessionRNG creates an independent stream. A zero seed requests a random start.
func newSessionRNG(seed int64) *rand.Rand {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return rand.New(rand.NewSource(seed))
}

// randomSource retains the legacy global stream only for older test fixtures.
func (m *Model) randomSource() *rand.Rand {
	if m.random != nil {
		return m.random
	}
	return rng
}
