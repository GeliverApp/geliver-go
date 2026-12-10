package geliver

import (
	"context"
	"net/url"
)

// PriceListParams keeps decimal dimensions and weight in their original string form.
type PriceListParams struct {
	ParamType    string
	Length       string
	Width        string
	Height       string
	Weight       string
	DistanceUnit *string
	MassUnit     *string
}

// ListPrices queries price list for given parcel dimensions/weight.
func (c *Client) ListPrices(ctx context.Context, p PriceListParams) (map[string]any, error) {
	q := url.Values{}
	q.Set("paramType", p.ParamType)
	q.Set("length", p.Length)
	q.Set("width", p.Width)
	q.Set("height", p.Height)
	q.Set("weight", p.Weight)
	if p.DistanceUnit != nil {
		q.Set("distanceUnit", *p.DistanceUnit)
	}
	if p.MassUnit != nil {
		q.Set("massUnit", *p.MassUnit)
	}
	var out map[string]any
	if err := c.do(ctx, "GET", "/priceList", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
