package usecase

import (
	"context"

	"github.com/leonardo1317/agent-core/internal/domain/gateway"
	"github.com/leonardo1317/agent-core/internal/domain/model"
)

type ResolveCapabilities interface {
	Execute(ctx context.Context, groups []string) ([]model.Capability, error)
}

type resolveCapabilities struct {
	retrieveCapabilitiesGateway gateway.RetrieveCapabilitiesGateway
}

func NewResolveCapabilities(
	retrieveCapabilitiesGateway gateway.RetrieveCapabilitiesGateway,
	) ResolveCapabilities {
	return &resolveCapabilities{
		retrieveCapabilitiesGateway: retrieveCapabilitiesGateway,
	}
}

func (usecase *resolveCapabilities) Execute(ctx context.Context, groups []string) ([]model.Capability, error) {

	capabilities, err := usecase.retrieveCapabilitiesGateway.Execute(ctx, groups)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var result []model.Capability

	for _, capability := range capabilities {
		if _, ok := seen[capability.Name]; !ok {
			seen[capability.Name] = struct{}{}
			result = append(result, capability)
		}
	}

	return result, nil
}