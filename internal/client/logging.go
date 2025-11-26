package client

import (
	"log"
	"net/http"
)

// Интерсептор для логирования
func LoggingInterceptor() Interceptor {
	return func(next http.RoundTripper) http.RoundTripper {
		return &LoggingTransport{transport: next}
	}
}

type LoggingTransport struct {
	transport http.RoundTripper
}

func (s *LoggingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	request := "request: " + r.Method + " " + r.URL.String()
	log.Println("start: ", request)

	resp, err := s.transport.RoundTrip(r)
	if err != nil {
		log.Println("error:", err.Error())
		return resp, err
	}
	log.Println("response:", resp.Status, request)
	return resp, err
}
