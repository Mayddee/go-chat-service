package app

import (
	"go.uber.org/dig"
	"github.com/go-project/ChatService/api/router"
	"github.com/go-project/ChatService/internal/config"
	"github.com/go-project/ChatService/server"
)

func BuildContainer() *dig.Container {
	container := dig.New()
	
	// Provide Config
	container.Provide(config.NewConfig)
	// Provide Router
	container.Provide(router.NewRouter)
	// Provide Server
	container.Provide(server.NewServer)

	container.Provide(database.NewConnection)
    container.Provide(repositories.NewMessageRepository)
    container.Provide(services.NewMessageService)

	return container
}