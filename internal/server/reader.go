package server

import (
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func sendUpdate(conn *websocket.Conn){
    lt, rb, _ := getRectanglePoints()
    message := fmt.Sprintf("%f %f %f %f",lt.X,lt.Y,rb.X,rb.Y)
    // log.Println(message)
    conn.WriteMessage(websocket.TextMessage, []byte(message))
}

func sendUpdates(conn *websocket.Conn, close chan string){
    ticker := time.NewTicker(time.Second / 4)
    for {
        select{
        case <-close:
            return
        case <-ticker.C:
            sendUpdate(conn)
        }
    }
}

func reader(conn *websocket.Conn){
    close := make(chan string) 
    // go sendUpdates(conn, close)
	for {
		_, req_data, err := conn.ReadMessage()
		if err != nil{
			log.Println(err)
            close <- err.Error()
			return
		}
        if(string(req_data) == "new image"){
            sendUpdate(conn)
        }
        log.Println(string(req_data))
	}
}
