package engine

// restVelocityThreshold prevents endless micro-bouncing when an inelastic or
// partially elastic body settles onto a surface under gravity.
const restVelocityThreshold = 0.25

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
		e := b.Restitution
		if e < 0 {
			e = 0
		} else if e > 1 {
			e = 1
		}

		b.Velocity.Y = -b.Velocity.Y * e
		if e < 1 && b.Velocity.Y < restVelocityThreshold {
			b.Velocity.Y = 0
		}
	}

	return true
}
