package engine

import "testing"

func TestVec2Operations(t *testing.T) {
	a := Vec2{X: 1.5, Y: -2.0}
	b := Vec2{X: -0.5, Y: 4.5}

	sum := a.Add(b)
	if !almostEqual(sum.X, 1.0, 1e-9) || !almostEqual(sum.Y, 2.5, 1e-9) {
		t.Fatalf("Add: got %+v, want {X:1 Y:2.5}", sum)
	}

	diff := a.Sub(b)
	if !almostEqual(diff.X, 2.0, 1e-9) || !almostEqual(diff.Y, -6.5, 1e-9) {
		t.Fatalf("Sub: got %+v, want {X:2 Y:-6.5}", diff)
	}

	scaled := a.Scale(2.0)
	if !almostEqual(scaled.X, 3.0, 1e-9) || !almostEqual(scaled.Y, -4.0, 1e-9) {
		t.Fatalf("Scale: got %+v, want {X:3 Y:-4}", scaled)
	}

	dot := a.Dot(b)
	if !almostEqual(dot, -9.75, 1e-9) {
		t.Fatalf("Dot: got %v, want -9.75", dot)
	}

	v := Vec2{X: 3.0, Y: 4.0}
	if !almostEqual(v.LengthSq(), 25.0, 1e-9) {
		t.Fatalf("LengthSq: got %v, want 25", v.LengthSq())
	}
	if !almostEqual(v.Length(), 5.0, 1e-9) {
		t.Fatalf("Length: got %v, want 5", v.Length())
	}

	unit := v.Normalize()
	if !almostEqual(unit.X, 0.6, 1e-9) || !almostEqual(unit.Y, 0.8, 1e-9) {
		t.Fatalf("Normalize: got %+v, want {X:0.6 Y:0.8}", unit)
	}

	zeroUnit := (Vec2{}).Normalize()
	if zeroUnit != (Vec2{}) {
		t.Fatalf("Normalize zero vector: got %+v, want {X:0 Y:0}", zeroUnit)
	}
}
