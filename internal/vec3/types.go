package vec3

type V struct{
    X   float32
    Y   float32
    Z   float32
}

type Rect struct{
    p1, p2, p3, p4 V
}

var Zero = V{0, 0, 0}
