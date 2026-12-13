package geliver

import "context"

// GetCurrentOrganization returns the organization and default sender address IDs for this API token.
func (c *Client) GetCurrentOrganization(ctx context.Context) (*CurrentOrganization, error) {
	var out CurrentOrganization
	if err := c.do(ctx, "GET", "/organizations/me", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBalance returns the organization balance as a typed structure.
func (c *Client) GetBalance(ctx context.Context, organizationID string) (*OrganizationBalance, error) {
	var out OrganizationBalance
	if err := c.doRequest(ctx, "GET", "/organizations/"+organizationID+"/balance", nil, nil, &out.Data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
