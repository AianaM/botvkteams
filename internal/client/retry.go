package client

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

type BackoffStrategy func(attemptNumber int) time.Duration

func ExponentialBackoff(attempt int) time.Duration {
	return time.Duration(math.Pow(2, float64(attempt))) * time.Second
}

func ImmediateRetry(attempt int) time.Duration {
	return time.Duration(attempt) * time.Millisecond
}

type ShouldRetryStrategy func(err error, resp *http.Response) bool

func DefaultShouldRetry(err error, resp *http.Response) bool {
	if err != nil {
		return true
	}
	return resp.StatusCode >= 502 && resp.StatusCode <= 504
}

func RetryInterceptor(maxRetries int, shouldRetry ShouldRetryStrategy, backoff BackoffStrategy) Interceptor {
	return func(next http.RoundTripper) http.RoundTripper {
		return &RetryTransport{transport: next, maxRetries: maxRetries, shouldRetry: shouldRetry}
	}
}

type RetryTransport struct {
	transport   http.RoundTripper
	maxRetries  int
	shouldRetry func(err error, resp *http.Response) bool
}

func (s *RetryTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var bodyBytes []byte
	if r.Body != nil {
		bodyBytes, _ = io.ReadAll(r.Body)
		r.Body.Close()
	}
	var lastErr error
	for i := 0; i <= s.maxRetries; i++ {
		if bodyBytes != nil {
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		resp, err := s.transport.RoundTrip(r)

		if !s.shouldRetry(err, resp) {
			return resp, err
		}

		time.Sleep(time.Duration(math.Pow(2, float64(i))) * time.Second)

		if resp != nil && resp.Body != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		lastErr = err
	}
	return nil, fmt.Errorf("failed after %d retries, last error: %w", s.maxRetries, lastErr)
}
