package contracts

type AgentRequest struct {
	SessionID string         `json:"session_id" binding:"required" example:"sess-550e8400-e29b-41d4-a716-446655440000"`
	Message   string         `json:"message"    binding:"required,min=1,max=2000"                                       example:"Get customer data and summarize their activity"`
	Context   map[string]any `json:"context"    binding:"required"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

func (r *AgentRequest) ContextSub() string {
	if v, ok := r.Context["sub"].(string); ok {
		return v
	}
	return ""
}

func (r *AgentRequest) ContextGroups() []string {
	v, ok := r.Context["groups"].([]any)
	if !ok {
		return []string{}
	}
	groups := make([]string, len(v))
	for i, g := range v {
		groups[i] = g.(string)
	}
	return groups
}


func (r *AgentRequest) IsValid() bool {
	return r.ContextSub() != "" && len(r.ContextGroups()) > 0
}