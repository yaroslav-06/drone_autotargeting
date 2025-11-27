package loadimage

import (
	"image"
	"image/png"
	"os"
)

func LoadPNGImage(path string) (image.Image, error) {
    file, err := os.Open(path) // Replace with your image path
	if err != nil {
        return nil, err
	}
	defer file.Close()

	// Decode the image
	img, err := png.Decode(file)
	if err != nil {
        return nil, err
	}

    return img, nil
}
