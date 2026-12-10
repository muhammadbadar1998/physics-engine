package engine

// Gravity is standard Earth gravitational acceleration in m/s² (+Y points up).
var Gravity = Vec2{X: 0, Y: -9.81}

// Body represents a rigid circular body in 2D space using SI units.
type Body struct {
	Position    Vec2    // Center position in meters
	Velocity    Vec2    // Linear velocity in m/s
	Force       Vec2    // Accumulated net force in Newtons for the current step
	Radius      float64 // Radius in meters
	Mass        float64 // Mass in kg (<= 0 denotes a static, immovable body)
	Restitution float64 // Bounciness in [0, 1] (0 = inelastic, 1 = perfectly elastic)
}

// InverseMass returns 1/Mass for dynamic bodies, or 0 for static bodies (Mass <= 0).
func (b Body) InverseMass() float64 {
	if b.Mass <= 0 {
		return 0
	}
	return 1.0 / b.Mass
}

// ApplyForce accumulates an external force f (in Newtons) onto the body for the next step.
func (b *Body) ApplyForce(f Vec2) {
	b.Force = b.Force.Add(f)
}

// ClearForces resets the accumulated force vector to zero.
func (b *Body) ClearForces() {
	b.Force = Vec2{}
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
