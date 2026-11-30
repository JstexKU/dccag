package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// version подставляется при релизной сборке: -ldflags "-X main.version=v1.2.3".
// В исходниках хранится номер без префикса «v».
var version = "3.5.0"

// displayVersion возвращает версию для интерфейса в виде «v2.9.0»:
// релизная сборка подставляет тег целиком, локальная — только номер.
func displayVersion() string {
	return "v" + strings.TrimPrefix(version, "v")
}

var (
	showVersionFlag = flag.Bool("version", false, "Show version and exit")
	noSaveFlag      = flag.Bool("no-save", false, "Do not read or write the save file")
	resetSaveFlag   = flag.Bool("reset-save", false, "Delete the save file and exit")
	seedFlag        = flag.Int64("seed", 0, "Random seed for reproducible runs (0 = random)")
	manualFlag      = flag.Bool("manual", false, "Start in manual control mode (toggle with M)")
	debugReportFlag = flag.Bool("report", false, "Collect telemetry and write dccag_report.json")
	themeFlag = flag.String("theme", "", "Terminal theme: classic or dark-fantasy (overrides preference for this session)")
	symbolsFlag = flag.String("symbols", "unicode", "Graphic symbol profile: unicode or ascii")
	backgroundFlag = flag.String("background", "auto", "Terminal background: auto, dark or light (foreground colors only)")
)

// initialModelFromSave chooses the profile before consuming any randomness.
// A loaded profile must not generate and discard an entire default expedition.
func initialModelFromSave() Model {
	return initialModelFromSaveWithRNG(nil)
}

func initialModelFromSaveWithRNG(session *rand.Rand) Model {
	if sd, ok := loadSave(); ok {
		m := initialModelWithRNG(session, sd.Legacy, sd.Hero, sd.Companions...)
		m.Lang = sd.Lang
		m.Tactics = sd.Tactics
		m.relocalizeStart()
		return m
	}
	return initialModelWithRNG(session, TownLegacy{}, nil)
}

func main() {
	// Фиксация 1 потока для стабильной работы на 32-битных архитектурах и в iSH
	runtime.GOMAXPROCS(1)

	flag.Parse()

	if *showVersionFlag {
		fmt.Println("dccag", displayVersion())
		return
	}
	if *noSaveFlag {
		saveEnabled = false
	}
	if *resetSaveFlag {
		path, err := savePath()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Cannot locate save:", err)
			os.Exit(1)
		}
		if err := os.Remove(path); err != nil {
			if !os.IsNotExist(err) {
				fmt.Fprintln(os.Stderr, "Cannot remove save:", err)
				os.Exit(1)
			}
			fmt.Println("No save file:", path)
		} else {
			fmt.Println("Save file removed:", path)
		}
		return
	}
	theme, err := initialTheme(*themeFlag, saveEnabled)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	symbols, err := parseSymbolProfile(*symbolsFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	lightBackground, err := resolveLightBackground(*backgroundFlag, lipgloss.HasDarkBackground)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	m := initialModelFromSaveWithRNG(newSessionRNG(*seedFlag))
	m.LightBackground = lightBackground
	m.Symbols = symbols
	m.Theme = theme
	m.ManualMode = *manualFlag

	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()

	// Выход из игры завершает экспедицию: наследие и настройки сохраняются.
	if fm, ok := finalModel.(Model); ok {
		if err == nil && saveEnabled && fm.ThemeDirty {
			if prefErr := persistTheme(fm.Theme); prefErr != nil {
				fmt.Fprintf(os.Stderr, "Cannot save theme: %v\n", prefErr)
			}
		}
		persistState(fm.Lang, legacyAfterRun(fm), fm.Tactics, fm.Blueprint, fm.Companions...)
		if *debugReportFlag {
			fm.accumulateDebugReport()
			saveDebugReportToFile()
		}
	}

	if err != nil {
		fmt.Printf("Startup error: %v\n", err)
		os.Exit(1)
	}
}