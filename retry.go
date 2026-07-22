package bayarcash

import (
	"context"
	"time"
)

// Retry calls fn repeatedly until it returns a non-nil result or the timeout
// elapses, sleeping for the given interval between attempts. It mirrors the PHP
// SDK's retry() helper and returns a *TimeoutError on timeout. The provided
// context aborts the wait.
func (c *Client) Retry(ctx context.Context, timeout time.Duration, fn func() (any, error), sleep time.Duration) (any, error) {
	start := time.Now()

	for {
		output, err := fn()
		if err != nil {
			return nil, err
		}
		if output != nil {
			return output, nil
		}

		if time.Since(start) < timeout {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleep):
			}
			continue
		}

		return nil, &TimeoutError{Output: []any{}}
	}
}
