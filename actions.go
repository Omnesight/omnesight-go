package omnesight

import "context"

// ActionsResource provides access to the Supervised Action Protocol (SAP) API.
type ActionsResource struct {
	client *Client
}

// Submit sends an action for governance review and approval.
func (a *ActionsResource) Submit(ctx context.Context, req *ActionRequest) (*ActionResult, error) {
	var result ActionResult
	if err := a.client.request(ctx, "POST", "/api/v1/actions/submit", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetStatus retrieves the current status of an action.
func (a *ActionsResource) GetStatus(ctx context.Context, actionID string) (*ActionStatus, error) {
	var result ActionStatus
	if err := a.client.request(ctx, "GET", "/api/v1/actions/"+actionID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
