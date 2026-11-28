package main

import "testing"

func TestStructuredLogCapturesEventLanguageAndArguments(t *testing.T) {
	m := Model{Lang: LangEN, TerminalState: TerminalState{LogScroll: 4}}
	args := []any{37}
	m.addEvent(logGold, "town.log.market_sold", args...)
	args[0] = 99
	m.Lang = LangRU
	m.addEvent(logGold, "town.log.market_sold", 12)
	if len(m.Logs) != 2 || m.LogScroll != 0 {
		t.Fatal("events must append and reset scrolling")
	}
	first, second := m.Logs[0], m.Logs[1]
	if first.Key != "town.log.market_sold" || first.Tone != logGold || first.Language != LangEN ||
		first.text() != T(LangEN, "town.log.market_sold", 37) ||
		second.text() != T(LangRU, "town.log.market_sold", 12) {
		t.Fatal("event text must retain original language and arguments")
	}
	if renderLogEntry(first) != goldStyle.Render(first.text()) {
		t.Fatal("terminal tone must preserve existing style")
	}
}

func TestStructuredLogKeepsLastHundredEntries(t *testing.T) {
	m := Model{Lang: LangEN}
	for i := 0; i < 105; i++ {
		m.addEvent(logGold, "town.log.market_sold", i)
	}
	if len(m.Logs) != 100 || m.Logs[0].Args[0] != 5 || m.Logs[99].Args[0] != 104 {
		t.Fatal("journal must preserve the last 100 entries in order")
	}
	m.addTextLog(logSubtle, "raw excerpt")
	if got := m.Logs[99]; got.text() != "raw excerpt" || got.Tone != logSubtle {
		t.Fatal("literal message must retain text and tone")
	}
	m.relocalizeStart()
	if len(m.Logs) != 1 || m.Logs[0].Key != "dungeon.log.start" ||
		m.Logs[0].text() != T(LangEN, "dungeon.log.start") {
		t.Fatal("restart must reset journal with a structured starting event")
	}
}
