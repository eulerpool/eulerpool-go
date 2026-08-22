package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type EarningCallsService struct{ c *httpClient }

func (s *EarningCallsService) List(ctx context.Context, ticker string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/earning-calls/list/%s", url.PathEscape(ticker)), nil)
}

func (s *EarningCallsService) Transcript(ctx context.Context, id string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/earning-calls/transcript/%s", url.PathEscape(id)), nil)
}
