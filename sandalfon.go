package omnesight

import "context"

// SandalfonResource provides access to the Sandalfon decision engine API.
type SandalfonResource struct {
	client *Client
}

// Query submits a decision query to the Sandalfon engine.
func (s *SandalfonResource) Query(ctx context.Context, req *SandalfonQuery) (*SandalfonResult, error) {
	var result SandalfonResult
	if err := s.client.request(ctx, "POST", "/api/v1/sandalfon/query", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
