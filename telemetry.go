package omnesight

import "context"

// TelemetryResource provides access to the telemetry ingestion and query API.
type TelemetryResource struct {
	client *Client
}

// IngestRequest wraps one or more telemetry events for ingestion.
type IngestRequest struct {
	Events []TelemetryEvent `json:"events"`
}

// IngestStream sends telemetry events to the ingestion pipeline.
func (t *TelemetryResource) IngestStream(ctx context.Context, events []TelemetryEvent) (*TelemetryIngestResponse, error) {
	body := IngestRequest{Events: events}
	var result TelemetryIngestResponse
	if err := t.client.request(ctx, "POST", "/api/v1/telemetry/ingest", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Query searches telemetry records matching the given criteria.
func (t *TelemetryResource) Query(ctx context.Context, q *TelemetryQuery) ([]TelemetryRecord, error) {
	var result []TelemetryRecord
	if err := t.client.request(ctx, "POST", "/api/v1/telemetry/query", q, &result); err != nil {
		return nil, err
	}
	return result, nil
}
