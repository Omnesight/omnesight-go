package omnesight

import "time"

// ─── Engine Types ───────────────────────────────────────────────

// EngineRequest represents a request to run a scientific engine.
type EngineRequest struct {
	EngineType string         `json:"engine_type"`
	ModelID    string         `json:"model_id"`
	InputData  map[string]any `json:"input_data"`
	Parameters map[string]any `json:"parameters,omitempty"`
}

// EngineResult is the response from a scientific engine run.
type EngineResult struct {
	EngineID   string         `json:"engine_id"`
	Status     string         `json:"status"`
	Result     map[string]any `json:"result"`
	ExecutedAt time.Time      `json:"executed_at"`
	DurationMs float64        `json:"duration_ms"`
}

// EngineListItem represents a single engine in a listing.
type EngineListItem struct {
	EngineID   string `json:"engine_id"`
	EngineType string `json:"engine_type"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

// ─── Telemetry Types ────────────────────────────────────────────

// TelemetryEvent represents a single telemetry event.
type TelemetryEvent struct {
	EventType string         `json:"event_type"`
	Source    string         `json:"source"`
	Timestamp string         `json:"timestamp,omitempty"`
	Payload   map[string]any `json:"payload"`
	Tags      map[string]string `json:"tags,omitempty"`
}

// TelemetryIngestResponse is the response from ingesting telemetry events.
type TelemetryIngestResponse struct {
	Accepted  int    `json:"accepted"`
	Rejected  int    `json:"rejected"`
	StreamID  string `json:"stream_id"`
	Timestamp string `json:"timestamp"`
}

// TelemetryQuery represents a telemetry query request.
type TelemetryQuery struct {
	Source    string `json:"source"`
	EventType string `json:"event_type,omitempty"`
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// TelemetryRecord is a single record from a telemetry query.
type TelemetryRecord struct {
	EventID   string         `json:"event_id"`
	EventType string         `json:"event_type"`
	Source    string         `json:"source"`
	Timestamp string         `json:"timestamp"`
	Payload   map[string]any `json:"payload"`
}

// ─── Reconciliation Types ───────────────────────────────────────

// ReconciliationRequest represents a request to scan for discrepancies.
type ReconciliationRequest struct {
	SourceLedger string         `json:"source_ledger"`
	TargetLedger string         `json:"target_ledger"`
	DateRange    *DateRange     `json:"date_range,omitempty"`
	Filters      map[string]any `json:"filters,omitempty"`
}

// DateRange specifies a date range for reconciliation queries.
type DateRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Discrepancy represents a single reconciliation discrepancy.
type Discrepancy struct {
	DiscrepancyID string  `json:"discrepancy_id"`
	Type          string  `json:"type"`
	SourceAmount  float64 `json:"source_amount"`
	TargetAmount  float64 `json:"target_amount"`
	Difference    float64 `json:"difference"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	DetectedAt    string  `json:"detected_at"`
}

// ReconciliationStatus represents the status of a reconciliation job.
type ReconciliationStatus struct {
	ReconciliationID string `json:"reconciliation_id"`
	Status           string `json:"status"`
	Progress         int    `json:"progress"`
	DiscrepancyCount int    `json:"discrepancy_count"`
	StartedAt        string `json:"started_at"`
	CompletedAt      string `json:"completed_at,omitempty"`
}

// ─── Action Types ───────────────────────────────────────────────

// ActionRequest represents a request to submit an action for approval.
type ActionRequest struct {
	ActionType  string         `json:"action_type"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	RequesterID string         `json:"requester_id,omitempty"`
}

// ActionResult is the response from an action submission.
type ActionResult struct {
	ActionID   string `json:"action_id"`
	Status     string `json:"status"`
	ApprovedBy string `json:"approved_by"`
	ExecutedAt string `json:"executed_at"`
}

// ActionStatus represents the current status of an action.
type ActionStatus struct {
	ActionID   string `json:"action_id"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	ReviewedAt string `json:"reviewed_at,omitempty"`
	ReviewedBy string `json:"reviewed_by,omitempty"`
}

// ─── Sandalfon Types ────────────────────────────────────────────

// SandalfonQuery represents a query to the Sandalfon decision engine.
type SandalfonQuery struct {
	QueryType  string         `json:"query_type"`
	Context    map[string]any `json:"context"`
	Parameters map[string]any `json:"parameters,omitempty"`
}

// SandalfonResult is the response from a Sandalfon query.
type SandalfonResult struct {
	QueryID    string         `json:"query_id"`
	Decision   string         `json:"decision"`
	Confidence float64        `json:"confidence"`
	Reasoning  string         `json:"reasoning"`
	Metadata   map[string]any `json:"metadata"`
	Timestamp  string         `json:"timestamp"`
}

// ─── List / Pagination ─────────────────────────────────────────

// ListParams contains common pagination parameters.
type ListParams struct {
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Status string `json:"status,omitempty"`
}
