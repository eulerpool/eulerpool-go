package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type SentimentService struct{ c *httpClient }

func (s *SentimentService) InsiderSentiment(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/insider-sentiment/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) NewsSentiment(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/news-sentiment/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) SocialSentiment(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/social-sentiment/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) PriceMetrics(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/price-metrics/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) FundOwnership(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/fund-ownership/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) InstitutionalOwnership(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/sentiment/institutional-ownership/%s", url.PathEscape(isin)), nil)
}

func (s *SentimentService) SectorMetrics(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/sentiment/sector-metrics", nil)
}
