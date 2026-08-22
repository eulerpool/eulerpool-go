package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type FairValueService struct{ c *httpClient }

func (s *FairValueService) ByIsin(ctx context.Context, isin string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/fair-value/by-isin/%s", url.PathEscape(isin)), nil)
}
