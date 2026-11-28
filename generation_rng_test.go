package main

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestExplicitGenerationRNGDoesNotConsumeGlobalStream(t *testing.T) {
	seedRNG(100)
	a := initialModel()
	b := initialModel()
	b.CurrentQuest = a.CurrentQuest
	b.Floor = a.Floor

	seedRNG(555)
	wantGlobal := rng.Int63()
	seedRNG(555)

	first := rand.New(rand.NewSource(42))
	second := rand.New(rand.NewSource(42))
	a.generateDungeonWithRNG(first)
	noise := rand.New(rand.NewSource(99))
	for i := 0; i < 10; i++ {
		_ = spawnMonsterPackWithRNG(noise, false, 5)
		_ = generateItemForClassWithRNG(noise, ClassMage, 5)
	}
	b.generateDungeonWithRNG(second)

	if !reflect.DeepEqual(a.Grid, b.Grid) || !reflect.DeepEqual(a.Packs, b.Packs) ||
		a.PartyPos != b.PartyPos {
		t.Fatal("independent streams with the same seed must generate the same dungeon")
	}
	for i := 0; i < 20; i++ {
		itemA := generateItemForClassWithRNG(first, ClassWarrior, 8)
		packA := spawnMonsterPackWithRNG(first, false, 8)
		_ = noise.Int63()
		itemB := generateItemForClassWithRNG(second, ClassWarrior, 8)
		packB := spawnMonsterPackWithRNG(second, false, 8)
		if !reflect.DeepEqual(itemA, itemB) || !reflect.DeepEqual(packA, packB) {
			t.Fatal("independent generation streams diverged")
		}
	}
	if rng.Int63() != wantGlobal {
		t.Fatal("explicit generation unexpectedly consumed global RNG")
	}
}

func TestGenerationRNGCompatibility(t *testing.T) {
	const seed = 987
	seedRNG(seed)
	wantItem := generateItemForClass(ClassMage, 8)
	wantSlot := generateItemForClassSlot(ClassRogue, SlotHead, 8)
	wantPack := spawnMonsterPack(false, 8)
	wantNext := rng.Int63()

	random := rand.New(rand.NewSource(seed))
	gotItem := generateItemForClassWithRNG(random, ClassMage, 8)
	gotSlot := generateItemForClassSlotWithRNG(random, ClassRogue, SlotHead, 8)
	gotPack := spawnMonsterPackWithRNG(random, false, 8)
	if !reflect.DeepEqual(gotItem, wantItem) || !reflect.DeepEqual(gotSlot, wantSlot) ||
		!reflect.DeepEqual(gotPack, wantPack) || random.Int63() != wantNext {
		t.Fatal("explicit generators must preserve existing results and draw order")
	}
}
