package main

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestPartyTownRNGCompatibility(t *testing.T) {
	leader := HeroBlueprint{Name: "Leader", Race: RaceElf, Class: ClassMage}
	companion := HeroBlueprint{Name: "Companion", Race: RaceHuman, Class: ClassWarrior}
	const seed = 2026
	seedRNG(seed)
	wantParty := buildStartingParty(2, &leader, companion)
	wantRandomParty := buildStartingParty(0, nil)
	wantBlueprints := randomPartyBlueprints(LangEN)
	wantTown := generateTown()
	wantEst := generateTownEstablishments()
	wantNext := rng.Int63()

	random := rand.New(rand.NewSource(seed))
	gotParty := buildStartingPartyWithRNG(random, 2, &leader, companion)
	gotRandomParty := buildStartingPartyWithRNG(random, 0, nil)
	gotBlueprints := randomPartyBlueprintsWithRNG(random, LangEN)
	gotTown := generateTownWithRNG(random)
	gotEst := generateTownEstablishmentsWithRNG(random)
	if !reflect.DeepEqual(gotParty, wantParty) ||
		!reflect.DeepEqual(gotRandomParty, wantRandomParty) ||
		!reflect.DeepEqual(gotBlueprints, wantBlueprints) ||
		!reflect.DeepEqual(gotTown, wantTown) ||
		gotEst != wantEst || random.Int63() != wantNext {
		t.Fatal("explicit RNG changed party or town generation")
	}
}

func TestPartyTownGenerationIsIndependent(t *testing.T) {
	seedRNG(123)
	wantGlobal := rng.Int63()
	seedRNG(123)

	a := rand.New(rand.NewSource(777))
	b := rand.New(rand.NewSource(777))
	noise := rand.New(rand.NewSource(42))
	partyA := buildStartingPartyWithRNG(a, 0, nil)
	_ = buildStartingPartyWithRNG(noise, 1, nil)
	partyB := buildStartingPartyWithRNG(b, 0, nil)
	townA := generateTownWithRNG(a)
	_ = generateTownWithRNG(noise)
	townB := generateTownWithRNG(b)
	blueprintsA := randomPartyBlueprintsWithRNG(a, LangRU)
	_ = randomPartyBlueprintsWithRNG(noise, LangEN)
	blueprintsB := randomPartyBlueprintsWithRNG(b, LangRU)

	if !reflect.DeepEqual(partyA, partyB) || !reflect.DeepEqual(townA, townB) ||
		!reflect.DeepEqual(blueprintsA, blueprintsB) || a.Int63() != b.Int63() {
		t.Fatal("independent generation streams diverged")
	}
	if rng.Int63() != wantGlobal {
		t.Fatal("explicit party or town generator consumed global RNG")
	}
}
