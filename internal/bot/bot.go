package bot

import (
	"fmt"
	"net/http"

	"github.com/AianaM/botvkteams/internal/client"
)

type BotConfig struct {
	Client  *client.Client
	HostURL string
	Token   string
}

func New(client *client.Client, hostURL string, token string) *BotConfig {
	return &BotConfig{
		Client:  client,
		HostURL: hostURL,
		Token:   token,
	}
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

func (b *BotConfig) Do(request *http.Request, response BaseResponseChecker) (resp *http.Response, err error) {
	resp, err = b.Client.Do(request, response)
	if err != nil {
		return resp, err
	}
	responseStatusErr := response.responseStatusOk()

	return resp, responseStatusErr
}
