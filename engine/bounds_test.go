package engine

import "testing"

func TestResolveFloorNoCollision(t *testing.T) {
	initial := Body{
		Position:    Vec2{X: 3, Y: 2.0},
		Velocity:    Vec2{X: 1, Y: -5},
		Radius:      0.5,
		Restitution: 0.75,
	}
	b := initial

	hit := ResolveFloor(&b, 1.0) // minY = 1.5
	if hit {
		t.Fatalf("expected no collision, got hit=true")
	}
	if b != initial {
		t.Fatalf("body modified when above floor: got %+v, want %+v", b, initial)
	}
}

func TestResolveFloorBounce(t *testing.T) {
	b := Body{
		Position:    Vec2{X: 4, Y: 1.2},
		Velocity:    Vec2{X: 2, Y: -8},
		Radius:      0.4,
		Restitution: 0.75,
	}

	hit := ResolveFloor(&b, 1.0) // minY = 1.4
	if !hit {
		t.Fatalf("expected collision, got hit=false")
	}
	if !almostEqual(b.Position.Y, 1.4, 1e-9) {
		t.Fatalf("Position.Y: got %v, want 1.4", b.Position.Y)
	}
	if !almostEqual(b.Velocity.X, 2.0, 1e-9) {
		t.Fatalf("Velocity.X should be unchanged: got %v, want 2.0", b.Velocity.X)
	}
	if !almostEqual(b.Velocity.Y, 6.0, 1e-9) {
		t.Fatalf("Velocity.Y: got %v, want 6.0", b.Velocity.Y)
	}
}

func TestResolveFloorElastic(t *testing.T) {
	b := Body{
		Position:    Vec2{X: 0, Y: 0.3},
		Velocity:    Vec2{X: 0, Y: -4.2},
		Radius:      0.5,
		Restitution: 1.0,
	}

	if !ResolveFloor(&b, 0.0) {
		t.Fatalf("expected collision")
	}
	if !almostEqual(b.Velocity.Y, 4.2, 1e-9) {
		t.Fatalf("Velocity.Y: got %v, want 4.2", b.Velocity.Y)
	}

	// Even very small velocities should bounce cleanly when restitution == 1.0.
	bSmall := Body{
		Position:    Vec2{X: 0, Y: 0.4},
		Velocity:    Vec2{X: 0, Y: -0.1},
		Radius:      0.5,
		Restitution: 1.0,
	}
	if !ResolveFloor(&bSmall, 0.0) {
		t.Fatalf("expected collision")
	}
	if !almostEqual(bSmall.Velocity.Y, 0.1, 1e-9) {
		t.Fatalf("elastic small Velocity.Y: got %v, want 0.1", bSmall.Velocity.Y)
	}
}

func TestResolveFloorInelastic(t *testing.T) {
	b := Body{
		Position:    Vec2{X: 0, Y: 0.3},
		Velocity:    Vec2{X: 1.5, Y: -9.0},
		Radius:      0.5,
		Restitution: 0.0,
	}

	if !ResolveFloor(&b, 0.0) {
		t.Fatalf("expected collision")
	}
	if !almostEqual(b.Position.Y, 0.5, 1e-9) {
		t.Fatalf("Position.Y: got %v, want 0.5", b.Position.Y)
	}
	if !almostEqual(b.Velocity.Y, 0.0, 1e-9) {
		t.Fatalf("Velocity.Y: got %v, want 0.0", b.Velocity.Y)
	}
}

func TestResolveFloorSettlingThreshold(t *testing.T) {
	b := Body{
		Position:    Vec2{X: 0, Y: 0.45},
		Velocity:    Vec2{X: 0, Y: -0.2}, // reflected * 0.75 = 0.15 < restVelocityThreshold
		Radius:      0.5,
		Restitution: 0.75,
	}

	if !ResolveFloor(&b, 0.0) {
		t.Fatalf("expected collision")
	}
	if b.Velocity.Y != 0 {
		t.Fatalf("expected Velocity.Y to snap to 0 below threshold, got %v", b.Velocity.Y)
	}
}

func TestResolveFloorMovingUpward(t *testing.T) {
	b := Body{
		Position:    Vec2{X: 0, Y: 0.4},
		Velocity:    Vec2{X: 0, Y: 3.0},
		Radius:      0.5,
		Restitution: 0.75,
	}

	if !ResolveFloor(&b, 0.0) {
		t.Fatalf("expected collision")
	}
	if !almostEqual(b.Position.Y, 0.5, 1e-9) {
		t.Fatalf("Position.Y: got %v, want 0.5", b.Position.Y)
	}
	if !almostEqual(b.Velocity.Y, 3.0, 1e-9) {
		t.Fatalf("upward Velocity.Y should not flip: got %v, want 3.0", b.Velocity.Y)
	}
}

func TestResolveFloorClampsRestitution(t *testing.T) {
	bNeg := Body{
		Position:    Vec2{X: 0, Y: 0.4},
		Velocity:    Vec2{X: 0, Y: -4.0},
		Radius:      0.5,
		Restitution: -0.5,
	}
	ResolveFloor(&bNeg, 0.0)
	if !almostEqual(bNeg.Velocity.Y, 0.0, 1e-9) {
		t.Fatalf("negative restitution should clamp to 0: got %v", bNeg.Velocity.Y)
	}

	bOver := Body{
		Position:    Vec2{X: 0, Y: 0.4},
		Velocity:    Vec2{X: 0, Y: -4.0},
		Radius:      0.5,
		Restitution: 1.5,
	}
	ResolveFloor(&bOver, 0.0)
	if !almostEqual(bOver.Velocity.Y, 4.0, 1e-9) {
		t.Fatalf("restitution > 1 should clamp to 1: got %v", bOver.Velocity.Y)
	}
}

func TestResolveBoundsLeftWall(t *testing.T) {
	bounds := Bounds{MinX: 0, MaxX: 16, MinY: 1}
	b := Body{
		Position:    Vec2{X: 0.2, Y: 5},
		Velocity:    Vec2{X: -4.0, Y: 1.0},
		Radius:      0.5,
		Restitution: 0.5,
	}

	if !ResolveBounds(&b, bounds) {
		t.Fatalf("expected left wall collision")
	}
	if !almostEqual(b.Position.X, 0.5, 1e-9) {
		t.Fatalf("Position.X: got %v, want 0.5", b.Position.X)
	}
	if !almostEqual(b.Velocity.X, 2.0, 1e-9) {
		t.Fatalf("Velocity.X: got %v, want 2.0", b.Velocity.X)
	}
	if !almostEqual(b.Velocity.Y, 1.0, 1e-9) {
		t.Fatalf("Velocity.Y should be unchanged: got %v, want 1.0", b.Velocity.Y)
	}
}

func TestResolveBoundsRightWall(t *testing.T) {
	bounds := Bounds{MinX: 0, MaxX: 16, MinY: 1}
	b := Body{
		Position:    Vec2{X: 15.8, Y: 5},
		Velocity:    Vec2{X: 6.0, Y: -2.0},
		Radius:      0.5,
		Restitution: 0.75,
	}

	if !ResolveBounds(&b, bounds) {
		t.Fatalf("expected right wall collision")
	}
	if !almostEqual(b.Position.X, 15.5, 1e-9) {
		t.Fatalf("Position.X: got %v, want 15.5", b.Position.X)
	}
	if !almostEqual(b.Velocity.X, -4.5, 1e-9) {
		t.Fatalf("Velocity.X: got %v, want -4.5", b.Velocity.X)
	}
	if !almostEqual(b.Velocity.Y, -2.0, 1e-9) {
		t.Fatalf("Velocity.Y should be unchanged: got %v, want -2.0", b.Velocity.Y)
	}
}

func TestResolveBoundsCornerCollision(t *testing.T) {
	bounds := Bounds{MinX: 0, MaxX: 16, MinY: 1}
	b := Body{
		Position:    Vec2{X: 0.1, Y: 1.2},
		Velocity:    Vec2{X: -4.0, Y: -8.0},
		Radius:      0.5,
		Restitution: 0.5,
	}

	if !ResolveBounds(&b, bounds) {
		t.Fatalf("expected corner collision")
	}
	if !almostEqual(b.Position.X, 0.5, 1e-9) || !almostEqual(b.Position.Y, 1.5, 1e-9) {
		t.Fatalf("Position: got %+v, want {X:0.5 Y:1.5}", b.Position)
	}
	if !almostEqual(b.Velocity.X, 2.0, 1e-9) || !almostEqual(b.Velocity.Y, 4.0, 1e-9) {
		t.Fatalf("Velocity: got %+v, want {X:2 Y:4}", b.Velocity)
	}
}
