// Package traefik_blocker_plugin is a Traefik plugin that blocks requests based on path, method, or combined rules.
package traefik_blocker_plugin

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
)

// Config holds the plugin configuration.
type Config struct {
	Rules         []Rule   `json:"rules,omitempty" yaml:"rules,omitempty"`
	DefaultStatus int      `json:"defaultStatus,omitempty" yaml:"defaultStatus,omitempty"`
	LogicOperator string   `json:"logicOperator,omitempty" yaml:"logicOperator,omitempty"` // "OR" or "AND" for multiple rules
	Whitelist     []string `json:"whitelist,omitempty" yaml:"whitelist,omitempty"`         // CIDR network ranges to whitelist
}

// Rule represents a single blocking rule.
type Rule struct {
	Host       string   `json:"host,omitempty" yaml:"host,omitempty"`             // Regex pattern for hostname
	Path       string   `json:"path,omitempty" yaml:"path,omitempty"`             // Regex pattern for path
	Methods    []string `json:"methods,omitempty" yaml:"methods,omitempty"`       // HTTP methods to block
	StatusCode int      `json:"statusCode,omitempty" yaml:"statusCode,omitempty"` // Custom status code for this rule
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		DefaultStatus: http.StatusForbidden,
		LogicOperator: "OR", // Default: block if ANY rule matches
		Rules:         []Rule{},
	}
}

// Blocker is a middleware that blocks requests based on configured rules.
type Blocker struct {
	next            http.Handler
	name            string
	rules           []compiledRule
	defaultStatus   int
	logicOperator   string
	whitelistedNets []*net.IPNet
}

type compiledRule struct {
	hostRegex  *regexp.Regexp
	pathRegex  *regexp.Regexp
	methods    map[string]bool
	statusCode int
}

// New creates a new Blocker middleware.
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if config.DefaultStatus == 0 {
		config.DefaultStatus = http.StatusForbidden
	}

	if config.LogicOperator == "" {
		config.LogicOperator = "OR"
	}

	// Validate logic operator
	operator := strings.ToUpper(config.LogicOperator)
	if operator != "OR" && operator != "AND" {
		return nil, fmt.Errorf("invalid logicOperator: %s (must be OR or AND)", config.LogicOperator)
	}

	// Parse whitelist CIDR ranges
	whitelistedNets := make([]*net.IPNet, 0, len(config.Whitelist))
	for _, cidr := range config.Whitelist {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR in whitelist: %s: %w", cidr, err)
		}
		whitelistedNets = append(whitelistedNets, ipNet)
	}

	// Compile rules
	compiledRules := make([]compiledRule, 0, len(config.Rules))
	for i, rule := range config.Rules {
		cr := compiledRule{
			methods:    make(map[string]bool),
			statusCode: rule.StatusCode,
		}

		// If no custom status code, use default
		if cr.statusCode == 0 {
			cr.statusCode = config.DefaultStatus
		}

		// Compile host regex if provided
		if rule.Host != "" {
			regex, err := regexp.Compile(rule.Host)
			if err != nil {
				return nil, fmt.Errorf("invalid host regex in rule %d: %w", i, err)
			}
			cr.hostRegex = regex
		}

		// Compile path regex if provided
		if rule.Path != "" {
			regex, err := regexp.Compile(rule.Path)
			if err != nil {
				return nil, fmt.Errorf("invalid path regex in rule %d: %w", i, err)
			}
			cr.pathRegex = regex
		}

		// Store methods in a map for quick lookup
		for _, method := range rule.Methods {
			cr.methods[strings.ToUpper(method)] = true
		}

		compiledRules = append(compiledRules, cr)
	}

	return &Blocker{
		next:            next,
		name:            name,
		rules:           compiledRules,
		defaultStatus:   config.DefaultStatus,
		logicOperator:   operator,
		whitelistedNets: whitelistedNets,
	}, nil
}

// ServeHTTP handles the HTTP request.
func (b *Blocker) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// Check if the source IP is whitelisted
	if b.isWhitelisted(req) {
		b.next.ServeHTTP(rw, req)
		return
	}

	if b.logicOperator == "OR" {
		// OR logic: block if ANY rule matches
		for _, rule := range b.rules {
			if b.ruleMatches(rule, req) {
				http.Error(rw, http.StatusText(rule.statusCode), rule.statusCode)
				return
			}
		}
	} else {
		// AND logic: block only if ALL rules match
		allMatch := len(b.rules) > 0
		statusCode := b.defaultStatus

		for _, rule := range b.rules {
			if !b.ruleMatches(rule, req) {
				allMatch = false
				break
			}
			// Use the status code from the first matching rule
			if statusCode == b.defaultStatus {
				statusCode = rule.statusCode
			}
		}

		if allMatch {
			http.Error(rw, http.StatusText(statusCode), statusCode)
			return
		}
	}

	// No blocking rule matched, pass to next handler
	b.next.ServeHTTP(rw, req)
}

// ruleMatches checks if a single rule matches the request.
// Within a rule, all conditions must match (AND logic).
func (b *Blocker) ruleMatches(rule compiledRule, req *http.Request) bool {
	// Check host if pattern is defined
	if rule.hostRegex != nil {
		if !rule.hostRegex.MatchString(req.Host) {
			return false
		}
	}

	// Check path if pattern is defined
	if rule.pathRegex != nil {
		if !rule.pathRegex.MatchString(req.URL.Path) {
			return false
		}
	}

	// Check method if methods are defined
	if len(rule.methods) > 0 {
		if !rule.methods[req.Method] {
			return false
		}
	}

	// If we get here, all conditions in the rule matched
	return true
}

// isWhitelisted checks if the source IP is in the whitelist.
func (b *Blocker) isWhitelisted(req *http.Request) bool {
	if len(b.whitelistedNets) == 0 {
		return false
	}

	ip := b.getSourceIP(req)
	if ip == nil {
		return false
	}

	for _, ipNet := range b.whitelistedNets {
		if ipNet.Contains(ip) {
			return true
		}
	}

	return false
}

// getSourceIP extracts the source IP from the X-Forwarded-For header.
// It returns the first IP in the X-Forwarded-For header, or the RemoteAddr if the header is not present.
func (b *Blocker) getSourceIP(req *http.Request) net.IP {
	// Try to get IP from X-Forwarded-For header first
	xff := req.Header.Get("X-Forwarded-For")
	if xff != "" {
		// X-Forwarded-For can contain multiple IPs separated by commas
		// Get the first one (the original client IP)
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			ipStr := strings.TrimSpace(ips[0])
			ip := net.ParseIP(ipStr)
			if ip != nil {
				return ip
			}
		}
	}

	// Fall back to RemoteAddr
	ipStr, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		// If RemoteAddr doesn't have a port, try to parse it directly
		ip := net.ParseIP(req.RemoteAddr)
		return ip
	}

	return net.ParseIP(ipStr)
}
