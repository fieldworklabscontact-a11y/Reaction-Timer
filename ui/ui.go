package ui

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Button struct {
	X, Y, W, H float32
	Label      string
	OnClick    func()
	hovered    bool
}

func inRect(px, py, x, y, w, h float32) bool {
	return px >= x && px <= x+w && py >= y && py <= y+h
}

func (b *Button) Update() {
	mx, my := ebiten.CursorPosition()
	b.hovered = inRect(float32(mx), float32(my), b.X, b.Y, b.W, b.H)
	if b.hovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && b.OnClick != nil {
		b.OnClick()
	}
}

func (b *Button) Draw(screen *ebiten.Image) {
	bg := color.RGBA{55, 65, 85, 255}
	if b.hovered {
		bg = color.RGBA{75, 90, 120, 255}
	}
	vector.FillRect(screen, b.X, b.Y, b.W, b.H, bg, false)
	vector.StrokeRect(screen, b.X, b.Y, b.W, b.H, 1.5, color.RGBA{180, 190, 210, 255}, false)
	ebitenutil.DebugPrintAt(screen, b.Label, int(b.X)+12, int(b.Y+b.H/2)-8)

}

type App struct {
	counter int
	btn     *Button
}

func NewApp() *App {
	a := &App{}
	a.btn = &Button{
		X: 50, Y: 50, W: 160, H: 40,
		Label: "Increment Counter",
		OnClick: func() {
			a.counter++
		},
	}
	return a
}
func (a *App) Update() error {
	a.btn.Update()
	return nil
}
func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{24, 26, 32, 255})
	vector.FillRect(screen, 30, 30, 320, 260, color.RGBA{34, 37, 46, 255}, false)
	vector.StrokeRect(screen, 30, 30, 320, 260, 1, color.RGBA{70, 75, 90, 255}, false)
	a.btn.Draw(screen)
	status := fmt.Sprintf("Clicks: %d", a.counter)
	ebitenutil.DebugPrintAt(screen, status, 50, 255)
}
func (a *App) Layout(w, h int) (int, int) { return 640, 480 }
func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Ebitengine UI Template")
	if err := ebiten.RunGame(NewApp()); err != nil {
		log.Fatal(err)
	}
}

//this is a template
