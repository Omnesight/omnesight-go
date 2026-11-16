package omnesight

import "context"

// ReconciliationResource provides access to the cross-ledger reconciliation API.
type ReconciliationResource struct {
	client *Client
}

// ScanDiscrepancies runs a reconciliation scan between two ledgers.
func (r *ReconciliationResource) ScanDiscrepancies(ctx context.Context, req *ReconciliationRequest) ([]Discrepancy, error) {
	var raw struct {
		Discrepancies []Discrepancy `json:"discrepancies"`
	}
	if err := r.client.request(ctx, "POST", "/api/v1/reconciliation/scan", req, &raw); err != nil {
		return nil, err
	}
	return raw.Discrepancies, nil
}

// GetStatus retrieves the status of a reconciliation job.
func (r *ReconciliationResource) GetStatus(ctx context.Context, reconciliationID string) (*ReconciliationStatus, error) {
	var result ReconciliationStatus
	if err := r.client.request(ctx, "GET", "/api/v1/reconciliation/"+reconciliationID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
