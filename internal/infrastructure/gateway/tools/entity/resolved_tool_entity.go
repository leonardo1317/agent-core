package entity

import "github.com/leonardo1317/agent-core/internal/domain/model"

type ResolvedToolEntity struct {
	ToolID         string         `db:"tool_id"`
	Key            string         `db:"key"`
	Name           string         `db:"name"`
	Description    string         `db:"description"`
	Endpoint       string         `db:"endpoint"`
	ConfigOverride map[string]any `db:"config_override"`
	NodeID         string         `db:"node_id"`
	RoleKey        string         `db:"role_key"`
}

func (e ResolvedToolEntity) ToDomain() model.ResolvedTool {
    return model.ResolvedTool{
        ToolID:         e.ToolID,
        Key:            e.Key,
        Description:    e.Description,
        Endpoint:       e.Endpoint,
        ConfigOverride: e.ConfigOverride,
        NodeID:         e.NodeID,
        RoleKey:        e.RoleKey,
    }
}
