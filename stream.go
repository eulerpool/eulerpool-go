package eulerpool

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Tick is a plant event from the streaming API (WebSocket JSON or SSE).
type Tick struct {
	Ev       string  `json:"ev"`
	Ticker   string  `json:"ticker,omitempty"`
	Price    float64 `json:"price,omitempty"`
	Size     float64 `json:"size,omitempty"`
	Bid      float64 `json:"bid,omitempty"`
	Ask      float64 `json:"ask,omitempty"`
	BidSize  float64 `json:"bs,omitempty"`
	AskSize  float64 `json:"as,omitempty"`
	Ts       int64   `json:"ts,omitempty"`
	Status   string  `json:"status,omitempty"`
	Open     float64 `json:"open,omitempty"`
	High     float64 `json:"high,omitempty"`
	Low      float64 `json:"low,omitempty"`
	Close    float64 `json:"close,omitempty"`
	Volume   float64 `json:"volume,omitempty"`
	Start    int64   `json:"start,omitempty"`
	End      int64   `json:"end,omitempty"`
	Type     string  `json:"type,omitempty"`
	Source   string  `json:"source,omitempty"`
	Message  string  `json:"message,omitempty"`
}

// StreamService consumes the Eulerpool tick plant via SSE
// (GET /market/stream). Prefer the WebSocket at wss://api.eulerpool.com/v1/subscribe
// from Python/JS when you need sub-millisecond fan-out.
type StreamService struct {
	h *httpClient
}

// Subscribe streams ticks until ctx is cancelled. Channels: T, Q, A, L2.
func (s *StreamService) Subscribe(ctx context.Context, tickers []string, channels []string) (<-chan Tick, <-chan error) {
	out := make(chan Tick, 64)
	errs := make(chan error, 1)
	go func() {
		defer close(out)
		defer close(errs)
		if len(channels) == 0 {
			channels = []string{"T", "Q"}
		}
		q := url.Values{}
		q.Set("tickers", strings.Join(tickers, ","))
		q.Set("channels", strings.Join(channels, ","))
		if !s.h.useAuthHeader {
			q.Set("token", s.h.apiKey)
		}
		u := s.h.baseURL + "/market/stream?" + q.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			errs <- err
			return
		}
		req.Header.Set("Accept", "text/event-stream")
		req.Header.Set("Authorization", "Bearer "+s.h.apiKey)
		cli := s.h.client
		if cli.Timeout > 0 {
			c2 := *cli
			c2.Timeout = 0
			cli = &c2
		}
		res, err := cli.Do(req)
		if err != nil {
			errs <- err
			return
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			errs <- fmt.Errorf("stream: unexpected status %d", res.StatusCode)
			return
		}
		sc := bufio.NewScanner(res.Body)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			var t Tick
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &t); err != nil {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case out <- t:
			}
		}
		if err := sc.Err(); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()
	return out, errs
}
