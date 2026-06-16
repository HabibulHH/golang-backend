package main

import "github.com/coder/websocket"

type Client struct {
	conn     *websocket.Conn
	username string
	send     chan []byte
}

func NewClient(conn *websocket.Conn, username string) *Client {
	return &Client{
		conn:     conn,
		username: username,
		send:     make(chan []byte, 256),
	}
}
