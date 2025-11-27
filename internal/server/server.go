package server

import (
	"drone_camera/internal/vec3"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
}

func ws_handler(w http.ResponseWriter, r *http.Request) {
	upgrader.CheckOrigin = func(r *http.Request) bool {return true}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil{
		log.Println(err)
	}
	log.Println("Client connected")
	reader(ws)
}

var getRectanglePoints func () (vec3.V, vec3.V, error)

func Init(port string, getRect func() (vec3.V, vec3.V, error)){
    getRectanglePoints = getRect
	log.Printf("starting server at port %s\n", port)
	http.HandleFunc("/", ws_handler)
    err := http.ListenAndServe(":" + port, nil)
	if err != nil{
		log.Printf("server started at the port %s\n", port)
	}
}
