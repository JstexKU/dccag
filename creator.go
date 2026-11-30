package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// ============================================================
// ЭКРАН СОЗДАНИЯ ГЕРОЯ-ЛИДЕРА
// ============================================================

const (
	rowSlot = iota // выбор героя: 1 — лидер, 2–5 — спутники
	rowName
	rowGender
	rowRace
	rowClass
	rowCalling
	rowStatFirst // строки rowStatFirst … rowStatFirst+statCount-1 — очки характеристик
	rowConfirm   = rowStatFirst + statCount
	creatorRows  = rowConfirm + 1
)

const menuCountdownStart = 20

// CreatorState — состояние экрана создания отряда.
type CreatorState struct {
	Draft HeroBlueprint // редактируемый чертёж выбранного героя (Slots[Slot] обновляется при смене слота)
	Row   int           // выбранная строка
	Err   string        // ключ словаря с текстом ошибки (пусто — ошибки нет)

	Slot  int                      // выбранный герой: 0 — лидер, 1–4 — спутники
	Slots [partySize]HeroBlueprint // чертежи всех героев; слот без имени остаётся случайным
}

func cycle[E comparable](list []E, cur E, dir int) E {
	idx := 0
	for i, v := range list {
		if v == cur {
			idx = i
			break
		}
	}
	return list[(idx+dir+len(list))%len(list)]
}

// openCreator открывает экран; созданные ранее герои подставляются для правки.
func (m *Model) openCreator() {
	var slots [partySize]HeroBlueprint
	for i := range slots {
		slots[i] = defaultBlueprint()
	}
	if m.Blueprint != nil {
		slots[0] = *m.Blueprint
		for i, c := range m.Companions {
			if i+1 < partySize {
				slots[i+1] = c
			}
		}
	}
	m.Creator = CreatorState{Draft: slots[0], Row: rowName, Slots: slots}
	m.State = StateCreator
	m.MenuGen++ // отложенный тик меню устарел и не должен сработать
}

// syncDraft записывает редактируемого героя в его слот.
func (m *Model) syncDraft() {
	c := &m.Creator
	if c.Slot >= 0 && c.Slot < partySize {
		c.Slots[c.Slot] = c.Draft
	}
}

// switchSlot переключается на другого героя; значение по кругу.
func (m *Model) switchSlot(to int) {
	c := &m.Creator
	m.syncDraft()
	c.Slot = (to%partySize + partySize) % partySize
	c.Draft = c.Slots[c.Slot]
}

// filledSlots возвращает чертежи героев, у которых есть пригодное имя, и индексы их слотов.
func (c CreatorState) filledSlots() []int {
	var out []int
	for i, bp := range c.Slots {
		if bp.Sanitized().Valid() {
			out = append(out, i)
		}
	}
	return out
}

// closeCreator возвращает в главное меню и заново запускает его таймер.
func (m *Model) closeCreator() tea.Cmd {
	m.State = StateMenu
	m.MenuCountdown = menuCountdownStart
	m.MenuGen++
	return menuTickCmd(m.MenuGen)
}

func (m *Model) confirmCreator() tea.Cmd {
	m.syncDraft()
	c := &m.Creator
	filled := c.filledSlots()

	leaderOK := c.Slots[0].Sanitized().Valid()
	if !leaderOK {
		// Лидер обязателен. Если заполнены только спутники, подсказываем, чего не хватает.
		c.Err = "creator.err.name"
		if len(filled) > 0 {
			c.Err = "creator.err.leader"
		}
		m.switchSlot(0)
		c.Row = rowName
		return nil
	}

	leader := c.Slots[0].Sanitized()
	var companions []HeroBlueprint
	for _, i := range filled {
		if i > 0 {
			companions = append(companions, c.Slots[i].Sanitized())
		}
	}

	m.Blueprint = &leader
	m.Companions = companions
	m.Party = buildStartingPartyWithRNG(m.randomSource(), m.Legacy.SmithyLevel, m.Blueprint, m.Companions...)
	persistState(m.Lang, m.Legacy, m.Tactics, m.Blueprint, m.Companions...)
	return m.closeCreator()
}

// removeHero убирает сохранённый отряд: следующие забеги снова идут со случайным составом.
func (m *Model) removeHero() {
	if m.Blueprint == nil {
		return
	}
	m.Blueprint = nil
	m.Companions = nil
	m.Party = buildStartingPartyWithRNG(m.randomSource(), m.Legacy.SmithyLevel, nil)
	persistState(m.Lang, m.Legacy, m.Tactics, nil)
}

// handleMenuKey — клавиши главного меню, связанные с героем и режимом.
// Удаление героя требует повторного нажатия X, любая другая клавиша отменяет его.
func (m *Model) handleMenuKey(key string) (tea.Cmd, bool) {
	if key != "x" {
		m.MenuConfirmRemove = false
	}
	switch key {
	case "v":
		m.toggleTheme()
		return nil, true
	case "u":
		m.toggleSymbols()
		return nil, true
	case "m":
		m.ManualMode = !m.ManualMode
		return nil, true
	case "c":
		m.openCreator()
		return nil, true
	case "x":
		if m.Blueprint == nil {
			return nil, true
		}
		if !m.MenuConfirmRemove {
			m.MenuConfirmRemove = true
			return nil, true
		}
		m.MenuConfirmRemove = false
		m.removeHero()
		return nil, true
	}
	return nil, false
}

// creatorAdjust меняет значение выбранной строки (dir = +1 / -1).
func (m *Model) creatorAdjust(dir int) {
	c := &m.Creator
	d := &c.Draft
	switch {
	case c.Row == rowSlot:
		m.switchSlot(c.Slot + dir)
	case c.Row == rowGender:
		d.Gender = 1 - d.Gender
	case c.Row == rowRace:
		d.Race = cycle(AllRaces, d.Race, dir)
	case c.Row == rowClass:
		d.Class = cycle(AllClasses, d.Class, dir)
	case c.Row == rowCalling:
		if c.Slot == 0 { // призвание есть только у лидера
			d.Calling = cycle(AllCallings, d.Calling, dir)
		}
	case c.Row >= rowStatFirst && c.Row < rowConfirm:
		d.AdjustPoint(c.Row-rowStatFirst, dir)
	}
}

// creatorTypeRune обрабатывает введённый символ: текст имени или «+»/«-» на строках очков.
func (m *Model) creatorTypeRune(r rune) {
	c := &m.Creator
	switch {
	case c.Row == rowName:
		if !allowedNameRune(r) {
			return
		}
		name := []rune(c.Draft.Name)
		if len(name) >= creatorNameMax {
			return
		}
		if r == ' ' && (len(name) == 0 || name[len(name)-1] == ' ') {
			return
		}
		c.Draft.Name += string(r)
	case c.Row >= rowStatFirst && c.Row < rowConfirm:
		stat := c.Row - rowStatFirst
		switch r {
		case '+', '=':
			c.Draft.AdjustPoint(stat, +1)
		case '-', '_':
			c.Draft.AdjustPoint(stat, -1)
		}
	}
}

// handleCreatorKey перехватывает все клавиши, пока открыт экран создания:
// буквы здесь — это текст имени, а не горячие клавиши игры.
func (m *Model) handleCreatorKey(msg tea.KeyMsg) tea.Cmd {
	c := &m.Creator
	c.Err = ""

	// Печатные символы — всегда текст, даже если пришла пачка из нескольких рун:
	// вставленное слово «esc» или «up» не должно сработать как команда.
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
		if msg.Alt {
			return nil
		}
		runes := msg.Runes
		if msg.Type == tea.KeySpace && len(runes) == 0 {
			runes = []rune{' '}
		}
		for _, r := range runes {
			m.creatorTypeRune(r)
		}
		return nil
	}

	switch msg.String() {
	case "ctrl+c":
		return tea.Quit
	case "esc":
		return m.closeCreator()
	case "ctrl+r":
		bp := randomBlueprintWithRNG(m.randomSource(), m.Lang)
		if c.Slot != 0 {
			bp.Calling = c.Draft.Calling
		}
		c.Draft = bp
		return nil
	case "ctrl+t": // случайный отряд целиком
		m.Creator.Slots = randomPartyBlueprintsWithRNG(m.randomSource(), m.Lang)
		c.Draft = c.Slots[c.Slot]
		return nil
	case "pgdown", "ctrl+n":
		m.switchSlot(c.Slot + 1)
		return nil
	case "pgup", "ctrl+p":
		m.switchSlot(c.Slot - 1)
		return nil
	case "delete", "ctrl+d": // очистить героя в этом слоте
		c.Draft = defaultBlueprint()
		return nil
	case "ctrl+l":
		m.Lang = NextLanguage(m.Lang)
		return nil
	case "up", "shift+tab":
		c.Row = (c.Row + creatorRows - 1) % creatorRows
		return nil
	case "down", "tab":
		c.Row = (c.Row + 1) % creatorRows
		return nil
	case "enter":
		if c.Row == rowConfirm {
			return m.confirmCreator()
		}
		c.Row++
		return nil
	case "left":
		m.creatorAdjust(-1)
		return nil
	case "right":
		m.creatorAdjust(+1)
		return nil
	case "backspace":
		if c.Row == rowName {
			r := []rune(c.Draft.Name)
			if len(r) > 0 {
				c.Draft.Name = string(r[:len(r)-1])
			}
		}
		return nil
	}

	return nil
}

func callingValue(c LeaderCalling) int {
	switch c {
	case CallingStrategist:
		return callingStrategistGoldPct
	case CallingMentor:
		return callingMentorExpPct
	}
	return callingInspirerStressCut
}

func (m Model) raceLabel(r RaceType) string {
	return T(m.Lang, "race."+string(r)+".name")
}

func (m Model) classLabel(c HeroClass) string {
	return T(m.Lang, "class."+string(c)+".name")
}

func (m Model) callingLabel(c LeaderCalling) string {
	return T(m.Lang, "calling."+string(c)+".name")
}

func (m Model) genderLabel(g Gender) string {
	if g == GenderFemale {
		return T(m.Lang, "creator.gender.female")
	}
	return T(m.Lang, "creator.gender.male")
}

// menuHeroLine — строка главного меню о созданном герое (пусто, если героя нет).
func (m Model) menuHeroLine() string {
	if m.Blueprint == nil {
		return ""
	}
	bp := *m.Blueprint
	if n := len(m.Companions); n > 0 {
		return m.themeStyles().Heal.Render(T(m.Lang, "menu.party_set", bp.Name, m.raceLabel(bp.Race), m.classLabel(bp.Class), m.callingLabel(bp.Calling), n))
	}
	return m.themeStyles().Heal.Render(T(m.Lang, "menu.hero_set", bp.Name, m.raceLabel(bp.Race), m.classLabel(bp.Class), m.callingLabel(bp.Calling)))
}

// menuHeroKeys — подсказка по клавишам героя для главного меню.
func (m Model) menuHeroKeys() string {
	switch {
	case m.Blueprint == nil:
		return m.themeStyles().Accent.Render(T(m.Lang, "menu.keys_create"))
	case m.MenuConfirmRemove:
		return m.themeStyles().Danger.Render(T(m.Lang, "menu.keys_confirm"))
	}
	return m.themeStyles().Accent.Render(T(m.Lang, "menu.keys_edit"))
}

// Keep the input box at its original cell width without changing the
// accepted name length or contents. When editing a wide name, show the
// suffix and cursor; the stored draft remains complete.
func creatorNameField(name string, active bool) string {
	if active {
		name = truncatePlainLeft(name, creatorNameMax) + "_"
	} else {
		name = truncateStyledLine(name, creatorNameMax+1)
	}
	return "[ " + padRight(name, creatorNameMax+1) + " ]"
}

func (m Model) renderCreatorScreen() string {
	c := m.Creator
	d := c.Draft
	prev := d.Preview(m.Legacy.SmithyLevel)
	styles := m.themeStyles()
	width, _ := m.scrollFrameSize(0)
	header := []string{styles.Gold.Render(T(m.Lang, "creator.title"))}
	if m.TermHeight >= 30 {
		header = append(header, wrapScrollableRows([]string{styles.Subtle.Render(T(m.Lang, "creator.subtitle"))}, width)...)
	}

	var rows []string
	var rowStarts []int
	var selectedStart, selectedEnd int
	row := func(idx int, label, value string) {
		rowStarts = append(rowStarts, len(rows))
		marker := "  "
		if c.Row == idx {
			marker = styles.Accent.Render("▶ ")
			selectedStart = len(rows)
		}
		prefix := marker + padRight(label, 12) + " "
		if label == "" {
			prefix = marker
		}
		if idx == rowName && terminalCellWidth(prefix+value) > width {
			rows = append(rows, marker+label, "  "+value)
		} else {
			rows = append(rows, wrapScrollableRows([]string{prefix + value}, width)...)
		}
		if c.Row == idx {
			selectedEnd = len(rows)
		}
	}
	arrows := func(text string) string { return "◀ " + text + " ▶" }

	filledCount := 0
	var slotParts []string
	for i := 0; i < partySize; i++ {
		bp := c.Slots[i]
		if i == c.Slot {
			bp = d
		}
		label := fmt.Sprintf("%d", i+1)
		if i == 0 {
			label += "★"
		}
		name := "—"
		if bp.Sanitized().Valid() {
			name = shortenItemName(cleanName(bp.Name), 8)
			filledCount++
		}
		cell := label + " " + name
		switch {
		case i == c.Slot:
			cell = m.themeStyles().Accent.Render("[" + cell + "]")
		case name == "—":
			cell = m.themeStyles().Subtle.Render(cell)
		default:
			cell = m.themeStyles().Heal.Render(cell)
		}
		slotParts = append(slotParts, cell)
	}
	row(rowSlot, T(m.Lang, "creator.field.slot"), "◀ "+strings.Join(slotParts, " ")+" ▶")

	nameBox := creatorNameField(d.Name, c.Row == rowName)
	row(rowName, T(m.Lang, "creator.field.name"), nameBox)
	row(rowGender, T(m.Lang, "creator.field.gender"), arrows(m.genderLabel(d.Gender)))
	row(rowRace, T(m.Lang, "creator.field.race"),
		arrows(m.raceLabel(d.Race))+"  "+m.themeStyles().Subtle.Render(T(m.Lang, "creator.race."+string(d.Race))))
	row(rowClass, T(m.Lang, "creator.field.class"),
		arrows(m.classLabel(d.Class))+"  "+m.themeStyles().Subtle.Render(T(m.Lang, prev.SkillKey)))
	if c.Slot == 0 {
		row(rowCalling, T(m.Lang, "creator.field.calling"),
			arrows(m.callingLabel(d.Calling))+"  "+m.themeStyles().Subtle.Render(T(m.Lang, "calling."+string(d.Calling)+".desc", callingValue(d.Calling))))
	} else {
		row(rowCalling, T(m.Lang, "creator.field.calling"), m.themeStyles().Subtle.Render("— "+T(m.Lang, "creator.calling_leader_only")))
	}

	pointsLine := T(m.Lang, "creator.points", d.PointsLeft(), creatorPoints)
	if d.PointsLeft() > 0 {
		pointsLine = m.themeStyles().Accent.Render(pointsLine)
	} else {
		pointsLine = m.themeStyles().Subtle.Render(pointsLine)
	}
	rowStarts = append(rowStarts, len(rows))
	rows = append(rows, wrapScrollableRows([]string{"  " + pointsLine}, width)...)

	statValues := [statCount]int{prev.HP, prev.MP, prev.Atk, prev.Def, prev.Spd}
	for i := 0; i < statCount; i++ {
		spec := statSpecs[i]
		bonus := ""
		if d.Points[i] > 0 {
			bonus = fmt.Sprintf(" (+%d)", d.Points[i]*spec.perPoint)
		}
		row(rowStatFirst+i, T(m.Lang, spec.labelKey),
			fmt.Sprintf("◀ %d/%d ▶  %d%s", d.Points[i], spec.maxPoints, statValues[i], bonus))
	}

	confirm := "[ " + T(m.Lang, "creator.confirm") + " ]"
	if c.Row == rowConfirm {
		confirm = m.themeStyles().Heal.Render(confirm)
	} else {
		confirm = m.themeStyles().Subtle.Render(confirm)
	}
	row(rowConfirm, "", confirm)

	role := T(m.Lang, "creator.role", prev.Role.AggroWeight)
	if prev.Role.CanGuard {
		role += ", " + T(m.Lang, "creator.flag.guard")
	}
	if prev.Role.CanHeal {
		role += ", " + T(m.Lang, "creator.flag.heal")
	}
	footer := wrapScrollableRows([]string{
		T(m.Lang, "creator.party_count", filledCount, partySize),
		fmt.Sprintf("HP %d MP %d  A %d D %d S %d", prev.HP, prev.MP, prev.Atk, prev.Def, prev.Spd),
		T(m.Lang, "creator.skill", T(m.Lang, prev.SkillKey), prev.SkillCost),
		role,
	}, width)
	if c.Err != "" {
		footer = append(footer, wrapScrollableRows([]string{styles.Danger.Render(T(m.Lang, c.Err))}, width)...)
	}
	controls := T(m.Lang, "creator.controls")
	controlRows, fits := fitControlRows(controls, width)
	if !fits {
		controlRows = []string{"[↑/↓] [←/→] [PgUp/PgDn]", "[Ctrl+R] [Ctrl+T] [Del] [Esc]"}
	}
	for _, control := range controlRows {
		footer = append(footer, styles.Subtle.Render(control))
	}
	_, visible := m.scrollFrameSize(len(header) + len(footer))
	if m.TermHeight >= 30 {
		rules := wrapScrollableRows([]string{styles.Subtle.Render(T(m.Lang, "creator.rules"))}, width)
		if len(rows)+len(rules)+1 <= visible {
			rows = append(rows, "")
			rows = append(rows, rules...)
		}
	}
	start := focusedViewportStart(rowStarts, selectedStart, selectedEnd, visible)
	body := normalizeLines(strings.Join(rows[start:min(len(rows), start+visible)], "\n"), width, visible)
	content := strings.Join(header, "\n") + "\n" + body + "\n" + strings.Join(footer, "\n")
	return styles.StatsBox.Render(normalizeLines(content, width, len(header)+visible+len(footer)))
}
