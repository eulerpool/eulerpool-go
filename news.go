package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type NewsService struct{ c *httpClient }

func (s *NewsService) Feed(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	return s.c.get(ctx, "/eulerpool-news/feed.xml", params)
}

func (s *NewsService) List(ctx context.Context, start, end int) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/eulerpool-news/news/%d/%d", start, end), nil)
}

func (s *NewsService) ByName(ctx context.Context, name string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/eulerpool-news/by-name/%s", url.PathEscape(name)), nil)
}

func (s *NewsService) ByIsin(ctx context.Context, identifier string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/eulerpool-news/by-isin/%s", url.PathEscape(identifier)), nil)
}
