package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type TrendsService struct{ c *httpClient }

func (s *TrendsService) TickerTrends(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/trends/ticker-trends/%s", url.PathEscape(symbol)), nil)
}
