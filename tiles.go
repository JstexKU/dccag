package main

import (
	"fmt"
	"math/rand"
)

func generateRelic(level int) PartyRelic {
	return generateRelicWithRNG(rng, level)
}

func generateRelicWithRNG(random *rand.Rand, level int) PartyRelic {
	chosen := AllRelics[random.Intn(len(AllRelics))]

	nameKey := fmt.Sprintf("relic.%s.name.%d", string(chosen), level)
	descKey := fmt.Sprintf("relic.%s.desc", string(chosen))

	relic := PartyRelic{
		Type:        chosen,
		NameKey:     nameKey,
		Level:       level,
		DescKey:     descKey,
		GoldMult:    1.0,
		EnemyDmgMod: 1.0,
	}

	switch chosen {
	case RelicGreedCompass:
		relic.GoldMult = 1.15 + (float64(level) * 0.10)
		relic.EnemyDmgMod = 1.20 - (float64(level) * 0.02)
	case RelicMartyrCrown:
		relic.MartyrFury = true
	case RelicHolyGrail:
		relic.StressRes = 10 + (level * 10)
	case RelicPioneerEye:
		relic.VisionBonus = 1 + (level / 2) // +1 радиус на ур.1-2, +2 на ур.3
	case RelicQuicksilverVial:
		relic.SpeedBonus = 1 + level // +2..+4 к скорости всего отряда
		relic.FirstStrike = true
	case RelicObsidianAnvil:
		relic.GearTempered = true // закалка T2+ экипировки
	case RelicWhisperingSkull:
		relic.PartyCritBonus = 1 + level // -2..-4 к порогу крита
		relic.CritStressRisk = max(5, 20-level*3)
	case RelicPhoenixCore:
		relic.PhoenixCharged = true // заряд возрождения при смертельном уроне
	case RelicHornOfPlenty:
		relic.PotionPotency = 1.15 + (float64(level) * 0.10) // +25%..+45% силы зелий и привала
	case RelicInquisitorSeal:
		relic.BaneDmgBonus = 3 + (level * 2) // +5..+9 чистый урон по нежити/демонам/элите
	}

	return relic
}

func (m *Model) handleAltar() {
	m.Stats.AltarsUsed++
	m.checkQuestProgress(QuestUseAltar, "", 1)
	target := m.getRandomLivingHero()

	if target != nil {
		bloodCost := max(15, target.HP*35/100)
		target.HP -= bloodCost
		target.BaseAtk += 3
		m.addStress(target, 25)

		hName := target.DisplayName(m.Lang)
		if target.HP <= 0 {
			target.HP = 0
			target.DeathCauseCode = "dungeon.death.altar"
			target.CauseOfDeath = T(m.Lang, "dungeon.death.altar")
			m.hazardDeath(target)
			verb := TVerb(m.Lang, target.Gender, "fall")
			m.addLog(dangerStyle.Render(T(m.Lang, "dungeon.log.altar_death", hName, verb)))
		} else {
			verb := TVerb(m.Lang, target.Gender, "sacrifice")
			m.addLog(altarStyle.Render(T(m.Lang, "dungeon.log.altar_success", hName, verb, bloodCost)))
		}
	}
}

func (m *Model) handleFountain() {
	m.Stats.FountainsUsed++
	// Квест «Благодать источника»: посещение святого источника
	m.checkQuestProgress(QuestUseFountain, "", 1)

	for _, h := range m.Party {
		if !h.IsDead {
			h.HP = h.MaxHP
			h.MP = h.MaxMP
			h.Stress = max(0, h.Stress-60)
			if h.Stress == 0 {
				h.Affliction = AfflictionNone
			}
			h.IsGuarding = false
			h.IsBerserk = false
			h.IsStealthed = false
			h.IsCharged = false
			h.IsAura = false
		}
	}
	m.addLog(fountStyle.Render(T(m.Lang, "dungeon.log.fountain")))
}

func (m *Model) handleTrappedChest() {
	m.Stats.ChestsOpened++
	m.checkQuestProgress(QuestOpenChests, "", 1)
	d20 := m.randomSource().Intn(20) + 1

	rogueBonus := 0
	for _, h := range m.Party {
		if (h.Class == ClassRogue || h.Class == ClassRanger) && !h.IsDead {
			rogueBonus = 3
			break
		}
	}

	rollSuccess := (d20+rogueBonus >= 12)

	if rollSuccess {
		m.Stats.TrapsDisarmed++
		// Квест «Сапёрное дело»: успешное снятие ловушки
		m.checkQuestProgress(QuestDisarmTraps, "", 1)

		gold := int(float64(m.randomSource().Intn(25)+15) * m.goldMult())
		m.Gold += gold
		m.Stats.TotalGoldEarned += gold
		// Квест «Золотая лихорадка»: учёт золота из сундука
		m.checkQuestProgress(QuestCollectGold, "", gold)

		targetClass := ClassWarrior
		if lh := m.getRandomLivingHero(); lh != nil {
			targetClass = lh.Class
			lh.AddTreasure()
			lh.RevealSecret()
			// Квест «Тайные тропы»: вскрытие тайника
			m.checkQuestProgress(QuestSecrets, "", 1)
			m.checkAndAwardTitle(lh)
		}
		rareItem := generateItemForClassWithRNG(m.randomSource(), targetClass, m.Floor+1)
		m.addLog(goldStyle.Render(T(m.Lang, "dungeon.log.trapped_chest_success", gold, rareItem.DisplayName(m.Lang))))
		m.equipOrBag(rareItem)
	} else {
		m.addLog(dangerStyle.Render(T(m.Lang, "dungeon.log.trapped_chest_boom", d20)))
		for _, h := range m.Party {
			if !h.IsDead {
				trapDmg := m.randomSource().Intn(12) + 10
				h.HP -= trapDmg
				m.addStress(h, 25)
				if h.HP <= 0 {
					h.HP = 0
					h.DeathCauseCode = "dungeon.death.trap"
					h.CauseOfDeath = T(m.Lang, "dungeon.death.trap")
					m.hazardDeath(h)
				}
			}
		}
	}
}

func (m *Model) handleRelicTile() {
	m.checkQuestProgress(QuestFindRelic, "", 1)

	newLevel := 2
	switch {
	case m.Floor >= 11:
		newLevel = 3
	case m.Floor >= 6 && m.Relic != nil && m.Relic.Level >= 2:
		newLevel = 3
	}

	newRelic := generateRelicWithRNG(m.randomSource(), newLevel)

	if m.Relic == nil || newRelic.Level > m.Relic.Level {
		m.Relic = &newRelic
		m.addLog(relicTileStyle.Render(T(m.Lang, "dungeon.log.relic_found", T(m.Lang, newRelic.NameKey))))
	} else {
		m.Gold += 80
		m.Stats.TotalGoldEarned += 80
		// Квест «Золотая лихорадка»: компенсация за дубликат реликвии
		m.checkQuestProgress(QuestCollectGold, "", 80)
		m.addLog(goldStyle.Render(T(m.Lang, "dungeon.log.relic_salvaged")))
	}
}

func (m *Model) handleLoreTile() {
	if m.Legacy.UnlockedLore == nil {
		m.Legacy.UnlockedLore = NewUnlockedLoreStore()
	}

	biome := getBiome(m.Floor)

	// 1. Поиск неизученных томов текущего биома и общий пул неизученных
	var poolUnseenBiome []LoreVolume
	var poolUnseenAny []LoreVolume

	for _, v := range AllLoreVolumes {
		if !m.Legacy.UnlockedLore.IsUnlocked(v.ID) {
			if v.BiomeOrigin == biome.Name {
				poolUnseenBiome = append(poolUnseenBiome, v)
			}
			poolUnseenAny = append(poolUnseenAny, v)
		}
	}

	var chosen LoreVolume
	if len(poolUnseenBiome) > 0 {
		chosen = poolUnseenBiome[m.randomSource().Intn(len(poolUnseenBiome))]
	} else if len(poolUnseenAny) > 0 {
		chosen = poolUnseenAny[m.randomSource().Intn(len(poolUnseenAny))]
	} else if len(AllLoreVolumes) > 0 {
		// Если вся литература уже изучена — перечитываем случайный фолиант
		chosen = AllLoreVolumes[m.randomSource().Intn(len(AllLoreVolumes))]
	} else {
		return
	}

	isNew := m.Legacy.UnlockedLore.Unlock(chosen.ID)
	m.Stats.LoreFound++

	// 2. Вывод в журнал событий
	titleText := T(m.Lang, chosen.TitleKey)
	if isNew {
		m.addLog(titleStyle.Render(T(m.Lang, "dungeon.log.lore_discovered", titleText)))
	} else {
		m.addLog(accentStyle.Render(T(m.Lang, "dungeon.log.lore_reread", titleText)))
	}
	m.addLog(subtleStyle.Render("\"" + T(m.Lang, chosen.ExcerptKey) + "\""))

	// 3. Активация бонуса найденного свитка/книги
	switch chosen.Bonus.Type {
	case LoreBonusPartyExp:
		expAmt := chosen.Bonus.Value
		if expAmt <= 0 {
			expAmt = 60
		}
		m.distributePartyExp(expAmt)

	case LoreBonusStressHeal:
		healAmt := chosen.Bonus.Value
		if healAmt <= 0 {
			healAmt = 20
		}
		for _, h := range m.Party {
			if !h.IsDead && !h.IsDowned {
				h.Stress = max(0, h.Stress-healAmt)
				if h.Stress < 60 {
					h.Affliction = AfflictionNone
				}
			}
		}

	case LoreBonusClassPerk:
		m.distributePartyExp(50)
		for _, h := range m.Party {
			if !h.IsDead && h.Class == chosen.Bonus.TargetClass {
				h.Stress = max(0, h.Stress-15)
			}
		}

	case LoreBonusRacePerk:
		m.distributePartyExp(50)
		for _, h := range m.Party {
			if !h.IsDead && h.Race == chosen.Bonus.TargetRace {
				h.Stress = max(0, h.Stress-15)
			}
		}

	case LoreBonusBaneDmg:
		m.distributePartyExp(40)
	}
}