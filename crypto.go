package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type CryptoService struct{ c *httpClient }

func (s *CryptoService) List(ctx context.Context, start, end int) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto/list/%d/%d", start, end), nil)
}

func (s *CryptoService) Profile(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto/profile/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoService) Quotes(ctx context.Context, identifier string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto/quotes/%s", url.PathEscape(identifier)), nil)
}
