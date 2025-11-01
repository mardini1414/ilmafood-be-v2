// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket

import "github.com/google/uuid"

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	// Registered clients.
	Clients map[uuid.UUID]Client

	// Inbound messages from the clients.
	Broadcast chan []byte

	// Register requests from the clients.
	Register chan *Client

	// Unregister requests from clients.
	Unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Clients:    make(map[uuid.UUID]Client),
	}
}

func (h *Hub) SendToUser(userID uuid.UUID, message []byte) {
	if client, ok := h.Clients[userID]; ok {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.Clients, userID)
		}
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client.userId] = *client
		case client := <-h.Unregister:
			if _, ok := h.Clients[client.userId]; ok {
				delete(h.Clients, client.userId)
				close(client.send)
			}
		case message := <-h.Broadcast:
			for client := range h.Clients {
				select {
				case h.Clients[client].send <- message:
				default:
					close(h.Clients[client].send)
					delete(h.Clients, client)
				}
			}
		}
	}
}
