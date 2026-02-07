package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gorilla/websocket"
)

type Message struct {
	ID        int64     `json:"id"`
	SenderID  int       `json:"sender_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Username  string    `json:"username"`
}

// Hub quản lý kết nối
type Hub struct {
	clients   map[*websocket.Conn]bool
	broadcast chan Message
	mu        sync.Mutex
	db        *sql.DB
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Hub) run() {
	for {
		msg := <-h.broadcast
		h.mu.Lock()
		for client := range h.clients {
			err := client.WriteJSON(msg)
			if err != nil {
				client.Close()
				delete(h.clients, client)
			}
		}
		h.mu.Unlock()
	}
}

func main() {
	connString := "server=localhost;user id=sa;password=123456;database=GoChatDB;"
	db, err := sql.Open("mssql", connString)
	if err != nil {
		log.Printf("⚠️ Không thể kết nối SQL Server: %v. Chạy chế độ Mock.", err)
	}

	hub := &Hub{
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan Message),
		db:        db,
	}
	go hub.run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		hub.mu.Lock()
		hub.clients[conn] = true
		hub.mu.Unlock()

		defer func() {
			hub.mu.Lock()
			delete(hub.clients, conn)
			hub.mu.Unlock()
			conn.Close()
		}()

		for {
			var msg Message
			err := conn.ReadJSON(&msg)
			if err != nil {
				break
			}
			msg.CreatedAt = time.Now()
			if hub.db != nil {
				_, _ = hub.db.Exec("INSERT INTO Messages (SenderID, Content, CreatedAt) VALUES (?, ?, ?)",
					msg.SenderID, msg.Content, msg.CreatedAt)
			}
			hub.broadcast <- msg
		}
	})

	http.Handle("/", http.FileServer(http.Dir(".")))

	port := "8888"
	fmt.Printf("Server đang chạy tại http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
