package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handleWs(w http.ResponseWriter, r *http.Request) {
	con, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection: %v\n", err)
	}

	defer con.Close()
	for {
		messageType, message, err := con.ReadMessage()
		if err != nil {
			log.Printf("Error while reading message: %v\n", err)
		}
		fmt.Printf("Recieved message: %s\n", message)
		if err := con.WriteMessage(messageType, message); err != nil {

			fmt.Printf("Error sending message: %v\n", err)
			break
		}
	}
}

type Client struct {
	ID   string
	conn *websocket.Conn
}

func main() {
	fmt.Println("Starting")
	http.HandleFunc("/ws", handleWs)
	log.Fatal(http.ListenAndServe(":3000", nil))
	fmt.Println("Server started at port http://localhost:2008")

}
