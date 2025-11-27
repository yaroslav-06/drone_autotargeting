package vec3

import (
	"fmt"
	"math"
)

func (a V) Add(b V) V {
    return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z}; 
}

func (a *V) Minus(b V) *V {
    a.X = -b.X
    a.Y = -b.Y
    a.Z = -b.Z
    return a
}

func (a *V) Adds(b *V) *V{
    a.X += b.X
    a.Y += b.Y
    a.Z += b.Z
    return a
}

func (a V) Subtract(b V) V {
    return V{a.X - b.X, a.Y - b.Y, a.Z - b.Z}; 
}

func (a V) Muliply(b float32) V {
    return V{a.X * b, a.Y * b, a.Z * b}; 
}

func abs(a float32) float32{
    if a > 0{
        return a
    }
    return -a
}

func (a V) AbsValues() V{
    return V{abs(a.X), abs(a.Y), abs(a.Z)}
}

func (a V) Abs() float64{
    return math.Sqrt(float64(a.X*a.X + a.Y*a.Y + a.Z*a.Z))
}

func (a *V) Muliplys(b float32) *V{
    a.X *= b
    a.Y *= b
    a.Z *= b
    return a
}

func (a V) Divide(b float32) *V {
    return &V{a.X / b, a.Y / b, a.Z / b}; 
}

func (a V) Dot(b V) V {
    return V{a.X * b.X, a.Y * b.Y, a.Z * b.Z}; 
}

func (a V) Cross(b V) V {
    return V{a.Y * b.Z - a.Z * b.Y, a.Z * b.X - a.X * b.Z, a.X * b.Y - a.Y * b.X}; 
}

func (a V) String() string {
    return fmt.Sprintf("{%9f, %9f, %9f}", a.X, a.Y, a.Z);
}

func (rect Rect) Area() float64 {
    h, w := rect.p1.Minus(rect.p2).Abs(), rect.p2.Minus(rect.p3).Abs()
    return h * w
}
