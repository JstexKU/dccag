package main

// logTone is a semantic category, not a terminal color or style.
type logTone uint8

const (
	logPlain logTone = iota
	logParty
	logDanger
	logHeal
	logAccent
	logGold
	logQuest
	logSubtle
	logTownArt
	logAltar
	logFount
	logTrappedChest
	logBarrel
	logPotion
	logRelicTile
	logEventTile
	logStress
	logTitle
	logFire
)

// logEntry stores the translation key and its event-time arguments. Language
// is captured at emission to preserve the existing mixed-language history
// when the player changes language. Raw text supports exceptional messages.
type logEntry struct {
	Tone logTone
	Language Language
	Key string
	Args []any
	Raw string
}

func (e logEntry) text() string {
	if e.Key == "" {
		return e.Raw
	}
	return T(e.Language, e.Key, e.Args...)
}

func (m *Model) addEvent(tone logTone, key string, args ...any) {
	m.appendLog(logEntry{
		Tone: tone, Language: m.Lang, Key: key,
		Args: append([]any(nil), args...),
	})
}

func (m *Model) addTextLog(tone logTone, text string) {
	m.appendLog(logEntry{Tone: tone, Language: m.Lang, Raw: text})
}

func (m *Model) addLog(text string) {
	m.addTextLog(logPlain, text)
}

func (m *Model) appendLog(entry logEntry) {
	reading := m.LogReading || m.LogScroll > 0 || m.LogLine > 0
	m.Logs = append(m.Logs, entry)
	if len(m.Logs) > 100 {
		m.Logs = m.Logs[len(m.Logs)-100:]
	}
	if reading {
		m.LogScroll = min(m.LogScroll+1, len(m.Logs)-1)
	}
}

func logTexts(entries []logEntry) []string {
	out := make([]string, len(entries))
	for i, entry := range entries {
		out[i] = entry.text()
	}
	return out
}
