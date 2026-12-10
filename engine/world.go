package engine

// World manages a collection of bodies, global environment parameters
// (gravity, linear drag), and optional containment bounds.
type World struct {
	Bodies  []Body
	Gravity Vec2
	Drag    float64 // Linear damping coefficient (N/(m/s)), applied when > 0
	Bounds  *Bounds
}

// NewWorld constructs a World with Earth gravity and optional boundary walls.
func NewWorld(bounds *Bounds) *World {
	return &World{
		Gravity: Gravity,
		Bounds:  bounds,
	}
}

// AddBody appends b to the world and returns its index in w.Bodies.
func (w *World) AddBody(b Body) int {
	w.Bodies = append(w.Bodies, b)
	return len(w.Bodies) - 1
}

// Step advances all bodies in the world by dt seconds:
// integrates forces, resolves pairwise circle-circle collisions, and enforces
// optional boundary walls.
func (w *World) Step(dt float64) {
	if dt <= 0 {
		return
	}

	for i := range w.Bodies {
		b := &w.Bodies[i]
		invMass := b.InverseMass()
		if invMass == 0 {
			b.ClearForces()
			continue
		}

		// F = m*a  =>  a = g + F_ext/m - (drag/m)*v
		accel := w.Gravity.Add(b.Force.Scale(invMass))
		if w.Drag > 0 {
			accel = accel.Add(b.Velocity.Scale(-w.Drag * invMass))
		}

		b.Integrate(dt, accel)
		b.ClearForces()
	}

	// Resolve pairwise circle-circle collisions.
	for i := 0; i < len(w.Bodies); i++ {
		for j := i + 1; j < len(w.Bodies); j++ {
			ResolveCircleCollision(&w.Bodies[i], &w.Bodies[j])
		}
	}

	if w.Bounds != nil {
		for i := range w.Bodies {
			b := &w.Bodies[i]
			if b.InverseMass() > 0 {
				ResolveBounds(b, *w.Bounds)
			}
		}
	}
}
