package engine

import (
	"math"
	"testing"
)

func TestResolveCircleCollisionNoOverlap(t *testing.T) {
	a := Body{Position: Vec2{X: 0, Y: 0}, Velocity: Vec2{X: 1, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 1}
	b := Body{Position: Vec2{X: 2, Y: 0}, Velocity: Vec2{X: -1, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 1}
	origA, origB := a, b

	if ResolveCircleCollision(&a, &b) {
		t.Fatalf("expected no collision when separated")
	}
	if a != origA || b != origB {
		t.Fatalf("bodies modified without overlap: a=%+v b=%+v", a, b)
	}
}

func TestResolveCircleCollisionEqualMassElasticHeadOn(t *testing.T) {
	a := Body{Position: Vec2{X: 0, Y: 0}, Velocity: Vec2{X: 4, Y: 0}, Radius: 0.6, Mass: 2, Restitution: 1}
	b := Body{Position: Vec2{X: 1.0, Y: 0}, Velocity: Vec2{X: -2, Y: 0}, Radius: 0.6, Mass: 2, Restitution: 1}

	if !ResolveCircleCollision(&a, &b) {
		t.Fatalf("expected collision")
	}

	// Gap was 1.0 < 1.2, so overlap 0.2 splits equally: a -> -0.1, b -> 1.1.
	if !almostEqual(a.Position.X, -0.1, 1e-9) || !almostEqual(b.Position.X, 1.1, 1e-9) {
		t.Fatalf("positions after separation: a=%+v b=%+v", a.Position, b.Position)
	}

	// Equal-mass elastic head-on collision exchanges velocities.
	if !almostEqual(a.Velocity.X, -2.0, 1e-9) || !almostEqual(b.Velocity.X, 4.0, 1e-9) {
		t.Fatalf("velocities after elastic bounce: a=%+v b=%+v", a.Velocity, b.Velocity)
	}
}

func TestResolveCircleCollisionUnequalMassMomentum(t *testing.T) {
	a := Body{Position: Vec2{X: 0, Y: 0}, Velocity: Vec2{X: 6, Y: 1}, Radius: 0.5, Mass: 1, Restitution: 0.8}
	b := Body{Position: Vec2{X: 0.9, Y: 0}, Velocity: Vec2{X: -2, Y: -3}, Radius: 0.5, Mass: 3, Restitution: 0.8}

	momBefore := a.Velocity.Scale(a.Mass).Add(b.Velocity.Scale(b.Mass))

	if !ResolveCircleCollision(&a, &b) {
		t.Fatalf("expected collision")
	}

	momAfter := a.Velocity.Scale(a.Mass).Add(b.Velocity.Scale(b.Mass))
	if !almostEqual(momBefore.X, momAfter.X, 1e-9) || !almostEqual(momBefore.Y, momAfter.Y, 1e-9) {
		t.Fatalf("momentum not conserved: before=%+v after=%+v", momBefore, momAfter)
	}

	// Tangential (Y) velocities are unaffected by normal (X) impulse.
	if !almostEqual(a.Velocity.Y, 1.0, 1e-9) || !almostEqual(b.Velocity.Y, -3.0, 1e-9) {
		t.Fatalf("tangential velocity changed: a.Vy=%v b.Vy=%v", a.Velocity.Y, b.Velocity.Y)
	}
}

func TestResolveCircleCollisionStaticVsDynamic(t *testing.T) {
	wall := Body{Position: Vec2{X: 0, Y: 0}, Velocity: Vec2{}, Radius: 1.0, Mass: 0, Restitution: 1}
	ball := Body{Position: Vec2{X: 1.3, Y: 0}, Velocity: Vec2{X: -5, Y: 0}, Radius: 0.5, Mass: 2, Restitution: 0.5}

	if !ResolveCircleCollision(&wall, &ball) {
		t.Fatalf("expected collision")
	}

	if wall.Position != (Vec2{X: 0, Y: 0}) || wall.Velocity != (Vec2{}) {
		t.Fatalf("static body moved: %+v", wall)
	}
	if !almostEqual(ball.Position.X, 1.5, 1e-9) {
		t.Fatalf("ball should separate to X=1.5, got %v", ball.Position.X)
	}
	if !almostEqual(ball.Velocity.X, 2.5, 1e-9) {
		t.Fatalf("ball should bounce at 2.5 m/s (min restitution 0.5), got %v", ball.Velocity.X)
	}
}

func TestResolveCircleCollisionSeparatingNoImpulse(t *testing.T) {
	a := Body{Position: Vec2{X: 0, Y: 0}, Velocity: Vec2{X: -3, Y: 0}, Radius: 0.6, Mass: 1, Restitution: 1}
	b := Body{Position: Vec2{X: 1.0, Y: 0}, Velocity: Vec2{X: 3, Y: 0}, Radius: 0.6, Mass: 1, Restitution: 1}

	if !ResolveCircleCollision(&a, &b) {
		t.Fatalf("expected overlap detection")
	}
	if !almostEqual(a.Position.X, -0.1, 1e-9) || !almostEqual(b.Position.X, 1.1, 1e-9) {
		t.Fatalf("expected positional separation, got a=%+v b=%+v", a.Position, b.Position)
	}
	if !almostEqual(a.Velocity.X, -3.0, 1e-9) || !almostEqual(b.Velocity.X, 3.0, 1e-9) {
		t.Fatalf("separating velocities should not flip: a=%+v b=%+v", a.Velocity, b.Velocity)
	}
}

func TestResolveCircleCollisionCoincidentCenters(t *testing.T) {
	a := Body{Position: Vec2{X: 4, Y: 4}, Velocity: Vec2{X: 1, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 0.5}
	b := Body{Position: Vec2{X: 4, Y: 4}, Velocity: Vec2{X: -1, Y: 0}, Radius: 0.5, Mass: 1, Restitution: 0.5}

	if !ResolveCircleCollision(&a, &b) {
		t.Fatalf("expected coincident collision")
	}

	dist := b.Position.Sub(a.Position).Length()
	if math.IsNaN(dist) || math.IsInf(dist, 0) || !almostEqual(dist, 1.0, 1e-9) {
		t.Fatalf("expected clean separation distance 1.0, got %v (a=%+v b=%+v)", dist, a.Position, b.Position)
	}
}
