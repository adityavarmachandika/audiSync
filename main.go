package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
	mu       sync.Mutex
	receiver *websocket.Conn
)

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()

	isReceiver := r.URL.Query().Get("role") == "receiver"
	if isReceiver {
		mu.Lock()
		receiver = conn
		mu.Unlock()
		defer func() {
			mu.Lock()
			if receiver == conn {
				receiver = nil
			}
			mu.Unlock()
		}()
	}

	for {
		msgType, message, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if isReceiver {
			continue
		}
		mu.Lock()
		if receiver != nil {
			if err := receiver.WriteMessage(msgType, message); err != nil {
				receiver = nil
			}
		}
		mu.Unlock()
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/ws", wsHandler)
	fmt.Println("Server started on http://localhost:" + port)
	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}