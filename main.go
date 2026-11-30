package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type State int

const (
	StateStart State = iota
	StateWaiting
	StateReady
	StateTooSoon
	StateResult
)

type Game struct {
	state        State
	triggerTime  time.Time
	greenAt      time.Time
	reactionTime time.Duration
}

func (g *Game) Update() error {
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	switch g.state {
	case StateStart, StateTooSoon, StateResult:
		if clicked {
			delay := time.Duration(1500+rand.IntN(3000)) * time.Millisecond
			g.triggerTime = time.Now().Add(delay)
			g.state = StateWaiting
		}
	case StateWaiting:
		if clicked {
			g.state = StateTooSoon
		} else if time.Now().After(g.triggerTime) {
			g.state = StateReady
			g.greenAt = time.Now()
		}
	case StateReady:
		if clicked {
			g.reactionTime = time.Since(g.greenAt)
			g.state = StateResult
		}
	}
	return nil
}
func (g *Game) Draw(screen *ebiten.Image) {
	var bg color.RGBA
	var msg string
	switch g.state {
	case StateStart:
		bg = color.RGBA{43, 135, 209, 255}
		msg = "REACTION TIMER\n\nClick or press SPACE to start"
	case StateWaiting:
		bg = color.RGBA{206, 38, 54, 255}
		msg = "WAIT FOR GREEN"
	case StateReady:
		bg = color.RGBA{75, 219, 106, 255}
		msg = "PRESS NOW!"
	case StateTooSoon:
		bg = color.RGBA{230, 140, 30, 255}
		msg = "Too soon!"
	case StateResult:
		bg = color.RGBA{43, 135, 209, 255}
		msg = fmt.Sprintf("%d ms\n\nClick or press SPACE to play again", g.reactionTime.Milliseconds())
	}
	screen.Fill(bg)
	ebitenutil.DebugPrintAt(screen, msg, 220, 210)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}
func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Reaction Timer")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
