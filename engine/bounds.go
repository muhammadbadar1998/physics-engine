package engine

// restVelocityThreshold prevents endless micro-bouncing when an inelastic or
// partially elastic body settles onto a surface under gravity.
const restVelocityThreshold = 0.25

// Bounds defines axis-aligned floor and side-wall boundaries in world meters.
type Bounds struct {
	MinX float64
	MaxX float64
	MinY float64
}

func clampRestitution(e float64) float64 {
	if e < 0 {
		return 0
	}
	if e > 1 {
		return 1
	}
	return e
}

// ResolveFloor resolves penetration against a horizontal floor at y = floorY
// and reflects downward velocity according to b.Restitution (clamped to [0, 1]).
// It reports whether the body was intersecting or below the floor.
func ResolveFloor(b *Body, floorY float64) bool {
	minY := floorY + b.Radius
	if b.Position.Y >= minY {
		return false
	}

	// Positional correction: push the body out of the floor.
	b.Position.Y = minY

	if b.Velocity.Y < 0 {
		e := clampRestitution(b.Restitution)
		b.Velocity.Y = -b.Velocity.Y * e
		if e < 1 && b.Velocity.Y < restVelocityThreshold {
			b.Velocity.Y = 0
		}
	}

	return true
}

// ResolveBounds resolves penetration and velocity reflection against the floor
// and left/right vertical walls defined by bounds. It reports whether any
// boundary was hit.
func ResolveBounds(b *Body, bounds Bounds) bool {
	hit := ResolveFloor(b, bounds.MinY)
	e := clampRestitution(b.Restitution)

	minX := bounds.MinX + b.Radius
	if b.Position.X < minX {
		b.Position.X = minX
		if b.Velocity.X < 0 {
			b.Velocity.X = -b.Velocity.X * e
		}
		hit = true
	}

	maxX := bounds.MaxX - b.Radius
	if b.Position.X > maxX {
		b.Position.X = maxX
		if b.Velocity.X > 0 {
			b.Velocity.X = -b.Velocity.X * e
		}
		hit = true
	}

	return hit
}
