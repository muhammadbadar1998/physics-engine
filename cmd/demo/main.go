package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/muhammadbadar1998/physics-engine/engine"
)

const (
	screenWidth    = 800
	screenHeight   = 600
	pixelsPerMeter = 50.0 // 800x600 viewport = 16m x 12m
	fixedDT        = 1.0 / 60.0
)

var (
	bgColor   = color.RGBA{R: 20, G: 24, B: 32, A: 255}
	gridColor = color.RGBA{R: 38, G: 45, B: 58, A: 255}
	ballColor = color.RGBA{R: 96, G: 189, B: 255, A: 255}
)

// worldToScreen converts world coordinates in meters (+Y up) to screen pixels (+Y down).
func worldToScreen(p engine.Vec2) (float32, float32) {
	sx := float32(p.X * pixelsPerMeter)
	sy := float32(screenHeight - p.Y*pixelsPerMeter)
	return sx, sy
}

type Game struct {
	ball   engine.Body
	paused bool
}

func NewGame() *Game {
	g := &Game{}
	g.reset()
	return g
}

func (g *Game) reset() {
	g.ball = engine.Body{
		Position: engine.Vec2{X: 8, Y: 10.5},
		Velocity: engine.Vec2{},
		Radius:   0.4,
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyR) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.reset()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.paused = !g.paused
	}

	if !g.paused {
		g.ball.Integrate(fixedDT, engine.Gravity)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	drawGrid(screen)

	bx, by := worldToScreen(g.ball.Position)
	br := float32(g.ball.Radius * pixelsPerMeter)
	vector.FillCircle(screen, bx, by, br, ballColor, true)

	state := "RUNNING"
	if g.paused {
		state = "PAUSED"
	}
	hud := fmt.Sprintf(
		"State: %s\nPos: (%.2f, %.2f) m\nVel: (%.2f, %.2f) m/s\n[Space/R] Reset  [P] Pause",
		state,
		g.ball.Position.X, g.ball.Position.Y,
		g.ball.Velocity.X, g.ball.Velocity.Y,
	)
	ebitenutil.DebugPrint(screen, hud)
}

func drawGrid(screen *ebiten.Image) {
	worldW := int(screenWidth / pixelsPerMeter)
	worldH := int(screenHeight / pixelsPerMeter)

	for mx := 1; mx < worldW; mx++ {
		x := float32(mx) * pixelsPerMeter
		vector.StrokeLine(screen, x, 0, x, screenHeight, 1, gridColor, false)
	}
	for my := 1; my < worldH; my++ {
		y := float32(screenHeight) - float32(my)*pixelsPerMeter
		vector.StrokeLine(screen, 0, y, screenWidth, y, 1, gridColor, false)
	}
}

func (g *Game) Layout(_, _ int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Physics Engine - PR #1: Falling Ball")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
