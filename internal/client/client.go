package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func New(timeout time.Duration, interceptors []Interceptor) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: NewInterceptorChain(interceptors),
		},
	}
}

func (c *Client) NewRequest(ctx context.Context, httpMethod, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, httpMethod, url, body)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return req, err
	}

	req.Header.Add("Content-Type", "application/json")

	return req, nil
}

func (c *Client) Do(request *http.Request, bodyInterface interface{}) (resp *http.Response, err error) {
	resp, err = c.httpClient.Do(request)
	if err != nil {
		return resp, fmt.Errorf("error making request to %s: %w", request.URL.Path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return resp, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	if bodyInterface != nil {
		decoder := json.NewDecoder(resp.Body)
		if err = decoder.Decode(bodyInterface); err != nil {
			return resp, fmt.Errorf("error decoding response body: %w", err)
		}
	}

	return resp, nil
}
