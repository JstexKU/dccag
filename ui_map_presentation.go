package main

import (
	"fmt"
	"strings"
)

// MapScale is session-only. Auto uses wider tiles only when the entire
// world width fits; manual 2x can crop, but retains a useful viewport.
type MapScale uint8

const (
	MapScaleAuto MapScale = iota
	MapScaleOne
	MapScaleTwo
)

type mapPresentation struct {
	width, height int // world cells, not terminal cells
	scale int         // terminal columns per world cell
	left, top int
	navigation bool
}

func (m Model) planMapPresentation(width,height int) mapPresentation {
	p := mapPresentation{scale:1}
	worldW,worldH:=m.MapWidth,m.MapHeight
	if m.InTown && m.Town!=nil && m.TownWalking {
		worldW,worldH=m.Town.W,m.Town.H
		p.navigation=height>=4
		if p.navigation {height--}
	}
	if width<=0 || height<=0 || worldW<=0 || worldH<=0 {return p}
	if (m.MapScale==MapScaleAuto && width/2>=worldW) ||
		(m.MapScale==MapScaleTwo && width/2>=30) {
		p.scale=2
	}
	p.width,p.height=min(width/p.scale,worldW),min(height,worldH)
	p.left=(width-p.width*p.scale)/2
	p.top=(height-p.height)/2
	return p
}

func (m Model) mapScaleHint(p mapPresentation) string {
	mode:=""
	if m.MapScale==MapScaleAuto {mode="A:"}
	if m.MapScale==MapScaleTwo && p.scale==1 {mode="2> "}
	return fmt.Sprintf("[Z] %s%dx",mode,p.scale)
}

// Only the playing map is projected. Service screens and the low-level
// one-cell render helpers retain their existing contracts.
func (m Model) renderPlayingMap(width,height int) string {
	if m.InTown && (!m.TownWalking || m.Town==nil) {return m.renderMap(width,height)}
	p:=m.planMapPresentation(width,height)
	if p.width<=0 || p.height<=0 {return m.renderMap(width,height)}
	var content string
	if m.InTown {content=m.renderTownMapScaled(p.width,p.height,p.scale)} else {
		content=m.renderDungeonMap(p.width,p.height,p.scale)
	}
	var lines []string
	if p.navigation {
		lines=append(lines,m.themeStyles().Gold.Render(padRightTruncate(m.townNavigationText(),width)))
	}
	blank:=strings.Repeat(" ",width)
	for i:=0;i<p.top;i++ {lines=append(lines,blank)}
	for _,line:=range strings.Split(content,"\n") {
		lines=append(lines,padRightTruncate(strings.Repeat(" ",p.left)+line,width))
	}
	for len(lines)<height {lines=append(lines,blank)}
	return strings.Join(lines,"\n")
}
