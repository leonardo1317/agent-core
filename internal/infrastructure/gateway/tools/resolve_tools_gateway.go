package tools

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/leonardo1317/agent-core/internal/domain/gateway"
	"github.com/leonardo1317/agent-core/internal/domain/model"
	"github.com/leonardo1317/agent-core/internal/infrastructure/gateway/tools/entity"
)

type resolveToolsGateway struct {
	db *pgxpool.Pool
}

const query = `
SELECT DISTINCT
    t.id,
    t.key,
    t.description,
    t.endpoint,
    nt.config_override,
    na.node_id,
    r.key AS role_key
FROM node_access na
JOIN roles r 
    ON r.id = na.role_id

JOIN role_permissions rp 
    ON rp.role_id = na.role_id
    AND rp.can_execute = true

JOIN tools t 
    ON t.id = rp.tool_id
    AND t.enabled = true

LEFT JOIN node_tools nt 
    ON nt.tool_id = t.id
    AND nt.node_id = na.node_id

WHERE na.tenant_id = $1
  AND na.user_id   = $2;
`

func NewResolveToolsGateway(db *pgxpool.Pool) gateway.ResolveToolsGateway {
	return &resolveToolsGateway{db: db}
}

func (gateway *resolveToolsGateway) Execute(ctx context.Context, tenantID, userID string) ([]model.ResolvedTool, error) {

rows, err := gateway.db.Query(ctx, query, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("error querying tools: %w", err)
	}
	defer rows.Close()

	var domainResults []model.ResolvedTool

	for rows.Next() {
		var entity entity.ResolvedToolEntity
		err := rows.Scan(
			&entity.ToolID,
			&entity.Key,
			&entity.Description,
			&entity.Endpoint,
			&entity.ConfigOverride,
			&entity.NodeID,
			&entity.RoleKey,
		)
		
		if err != nil {
			return nil, fmt.Errorf("error scanning tool row: %w", err)
		}

		domainResults = append(domainResults, entity.ToDomain())
	}

	return domainResults, nil
}