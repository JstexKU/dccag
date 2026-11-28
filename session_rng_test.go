package main

import "testing"

func TestSessionRNGIndependentExpeditions(t *testing.T) {
	const steps = 6000
	seedRNG(12345)
	wantGlobal := rng.Int63()
	seedRNG(12345)

	wantA := runHeadless(42, steps)
	wantB := runHeadless(99, steps)

	a := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	b := initialModelWithRNG(newSessionRNG(99), TownLegacy{}, nil)
	a.State, b.State = StatePlaying, StatePlaying
	for i := 0; i < steps; i++ {
		if a.State == StatePlaying {
			a.step()
		}
		if b.State == StatePlaying {
			b.step()
		}
	}
	if fingerprint(a) != fingerprint(wantA) || fingerprint(b) != fingerprint(wantB) {
		t.Fatal("interleaved sessions changed the independent expedition results")
	}
	if a.randomSource().Int63() != wantA.randomSource().Int63() ||
		b.randomSource().Int63() != wantB.randomSource().Int63() {
		t.Fatal("interleaved sessions changed the random draw sequence")
	}
	if rng.Int63() != wantGlobal {
		t.Fatal("session gameplay consumed the global compatibility RNG")
	}
}

func TestSessionRNGIsIndependentOfLegacyReseeding(t *testing.T) {
	a := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	b := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	seedRNG(900)
	if a.randomSource().Int63() != b.randomSource().Int63() {
		t.Fatal("legacy reseeding must not affect session-owned random streams")
	}
}
