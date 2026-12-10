package engine

import "math"

// ResolveCircleCollision detects overlap between two circular bodies a and b,
// separates them proportionally to their inverse masses, and applies a normal
// impulse to resolve their relative velocity according to restitution.
// It reports whether the two bodies were overlapping.
func ResolveCircleCollision(a, b *Body) bool {
	invMassA := a.InverseMass()
	invMassB := b.InverseMass()
	totalInvMass := invMassA + invMassB
	if totalInvMass == 0 {
		return false
	}

	delta := b.Position.Sub(a.Position)
	radiusSum := a.Radius + b.Radius
	distSq := delta.LengthSq()
	if distSq >= radiusSum*radiusSum {
		return false
	}

	var normal Vec2
	var penetration float64
	if distSq == 0 {
		// Coincident centers: pick an arbitrary unit normal so we never divide by zero.
		normal = Vec2{X: 1, Y: 0}
		penetration = radiusSum
	} else {
		dist := math.Sqrt(distSq)
		normal = delta.Scale(1.0 / dist)
		penetration = radiusSum - dist
	}

	// Positional correction: push bodies apart weighted by inverse mass.
	correction := normal.Scale(penetration / totalInvMass)
	a.Position = a.Position.Sub(correction.Scale(invMassA))
	b.Position = b.Position.Add(correction.Scale(invMassB))

	// Impulse resolution along the collision normal.
	relVel := b.Velocity.Sub(a.Velocity)
	velAlongNormal := relVel.Dot(normal)
	if velAlongNormal > 0 {
		// Bodies are already separating; positional correction alone is sufficient.
		return true
	}

	e := math.Min(clampRestitution(a.Restitution), clampRestitution(b.Restitution))
	j := -(1.0 + e) * velAlongNormal / totalInvMass
	impulse := normal.Scale(j)

	a.Velocity = a.Velocity.Sub(impulse.Scale(invMassA))
	b.Velocity = b.Velocity.Add(impulse.Scale(invMassB))

	return true
}
