package main

import (
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type GameState int

const (
	StateMenu GameState = iota
	StatePlaying
	StateDefeat
	StateStatsManual
	StateArmory
	StateInfoBook
	StateTactics
	StateCreator
	StateLibrary
	StateCharacter // окно «Персонажи» (ui_character.go)
)

type TownPhase int

const (
	TownPhaseSellLoot TownPhase = iota
	TownPhaseMagistrate
	TownPhaseChurch
	TownPhaseTavern
	TownPhaseGuild
	TownPhaseSmithy
	TownPhaseTannery
	TownPhaseAlchemist
	TownPhaseDepart
)

type Model struct {
	pathScratch *bfsWorkspace // Reused by sequential dungeon searches.
	random *rand.Rand // Session-owned random stream; nil only for legacy test models.

	Lang             Language
	State            GameState
	MenuCountdown    int
	TermWidth        int
	TermHeight       int
	MapWidth         int
	MapHeight        int
	Grid             [][]Tile
	Explored         [][]bool
	Packs            map[Point]*MonsterPack
	VisitedFloors    map[int]*FloorState // Кэш посещённых этажей подземелья
	PartyPos         Point
	CameraPos        Point // Плавная позиция центра камеры (устранение тряски экрана)
	PathHistory      []Point
	LoopDetectCount  int
	Party            []*Hero
	Bag              []EquipItem
	BagLevel         int
	Gold             int
	Floor            int
	InTown           bool
	TownPhase        TownPhase
	TownDialog       string
	TownHistory      []string
	TownEst          TownEstablishments
	Combat           *ActiveCombat
	Logs             []string
	AutoMode         bool
	SpeedMs          int
	TownDelayMs      int
	StatsScroll      int
	CharIndex        int // герой, открытый в окне «Персонажи»
	LogScroll        int
	CodexTab         int
	RestartCountdown int
	CurrentQuest     AutoQuest
	Relic            *PartyRelic
	Legacy           TownLegacy
	Stats            RunStats
	RunCounted       bool // защита от двойного учёта рана в accumulateDebugReport
	RestTurnsLeft    int  // сколько шагов отряд ещё сидит на привале (0 — не на привале)
	TickGen          int  // поколение цепочки тиков: устаревшие тики игнорируются
	Tactics          Tactics
	TacticsSel       int
	ManualMode       bool // ручное управление: игрок ходит по карте и командует в бою
	ManualLastCamp   int  // Stats.TotalSteps на момент последнего ручного привала
	MarketState      MarketServiceState
	MagistrateState  MagistrateServiceState
	ChurchState      ChurchServiceState
	TavernState      TavernServiceState
	GuildState       GuildServiceState
	SmithyState      ForgeServiceState
	TanneryState     ForgeServiceState
	AlchemistState   AlchemistServiceState
	LibraryState     LibraryState

	// Герой-лидер, созданный игроком (Blueprint == nil — отряд случайный), экран создания и меню.
	Blueprint         *HeroBlueprint
	Companions        []HeroBlueprint // созданные игроком спутники лидера (слоты 2–5)

	// Город-карта и вход в подземелье (v3.3).
	Town              *TownMap
	TownPos           Point            // где отряд на карте города
	TownWalking       bool             // отряд идёт по улицам (иначе показана карточка заведения)
	TownVisit         bool             // идёт визит, начатый на карте
	TownDwell         int              // тики паузы внутри заведения: карточка успевает показаться
	TownLeaving       bool             // заведение закончено, после паузы отряд выходит
	TownNextPhase     TownPhase        // куда отряд идёт после выхода
	GateState         GateServiceState // карточка Врат подземелья
	MaxFloor          int              // самый глубокий достигнутый этаж
	Training          bool             // отряд на тренировочном этаже
	TripStartMaxFloor int              // MaxFloor на момент выхода из города
	FailStreak        int              // вылазок подряд, закончившихся отступлением без продвижения

	Creator           CreatorState
	MenuGen           int  // поколение таймера меню: устаревшие тики игнорируются
	MenuConfirmRemove bool // в меню нажат X: ждём подтверждения удаления героя
}

type (
	// TickMsg несёт номер поколения цепочки тиков (см. Model.restartTicks).
	TickMsg        struct{ Gen int }
	RestartTickMsg time.Time
	// MenuTickMsg несёт номер поколения таймера меню (см. Model.MenuGen).
	MenuTickMsg struct{ Gen int }
)

func initialModelWithLegacy(legacy TownLegacy) Model {
	return initialModelWith(legacy, nil)
}

// initialModelWith создаёт модель новой экспедиции; с чертежом отряд ведёт созданный игроком лидер.
func initialModelWith(legacy TownLegacy, bp *HeroBlueprint, companions ...HeroBlueprint) Model {
	return initialModelWithRNG(nil, legacy, bp, companions...)
}

func initialModelWithRNG(session *rand.Rand, legacy TownLegacy, bp *HeroBlueprint, companions ...HeroBlueprint) Model {
	random := session
	if random == nil {
		random = rng
	}
	if legacy.UnlockedLore == nil {
		legacy.UnlockedLore = NewUnlockedLoreStore()
	}

	heroes := buildStartingPartyWithRNG(random, legacy.SmithyLevel, bp, companions...)

	activeRelic := generateRelicWithRNG(random, 1)

	m := Model{
		random:           session,
		Lang:             LangRU,
		State:            StateMenu,
		MenuCountdown:    menuCountdownStart,
		Blueprint:        bp,
		Companions:       sanitizeCompanions(bp, companions),
		Town:             generateTownWithRNG(random),
		MaxFloor:         1,
		Party:            heroes,
		Bag:              []EquipItem{},
		BagLevel:         0,
		Gold:             50 + legacy.TreasuryGold,
		Floor:            1,
		InTown:           false,
		TownPhase:        TownPhaseSellLoot,
		TownDialog:       "",
		TownHistory:      []string{},
		TownEst:          generateTownEstablishmentsWithRNG(random),
		Combat:           nil,
		Logs:             []string{},
		AutoMode:         true,
		SpeedMs:          260,
		TownDelayMs:      500,
		StatsScroll:      0,
		LogScroll:        0,
		CodexTab:         0,
		RestartCountdown: 10,
		CurrentQuest:     generateAutoQuestWithRNG(random, 1),
		Relic:            &activeRelic,
		Legacy:           legacy,
		Stats:            newStats(),
		Packs:            make(map[Point]*MonsterPack),
		VisitedFloors:    make(map[int]*FloorState),
		TermWidth:        120,
		TermHeight:       36,
		RunCounted:       false,
		RestTurnsLeft:    0,
		Tactics:          DefaultTactics(),
		LibraryState:     LibraryState{},
	}
	m.relocalizeStart()
	m.Stats.TotalGoldEarned = 50 + legacy.TreasuryGold
	m.initDungeonForFloor(1)
	m.CameraPos = m.PartyPos
	return m
}

// relocalizeStart обновляет стартовые тексты под текущий язык (нужно после смены Lang).
func (m *Model) relocalizeStart() {
	m.TownDialog = T(m.Lang, "town.log.enter_gate")
	m.Logs = []string{T(m.Lang, "dungeon.log.start")}
}

func initialModel() Model {
	return initialModelWithRNG(nil, TownLegacy{
		TreasuryGold: 0,
		SmithyLevel:  0,
		TanneryLevel: 0,
		ChurchLevel:  0,
		TavernLevel:  0,
		UnlockedLore: NewUnlockedLoreStore(),
	}, nil)
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.EnterAltScreen, menuTickCmd(m.MenuGen))
}

func (m *Model) addLog(msg string) {
	m.Logs = append(m.Logs, msg)
	if len(m.Logs) > 100 {
		m.Logs = m.Logs[len(m.Logs)-100:]
	}
	m.LogScroll = 0
}

func resetGameStatic(m Model) (Model, tea.Cmd) {
	if *debugReportFlag {
		m.accumulateDebugReport()
		saveDebugReportToFile()
	}

	// Налог с добычи уходит в казну столицы и сохраняется на диск.
	newLegacy := legacyAfterRun(m)
	if newLegacy.UnlockedLore == nil {
		newLegacy.UnlockedLore = m.Legacy.UnlockedLore
	}
	persistState(m.Lang, newLegacy, m.Tactics, m.Blueprint, m.Companions...)

	fresh := initialModelWithRNG(m.random, newLegacy, m.Blueprint, m.Companions...)
	fresh.MenuGen = m.MenuGen + 1
	fresh.Lang = m.Lang
	fresh.Tactics = m.Tactics
	fresh.ManualMode = m.ManualMode
	fresh.TickGen = m.TickGen + 1
	fresh.TermWidth = m.TermWidth
	fresh.TermHeight = m.TermHeight
	fresh.relocalizeStart()

	// Новая экспедиция начинается с меню-заставки; цепочку игровых тиков запустит выход из меню.
	return fresh, menuTickCmd(fresh.MenuGen)
}

func (m Model) resetGame() (Model, tea.Cmd) {
	return resetGameStatic(m)
}