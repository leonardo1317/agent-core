package contracts

type AgentResponse struct {
	RequestID string         `json:"request_id" example:"req-550e8400-e29b-41d4-a716-446655440000"`
	SessionID string         `json:"session_id" example:"sess-550e8400-e29b-41d4-a716-446655440000"`
	Response  string         `json:"response"   example:"Here is the summary of the customer activity..."`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

type AgentResponseMetadata struct {
	ToolsUsed  []string `json:"tools_used"  example:"get_customer_data"`
	Iterations int      `json:"iterations"  example:"2"`
}