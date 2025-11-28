package client_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AianaM/botvkteams/internal/client"
)

// mockTransport позволяет контролировать поведение http.RoundTripper
type mockTransport struct {
	responses []*http.Response
	errors    []error
	callCount int
}

func (m *mockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if m.callCount >= len(m.responses) {
		return nil, errors.New("no more responses configured")
	}
	resp := m.responses[m.callCount]
	err := m.errors[m.callCount]
	m.callCount++
	return resp, err
}

func TestRetryTransport_RoundTrip(t *testing.T) {
	tests := []struct {
		name          string
		maxRetries    int
		mockResponses []*http.Response
		mockErrors    []error
		requestBody   string
		wantErr       bool
		wantCalls     int
		wantStatus    int
	}{
		{
			name:       "success on first attempt",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   1,
			wantStatus:  200,
		},
		{
			name:       "retry on 502 then success",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 502,
					Body:       io.NopCloser(strings.NewReader("Bad Gateway")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil, nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   2,
			wantStatus:  200,
		},
		{
			name:       "retry on 503 then success",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 503,
					Body:       io.NopCloser(strings.NewReader("Service Unavailable")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil, nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   2,
			wantStatus:  200,
		},
		{
			name:       "retry on 504 then success",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 504,
					Body:       io.NopCloser(strings.NewReader("Gateway Timeout")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil, nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   2,
			wantStatus:  200,
		},
		{
			name:       "retry on error with response then success",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors: []error{
				errors.New("network error"),
				nil,
			},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   2,
			wantStatus:  200,
		},
		{
			name:       "no retry on network error with nil response",
			maxRetries: 3,
			mockResponses: []*http.Response{
				nil, // Полный сбой сети
			},
			mockErrors: []error{
				errors.New("connection refused"),
			},
			requestBody: "test body",
			wantErr:     true,
			wantCalls:   1,
		},
		{
			name:       "all retries exhausted",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 503,
					Body:       io.NopCloser(strings.NewReader("Service Unavailable")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 503,
					Body:       io.NopCloser(strings.NewReader("Service Unavailable")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
				{
					StatusCode: 503,
					Body:       io.NopCloser(strings.NewReader("Service Unavailable")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil, nil, nil},
			requestBody: "test body",
			wantErr:     true,
			wantCalls:   3,
		},
		{
			name:       "no retry on 4xx error",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 404,
					Body:       io.NopCloser(strings.NewReader("Not Found")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   1,
			wantStatus:  404,
		},
		{
			name:       "no retry on 500 error",
			maxRetries: 3,
			mockResponses: []*http.Response{
				{
					StatusCode: 500,
					Body:       io.NopCloser(strings.NewReader("Internal Server Error")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil},
			requestBody: "test body",
			wantErr:     false,
			wantCalls:   1,
			wantStatus:  500,
		},
		{
			name:       "request without body",
			maxRetries: 2,
			mockResponses: []*http.Response{
				{
					StatusCode: 200,
					Body:       io.NopCloser(strings.NewReader("OK")),
					Request:    httptest.NewRequest("POST", "http://example.com", nil),
				},
			},
			mockErrors:  []error{nil},
			requestBody: "",
			wantErr:     false,
			wantCalls:   1,
			wantStatus:  200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockTransport{
				responses: tt.mockResponses,
				errors:    tt.mockErrors,
			}

			// Используем реальную DefaultShouldRetry функцию
			interceptor := client.RetryInterceptor(tt.maxRetries, client.DefaultShouldRetry, client.ImmediateRetry)
			transport := interceptor(mock)

			var reqBody io.Reader
			if tt.requestBody != "" {
				reqBody = strings.NewReader(tt.requestBody)
			}
			req := httptest.NewRequest("POST", "http://example.com/test", reqBody)

			got, gotErr := transport.RoundTrip(req)

			if (gotErr != nil) != tt.wantErr {
				t.Errorf("RoundTrip() error = %v, wantErr %v", gotErr, tt.wantErr)
				return
			}

			if mock.callCount != tt.wantCalls {
				t.Errorf("RoundTrip() made %d calls, want %d", mock.callCount, tt.wantCalls)
			}

			if !tt.wantErr && got != nil {
				if got.StatusCode != tt.wantStatus {
					t.Errorf("RoundTrip() status = %d, want %d", got.StatusCode, tt.wantStatus)
				}
				if got.Body != nil {
					got.Body.Close()
				}
			}
		})
	}
}

func TestDefaultShouldRetry(t *testing.T) {
	tests := []struct {
		name string
		err  error
		resp *http.Response
		want bool
	}{
		{
			name: "retry on 502",
			err:  nil,
			resp: &http.Response{
				StatusCode: 502,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: true,
		},
		{
			name: "retry on 503",
			err:  nil,
			resp: &http.Response{
				StatusCode: 503,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: true,
		},
		{
			name: "retry on 504",
			err:  nil,
			resp: &http.Response{
				StatusCode: 504,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: true,
		},
		{
			name: "no retry on 200",
			err:  nil,
			resp: &http.Response{
				StatusCode: 200,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: false,
		},
		{
			name: "no retry on 404",
			err:  nil,
			resp: &http.Response{
				StatusCode: 404,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: false,
		},
		{
			name: "no retry on 500",
			err:  nil,
			resp: &http.Response{
				StatusCode: 500,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: false,
		},
		{
			name: "retry on error with response",
			err:  errors.New("network error"),
			resp: &http.Response{
				StatusCode: 200,
				Request:    httptest.NewRequest("GET", "http://example.com", nil),
			},
			want: true,
		},
		{
			name: "no retry when response is nil",
			err:  errors.New("network error"),
			resp: nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.DefaultShouldRetry(tt.err, tt.resp)
			if got != tt.want {
				t.Errorf("DefaultShouldRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}
