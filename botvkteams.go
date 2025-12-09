package botvkteams

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

type SomeClient interface {
	Do(request *http.Request, bodyInterface interface{}) (resp *http.Response, err error)
	NewRequest(ctx context.Context, httpMethod string, url string, body io.Reader) (*http.Request, error)
}

type Config struct {
	Client SomeClient
}

func New(someClient SomeClient) *Config {
	return &Config{Client: someClient}
}

type BaseResponseChecker interface {
	responseStatusOk() error
}

type BaseResponse struct {
	Ok          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
}

func (b *BaseResponse) responseStatusOk() error {
	if b.Ok {
		return nil
	}
	if b.Description != "" {
		return fmt.Errorf("response status is NotOK: %s", b.Description)
	}
	return fmt.Errorf("response status is NotOK")
}

func (b *Config) Do(request *http.Request, response BaseResponseChecker) (resp *http.Response, err error) {
	resp, err = b.Client.Do(request, response)
	if err != nil {
		return resp, err
	}
	responseStatusErr := response.responseStatusOk()

	return resp, responseStatusErr
}
