package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type httpClient struct {
	apiKey        string
	baseURL       string
	useAuthHeader bool
	maxRetries    int
	timeout       time.Duration
	client        *http.Client
}

func newHTTPClient(apiKey string, opts *ClientOptions) *httpClient {
	baseURL := "https://api.eulerpool.com/api/1"
	useAuth := false
	maxRetries := 2
	timeout := 30 * time.Second

	if opts != nil {
		if opts.BaseURL != "" {
			baseURL = strings.TrimRight(opts.BaseURL, "/")
		}
		if opts.UseAuthHeader {
			useAuth = true
		}
		if opts.MaxRetries > 0 {
			maxRetries = opts.MaxRetries
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
	}

	return &httpClient{
		apiKey:        apiKey,
		baseURL:       baseURL,
		useAuthHeader: useAuth,
		maxRetries:    maxRetries,
		timeout:       timeout,
		client:        &http.Client{Timeout: timeout},
	}
}

func (h *httpClient) get(ctx context.Context, path string, params map[string]string) (json.RawMessage, error) {
	return h.do(ctx, http.MethodGet, path, params, nil)
}

func (h *httpClient) post(ctx context.Context, path string, params map[string]string, body interface{}) (json.RawMessage, error) {
	return h.do(ctx, http.MethodPost, path, params, body)
}

func (h *httpClient) do(ctx context.Context, method, path string, params map[string]string, body interface{}) (json.RawMessage, error) {
	u, err := url.Parse(h.baseURL + path)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	if !h.useAuthHeader {
		q.Set("token", h.apiKey)
	}
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = strings.NewReader(string(b))
	}

	var lastErr error
	for attempt := 0; attempt <= h.maxRetries; attempt++ {
		if attempt > 0 {
			wait := time.Duration(1<<uint(attempt-1)) * time.Second
			if wait > 8*time.Second {
				wait = 8 * time.Second
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		if h.useAuthHeader {
			req.Header.Set("Authorization", "Bearer "+h.apiKey)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := h.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return json.RawMessage(respBody), nil
		}

		msg := parseErrorMessage(respBody, resp.Status)
		apiErr := newError(resp.StatusCode, msg)

		if resp.StatusCode == 429 {
			if rle, ok := apiErr.(*RateLimitError); ok {
				if ra := resp.Header.Get("Retry-After"); ra != "" {
					if v, err := strconv.Atoi(ra); err == nil {
						rle.RetryAfter = v
					}
				}
			}
		}

		if !isRetryable(resp.StatusCode) {
			return nil, apiErr
		}
		lastErr = apiErr
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("eulerpool: request failed after retries")
}

func parseErrorMessage(body []byte, fallback string) string {
	var parsed struct {
		Message string `json:"message"`
		Err     string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Message != "" {
			return parsed.Message
		}
		if parsed.Err != "" {
			return parsed.Err
		}
	}
	if len(body) > 0 {
		return string(body)
	}
	return fallback
}

func isRetryable(status int) bool {
	return status == 429 || status >= 500
}
