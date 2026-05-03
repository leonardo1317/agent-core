package main

import (
	"github.com/leonardo1317/agent-core/internal/infrastructure/config"
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler"
)

func main() {

	agentHandler := handler.NewAgentHandler()

	server := config.NewHttpServer(agentHandler)
	server.Run("8080")
}
