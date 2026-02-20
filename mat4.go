package cubes

import "math"

// Mat4 is a 4x4 matrix in column-major order (OpenGL convention).
// Index layout: m[col*4 + row]
//
//	m[0] m[4] m[8]  m[12]
//	m[1] m[5] m[9]  m[13]
//	m[2] m[6] m[10] m[14]
//	m[3] m[7] m[11] m[15]
type Mat4 [16]float64

func Identity() Mat4 {
	var m Mat4
	m[0] = 1
	m[5] = 1
	m[10] = 1
	m[15] = 1
	return m
}

// MulMat returns a * b.
func (a Mat4) MulMat(b Mat4) Mat4 {
	var m Mat4
	for col := range 4 {
		for row := range 4 {
			var sum float64
			for k := range 4 {
				sum += a[k*4+row] * b[col*4+k]
			}
			m[col*4+row] = sum
		}
	}
	return m
}

// MulVec3 multiplies the matrix by a Vec3, treating it as a point (w=1).
// Returns the resulting Vec3 (ignoring w).
func (a Mat4) MulVec3(v Vec3) Vec3 {
	return Vec3{
		X: a[0]*v.X + a[4]*v.Y + a[8]*v.Z + a[12],
		Y: a[1]*v.X + a[5]*v.Y + a[9]*v.Z + a[13],
		Z: a[2]*v.X + a[6]*v.Y + a[10]*v.Z + a[14],
	}
}

func RotationX(rad float64) Mat4 {
	s, c := math.Sin(rad), math.Cos(rad)
	m := Identity()
	m[5] = c
	m[6] = s
	m[9] = -s
	m[10] = c
	return m
}

func RotationY(rad float64) Mat4 {
	s, c := math.Sin(rad), math.Cos(rad)
	m := Identity()
	m[0] = c
	m[2] = -s
	m[8] = s
	m[10] = c
	return m
}

func RotationZ(rad float64) Mat4 {
	s, c := math.Sin(rad), math.Cos(rad)
	m := Identity()
	m[0] = c
	m[1] = s
	m[4] = -s
	m[5] = c
	return m
}

func Translation(v Vec3) Mat4 {
	m := Identity()
	m[12] = v.X
	m[13] = v.Y
	m[14] = v.Z
	return m
}

func Scaling(v Vec3) Mat4 {
	m := Identity()
	m[0] = v.X
	m[5] = v.Y
	m[10] = v.Z
	return m
}

// LookAt builds a view matrix. Eye is camera position, center is the look-at
// target, up is the world up vector.
func LookAt(eye, center, up Vec3) Mat4 {
	f := center.Sub(eye).Normalize() // forward
	s := f.Cross(up).Normalize()     // right
	u := s.Cross(f)                  // recomputed up

	var m Mat4
	m[0] = s.X
	m[4] = s.Y
	m[8] = s.Z
	m[1] = u.X
	m[5] = u.Y
	m[9] = u.Z
	m[2] = -f.X
	m[6] = -f.Y
	m[10] = -f.Z
	m[15] = 1

	m[12] = -s.Dot(eye)
	m[13] = -u.Dot(eye)
	m[14] = f.Dot(eye)
	return m
}

// Ortho builds an orthographic projection matrix.
func Ortho(left, right, bottom, top, near, far float64) Mat4 {
	var m Mat4
	m[0] = 2 / (right - left)
	m[5] = 2 / (top - bottom)
	m[10] = -2 / (far - near)
	m[12] = -(right + left) / (right - left)
	m[13] = -(top + bottom) / (top - bottom)
	m[14] = -(far + near) / (far - near)
	m[15] = 1
	return m
}
