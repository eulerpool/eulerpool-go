package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type IndexService struct{ c *httpClient }

func (s *IndexService) Constituents(ctx context.Context, id string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/index/constituents/%s", url.PathEscape(id)), nil)
}
