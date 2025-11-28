package client

import (
	"net/http"
)

func HostUrlInterceptor(host, path, scheme string) Interceptor {
	return func(next http.RoundTripper) http.RoundTripper {
		return &HostUrlTransport{
			transport: next,
			Host:      host,
			Path:      path,
			Scheme:    scheme,
		}
	}
}

type HostUrlTransport struct {
	transport http.RoundTripper
	Host      string
	Path      string
	Scheme    string
}

func (s *HostUrlTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Host = s.Host
	req.URL.Path = s.Path + req.URL.Path
	req.URL.Scheme = s.Scheme

	return s.transport.RoundTrip(req)
}
