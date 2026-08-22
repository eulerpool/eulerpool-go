package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type CalendarService struct{ c *httpClient }

func (s *CalendarService) Ipo(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/calendar/ipo", nil)
}

func (s *CalendarService) Dividends(ctx context.Context, year string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/calendar/dividends/%s", url.PathEscape(year)), nil)
}

func (s *CalendarService) Earnings(ctx context.Context, date string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/calendar/earnings/%s", url.PathEscape(date)), nil)
}

func (s *CalendarService) EarningsBySymbol(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/calendar/earnings-by-symbol/%s", url.PathEscape(symbol)), nil)
}

func (s *CalendarService) EarningsSurprises(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/calendar/earnings-surprises/%s", url.PathEscape(symbol)), nil)
}
