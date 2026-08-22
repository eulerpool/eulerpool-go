package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type MutualFundService struct{ c *httpClient }

func (s *MutualFundService) Profile(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/mutual-fund/profile/%s", url.PathEscape(isin)), nil)
}

func (s *MutualFundService) Holdings(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/mutual-fund/holdings/%s", url.PathEscape(symbol)), nil)
}

func (s *MutualFundService) Sectors(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/mutual-fund/sectors/%s", url.PathEscape(symbol)), nil)
}

func (s *MutualFundService) Countries(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/mutual-fund/countries/%s", url.PathEscape(symbol)), nil)
}
