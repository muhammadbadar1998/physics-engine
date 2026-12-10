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
	worldWidth         = screenWidth / pixelsPerMeter
	fixedDT            = 1.0 / 60.0
	floorY             = 1.0
	defaultRadius      = 0.4
	defaultMass        = 1.0
	heavyRadius        = 0.65
	heavyMass          = 3.0
	defaultRestitution = 0.75
	defaultDrag        = 0.15
	windForce          = 15.0 // Newtons
	vectorScale        = 0.15 // seconds of velocity shown as arrow length
)

var (
	bgColor        = color.RGBA{R: 20, G: 24, B: 32, A: 255}
	gridColor      = color.RGBA{R: 38, G: 45, B: 58, A: 255}
	floorFillColor = color.RGBA{R: 32, G: 40, B: 52, A: 255}
	floorLineColor = color.RGBA{R: 94, G: 204, B: 179, A: 255}
	wallLineColor  = color.RGBA{R: 72, G: 112, B: 132, A: 255}
	ballColor      = color.RGBA{R: 96, G: 189, B: 255, A: 255}
	heavyBallColor = color.RGBA{R: 255, G: 138, B: 101, A: 255}
	vectorColor    = color.RGBA{R: 255, G: 206, B: 86, A: 255}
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
	world       *engine.World
	paused      bool
	showVectors bool
}

func NewGame() *Game {
	g := &Game{showVectors: true}
	g.reset()
	return g
}

func (g *Game) reset() {
	bounds := engine.Bounds{
		MinX: 0,
		MaxX: worldWidth,
		MinY: floorY,
	}
	w := engine.NewWorld(&bounds)
	w.Drag = defaultDrag
	w.AddBody(engine.Body{
		Position:    engine.Vec2{X: 7.7, Y: 10.5},
		Radius:      defaultRadius,
		Mass:        defaultMass,
		Restitution: defaultRestitution,
	})
	w.AddBody(engine.Body{
		Position:    engine.Vec2{X: 8.2, Y: 7.0},
		Radius:      defaultRadius,
		Mass:        defaultMass,
		Restitution: defaultRestitution,
	})
	g.world = w
}

func (g *Game) spawnAt(pos engine.Vec2, radius, mass float64) {
	if pos.X < radius {
		pos.X = radius
	} else if pos.X > worldWidth-radius {
		pos.X = worldWidth - radius
	}
	if pos.Y < floorY+radius {
		pos.Y = floorY + radius
	}

	g.world.AddBody(engine.Body{
		Position:    pos,
		Radius:      radius,
		Mass:        mass,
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
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		g.showVectors = !g.showVectors
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		cx, cy := ebiten.CursorPosition()
		g.spawnAt(screenToWorld(cx, cy), defaultRadius, defaultMass)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		cx, cy := ebiten.CursorPosition()
		g.spawnAt(screenToWorld(cx, cy), heavyRadius, heavyMass)
	}

	if !g.paused {
		windX := 0.0
		if ebiten.IsKeyPressed(ebiten.KeyLeft) {
			windX -= windForce
		}
		if ebiten.IsKeyPressed(ebiten.KeyRight) {
			windX += windForce
		}
		if windX != 0 {
			wind := engine.Vec2{X: windX, Y: 0}
			for i := range g.world.Bodies {
				g.world.Bodies[i].ApplyForce(wind)
			}
		}

		g.world.Step(fixedDT)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	drawGrid(screen)
	drawBounds(screen)

	for _, b := range g.world.Bodies {
		bx, by := worldToScreen(b.Position)
		br := float32(b.Radius * pixelsPerMeter)
		clr := ballColor
		if b.Mass > defaultMass {
			clr = heavyBallColor
		}
		vector.FillCircle(screen, bx, by, br, clr, true)

		if g.showVectors {
			tip := b.Position.Add(b.Velocity.Scale(vectorScale))
			tx, ty := worldToScreen(tip)
			vector.StrokeLine(screen, bx, by, tx, ty, 2, vectorColor, true)
		}
	}

	state := "RUNNING"
	if g.paused {
		state = "PAUSED"
	}
	vectorsState := "OFF"
	if g.showVectors {
		vectorsState = "ON"
	}

	var firstPos, firstVel engine.Vec2
	if len(g.world.Bodies) > 0 {
		firstPos = g.world.Bodies[0].Position
		firstVel = g.world.Bodies[0].Velocity
	}

	hud := fmt.Sprintf(
		"State: %s  |  Bodies: %d  |  Drag: %.2f  |  Vectors: %s\nBall[0] Pos: (%.2f, %.2f) m  Vel: (%.2f, %.2f) m/s\n[L-Click] Ball  [R-Click] Heavy  [Left/Right] Wind  [V] Vectors  [Space/R] Reset  [P] Pause",
		state, len(g.world.Bodies), g.world.Drag, vectorsState,
		firstPos.X, firstPos.Y,
		firstVel.X, firstVel.Y,
	)
	ebitenutil.DebugPrint(screen, hud)
}

func drawBounds(screen *ebiten.Image) {
	_, fy := worldToScreen(engine.Vec2{X: 0, Y: floorY})
	vector.FillRect(screen, 0, fy, screenWidth, float32(screenHeight)-fy, floorFillColor, false)
	vector.StrokeLine(screen, 0, fy, screenWidth, fy, 2, floorLineColor, false)

	// Subtle side-wall borders inside the left and right edges.
	vector.StrokeLine(screen, 1, 0, 1, fy, 2, wallLineColor, false)
	vector.StrokeLine(screen, screenWidth-1, 0, screenWidth-1, fy, 2, wallLineColor, false)
}

func drawGrid(screen *ebiten.Image) {
	worldW := int(worldWidth)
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
	ebiten.SetWindowTitle("Physics Engine - PR #4: Circle Collisions")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
