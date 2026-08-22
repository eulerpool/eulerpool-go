package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type CommodityService struct{ c *httpClient }

func (s *CommodityService) Profile(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/commodity/profile/%s", url.PathEscape(ticker)), nil)
}

func (s *CommodityService) Quotes(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/commodity/quotes/%s", url.PathEscape(ticker)), nil)
}

func (s *CommodityService) List(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/commodity/list", nil)
}
