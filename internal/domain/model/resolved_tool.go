package model

type ResolvedTool struct {
    ToolID         string
    Key            string
    Name           string
    Description    string
    Endpoint       string
    ConfigOverride map[string]any
    NodeID         string
    RoleKey        string
}