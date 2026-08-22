package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type AaqService struct{ c *httpClient }

func (s *AaqService) ByIsin(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/aaqs/by-isin/%s", url.PathEscape(isin)), nil)
}
