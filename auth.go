package botvkteams

import (
	"net/http"

	"github.com/AianaM/botvkteams/internal/client"
)

// Интерсептор для добавления токена
func AuthTokenInterceptor(token string) client.Interceptor {
	return func(next http.RoundTripper) http.RoundTripper {
		return &authRoundTripper{next: next, token: token}
	}
}

type authRoundTripper struct {
	next  http.RoundTripper
	token string
}

func (s *authRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	query := req.URL.Query()
	query.Add("token", s.token)
	req.URL.RawQuery = query.Encode()

	return s.next.RoundTrip(req)
}
