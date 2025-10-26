package server

import(
	"github.com/codegangsta/negroni"
	"fmt"
	"github.com/go-project/ChatService/api/router"
	"github.com/go-project/ChatService/internal/config"
	"net/http"
)

type Server struct {
	AppConfig *config.Config
	Router *router.Router
}

func NewServer(appConfig *config.Config, router *router.Router) *Server {
	return &Server{
		AppConfig: appConfig,
		Router: router,
	}
}

// Run - метод для запуска нашего http-сервера
func (server *Server) Run() {
	ngRouter := server.Router.SetupRoutes()
	ngClassic := negroni.Classic();
	ngClassic.UseHandler(ngRouter)
	err := http.ListenAndServe(":8080", ngClassic)

	fmt.Println("Server running on :8080")

	if err != nil {
		return
	}
}