package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// saveVersion — версия ФОРМАТА файла сохранения, а не версия игры. Игра 2.x и 3.x пишут
// version 1; число увеличивается только при несовместимом изменении структуры SaveData.
const saveVersion = 1

// SaveData — всё, что переживает закрытие игры: наследие столицы,
// язык интерфейса, настройки автопилота и созданный игроком герой-лидер.
type SaveData struct {
	Version int            `json:"version"`
	Lang    Language       `json:"lang"`
	Legacy  TownLegacy     `json:"legacy"`
	Tactics Tactics        `json:"tactics"`
	Hero    *HeroBlueprint `json:"hero,omitempty"`

	// Спутники лидера, созданные игроком (до четырёх). Без лидера не используются.
	Companions []HeroBlueprint `json:"companions,omitempty"`
}

var (
	saveEnabled      = true // отключается флагом -no-save
	savePathOverride string // используется тестами
)

func savePath() (string, error) {
	if savePathOverride != "" {
		return savePathOverride, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "dccag", "save.json"), nil
}

// sanitized страхует от отрицательных и «раздутых» значений в испорченном файле сохранения.
func (l TownLegacy) sanitized() TownLegacy {
	l.TreasuryGold = max(0, l.TreasuryGold)
	l.TotalInvested = max(0, l.TotalInvested)
	l.SmithyLevel = clampInt(l.SmithyLevel, 0, 99)
	l.TanneryLevel = clampInt(l.TanneryLevel, 0, 99)
	l.ChurchLevel = clampInt(l.ChurchLevel, 0, 99)
	l.TavernLevel = clampInt(l.TavernLevel, 0, 99)
	if l.UnlockedLore == nil {
		l.UnlockedLore = NewUnlockedLoreStore()
	}
	return l
}

// loadSave читает сохранение; второе значение false, если файла нет или он повреждён.
func loadSave() (SaveData, bool) {
	if !saveEnabled {
		return SaveData{}, false
	}
	path, err := savePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot locate save: %v\n", err)
		return SaveData{}, false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "Cannot read save %s: %v\n", path, err)
		}
		return SaveData{}, false
	}
	sd, err := decodeSave(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot load save %s (original preserved): %v\n", path, err)
		return SaveData{}, false
	}
	return sd, true
}

// decodeSave проверяет формат и нормализует поддерживаемые данные.
// Версия 0 не объявлялась поддерживаемым форматом: существующие 2.x/3.x пишут 1.
func decodeSave(raw []byte) (SaveData, error) {
	var sd SaveData
	if err := json.Unmarshal(raw, &sd); err != nil {
		return SaveData{}, err
	}
	if sd.Version != saveVersion {
		return SaveData{}, fmt.Errorf("unsupported save version %d (expected %d)", sd.Version, saveVersion)
	}
	if sd.Tactics == (Tactics{}) {
		sd.Tactics = DefaultTactics()
	}
	if sd.Tactics.TrainingGap == 0 {
		sd.Tactics.TrainingGap = DefaultTactics().TrainingGap // сохранения до 3.3 не знали про тренировку
	}
	sd.Tactics = sd.Tactics.Clamped()
	sd.Legacy = sd.Legacy.sanitized()

	validLang := false
	for _, l := range SupportedLanguages {
		if sd.Lang == l {
			validLang = true
			break
		}
	}
	if !validLang {
		sd.Lang = LangRU
	}

	if sd.Hero != nil {
		hero := sd.Hero.Sanitized()
		if hero.Valid() {
			sd.Hero = &hero
		} else {
			sd.Hero = nil
		}
	}
	sd.Companions = sanitizeCompanions(sd.Hero, sd.Companions)
	return sd, nil
}

// writeSave атомарно записывает сохранение (через временный файл).
func writeSave(sd SaveData) error {
	path, err := savePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	sd.Version = saveVersion
	raw, err := json.MarshalIndent(sd, "", "  ")
	if err != nil {
		return err
	}
	// Не затираем повреждённые или более новые профили. Игрок может
	// вручную восстановить резервную копию либо явно сбросить профиль.
	old, err := os.ReadFile(path)
	if err == nil {
		if _, err := decodeSave(old); err != nil {
			return fmt.Errorf("refusing to overwrite existing save: %w", err)
		}
		if err := replaceSaveFile(path+".bak", old); err != nil {
			return fmt.Errorf("backup save: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read existing save: %w", err)
	}
	return replaceSaveFile(path, raw)
}

// replaceSaveFile пишет в уникальный временный файл в той же директории.
// При ошибке временный файл удаляется, исходный путь не удаляется заранее.
func replaceSaveFile(path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".dccag-save-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	defer f.Close()
	if _, err := f.Write(raw); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// persistState сохраняет состояние, если сохранения включены. Ошибки записи не должны ронять игру.
func persistState(lang Language, legacy TownLegacy, t Tactics, hero *HeroBlueprint, companions ...HeroBlueprint) {
	if !saveEnabled {
		return
	}
	if err := writeSave(SaveData{Lang: lang, Legacy: legacy, Tactics: t, Hero: hero, Companions: sanitizeCompanions(hero, companions)}); err != nil {
		fmt.Fprintf(os.Stderr, "Cannot save profile: %v\n", err)
	}
}

// legacyAfterRun считает наследие, которое достанется следующему забегу:
// налог с добычи уходит в казну и учитывается как вклад в развитие столицы.
func legacyAfterRun(m Model) TownLegacy {
	saved := int(float64(m.Gold) * LegacyTaxRate)
	legacy := m.Legacy
	legacy.TreasuryGold = saved
	legacy.TotalInvested += saved

	if legacy.UnlockedLore == nil {
		legacy.UnlockedLore = NewUnlockedLoreStore()
	} else {
		cloned := NewUnlockedLoreStore()
		for k, v := range legacy.UnlockedLore {
			cloned[k] = v
		}
		legacy.UnlockedLore = cloned
	}
	return legacy
}

// sanitizeCompanions оставляет только пригодных спутников (не больше четырёх) и только
// при наличии лидера: без него отряд всё равно собирается случайно.
func sanitizeCompanions(leader *HeroBlueprint, list []HeroBlueprint) []HeroBlueprint {
	if leader == nil || len(list) == 0 {
		return nil
	}
	var out []HeroBlueprint
	for _, c := range list {
		c = c.Sanitized()
		if !c.Valid() || len(out) >= partySize-1 {
			continue
		}
		out = append(out, c)
	}
	return out
}
