package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type IdentifiersService struct{ c *httpClient }

// Lookup returns the Eulerpool IDs for up to 100 codes of any kind,
// e.g. Lookup(ctx, "AAPL", "US30303M1027").
func (s *IdentifiersService) Lookup(ctx context.Context, ids ...string) (json.RawMessage, error) {
	return s.c.get(ctx, "/identifiers", map[string]string{"ids": strings.Join(ids, ",")})
}

// Get returns one Eulerpool ID with everything that belongs to it. id takes an
// Eulerpool ID, ticker, ISIN, LEI, FIGI, CIK, CUSIP, SEDOL, or WKN.
func (s *IdentifiersService) Get(ctx context.Context, id string, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/identifiers/%s", url.PathEscape(id)), params)
}

func (s *IdentifiersService) History(ctx context.Context, id string, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/identifiers/%s/history", url.PathEscape(id)), params)
}

func (s *IdentifiersService) Events(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, "/identifiers/events", params)
}

func (s *IdentifiersService) Changes(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, "/identifiers/changes", params)
}

func (s *IdentifiersService) Metrics(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/identifiers/metrics", nil)
}

// Files lists the registry files with their addresses.
func (s *IdentifiersService) Files(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/identifiers/files", nil)
}
