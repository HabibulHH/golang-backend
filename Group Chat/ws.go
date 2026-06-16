package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"
)

type Message struct {
	Username string `json:"username"`
	Message  string `json:"message"`
}

func handleWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("accept error:", err)
		return
	}

	username := r.URL.Query().Get("username")
	if username == "" {
		username = "Annonymous"
	}

	client := NewClient(conn, username)
	hub.Register(client)
	log.Println("Connected:", username)

	// write pump
	go func() {
		defer conn.Close(websocket.StatusNormalClosure, "closed")

		for msg := range client.send {
			err := conn.Write(r.Context(), websocket.MessageText, msg)
			if err != nil {
				break
			}
		}
	}()

	// read pump
	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			break
		}

		msg := Message{
			Username: username,
			Message:  string(data),
		}

		jsonMsg, _ := json.Marshal(msg)

		hub.Broadcast(jsonMsg, client)
	}

	hub.Unregister(client)
	conn.Close(websocket.StatusNormalClosure, "bye")
	log.Println("Disconnected:", username)
}
