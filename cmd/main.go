package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/leonardo1317/agent-core/internal/application/usecase"
	"github.com/leonardo1317/agent-core/internal/infrastructure/config"
	"github.com/leonardo1317/agent-core/internal/infrastructure/gateway/tools"
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system env")
	}
	
	db, err := config.NewPool(context.Background(), config.Load())
	if err != nil {
		panic(err)
	}
	resolveToolsGateway := tools.NewResolveToolsGateway(db)
	resolveTools := usecase.NewResolveTools(resolveToolsGateway)
	agentHandler := handler.NewAgentHandler(resolveTools)

	server := config.NewHttpServer(agentHandler)
	server.Run("8080")
}

