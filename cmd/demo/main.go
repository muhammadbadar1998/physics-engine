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
	screenWidth        = 800
	screenHeight       = 600
	pixelsPerMeter     = 50.0 // 800x600 viewport = 16m x 12m
	fixedDT            = 1.0 / 60.0
	floorY             = 1.0
	defaultRadius      = 0.4
	defaultRestitution = 0.75
)

var (
	bgColor        = color.RGBA{R: 20, G: 24, B: 32, A: 255}
	gridColor      = color.RGBA{R: 38, G: 45, B: 58, A: 255}
	floorFillColor = color.RGBA{R: 32, G: 40, B: 52, A: 255}
	floorLineColor = color.RGBA{R: 94, G: 204, B: 179, A: 255}
	ballColor      = color.RGBA{R: 96, G: 189, B: 255, A: 255}
)

// worldToScreen converts world coordinates in meters (+Y up) to screen pixels (+Y down).
func worldToScreen(p engine.Vec2) (float32, float32) {
	sx := float32(p.X * pixelsPerMeter)
	sy := float32(screenHeight - p.Y*pixelsPerMeter)
	return sx, sy
}

// screenToWorld converts screen pixels (+Y down) to world coordinates in meters (+Y up).
func screenToWorld(sx, sy int) engine.Vec2 {
	return engine.Vec2{
		X: float64(sx) / pixelsPerMeter,
		Y: float64(screenHeight-sy) / pixelsPerMeter,
	}
}

type Game struct {
	balls  []engine.Body
	paused bool
}

func NewGame() *Game {
	g := &Game{}
	g.reset()
	return g
}

func (g *Game) reset() {
	g.balls = []engine.Body{
		{
			Position:    engine.Vec2{X: 8, Y: 10.5},
			Radius:      defaultRadius,
			Restitution: defaultRestitution,
		},
	}
}

func (g *Game) spawnAt(pos engine.Vec2) {
	minY := floorY + defaultRadius
	if pos.Y < minY {
		pos.Y = minY
	}
	g.balls = append(g.balls, engine.Body{
		Position:    pos,
		Radius:      defaultRadius,
		Restitution: defaultRestitution,
	})
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyR) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.reset()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.paused = !g.paused
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		cx, cy := ebiten.CursorPosition()
		g.spawnAt(screenToWorld(cx, cy))
	}

	if !g.paused {
		for i := range g.balls {
			g.balls[i].Integrate(fixedDT, engine.Gravity)
			engine.ResolveFloor(&g.balls[i], floorY)
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	drawGrid(screen)
	drawFloor(screen)

	for _, b := range g.balls {
		bx, by := worldToScreen(b.Position)
		br := float32(b.Radius * pixelsPerMeter)
		vector.FillCircle(screen, bx, by, br, ballColor, true)
	}

	state := "RUNNING"
	if g.paused {
		state = "PAUSED"
	}

	var firstPos, firstVel engine.Vec2
	if len(g.balls) > 0 {
		firstPos = g.balls[0].Position
		firstVel = g.balls[0].Velocity
	}

	hud := fmt.Sprintf(
		"State: %s  |  Bodies: %d  |  Restitution: %.2f\nBall[0] Pos: (%.2f, %.2f) m  Vel: (%.2f, %.2f) m/s\n[Click] Spawn  [Space/R] Reset  [P] Pause",
		state, len(g.balls), defaultRestitution,
		firstPos.X, firstPos.Y,
		firstVel.X, firstVel.Y,
	)
	ebitenutil.DebugPrint(screen, hud)
}

func drawFloor(screen *ebiten.Image) {
	_, fy := worldToScreen(engine.Vec2{X: 0, Y: floorY})
	vector.FillRect(screen, 0, fy, screenWidth, float32(screenHeight)-fy, floorFillColor, false)
	vector.StrokeLine(screen, 0, fy, screenWidth, fy, 2, floorLineColor, false)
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
	ebiten.SetWindowTitle("Physics Engine - PR #2: Floor Bounce")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
