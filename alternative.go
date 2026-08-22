package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type AlternativeService struct{ c *httpClient }

func (s *AlternativeService) SuperinvestorsList(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/superinvestors/list", nil)
}

func (s *AlternativeService) SuperinvestorsHoldings(ctx context.Context, slug string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/alternative/superinvestors/holdings/%s", url.PathEscape(slug)), nil)
}

func (s *AlternativeService) SuperinvestorsTopHoldings(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/superinvestors/top-holdings", nil)
}

func (s *AlternativeService) SuperinvestorsRecentActivity(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/superinvestors/recent-activity", nil)
}

func (s *AlternativeService) CongressTrading(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/congress-trading", nil)
}

func (s *AlternativeService) InvestmentThemes(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/investment-themes", nil)
}

func (s *AlternativeService) FearAndGreed(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/alternative/fear-and-greed", nil)
}

func (s *AlternativeService) Cot(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/alternative/cot/%s", url.PathEscape(symbol)), nil)
}

func (s *AlternativeService) GoogleTrends(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/alternative/google-trends/%s", url.PathEscape(ticker)), nil)
}

func (s *AlternativeService) WikipediaPageviews(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/alternative/wikipedia-pageviews/%s", url.PathEscape(ticker)), nil)
}
