package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type InstitutionalService struct{ c *httpClient }

func (s *InstitutionalService) Profile(ctx context.Context, cik string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/institutional/profile/%s", url.PathEscape(cik)), nil)
}

func (s *InstitutionalService) Portfolio(ctx context.Context, cik string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/institutional/portfolio/%s", url.PathEscape(cik)), nil)
}
