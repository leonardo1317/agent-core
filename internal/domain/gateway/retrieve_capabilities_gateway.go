package gateway

import (
	"context"

	"github.com/leonardo1317/agent-core/internal/domain/model"
)

type RetrieveCapabilitiesGateway interface {
	Execute(ctx context.Context, groups []string) ([]model.Capability, error)
}