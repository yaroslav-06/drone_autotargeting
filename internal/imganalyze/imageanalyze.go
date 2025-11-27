package imganalyze

import (
	"drone_camera/internal/vec3"
	"image"
)

type p struct {
    x int
    y int
}


func GetDarkCoordinatesBox(img image.Image) (vec3.V, vec3.V) {
    top := TopMostDarkCoords(img)
    bottom := BottomMostDarkCoords(img)
    left := LeftMostDarkCoords(img)
    right := RightMostDarkCoords(img)
    h, w := float32(img.Bounds().Dy()), float32(img.Bounds().Dx())
    return vec3.V{X: float32(left.x)/w, Y: float32(top.y)/h, Z: 0},
           vec3.V{X: float32(right.x)/w, Y: float32(bottom.y)/h, Z: 0}
}
