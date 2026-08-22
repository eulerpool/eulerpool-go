package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type EtfService struct{ c *httpClient }

func (s *EtfService) Profile(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/profile/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) Holdings(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/holdings/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) Sectors(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/sectors/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) Countries(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/countries/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) Quotes(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/quotes/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) Description(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/description/%s", url.PathEscape(isin)), nil)
}

func (s *EtfService) List(ctx context.Context, start, end int) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/etf/list/%d/%d", start, end), nil)
}
