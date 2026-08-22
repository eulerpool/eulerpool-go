package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type IceSwapService struct{ c *httpClient }

func (s *IceSwapService) Data(ctx context.Context, code string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/ice-swap/%s", url.PathEscape(code)), nil)
}
