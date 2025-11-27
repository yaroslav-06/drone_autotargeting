package imganalyze

import (
	"image"
	"math"
)

const percentageToDark = 0.2

func isDark(r uint32, g uint32, b uint32) bool {
    return r + g + b < uint32(math.Floor((float64(((1 << 16) - 1)) * percentageToDark * 3))) 
}

func LeftMostDarkCoords(img image.Image) p {
    bounds := img.Bounds()

    for x := bounds.Min.X; x < bounds.Max.X; x++ {
        for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
            if isDark(r, g, b) {
                return p{x, y}
            }
		}
    }
    return p{bounds.Dx() / 2, bounds.Dy() / 2}
}

func TopMostDarkCoords(img image.Image) p {
    bounds := img.Bounds()

    for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
        for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
            if isDark(r, g, b) {
                return p{x, y}
            }
		}
    }
    return p{bounds.Dx() / 2, bounds.Dy() / 2}
}

func RightMostDarkCoords(img image.Image) p {
    bounds := img.Bounds()

    for x := bounds.Max.X - 1; x >= bounds.Min.X; x-- {
        for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
            if isDark(r, g, b) {
                return p{x, y}
            }
		}
    }
    return p{bounds.Dx() / 2, bounds.Dy() / 2}
}

func BottomMostDarkCoords(img image.Image) p {
    bounds := img.Bounds()

    for y := bounds.Max.Y - 1; y >= bounds.Min.Y; y-- {
        for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
            if isDark(r, g, b) {
                return p{x, y}
            }
		}
    }
    return p{bounds.Dx() / 2, bounds.Dy() / 2}
}

