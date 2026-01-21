# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.0.2]

### Added
- IP whitelist support via `whitelist` configuration parameter
  - Accepts CIDR network ranges (IPv4 and IPv6)
  - Extracts source IP from `X-Forwarded-For` header (first entry)
  - Falls back to `RemoteAddr` when `X-Forwarded-For` is not present
  - Whitelisted IPs bypass all blocking rules
- Comprehensive test coverage for whitelist functionality
- Documentation and examples for whitelist feature

### Changed
- Updated Go version from 1.21 to 1.23
- Updated dependencies to latest stable versions

## [0.0.1] - Initial Release

### Added
- Block requests by hostname using regex patterns
- Block requests by path using regex patterns
- Block requests by HTTP method(s)
- Combine host, path, and method rules (AND logic within a rule)
- Multiple rules with OR/AND logic between rules
- Custom status codes per rule
- High performance with compiled regex patterns
- Comprehensive test suite
- Full documentation with examples
- Kubernetes IngressRoute examples
- Traefik static configuration examples

### Features
- Flexible rule matching with regex support
- Configurable logic operators (OR/AND)
- Default status code configuration (403 Forbidden)
- Per-rule custom status codes
- Ready to use with Traefik v3 via Yaegi interpreter
