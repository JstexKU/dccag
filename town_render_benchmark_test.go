package main

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Copied unchanged into both control worktrees by benchmark-town.sh.
func BenchmarkTownMap(b *testing.B) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	r.SetColorProfile(termenv.TrueColor)
	b.Cleanup(func(){r.SetColorProfile(old)})
	for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
		for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
			for _,size:=range [][2]int{{38,4},{64,24},{90,44}} {
				b.Run(fmt.Sprintf("%s/%s/%dx%d",theme,symbols,size[0],size[1]),func(b *testing.B){
					m:=benchmarkViewModel(b,"town",120,40)
					m.Theme,m.Symbols=theme,symbols
					frame:=m.renderTownMap(size[0],size[1])
					if frame=="" {b.Fatal("empty town")}
					b.ReportAllocs()
					b.ResetTimer()
					for i:=0;i<b.N;i++ {frame=m.renderTownMap(size[0],size[1])}
					b.StopTimer()
					b.ReportMetric(float64(len(frame)),"frame-B")
				})
			}
		}
	}
}
