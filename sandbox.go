package omnesight

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SandboxEngine provides deterministic offline responses for all SDK methods.
type SandboxEngine struct {
	callCount int
}

// NewSandboxEngine creates a new sandbox engine.
func NewSandboxEngine() *SandboxEngine {
	return &SandboxEngine{}
}

// Handle routes a sandbox request and populates the result with deterministic data.
func (s *SandboxEngine) Handle(method, path string, body any, result any) error {
	s.callCount++

	var response any

	switch {
	// Hackmalim — run engine
	case method == "POST" && strings.HasSuffix(path, "/engines/run"):
		response = map[string]any{
			"engine_id":   "sandbox-engine-001",
			"status":      "completed",
			"result":      map[string]any{"prediction": []float64{4.0, 5.0, 6.0}, "confidence": 0.95, "model": "arima-v2-sandbox"},
			"executed_at": time.Now().UTC().Format(time.RFC3339),
			"duration_ms": 42.5,
		}

	// Hackmalim — list engines
	case method == "GET" && strings.HasSuffix(path, "/engines"):
		response = []map[string]any{
			{"engine_id": "sandbox-engine-001", "engine_type": "forecast", "status": "ready", "created_at": "2025-01-15T10:00:00Z"},
			{"engine_id": "sandbox-engine-002", "engine_type": "anomaly_detection", "status": "ready", "created_at": "2025-01-16T08:30:00Z"},
		}

	// Hackmalim — get engine
	case method == "GET" && strings.Contains(path, "/engines/"):
		response = map[string]any{
			"engine_id":   "sandbox-engine-001",
			"engine_type": "forecast",
			"status":      "ready",
			"created_at":  "2025-01-15T10:00:00Z",
		}

	// Sandalfon — query
	case method == "POST" && strings.HasSuffix(path, "/sandalfon/query"):
		response = map[string]any{
			"query_id":   "sandbox-query-001",
			"decision":   "approve",
			"confidence": 0.92,
			"reasoning":  "Sandbox deterministic decision — all parameters within acceptable thresholds.",
			"metadata":   map[string]any{"policy_version": "2.1.0", "rules_evaluated": 12},
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
		}

	// Telemetry — ingest
	case method == "POST" && strings.HasSuffix(path, "/telemetry/ingest"):
		accepted := 1
		if body != nil {
			if events, ok := extractEvents(body); ok {
				accepted = len(events)
			}
		}
		response = map[string]any{
			"accepted":  accepted,
			"rejected":  0,
			"stream_id": "sandbox-stream-001",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}

	// Telemetry — query
	case method == "POST" && strings.HasSuffix(path, "/telemetry/query"):
		response = []map[string]any{
			{
				"event_id":   "sandbox-evt-001",
				"event_type": "temperature_reading",
				"source":     "scada-sensor-01",
				"timestamp":  time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339),
				"payload":    map[string]any{"value": 72.5, "unit": "fahrenheit"},
			},
			{
				"event_id":   "sandbox-evt-002",
				"event_type": "pressure_reading",
				"source":     "scada-sensor-02",
				"timestamp":  time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339),
				"payload":    map[string]any{"value": 14.7, "unit": "psi"},
			},
		}

	// Reconciliation — scan discrepancies
	case method == "POST" && strings.HasSuffix(path, "/reconciliation/scan"):
		response = map[string]any{
			"discrepancies": []map[string]any{
				{
					"discrepancy_id": "sandbox-disc-001",
					"type":           "amount_mismatch",
					"source_amount":  10000.00,
					"target_amount":  9850.00,
					"difference":     150.00,
					"currency":       "XOF",
					"status":         "detected",
					"detected_at":    time.Now().UTC().Format(time.RFC3339),
				},
			},
		}

	// Reconciliation — status
	case method == "GET" && strings.Contains(path, "/reconciliation/"):
		response = map[string]any{
			"reconciliation_id": "sandbox-recon-001",
			"status":            "completed",
			"progress":          100,
			"discrepancy_count": 1,
			"started_at":        time.Now().Add(-10 * time.Minute).UTC().Format(time.RFC3339),
			"completed_at":      time.Now().UTC().Format(time.RFC3339),
		}

	// Actions — submit
	case method == "POST" && strings.HasSuffix(path, "/actions/submit"):
		response = map[string]any{
			"action_id":   "sandbox-action-001",
			"status":      "approved",
			"approved_by": "sandbox-governance",
			"executed_at": time.Now().UTC().Format(time.RFC3339),
		}

	// Actions — status
	case method == "GET" && strings.Contains(path, "/actions/"):
		response = map[string]any{
			"action_id":   "sandbox-action-001",
			"status":      "approved",
			"created_at":  time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339),
			"reviewed_at": time.Now().UTC().Format(time.RFC3339),
			"reviewed_by": "sandbox-governance",
		}

	default:
		return &NotFoundError{OmnesightError: OmnesightError{
			StatusCode: 404,
			Message:    fmt.Sprintf("sandbox: no handler for %s %s", method, path),
		}}
	}

	// Marshal and unmarshal to populate the result struct
	b, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("sandbox: marshal error: %w", err)
	}
	if result != nil {
		if err := json.Unmarshal(b, result); err != nil {
			return fmt.Errorf("sandbox: unmarshal error: %w", err)
		}
	}
	return nil
}

// extractEvents attempts to extract an events slice from the body.
func extractEvents(body any) ([]any, bool) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, false
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, false
	}
	if events, ok := m["events"]; ok {
		if arr, ok := events.([]any); ok {
			return arr, true
		}
	}
	return nil, false
}
