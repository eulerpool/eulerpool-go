package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type EquityExtendedService struct{ c *httpClient }

func (s *EquityExtendedService) Aaqs(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/aaqs/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) OptionsChain(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/options-chain/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) TechnicalSignals(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/technical-signals/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) BasicFinancials(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/basic-financials/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) EbitdaEstimates(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/ebitda-estimates/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) SecFilings(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/sec-filings/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) EarningsCalendar(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/earnings-calendar/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) TechIndicators(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/tech-indicators/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) PriceTargetHistory(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/price-target-history/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) Peers(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/peers/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) ShortInterest(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/short-interest/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) ShortVolume(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/short-volume/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) IndexHistory(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/index-history/%s", url.PathEscape(symbol)), nil)
}

func (s *EquityExtendedService) MarketNews(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity-extended/market-news", nil)
}

func (s *EquityExtendedService) SymbolChanges(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity-extended/symbol-changes", nil)
}

func (s *EquityExtendedService) IsinChanges(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity-extended/isin-changes", nil)
}

func (s *EquityExtendedService) FinancialsReported(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/financials-reported/%s", url.PathEscape(isin)), nil)
}

func (s *EquityExtendedService) AggregateSignals(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity-extended/aggregate-signals/%s", url.PathEscape(isin)), nil)
}
