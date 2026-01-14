package traefik_blocker_plugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBlocker_ServeHTTP_OR_Logic(t *testing.T) {
	tests := []struct {
		name           string
		config         *Config
		requestHost    string
		requestPath    string
		requestMethod  string
		expectedStatus int
		shouldBlock    bool
	}{
		{
			name: "Block by hostname regex",
			config: &Config{
				Rules: []Rule{
					{Host: "^admin\\."},
				},
				LogicOperator: "OR",
			},
			requestHost:    "admin.example.com",
			requestPath:    "/anything",
			requestMethod:  "GET",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Block by hostname and path combined",
			config: &Config{
				Rules: []Rule{
					{Host: "\\.internal\\.", Path: "^/api/"},
				},
				LogicOperator: "OR",
			},
			requestHost:    "app.internal.company.com",
			requestPath:    "/api/data",
			requestMethod:  "GET",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Don't block - host matches but path doesn't",
			config: &Config{
				Rules: []Rule{
					{Host: "^admin\\.", Path: "^/secret"},
				},
				LogicOperator: "OR",
			},
			requestHost:    "admin.example.com",
			requestPath:    "/public",
			requestMethod:  "GET",
			expectedStatus: http.StatusOK,
			shouldBlock:    false,
		},
		{
			name: "Block by path regex - exact match",
			config: &Config{
				Rules: []Rule{
					{Path: "^/admin$"},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/admin",
			requestMethod:  "GET",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Block by path regex - prefix match",
			config: &Config{
				Rules: []Rule{
					{Path: "^/api/"},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/api/users",
			requestMethod:  "GET",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Block by method",
			config: &Config{
				Rules: []Rule{
					{Methods: []string{"DELETE", "PUT"}},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/anything",
			requestMethod:  "DELETE",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Block by host, path AND method combined",
			config: &Config{
				Rules: []Rule{
					{Host: "^admin\\.", Path: "^/api", Methods: []string{"POST"}},
				},
				LogicOperator: "OR",
			},
			requestHost:    "admin.example.com",
			requestPath:    "/api/users",
			requestMethod:  "POST",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Don't block - path matches but method doesn't",
			config: &Config{
				Rules: []Rule{
					{Path: "^/admin", Methods: []string{"POST"}},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/admin/users",
			requestMethod:  "GET",
			expectedStatus: http.StatusOK,
			shouldBlock:    false,
		},
		{
			name: "Block with custom status code",
			config: &Config{
				Rules: []Rule{
					{Path: "^/secret", StatusCode: http.StatusNotFound},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/secret",
			requestMethod:  "GET",
			expectedStatus: http.StatusNotFound,
			shouldBlock:    true,
		},
		{
			name: "Multiple rules - block if ANY matches (OR)",
			config: &Config{
				Rules: []Rule{
					{Path: "^/admin"},
					{Methods: []string{"DELETE"}},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/public",
			requestMethod:  "DELETE",
			expectedStatus: http.StatusForbidden,
			shouldBlock:    true,
		},
		{
			name: "Don't block - no rules match",
			config: &Config{
				Rules: []Rule{
					{Path: "^/admin"},
				},
				LogicOperator: "OR",
			},
			requestHost:    "example.com",
			requestPath:    "/public",
			requestMethod:  "GET",
			expectedStatus: http.StatusOK,
			shouldBlock:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			handler, err := New(context.Background(), nextHandler, tt.config, "test-blocker")
			if err != nil {
				t.Fatalf("Failed to create middleware: %v", err)
			}

			req := httptest.NewRequest(tt.requestMethod, "http://"+tt.requestHost+tt.requestPath, nil)
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}