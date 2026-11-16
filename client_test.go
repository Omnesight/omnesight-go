package omnesight

import (
	"context"
	"testing"
)

func TestNewClientDefaults(t *testing.T) {
	client := NewClient("test-key")
	if client.apiKey != "test-key" {
		t.Fatalf("expected apiKey 'test-key', got '%s'", client.apiKey)
	}
	if client.baseURL != DefaultBaseURL {
		t.Fatalf("expected baseURL '%s', got '%s'", DefaultBaseURL, client.baseURL)
	}
	if client.sandbox {
		t.Fatal("expected sandbox to be false by default")
	}
}

func TestNewClientSandboxMode(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	if !client.sandbox {
		t.Fatal("expected sandbox to be true")
	}
	if client.baseURL != SandboxBaseURL {
		t.Fatalf("expected baseURL '%s', got '%s'", SandboxBaseURL, client.baseURL)
	}
	if client.sandboxEng == nil {
		t.Fatal("expected sandboxEng to be initialized")
	}
}

func TestIsSandbox(t *testing.T) {
	prod := NewClient("key")
	if prod.IsSandbox() {
		t.Fatal("expected IsSandbox false for production client")
	}
	sb := NewClient("key", WithSandbox(true))
	if !sb.IsSandbox() {
		t.Fatal("expected IsSandbox true for sandbox client")
	}
}

func TestSandboxHackmalimRunEngine(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	result, err := client.Hackmalim.RunEngine(ctx, &EngineRequest{
		EngineType: "forecast",
		ModelID:    "arima-v2",
		InputData:  map[string]any{"series": []float64{1, 2, 3}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.EngineID != "sandbox-engine-001" {
		t.Fatalf("expected engine_id 'sandbox-engine-001', got '%s'", result.EngineID)
	}
	if result.Status != "completed" {
		t.Fatalf("expected status 'completed', got '%s'", result.Status)
	}
}

func TestSandboxHackmalimListEngines(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	engines, err := client.Hackmalim.ListEngines(ctx, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(engines) != 2 {
		t.Fatalf("expected 2 engines, got %d", len(engines))
	}
}

func TestSandboxSandalfonQuery(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	result, err := client.Sandalfon.Query(ctx, &SandalfonQuery{
		QueryType: "risk_assessment",
		Context:   map[string]any{"transaction_amount": 50000},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Decision != "approve" {
		t.Fatalf("expected decision 'approve', got '%s'", result.Decision)
	}
	if result.Confidence != 0.92 {
		t.Fatalf("expected confidence 0.92, got %f", result.Confidence)
	}
}

func TestSandboxTelemetryIngest(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	events := []TelemetryEvent{
		{EventType: "temperature", Source: "sensor-01", Payload: map[string]any{"value": 72.5}},
		{EventType: "pressure", Source: "sensor-02", Payload: map[string]any{"value": 14.7}},
	}

	resp, err := client.Telemetry.IngestStream(ctx, events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Accepted != 2 {
		t.Fatalf("expected 2 accepted, got %d", resp.Accepted)
	}
	if resp.Rejected != 0 {
		t.Fatalf("expected 0 rejected, got %d", resp.Rejected)
	}
}

func TestSandboxTelemetryQuery(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	records, err := client.Telemetry.Query(ctx, &TelemetryQuery{
		Source: "scada-sensor-01",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
}

func TestSandboxReconciliationScan(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	discrepancies, err := client.Reconciliation.ScanDiscrepancies(ctx, &ReconciliationRequest{
		SourceLedger: "sap-gl",
		TargetLedger: "t24-core",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(discrepancies) != 1 {
		t.Fatalf("expected 1 discrepancy, got %d", len(discrepancies))
	}
	if discrepancies[0].Difference != 150.0 {
		t.Fatalf("expected difference 150.0, got %f", discrepancies[0].Difference)
	}
	if discrepancies[0].Currency != "XOF" {
		t.Fatalf("expected currency 'XOF', got '%s'", discrepancies[0].Currency)
	}
}

func TestSandboxReconciliationStatus(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	status, err := client.Reconciliation.GetStatus(ctx, "sandbox-recon-001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Status != "completed" {
		t.Fatalf("expected status 'completed', got '%s'", status.Status)
	}
	if status.Progress != 100 {
		t.Fatalf("expected progress 100, got %d", status.Progress)
	}
}

func TestSandboxActionsSubmit(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	result, err := client.Actions.Submit(ctx, &ActionRequest{
		ActionType:  "ledger_adjustment",
		Description: "Correct discrepancy in T24 GL",
		Parameters:  map[string]any{"amount": 150.0, "currency": "XOF"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "approved" {
		t.Fatalf("expected status 'approved', got '%s'", result.Status)
	}
	if result.ApprovedBy != "sandbox-governance" {
		t.Fatalf("expected approved_by 'sandbox-governance', got '%s'", result.ApprovedBy)
	}
}

func TestSandboxActionsGetStatus(t *testing.T) {
	client := NewClient("sandbox", WithSandbox(true))
	ctx := context.Background()

	status, err := client.Actions.GetStatus(ctx, "sandbox-action-001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.ActionID != "sandbox-action-001" {
		t.Fatalf("expected action_id 'sandbox-action-001', got '%s'", status.ActionID)
	}
	if status.Status != "approved" {
		t.Fatalf("expected status 'approved', got '%s'", status.Status)
	}
}

func TestErrorTypes(t *testing.T) {
	err := newAPIError(401, "invalid api key", "req-123")
	if _, ok := err.(*AuthenticationError); !ok {
		t.Fatalf("expected AuthenticationError, got %T", err)
	}

	err = newAPIError(403, "policy blocked", "")
	if _, ok := err.(*PolicyViolationError); !ok {
		t.Fatalf("expected PolicyViolationError, got %T", err)
	}

	err = newAPIError(404, "not found", "")
	if _, ok := err.(*NotFoundError); !ok {
		t.Fatalf("expected NotFoundError, got %T", err)
	}

	err = newAPIError(429, "rate limited", "")
	if _, ok := err.(*RateLimitError); !ok {
		t.Fatalf("expected RateLimitError, got %T", err)
	}

	err = newAPIError(500, "server error", "")
	if _, ok := err.(*ServerError); !ok {
		t.Fatalf("expected ServerError, got %T", err)
	}
}

func TestWithBaseURL(t *testing.T) {
	client := NewClient("key", WithBaseURL("https://custom.api.com"))
	if client.baseURL != "https://custom.api.com" {
		t.Fatalf("expected custom base URL, got '%s'", client.baseURL)
	}
}

func TestSandboxOverridesBaseURL(t *testing.T) {
	client := NewClient("key", WithBaseURL("https://custom.api.com"), WithSandbox(true))
	if client.baseURL != SandboxBaseURL {
		t.Fatalf("expected sandbox URL to override custom URL, got '%s'", client.baseURL)
	}
}
