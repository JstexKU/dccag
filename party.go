package main

import "math/rand"

func (m *Model) currentBagCapacity() int {
	return bagUpgrades[m.BagLevel].Capacity
}

func (m *Model) isPartyWiped() bool {
	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			return false
		}
	}
	return true
}

func (m *Model) getRandomLivingHero() *Hero {
	var living []*Hero
	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			living = append(living, h)
		}
	}
	if len(living) == 0 {
		return nil
	}
	return living[m.randomSource().Intn(len(living))]
}

// addStress добавляет герою стресс: сначала снижает его по всем источникам сопротивления,
// затем переносит часть на союзников и проверяет срыв (добродетель или психоз) и сердечный приступ.
func (m *Model) addStress(h *Hero, amt int) {
	if h.IsDead || h.IsDowned {
		return
	}
	amt = m.reduceStress(h, amt)
	h.Stress += amt
	m.applyStressSplash(h, amt)
	m.checkBreakingPoint(h)
	m.checkHeartAttack(h)
}

// reduceStress возвращает величину стресса после всех снижений: реликвия, раса,
// предметы (не больше 50%) и призвание «Вдохновитель».
func (m *Model) reduceStress(h *Hero, amt int) int {
	if m.Relic != nil && m.Relic.StressRes > 0 {
		amt = amt * (100 - m.Relic.StressRes) / 100
	}

	// Расовое сопротивление стрессу (например, Дварфы)
	raceMod := GetRaceModifiers(h.Race)
	if raceMod.StressResPercent > 0 {
		amt = amt * (100 - raceMod.StressResPercent) / 100
	}

	itemRes := 0
	for _, it := range []*EquipItem{h.Head, h.Chest, h.Legs} {
		if it != nil {
			itemRes += it.StressRes
		}
	}
	if itemRes > 50 {
		itemRes = 50
	}
	amt = amt * (100 - itemRes) / 100

	// Призвание «Вдохновитель»: рядом с лидером союзники переносят стресс легче.
	if !h.IsLeader && m.activeCalling() == CallingInspirer {
		amt = amt * (100 - callingInspirerStressCut) / 100
	}
	return amt
}

// applyStressSplash переносит половину сильного стресса (от 15) на остальных живых союзников.
func (m *Model) applyStressSplash(h *Hero, amt int) {
	if amt < 15 {
		return
	}
	splash := amt / 2
	for _, ally := range m.Party {
		if !ally.IsDead && !ally.IsDowned && ally != h {
			ally.Stress += splash
		}
	}
}

// checkBreakingPoint — на 100 стресса здоровый герой либо обретает добродетель, либо ломается.
func (m *Model) checkBreakingPoint(h *Hero) {
	if h.Stress < 100 || h.Affliction != AfflictionNone {
		return
	}

	virtueChance := 20
	if h.Race == RaceOlongr {
		virtueChance = 40
	} else if h.Race == RaceDwarf {
		virtueChance = 30
	}

	if m.randomSource().Intn(100) < virtueChance {
		h.Affliction = AfflictionVirtuous
		h.Stress = 0
		h.HP = h.MaxHP
		verb1 := TVerb(m.Lang, h.Gender, "conquer")
		verb2 := TVerb(m.Lang, h.Gender, "gain")
		m.addLog(healStyle.Render(T(m.Lang, "dungeon.log.virtue", h.FullName(m.Lang), verb1, verb2)))
		for _, ally := range m.Party {
			if !ally.IsDead && !ally.IsDowned {
				ally.Stress = max(0, ally.Stress-20)
			}
		}
		return
	}

	affs := []AfflictionType{AfflictionParanoid, AfflictionSelfish, AfflictionManiac}
	h.Affliction = affs[m.randomSource().Intn(len(affs))]
	verb := TVerb(m.Lang, h.Gender, "broken")
	affName := T(m.Lang, "affliction."+string(h.Affliction))
	m.addLog(stressStyle.Render(T(m.Lang, "dungeon.log.affliction", h.FullName(m.Lang), verb, affName)))
}

// checkHeartAttack — на 200 стресса (если герой не добродетелен) случается сердечный приступ:
// герой с одним очком здоровья погибает, иначе остаётся на грани.
func (m *Model) checkHeartAttack(h *Hero) {
	if h.Stress < 200 || h.Affliction == AfflictionVirtuous {
		return
	}
	h.Stress = 200

	if h.HP <= 1 {
		h.HP = 0
		h.IsDowned = true
		h.IsGuarding = false
		h.IsBerserk = false
		h.IsStealthed = false
		h.IsCharged = false
		h.IsAura = false
		h.DeathCauseCode = "dungeon.death.heart_attack"
		h.CauseOfDeath = T(m.Lang, "dungeon.death.heart_attack", T(m.Lang, "affliction."+string(h.Affliction)))
		m.addLog(dangerStyle.Render(T(m.Lang, "dungeon.log.heart_attack_death", h.DisplayName(m.Lang))))
		m.onLeaderDowned(h)
		for _, ally := range m.Party {
			if !ally.IsDead && !ally.IsDowned {
				ally.Stress += 35
			}
		}
		return
	}

	h.HP = 1
	h.Stress = 160
	verb := TVerb(m.Lang, h.Gender, "clutch")
	m.addLog(dangerStyle.Render(T(m.Lang, "dungeon.log.heart_attack", h.FullName(m.Lang), verb)))
	for _, ally := range m.Party {
		if !ally.IsDead && !ally.IsDowned && ally != h {
			ally.Stress += 20
		}
	}
}

func (m *Model) checkAndDrinkPotions(h *Hero) {
	if h.IsDead || h.IsDowned || len(h.Potions) == 0 || m.InTown {
		return
	}
	if m.ManualMode && m.Combat != nil {
		return
	}

	remainingPotions := []*Potion{}
	for _, p := range h.Potions {
		if p == nil {
			continue
		}

		shouldDrink := false
		switch p.Type {
		case PotionHP:
			missingHP := h.MaxHP - h.HP
			if float64(h.HP)/float64(h.MaxHP) <= float64(m.Tactics.PotionHPPct)/100 || missingHP >= p.Power {
				shouldDrink = true
			}
		case PotionMP:
			missingMP := h.MaxMP - h.MP
			skillNeeded := h.SkillCost
			if h.MP < skillNeeded || (h.MaxMP > 0 && float64(h.MP)/float64(h.MaxMP) <= 0.30) || missingMP >= p.Power {
				shouldDrink = true
			}
		case PotionStress:
			if h.Stress >= 70 || h.Affliction != AfflictionNone {
				shouldDrink = true
			}
		}

		if shouldDrink {
			verb := TVerb(m.Lang, h.Gender, "drink")
			pName := getPotionName(*p, m.Lang)
			hName := h.DisplayName(m.Lang)
			switch p.Type {
			case PotionHP:
				h.HP = min(h.MaxHP, h.HP+p.Power)
				m.addLog(potionStyle.Render(T(m.Lang, "dungeon.log.potion_hp", hName, verb, pName, p.Power)))
			case PotionMP:
				h.MP = min(h.MaxHP, h.MP+p.Power)
				m.addLog(potionStyle.Render(T(m.Lang, "dungeon.log.potion_mp", hName, verb, pName, p.Power)))
			case PotionStress:
				h.Stress = max(0, h.Stress-p.Power)
				h.Affliction = AfflictionNone
				verbStress := TVerb(m.Lang, h.Gender, "take")
				m.addLog(potionStyle.Render(T(m.Lang, "dungeon.log.potion_stress", hName, verbStress, pName, p.Power)))
			}
		} else {
			remainingPotions = append(remainingPotions, p)
		}
	}
	h.Potions = remainingPotions
}

type classBase struct {
	MaxHP, MaxMP, BaseDef, Speed int
	SkillNameKey                 string
	SkillCost                    int
}

func baseStatsFor(class HeroClass) classBase {
	maxHP := 42
	baseDef := 2
	speed := 10
	skillNameKey := "skill.strike"
	skillCost := 10
	maxMP := 35

	switch class {
	case ClassTank:
		maxHP = 60
		baseDef = 4
		speed = 8
		skillNameKey = "skill.tank_stance"
		skillCost = 8
		maxMP = 30
	case ClassPaladin:
		maxHP = 54
		baseDef = 3
		speed = 9
		skillNameKey = "skill.paladin_holy"
		skillCost = 10
		maxMP = 35
	case ClassWarrior:
		maxHP = 48
		baseDef = 2
		speed = 10
		skillNameKey = "skill.warrior_rage"
		skillCost = 10
		maxMP = 25
	case ClassMonk:
		maxHP = 44
		baseDef = 1
		speed = 13
		skillNameKey = "skill.monk_flurry"
		skillCost = 8
		maxMP = 30
	case ClassRogue:
		maxHP = 35
		baseDef = 1
		speed = 15
		skillNameKey = "skill.rogue_stealth"
		skillCost = 12
		maxMP = 35
	case ClassRanger:
		maxHP = 38
		baseDef = 1
		speed = 13
		skillNameKey = "skill.ranger_shot"
		skillCost = 9
		maxMP = 30
	case ClassMage:
		maxHP = 28
		baseDef = 0
		speed = 11
		skillNameKey = "skill.mage_charge"
		skillCost = 15
		maxMP = 45
	case ClassWarlock:
		maxHP = 34
		baseDef = 1
		speed = 10
		skillNameKey = "skill.warlock_curse"
		skillCost = 11
		maxMP = 40
	case ClassCleric:
		maxHP = 34
		baseDef = 2
		speed = 9
		skillNameKey = "skill.cleric_aura"
		skillCost = 12
		maxMP = 40
	case ClassBard:
		maxHP = 36
		baseDef = 1
		speed = 12
		skillNameKey = "skill.bard_song"
		skillCost = 9
		maxMP = 40
	}

	return classBase{
		MaxHP: maxHP, MaxMP: maxMP, BaseDef: baseDef, Speed: speed,
		SkillNameKey: skillNameKey, SkillCost: skillCost,
	}
}

// createHero создаёт героя заданного класса, подбирая синергичную расу и аутентичное имя
func createHero(class HeroClass, floor int, smithyLvl int) *Hero {
	return createHeroWithRNG(rng, class, floor, smithyLvl)
}

func createHeroWithRNG(random *rand.Rand, class HeroClass, floor int, smithyLvl int) *Hero {
	race := PickRaceForClassWithRNG(random, class)
	gender := GenderMale
	if random.Intn(2) == 1 {
		gender = GenderFemale
	}
	nameDef := getRandomHeroNameWithRNG(random, race, gender)
	return buildHeroWithRNG(random, class, race, nameDef.NameKey, gender, floor, smithyLvl)
}

func buildHero(class HeroClass, race RaceType, nameKey string, gender Gender, floor int, smithyLvl int) *Hero {
	return buildHeroWithRNG(rng, class, race, nameKey, gender, floor, smithyLvl)
}

func buildHeroWithRNG(random *rand.Rand, class HeroClass, race RaceType, nameKey string, gender Gender, floor int, smithyLvl int) *Hero {
	targetLevel := max(1, floor/2)

	base := baseStatsFor(class)
	maxHP := base.MaxHP
	maxMP := base.MaxMP
	baseDef := base.BaseDef
	speed := base.Speed
	skillNameKey := base.SkillNameKey
	skillCost := base.SkillCost

	raceMod := GetRaceModifiers(race)
	if raceMod.MaxHPBonusPercent != 0 {
		maxHP += int(float64(maxHP) * raceMod.MaxHPBonusPercent)
	}

	h := &Hero{
		NameKey:      nameKey,
		Race:         race,
		Gender:       gender,
		Class:        class,
		Role:         GetClassRole(class),
		Level:        1,
		Exp:          0,
		MaxHP:        maxHP,
		HP:           maxHP,
		MaxMP:        maxMP,
		MP:           maxMP,
		BaseAtk:      heroBaseAtk + smithyLvl,
		BaseDef:      baseDef,
		Speed:        speed,
		SkillNameKey: skillNameKey,
		SkillCost:    skillCost,
		IsDead:       false,
		IsDowned:     false,
		Affliction:   AfflictionNone, // пустая строка ломала проверки «== / != AfflictionNone» и ключ перевода
		Potions:      []*Potion{},
	}

	for h.Level < targetLevel {
		h.GainExp(h.NextLevelExp())
	}

	itemFloor := max(1, floor)
	w := generateItemForClassSlotWithRNG(random, class, SlotWeapon, itemFloor)
	w.UpgradeLevel = smithyLvl
	h.Weapon = &w

	head := generateItemForClassSlotWithRNG(random, class, SlotHead, itemFloor)
	h.Head = &head
	ch := generateItemForClassSlotWithRNG(random, class, SlotChest, itemFloor)
	h.Chest = &ch
	legs := generateItemForClassSlotWithRNG(random, class, SlotLegs, itemFloor)
	h.Legs = &legs
	h.refreshGearBonuses() // здоровье и мана со стартовой экипировки

	return h
}

func (m *Model) distributePartyExp(expAmt int) {
	var living []*Hero
	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			living = append(living, h)
		}
	}
	if len(living) == 0 {
		return
	}

	expPerHero := expAmt / len(living)
	if expPerHero < 1 {
		expPerHero = 1
	}

	for _, h := range living {
		actualExp := expPerHero
		raceMod := GetRaceModifiers(h.Race)
		if raceMod.ExpBonusPercent > 0 {
			actualExp += int(float64(actualExp) * raceMod.ExpBonusPercent)
		}
		if m.activeCalling() == CallingMentor {
			actualExp += actualExp * callingMentorExpPct / 100
		}
		// Эликсир Усердия: прибавка до конца вылазки
		if h.ExpElixirPct > 0 {
			actualExp += actualExp * h.ExpElixirPct / 100
		}

		if h.GainExp(actualExp) {
			verb := TVerb(m.Lang, h.Gender, "reach")
			m.addLog(healStyle.Render(T(m.Lang, "dungeon.log.lvl_up", h.DisplayName(m.Lang), verb, h.Level)))
		}
	}
}

func (m *Model) equipOrBag(item EquipItem) {
	var bestHero *Hero
	maxDiff := -99999

	for _, h := range m.Party {
		if h.IsDead || h.IsDowned {
			continue
		}
		if item.AllowedClass != "" && item.AllowedClass != h.Class {
			continue
		}

		currItem := h.GetItemInSlot(item.Slot)
		currStat := 0
		if currItem != nil {
			currStat = currItem.TotalStat()
		}

		diff := item.TotalStat() - currStat
		if diff > maxDiff {
			maxDiff = diff
			bestHero = h
		}
	}

	if bestHero != nil && maxDiff > 0 {
		oldItem := bestHero.GetItemInSlot(item.Slot)
		if oldItem != nil {
			if len(m.Bag) < m.currentBagCapacity() {
				m.Bag = append(m.Bag, *oldItem)
			} else {
				m.addLog(subtleStyle.Render(T(m.Lang, "dungeon.log.bag_full", oldItem.DisplayName(m.Lang))))
			}
		}
		newItem := item
		bestHero.SetItemInSlot(newItem.Slot, &newItem)
		verb := TVerb(m.Lang, bestHero.Gender, "equip")
		slotName := T(m.Lang, "slot."+string(item.Slot))
		m.addLog(healStyle.Render(T(m.Lang, "dungeon.log.equip_swap",
			bestHero.DisplayName(m.Lang), verb, slotName, newItem.DisplayName(m.Lang), newItem.TotalStat())))
	} else {
		if len(m.Bag) >= m.currentBagCapacity() {
			m.addLog(subtleStyle.Render(T(m.Lang, "dungeon.log.bag_full", item.DisplayName(m.Lang))))
			return
		}
		m.Bag = append(m.Bag, item)
		m.addLog(subtleStyle.Render(T(m.Lang, "dungeon.log.bag_stored", item.DisplayName(m.Lang))))
	}
}

// recordFallenHero заносит героя в список павших и обнуляет его состояние. Снаряжение и зелья
// СТИРАЮТСЯ: павший ничего не оставляет отряду (мёртвый герой не возвращает вещи в сумку).
// Если у отряда реликвия «Корона мученика», остальные получают бонус к атаке.
func (m *Model) recordFallenHero(h *Hero) {
	m.Stats.FallenHeroes = append(m.Stats.FallenHeroes, FallenHeroRecord{
		FullName: h.FullName(m.Lang),
		Class:    h.Class,
		Cause:    h.CauseOfDeath,
		CauseCode: h.DeathCauseCode,
		Floor:    m.Floor,
	})

	h.IsDead = true
	h.IsDowned = false
	h.IsGuarding = false
	h.IsBerserk = false
	h.IsStealthed = false
	h.IsCharged = false
	h.IsAura = false
	h.Weapon = nil
	h.Head = nil
	h.Chest = nil
	h.Legs = nil
	h.Potions = []*Potion{}

	if m.Relic != nil && m.Relic.MartyrFury {
		m.addLog(fireStyle.Render(T(m.Lang, "dungeon.log.martyr_crown")))
		for _, ally := range m.Party {
			if !ally.IsDead && !ally.IsDowned {
				ally.BaseAtk += 4
			}
		}
	}
}