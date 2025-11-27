package main

import (
	"drone_camera/internal/imganalyze"
	loadimage "drone_camera/internal/load_image"
	"drone_camera/internal/server"
	"drone_camera/internal/vec3"
	"log"
	"os"
)

const path_to_image = "/Library/Application Support/Godot/app_userdata/New Game Project/latest_photo.png"
const port = "2001"

func main() {
    server.Init(port, func() (vec3.V, vec3.V, error) {
        img, err := loadimage.LoadPNGImage(os.Getenv("HOME") + path_to_image)
        if err != nil{
            log.Printf("can't open the image %s\n", err.Error())
            return vec3.V{X: 0.5, Y: 0.5}, vec3.V{X: 0.5, Y: 0.5}, err 
        }
        tl, br := imganalyze.GetDarkCoordinatesBox(img)
        log.Printf("darkest coords:\n    %v, %v\n", tl, br)
        return tl, br, nil
    })
}
