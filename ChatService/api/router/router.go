package router

import (
	"github.com/gorilla/mux"
	"github.com/go-project/ChatService/internal/app/ws"
	"net/http"
)

func (r *Router) SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Example HTTP endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ChatService is alive"))
	}).Methods("GET")

	// WebSocket
	router.HandleFunc("/ws/{conversationId}", ws.HandleConnection).Methods("GET")

	return router
}
