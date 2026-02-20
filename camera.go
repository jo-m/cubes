package cubes

// Camera defines a viewpoint with orthographic projection.
type Camera struct {
	Position Vec3
	Target   Vec3
	Up       Vec3

	// Ortho bounds (in view/world units).
	Left, Right, Bottom, Top, Near, Far float64
}

func (c Camera) ViewMatrix() Mat4 {
	return LookAt(c.Position, c.Target, c.Up)
}

func (c Camera) ProjectionMatrix() Mat4 {
	return Ortho(c.Left, c.Right, c.Bottom, c.Top, c.Near, c.Far)
}

func (c Camera) ViewProjection() Mat4 {
	return c.ProjectionMatrix().MulMat(c.ViewMatrix())
}
