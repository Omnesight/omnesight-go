package omnesight

import "context"

// HackmalimResource provides access to the Hackmalim scientific engine API.
type HackmalimResource struct {
	client *Client
}

// RunEngine submits a computation to a scientific engine and returns the result.
func (h *HackmalimResource) RunEngine(ctx context.Context, req *EngineRequest) (*EngineResult, error) {
	var result EngineResult
	if err := h.client.request(ctx, "POST", "/api/v1/engines/run", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListEngines returns a list of available engines.
func (h *HackmalimResource) ListEngines(ctx context.Context, params *ListParams) ([]EngineListItem, error) {
	var result []EngineListItem
	if err := h.client.request(ctx, "GET", "/api/v1/engines", params, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetEngine retrieves details about a specific engine.
func (h *HackmalimResource) GetEngine(ctx context.Context, engineID string) (*EngineListItem, error) {
	var result EngineListItem
	if err := h.client.request(ctx, "GET", "/api/v1/engines/"+engineID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
