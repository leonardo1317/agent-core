package capabilities

import (
	"context"
	"github.com/leonardo1317/agent-core/internal/domain/gateway"
	"github.com/leonardo1317/agent-core/internal/domain/model"
)

type retrieveCapabilitiesGateway struct {
}

func NewRetrieveCapabilitiesGateway() gateway.RetrieveCapabilitiesGateway {
	return &retrieveCapabilitiesGateway{}
}

func (gateway *retrieveCapabilitiesGateway) Execute(ctx context.Context, groups []string) ([]model.Capability, error) {
	return nil,nil
}