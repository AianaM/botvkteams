package client

import (
	"net/http"

	"github.com/google/uuid"
)

func IdentifierInterceptor() Interceptor {
	return func(next http.RoundTripper) http.RoundTripper {
		return &IdentifierTransport{transport: next}
	}
}

type IdentifierTransport struct {
	transport http.RoundTripper
}

func (s *IdentifierTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	reqID := uuid.NewString()
	req.Header.Set("X-Request-ID", reqID)

	return s.transport.RoundTrip(req)
}
