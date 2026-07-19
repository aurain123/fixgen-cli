package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxSchemaBytes = 1 << 20

// Schema downloads a schema document, rejecting slow or failed responses.
func Schema(ctx context.Context, url string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch schema: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch schema: unexpected status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSchemaBytes))
	if err != nil {
		return nil, fmt.Errorf("read schema: %w", err)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("fetch schema: empty response body")
	}
	return body, nil
}
