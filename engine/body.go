package engine

// Gravity is standard Earth gravitational acceleration in m/s² (+Y points up).
var Gravity = Vec2{X: 0, Y: -9.81}

// Body represents a rigid circular body in 2D space using SI units.
type Body struct {
	Position    Vec2    // Center position in meters
	Velocity    Vec2    // Linear velocity in m/s
	Radius      float64 // Radius in meters
	Restitution float64 // Bounciness in [0, 1] (0 = inelastic, 1 = perfectly elastic)
}

// Integrate advances the body state by dt seconds under constant acceleration
// using semi-implicit (symplectic) Euler integration.
func (b *Body) Integrate(dt float64, accel Vec2) {
	if dt <= 0 {
		return
	}

	// Update velocity first, then position with the updated velocity for
	// better energy stability compared to explicit Euler.
	b.Velocity = b.Velocity.Add(accel.Scale(dt))
	b.Position = b.Position.Add(b.Velocity.Scale(dt))
}
