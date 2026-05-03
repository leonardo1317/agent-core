package contracts

type AgentRequest struct {
	SessionID string         `json:"session_id" binding:"required" example:"sess-550e8400-e29b-41d4-a716-446655440000"`
	Message   string         `json:"message"    binding:"required,min=1,max=2000" example:"Get customer data and summarize their activity"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
