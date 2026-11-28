package main

import (
	"sort"
)

func (m *Model) SelectTarget() *Hero {
	var candidates []*Hero
	totalWeight := 0

	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			w := h.Role.AggroWeight
			if h.HP < h.MaxHP/3 {
				w += 25
			}
			candidates = append(candidates, h)
			totalWeight += w
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	r := m.randomSource().Intn(totalWeight)
	curr := 0
	for _, h := range candidates {
		w := h.Role.AggroWeight
		if h.HP < h.MaxHP/3 {
			w += 25
		}
		curr += w
		if r < curr {
			return h
		}
	}
	return candidates[0]
}

func (m *Model) ApplyDamage(target *Hero, rawDmg int) (actual *Hero, finalDmg int, guarded bool) {
	if target.Class != ClassTank && target.Class != ClassPaladin {
		for _, guard := range m.Party {
			if !guard.IsDead && !guard.IsDowned && guard.Role.CanGuard && guard != target && guard.HP > guard.MaxHP/4 {
				chance := 30
				mitigation := 0.75
				if guard.Class == ClassTank {
					chance = 60
					mitigation = 0.50
				} else if guard.Class == ClassPaladin {
					chance = 50
					mitigation = 0.60
				}

				if m.randomSource().Intn(100) < chance {
					mitigated := int(float64(rawDmg) * mitigation)
					guard.HP -= mitigated
					globalDebugReport.DamageGuarded += (rawDmg - mitigated)
					guard.AddBlock()
					return guard, mitigated, true
				}
			}
		}
	}

	target.HP -= rawDmg
	return target, rawDmg, false
}

func (m *Model) startCombat(pos Point, pack *MonsterPack) {
	combat := &ActiveCombat{
		Pos:          pos,
		Pack:         pack,
		HasBarrel:    m.randomSource().Intn(100) < 30,
		FleeCooldown: 0,
		Round:        1,
	}

	m.clearCombatStatuses()

	biome := getBiome(m.Floor)
	speedPenalty := 0
	if biome.Name == BiomeGrotto {
		speedPenalty = 2
	}

	relicSpeed := 0
	if m.Relic != nil {
		relicSpeed = m.Relic.SpeedBonus
	}
	frost := frostPenalty(pack)

	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			h.IsGuarding = false
			h.IsBerserk = false
			h.IsStealthed = false
			h.IsCharged = false
			h.IsAura = false
			initRoll := m.randomSource().Intn(20) + 1 + h.TotalSpeed() + relicSpeed + m.Legacy.TanneryLevel - speedPenalty - frost
			combat.TurnQueue = append(combat.TurnQueue, TurnOrderEntry{
				Type: CombatantHero, HeroRef: h, Initiative: initRoll,
			})
		}
	}

	for _, mob := range pack.Members {
		if !mob.IsDead {
			initRoll := m.randomSource().Intn(20) + 1 + mob.Speed
			combat.TurnQueue = append(combat.TurnQueue, TurnOrderEntry{
				Type: CombatantMonster, MonsterRef: mob, Initiative: initRoll,
			})
		}
	}

	sort.Slice(combat.TurnQueue, func(i, j int) bool {
		return combat.TurnQueue[i].Initiative > combat.TurnQueue[j].Initiative
	})

	// Реликвия «Флакон Живой Ртути»: гарантированный первый ход у самого быстрого героя
	if m.Relic != nil && m.Relic.FirstStrike && len(combat.TurnQueue) > 0 {
		firstHeroIdx := -1
		for idx, entry := range combat.TurnQueue {
			if entry.Type == CombatantHero {
				firstHeroIdx = idx
				break
			}
		}
		if firstHeroIdx > 0 {
			heroEntry := combat.TurnQueue[firstHeroIdx]
			combat.TurnQueue = append([]TurnOrderEntry{heroEntry}, append(combat.TurnQueue[:firstHeroIdx], combat.TurnQueue[firstHeroIdx+1:]...)...)
		}
	}

	m.Combat = combat
	m.addLog(accentStyle.Render(T(m.Lang, "combat.log.start", pack.LivingCount())))
	m.announceAffixes(pack, frost)
}

// onMonsterKilled — единая точка обработки гибели монстра от руки героя h.
func (m *Model) onMonsterKilled(h *Hero, mob *Monster) {
	mob.HP = 0
	mob.IsDead = true
	h.Feats.Kills++
	m.distributePartyExp(mob.Exp)

	g := int(float64(mob.Exp) * m.goldMult())
	m.Gold += g
	m.Stats.TotalGoldEarned += g
	m.Stats.MonsterKills[mob.Type]++
	m.checkQuestProgress(QuestHuntMonster, mob.Type, 1)

	// Квест «Золотая лихорадка»: учёт добычи золота с монстров
	m.checkQuestProgress(QuestCollectGold, "", g)

	// Квест «Охота на мутантов»: уничтожение монстра с аффиксом
	if mob.Affix != AffixNone && mob.Affix != "" {
		m.checkQuestProgress(QuestAffixBounty, mob.Type, 1)
	}

	// Награда и прогресс за уничтожение Мини-босса
	if m.Combat.Pack.IsMiniBoss && mob.ID == 1 {
		m.checkQuestProgress(QuestHuntMiniBoss, mob.Type, 1)
		miniBossItem := generateItemForClassWithRNG(m.randomSource(), h.Class, m.Floor+1)
		miniBossItem.UpgradeLevel = 2
		m.addLog(accentStyle.Render(T(m.Lang, "combat.log.miniboss_trophy", miniBossItem.DisplayName(m.Lang))))
		m.equipOrBag(miniBossItem)
	}

	// Награда и прогресс за уничтожение Главного Босса (Пепельного Дракона)
	if mob.Type == MobDragon {
		h.Feats.BossKills++
		m.checkQuestProgress(QuestHuntBoss, mob.Type, 1)
		bossItem := generateItemForClassWithRNG(m.randomSource(), h.Class, m.Floor+2)
		bossItem.UpgradeLevel = 4
		m.addLog(accentStyle.Render(T(m.Lang, "combat.log.boss_relic", bossItem.DisplayName(m.Lang))))
		m.equipOrBag(bossItem)
	}

	// Квест «Безупречный строй»: если пачка полностью повержена без потерь в отряде
	if m.Combat.Pack.LivingCount() == 0 {
		flawless := true
		for _, ally := range m.Party {
			if ally.IsDead || ally.IsDowned || float64(ally.HP)/float64(ally.MaxHP) < 0.20 {
				flawless = false
				break
			}
		}
		if flawless {
			m.checkQuestProgress(QuestFlawlessFight, "", 1)
		}
	}

	m.checkAndAwardTitle(h)
}