package engine

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestVec2Operations(t *testing.T) {
	a := Vec2{X: 1.5, Y: -2.0}
	b := Vec2{X: -0.5, Y: 4.5}

	sum := a.Add(b)
	if !almostEqual(sum.X, 1.0, 1e-9) || !almostEqual(sum.Y, 2.5, 1e-9) {
		t.Fatalf("Add: got %+v, want {X:1 Y:2.5}", sum)
	}

	scaled := a.Scale(2.0)
	if !almostEqual(scaled.X, 3.0, 1e-9) || !almostEqual(scaled.Y, -4.0, 1e-9) {
		t.Fatalf("Scale: got %+v, want {X:3 Y:-4}", scaled)
	}
}

func TestBodyIntegrateSingleStep(t *testing.T) {
	b := Body{
		Position: Vec2{X: 2, Y: 10},
		Velocity: Vec2{X: 1, Y: 0},
		Radius:   0.5,
	}
	dt := 0.5
	accel := Vec2{X: 0, Y: -10}

	b.Integrate(dt, accel)

	// v1 = (1, 0) + (0, -10)*0.5 = (1, -5)
	// p1 = (2, 10) + (1, -5)*0.5 = (2.5, 7.5)
	if !almostEqual(b.Velocity.X, 1.0, 1e-9) || !almostEqual(b.Velocity.Y, -5.0, 1e-9) {
		t.Fatalf("Velocity: got %+v, want {X:1 Y:-5}", b.Velocity)
	}
	if !almostEqual(b.Position.X, 2.5, 1e-9) || !almostEqual(b.Position.Y, 7.5, 1e-9) {
		t.Fatalf("Position: got %+v, want {X:2.5 Y:7.5}", b.Position)
	}
}

func TestBodyIntegrateMultiStepFreeFall(t *testing.T) {
	b := Body{
		Position: Vec2{X: 0, Y: 10},
		Radius:   0.4,
	}
	dt := 1.0 / 60.0

	// Simulate 1 second (60 steps) under Gravity.
	for i := 0; i < 60; i++ {
		b.Integrate(dt, Gravity)
	}

	// After 1s: v = -9.81 m/s.
	if !almostEqual(b.Velocity.Y, Gravity.Y, 1e-9) {
		t.Fatalf("Velocity.Y after 1s: got %v, want %v", b.Velocity.Y, Gravity.Y)
	}

	// Semi-implicit Euler position after N steps of dt=1/N:
	// sum_{k=1..N} k*g*dt^2 = g * (N+1)/(2N) = -9.81 * 61/120
	wantY := 10.0 + Gravity.Y*(61.0/120.0)
	if !almostEqual(b.Position.Y, wantY, 1e-9) {
		t.Fatalf("Position.Y after 1s: got %v, want %v", b.Position.Y, wantY)
	}
}

func TestBodyIntegrateNonPositiveDT(t *testing.T) {
	initial := Body{
		Position: Vec2{X: 3, Y: 4},
		Velocity: Vec2{X: 1, Y: -2},
		Radius:   0.5,
	}

	for _, dt := range []float64{0, -0.016} {
		b := initial
		b.Integrate(dt, Gravity)
		if b != initial {
			t.Fatalf("dt=%v modified body: got %+v, want %+v", dt, b, initial)
		}
	}
}
