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
func TestBlocker_Whitelist(t *testing.T) {
tests := []struct {
name            string
config          *Config
requestHost     string
requestPath     string
requestMethod   string
xForwardedFor   string
remoteAddr      string
expectedStatus  int
shouldBlock     bool
description     string
}{
{
name: "Whitelist allows request from trusted IP",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"192.168.1.0/24"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "192.168.1.100",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "IP from whitelist should bypass blocking rules",
},
{
name: "Whitelist does not allow request from non-trusted IP",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"192.168.1.0/24"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "203.0.113.50",
expectedStatus: http.StatusForbidden,
shouldBlock:    true,
description:    "IP not in whitelist should be blocked by rules",
},
{
name: "Whitelist with multiple networks",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"10.0.0.0/8", "192.168.0.0/16", "172.16.0.0/12"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "10.5.10.20",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "IP from any whitelisted network should bypass rules",
},
{
name: "Whitelist with single IP (CIDR /32)",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"203.0.113.50/32"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "203.0.113.50",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "Exact IP match in whitelist should bypass rules",
},
{
name: "Whitelist does not match similar IP",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"203.0.113.50/32"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "203.0.113.51",
expectedStatus: http.StatusForbidden,
shouldBlock:    true,
description:    "Similar but non-matching IP should be blocked",
},
{
name: "X-Forwarded-For with multiple IPs - use first",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"192.168.1.0/24"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "192.168.1.100, 10.0.0.1, 10.0.0.2",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "First IP in X-Forwarded-For should be used",
},
{
name: "X-Forwarded-For with multiple IPs - first not in whitelist",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"10.0.0.0/8"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "203.0.113.50, 10.0.0.1, 10.0.0.2",
expectedStatus: http.StatusForbidden,
shouldBlock:    true,
description:    "Should use first IP, not subsequent ones",
},
{
name: "Fallback to RemoteAddr when X-Forwarded-For not present",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{"127.0.0.0/8"},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "",
remoteAddr:     "127.0.0.1:12345",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "Should use RemoteAddr when X-Forwarded-For is missing",
},
{
name: "Empty whitelist - rules apply normally",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
},
Whitelist:     []string{},
LogicOperator: "OR",
},
requestHost:    "example.com",
requestPath:    "/admin",
requestMethod:  "GET",
xForwardedFor:  "192.168.1.100",
expectedStatus: http.StatusForbidden,
shouldBlock:    true,
description:    "With no whitelist, all requests should be evaluated",
},
{
name: "Whitelist allows access to all blocked endpoints",
config: &Config{
Rules: []Rule{
{Path: "^/admin"},
{Methods: []string{"DELETE", "PUT"}},
{Host: "^internal\\."},
},
Whitelist:     []string{"192.168.1.0/24"},
LogicOperator: "OR",
},
requestHost:    "internal.example.com",
requestPath:    "/admin",
requestMethod:  "DELETE",
xForwardedFor:  "192.168.1.100",
expectedStatus: http.StatusOK,
shouldBlock:    false,
description:    "Whitelisted IP should bypass ALL rules",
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

if tt.xForwardedFor != "" {
req.Header.Set("X-Forwarded-For", tt.xForwardedFor)
}

if tt.remoteAddr != "" {
req.RemoteAddr = tt.remoteAddr
}

rr := httptest.NewRecorder()

handler.ServeHTTP(rr, req)

if rr.Code != tt.expectedStatus {
t.Errorf("%s: Expected status %d, got %d", tt.description, tt.expectedStatus, rr.Code)
}
})
}
}

func TestBlocker_InvalidWhitelist(t *testing.T) {
tests := []struct {
name      string
whitelist []string
wantError bool
}{
{
name:      "Invalid CIDR notation",
whitelist: []string{"192.168.1.0/99"},
wantError: true,
},
{
name:      "Invalid IP address",
whitelist: []string{"not-an-ip/24"},
wantError: true,
},
{
name:      "Missing CIDR notation",
whitelist: []string{"192.168.1.100"},
wantError: true,
},
{
name:      "Valid CIDR",
whitelist: []string{"192.168.1.0/24"},
wantError: false,
},
{
name:      "Valid IPv6 CIDR",
whitelist: []string{"2001:db8::/32"},
wantError: false,
},
}

for _, tt := range tests {
t.Run(tt.name, func(t *testing.T) {
nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
})

config := &Config{
Rules: []Rule{
{Path: "^/test"},
},
Whitelist:     tt.whitelist,
LogicOperator: "OR",
}

_, err := New(context.Background(), nextHandler, config, "test-blocker")

if tt.wantError && err == nil {
t.Errorf("Expected error for whitelist %v, but got none", tt.whitelist)
}
if !tt.wantError && err != nil {
t.Errorf("Expected no error for whitelist %v, but got: %v", tt.whitelist, err)
}
})
}
}
