package engine

import "testing"

func TestWorldApplyForceRespectsMassAndClearsForces(t *testing.T) {
	w := NewWorld(nil)
	w.Gravity = Vec2{} // Isolate external force behavior

	lightIdx := w.AddBody(Body{Position: Vec2{X: 0, Y: 5}, Mass: 1.0, Radius: 0.4})
	heavyIdx := w.AddBody(Body{Position: Vec2{X: 0, Y: 5}, Mass: 2.0, Radius: 0.4})

	w.Bodies[lightIdx].ApplyForce(Vec2{X: 10, Y: 0})
	w.Bodies[heavyIdx].ApplyForce(Vec2{X: 10, Y: 0})

	w.Step(0.5)

	// a = F/m: light a=10 -> v=5; heavy a=5 -> v=2.5
	if !almostEqual(w.Bodies[lightIdx].Velocity.X, 5.0, 1e-9) {
		t.Fatalf("light Velocity.X: got %v, want 5.0", w.Bodies[lightIdx].Velocity.X)
	}
	if !almostEqual(w.Bodies[heavyIdx].Velocity.X, 2.5, 1e-9) {
		t.Fatalf("heavy Velocity.X: got %v, want 2.5", w.Bodies[heavyIdx].Velocity.X)
	}

	// Accumulated forces must be cleared after each step.
	if w.Bodies[lightIdx].Force != (Vec2{}) || w.Bodies[heavyIdx].Force != (Vec2{}) {
		t.Fatalf("expected forces cleared after Step, got light=%+v heavy=%+v",
			w.Bodies[lightIdx].Force, w.Bodies[heavyIdx].Force)
	}
}

func TestWorldLinearDragReducesSpeed(t *testing.T) {
	w := NewWorld(nil)
	w.Gravity = Vec2{}
	w.Drag = 0.5

	idx := w.AddBody(Body{
		Velocity: Vec2{X: 10, Y: 0},
		Mass:     1.0,
		Radius:   0.4,
	})

	for i := 0; i < 60; i++ {
		w.Step(1.0 / 60.0)
	}

	vx := w.Bodies[idx].Velocity.X
	if vx <= 0 || vx >= 10.0 {
		t.Fatalf("expected drag to damp velocity into (0, 10), got %v", vx)
	}
}

func TestWorldStaticBodyIgnoresForcesAndGravity(t *testing.T) {
	w := NewWorld(nil)
	idx := w.AddBody(Body{
		Position: Vec2{X: 4, Y: 8},
		Mass:     0, // static
		Radius:   0.5,
	})

	w.Bodies[idx].ApplyForce(Vec2{X: 100, Y: 50})
	w.Step(0.1)

	b := w.Bodies[idx]
	if b.Position != (Vec2{X: 4, Y: 8}) || b.Velocity != (Vec2{}) {
		t.Fatalf("static body moved: %+v", b)
	}
	if b.Force != (Vec2{}) {
		t.Fatalf("expected static body force cleared, got %+v", b.Force)
	}
}

func TestWorldStepEnforcesBounds(t *testing.T) {
	bounds := Bounds{MinX: 0, MaxX: 10, MinY: 1}
	w := NewWorld(&bounds)
	w.Gravity = Vec2{}

	idx := w.AddBody(Body{
		Position:    Vec2{X: 9.4, Y: 1.5},
		Velocity:    Vec2{X: 5.0, Y: -4.0},
		Radius:      0.5,
		Mass:        1.0,
		Restitution: 0.5,
	})

	w.Step(0.1)

	b := w.Bodies[idx]
	if !almostEqual(b.Position.X, 9.5, 1e-9) {
		t.Fatalf("Position.X clamped to right wall: got %v, want 9.5", b.Position.X)
	}
	if !almostEqual(b.Velocity.X, -2.5, 1e-9) {
		t.Fatalf("Velocity.X bounced off right wall: got %v, want -2.5", b.Velocity.X)
	}
	if !almostEqual(b.Position.Y, 1.5, 1e-9) {
		t.Fatalf("Position.Y clamped to floor: got %v, want 1.5", b.Position.Y)
	}
	if !almostEqual(b.Velocity.Y, 2.0, 1e-9) {
		t.Fatalf("Velocity.Y bounced off floor: got %v, want 2.0", b.Velocity.Y)
	}
}

func TestWorldStepResolvesCircleCollisions(t *testing.T) {
	w := NewWorld(nil)
	w.Gravity = Vec2{}

	aIdx := w.AddBody(Body{Position: Vec2{X: 0, Y: 5}, Velocity: Vec2{X: 5, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 1})
	bIdx := w.AddBody(Body{Position: Vec2{X: 1.5, Y: 5}, Velocity: Vec2{X: -5, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 1})

	// After 0.1s, centers move to 0.5 and 1.0 -> distance 0.5 < radiusSum 1.0.
	w.Step(0.1)

	if w.Bodies[aIdx].Velocity.X >= 0 || w.Bodies[bIdx].Velocity.X <= 0 {
		t.Fatalf("expected bodies to bounce apart: a.Vx=%v b.Vx=%v",
			w.Bodies[aIdx].Velocity.X, w.Bodies[bIdx].Velocity.X)
	}
	if !almostEqual(w.Bodies[bIdx].Position.X-w.Bodies[aIdx].Position.X, 1.0, 1e-9) {
		t.Fatalf("expected separated distance 1.0, got %v",
			w.Bodies[bIdx].Position.X-w.Bodies[aIdx].Position.X)
	}
}
