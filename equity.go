package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type EquityService struct{ c *httpClient }

func (s *EquityService) Profile(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/profile/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Quotes(ctx context.Context, identifier string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/quotes/%s", url.PathEscape(identifier)), nil)
}

func (s *EquityService) BalanceSheet(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/balancesheet/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) IncomeStatement(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/incomestatement/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) CashFlowStatement(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/cashflowstatement/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Ownership(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/ownership/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Executives(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/executives/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Peers(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/peers/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) SupplyChain(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/supply-chain/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Segments(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/segments/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Estimates(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/estimates/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Splits(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/splits/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Dividends(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/dividends/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) DividendsByFy(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/dividends-by-fy/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) InsiderTrades(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/insider-trades/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) EsgRating(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/esg-rating/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) ShortVolume(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/short-volume/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) ShortInterestPositions(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/short-interest-positions/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Regions(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/regions/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) CountryInsiderTrades(ctx context.Context, country string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/country-insider-trades/%s", url.PathEscape(country)), nil)
}

func (s *EquityService) Swot(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/swot/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Discover(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity/discover", nil)
}

func (s *EquityService) Metrics(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/metrics/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Upgrades(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/upgrades/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Overview(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/overview/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) IncomeStatementQuarterly(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/income-statement-quarterly/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) CashFlowStatementQuarterly(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/cashflow-statement-quarterly/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) FundamentalsQuarterly(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/fundamentals-quarterly/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Aaqs(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/aaqs/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) SharesOutstanding(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/shares-outstanding/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) MarketCap(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/market-cap/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Candles(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/candles/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) InsiderTradesDerivatives(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/insider-trades-derivatives/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) InsiderTradesEu(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/insider-trades-eu/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) ValuationHistory(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/valuation-history/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Returns(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/returns/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Growth(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/growth/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Margins(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/margins/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) DividendQuality(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/dividend-quality/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Kpi(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/kpi/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) Coverage(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/equity/coverage/%s", url.PathEscape(isin)), nil)
}

func (s *EquityService) List(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity/list", nil)
}

func (s *EquityService) Search(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/equity/search", nil)
}
