package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type MarketService struct{ c *httpClient }

// QuotesLatest returns the latest quotes. Pass ticker symbols to limit the
// response, e.g. QuotesLatest(ctx, "AAPL", "MSFT").
func (s *MarketService) QuotesLatest(ctx context.Context, stocks ...string) (json.RawMessage, error) {
	var params map[string]string
	if len(stocks) > 0 {
		params = map[string]string{"stocks": strings.Join(stocks, ",")}
	}
	return s.c.get(ctx, "/market/quotes/latest", params)
}

func (s *MarketService) QuotesIntraday(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/quotes/intraday/%s", url.PathEscape(isin)), nil)
}

func (s *MarketService) Options(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/options/%s", url.PathEscape(ticker)), nil)
}

func (s *MarketService) Analytics52Week(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/analytics/52week/%s", url.PathEscape(ticker)), nil)
}

func (s *MarketService) Indicators(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/market/indicators", nil)
}

func (s *MarketService) Fx(ctx context.Context, from, to string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/fx/%s/%s", url.PathEscape(from), url.PathEscape(to)), nil)
}

func (s *MarketService) QuotesExchanges(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/quotes/exchanges/%s", url.PathEscape(isin)), nil)
}

func (s *MarketService) AnalyticsFxReturns(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/analytics/fx-returns/%s", url.PathEscape(isin)), nil)
}

func (s *MarketService) TopMovers(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/market/top-movers", nil)
}

func (s *MarketService) MarketStatus(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/market/market-status", nil)
}

func (s *MarketService) QuotesBulk(ctx context.Context, isins []string) (json.RawMessage, error) {
	return s.c.post(ctx, "/market/quotes/bulk", nil, map[string][]string{"isins": isins})
}

func (s *MarketService) AnalyticsRisk(ctx context.Context, identifier string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/market/analytics/risk/%s", url.PathEscape(identifier)), nil)
}

func (s *MarketService) AnalyticsCorrelation(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, "/market/analytics/correlation", params)
}

func (s *MarketService) Holidays(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/market/holidays", nil)
}
