package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type ScreenerService struct{ c *httpClient }

func (s *ScreenerService) Screen(ctx context.Context, body interface{}) (json.RawMessage, error) {
	return s.c.post(ctx, "/screener/screen", nil, body)
}

func (s *ScreenerService) Universe(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/screener/universe", nil)
}

func (s *ScreenerService) Search(ctx context.Context, query string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/screener/search/%s", url.PathEscape(query)), nil)
}

func (s *ScreenerService) Metadata(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/screener/metadata", nil)
}
