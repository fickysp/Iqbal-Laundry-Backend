package websocket

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Pesan JSON yang akan dikirim ke Frontend
type StatusUpdateMessage struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

var upgrader = websocket.Upgrader{
	// Mengizinkan koneksi dari semua origin (penting agar tidak kena blokir CORS saat hackathon)
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Hub struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]bool),
	}
}

// 1. Handler Endpoint GET /ws (Untuk Frontend membuka koneksi)
func (h *Hub) HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Gagal upgrade ke WebSocket:", err)
		return
	}

	h.mu.Lock()
	h.clients[conn] = true
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		conn.Close()
	}()

	// Loop menjaga koneksi tetap terbuka & mendeteksi jika klien menutup browser
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

// 2. Fungsi Broadcast (Dipanggil dari Service saat status pesanan berubah)
func (h *Hub) BroadcastStatusUpdate(msg StatusUpdateMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		if err := client.WriteJSON(msg); err != nil {
			log.Println("Gagal kirim pesan WS, menutup koneksi:", err)
			client.Close()
			delete(h.clients, client)
		}
	}
}
