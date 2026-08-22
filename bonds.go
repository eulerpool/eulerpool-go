package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type BondsService struct{ c *httpClient }

func (s *BondsService) Profile(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/bonds/profile/%s", url.PathEscape(isin)), nil)
}

func (s *BondsService) Prices(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/bonds/prices/%s", url.PathEscape(isin)), nil)
}

func (s *BondsService) YieldCurve(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/bonds/yield-curve", nil)
}

func (s *BondsService) List(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/bonds/list", nil)
}

func (s *BondsService) Ticks(ctx context.Context, identifier string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/bonds/ticks/%s", url.PathEscape(identifier)), nil)
}
