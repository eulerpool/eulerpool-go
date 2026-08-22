package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type MacroService struct{ c *httpClient }

func (s *MacroService) Countries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/countries", nil)
}

func (s *MacroService) Country(ctx context.Context, country string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/country/%s", url.PathEscape(country)), nil)
}

func (s *MacroService) Indicator(ctx context.Context, country, slug string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/indicator/%s/%s", url.PathEscape(country), url.PathEscape(slug)), nil)
}

func (s *MacroService) FredSeries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/fred/series", nil)
}

func (s *MacroService) FredObservations(ctx context.Context, seriesID string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/fred/observations/%s", url.PathEscape(seriesID)), nil)
}

func (s *MacroService) EcbSeries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/ecb/series", nil)
}

func (s *MacroService) EcbObservations(ctx context.Context, seriesKey string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/ecb/observations/%s", url.PathEscape(seriesKey)), nil)
}

func (s *MacroService) ImfSeries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/imf/series", nil)
}

func (s *MacroService) ImfObservations(ctx context.Context, seriesID string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/imf/observations/%s", url.PathEscape(seriesID)), nil)
}

func (s *MacroService) WorldbankSeries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/worldbank/series", nil)
}

func (s *MacroService) WorldbankObservations(ctx context.Context, seriesID string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/worldbank/observations/%s", url.PathEscape(seriesID)), nil)
}

func (s *MacroService) EurostatSeries(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/eurostat/series", nil)
}

func (s *MacroService) EurostatObservations(ctx context.Context, seriesID string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/macro/eurostat/observations/%s", url.PathEscape(seriesID)), nil)
}

func (s *MacroService) Search(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/search", params)
}

func (s *MacroService) LatestFred(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/latest/fred", nil)
}

func (s *MacroService) LatestEcb(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/latest/ecb", nil)
}

func (s *MacroService) CalendarProperties(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/calendar/properties", nil)
}

func (s *MacroService) Calendar(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/calendar", nil)
}

func (s *MacroService) CountryRisk(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/macro/country-risk", nil)
}
