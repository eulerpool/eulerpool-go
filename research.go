package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type ResearchService struct{ c *httpClient }

func (s *ResearchService) Recommendations(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/research/recommendations/%s", url.PathEscape(ticker)), nil)
}

func (s *ResearchService) News(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/research/news/%s", url.PathEscape(ticker)), nil)
}

func (s *ResearchService) PressReleases(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/research/press-releases/%s", url.PathEscape(ticker)), nil)
}
