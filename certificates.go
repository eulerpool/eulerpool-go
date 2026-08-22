package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type CertificatesService struct{ c *httpClient }

func (s *CertificatesService) Profile(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/certificates/profile/%s", url.PathEscape(isin)), nil)
}

func (s *CertificatesService) List(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/certificates/list", nil)
}

func (s *CertificatesService) Quotes(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/certificates/quotes/%s", url.PathEscape(isin)), nil)
}
