package gateway

import (
	"context"

	"github.com/leonardo1317/agent-core/internal/domain/model"
)

type ResolveToolsGateway interface {
	Execute(ctx context.Context, tenantID, userID string) ([]model.ResolvedTool, error)
}