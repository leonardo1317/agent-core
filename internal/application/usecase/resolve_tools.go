package usecase

import (
	"context"
	"fmt"

	"github.com/leonardo1317/agent-core/internal/domain/gateway"
	"github.com/leonardo1317/agent-core/internal/domain/model"
)

type ResolveTools interface {
	Execute(ctx context.Context, tenantID, userID string) ([]model.ResolvedTool, error)
}

type resolveTools struct {
	resolveToolsGateway gateway.ResolveToolsGateway
}

func NewResolveTools(
	resolveToolsGateway gateway.ResolveToolsGateway,
	) ResolveTools {
	return &resolveTools{
		resolveToolsGateway: resolveToolsGateway,
	}
}

func (usecase *resolveTools) Execute(ctx context.Context, tenantID, userID string) ([]model.ResolvedTool, error) {
    tools, err := usecase.resolveToolsGateway.Execute(ctx, tenantID, userID)
    if err != nil {
        return nil, fmt.Errorf("tools lookup failed [user: %s]: %w", userID, err)
    }

    if len(tools) == 0 {
		return nil, fmt.Errorf("no tools found [tenant: %s, user: %s]", tenantID, userID)
    }

    return tools, nil
}