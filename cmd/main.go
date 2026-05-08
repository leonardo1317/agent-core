package main

import (
	"github.com/leonardo1317/agent-core/internal/application/usecase"
	"github.com/leonardo1317/agent-core/internal/infrastructure/config"
	"github.com/leonardo1317/agent-core/internal/infrastructure/gateway/capabilities"
	"github.com/leonardo1317/agent-core/internal/infrastructure/handler"
)

func main() {

	retrieveCapabilities := capabilities.NewRetrieveCapabilitiesGateway()
	resolveCapabilities := usecase.NewResolveCapabilities(retrieveCapabilities)
	agentHandler := handler.NewAgentHandler(resolveCapabilities)

	server := config.NewHttpServer(agentHandler)
	server.Run("8080")
}
