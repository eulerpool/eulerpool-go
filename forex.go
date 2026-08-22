package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type ForexService struct{ c *httpClient }

func (s *ForexService) List(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/forex/list", nil)
}

func (s *ForexService) Rates(ctx context.Context, baseCurrency string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/forex/rates/%s", url.PathEscape(baseCurrency)), nil)
}
