package main

import (
    "github.com/go-project/ChatService/internal/config"
	"fmt"
	"log"
	"github.com/go-project/ChatService/internal/app"
	"github.com/go-project/ChatService/server"
	"github.com/go-project/ChatService/internal/database"

)

func main() {
	// Load environment variables from .env file
	config.LoadEnvironment()

	//Container Running ---------------

	container := app.BuildContainer()
	
	// Start the server	
	err := container.Invoke(func(s *server.Server) {
		s.Run()
	})
	if err != nil {
		panic(err)
	}


	// appConfig := config.NewConfig()
	// db, err := database.NewConnection(appConfig.Database)
    // if err != nil {
	//     log.Fatalf("DB connection failed: %v", err)
    // }
    // defer db.Close()

    // database.RunMigrations(*appConfig.Database)



//----------------Old code ------------

	// appConfig := config.NewConfig()

	

	// db, err := database.NewConnection(appConfig.Database)
    // if err != nil {
    //     log.Fatalf("Failed to connect to database: %v", err)
    // }

	// database.RunMigrations(appConfig);

    // defer db.Close()


	//-------------------------------

	
}	

	
