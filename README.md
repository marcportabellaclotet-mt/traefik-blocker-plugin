# Traefik Blocker Plugin

A Traefik v3 middleware plugin for blocking HTTP requests based on paths, methods, or combined rules with flexible AND/OR logic.

## Features

- 🚫 Block requests by path (regex patterns)
- 🌐 Block requests by hostname (regex patterns)
- 🔒 Block requests by HTTP method(s)
- 🎯 Combine host, path, and method rules (AND logic within a rule)
- 🔀 Multiple rules with OR/AND logic
- 📊 Custom status codes per rule (default: 403)
- ✅ IP whitelist support (bypass rules for trusted networks)
- ⚡ High performance with compiled regex patterns

## Configuration

### Rule Logic

- **Within a rule**: All conditions must match (AND logic)
  - Example: `{Host: "^admin\\.", Path: "^/api", Methods: ["POST"]}` blocks only POST requests to /api paths on admin.* hostnames
  
- **Between rules**: Configurable via `logicOperator`
  - `OR` (default): Block if ANY rule matches
  - `AND`: Block only if ALL rules match

### Configuration Options

```yaml
rules:
  - host: "^admin\\."                # Regex pattern for hostname matching (optional)
    path: "^/admin"                 # Regex pattern for path matching (optional)
    methods: ["POST", "DELETE"]    # HTTP methods to block (optional)
    statusCode: 403                 # Custom status code (optional)
  - host: "\\.staging\\."            # Block all staging subdomains
    statusCode: 404
  - path: "^/api/internal"
    statusCode: 404

defaultStatus: 403                  # Default status code when not specified per rule
logicOperator: "OR"                # "OR" or "AND" for multiple rules

# IP Whitelist (optional)
whitelist:                         # CIDR ranges that bypass all blocking rules
  - "10.0.0.0/8"                  # Internal network
  - "192.168.1.0/24"              # Office network
  - "203.0.113.5/32"              # Specific IP
```

### IP Whitelist

The `whitelist` parameter allows you to specify CIDR network ranges that should bypass all blocking rules. When a request comes from an IP address that matches any of the whitelisted networks, the blocking rules are not evaluated, and the request is passed through to the next handler.

**How it works:**
- The plugin extracts the source IP from the `X-Forwarded-For` header (first entry)
- If `X-Forwarded-For` is not present, it falls back to `RemoteAddr`
- The IP is checked against all whitelisted CIDR ranges
- If a match is found, all blocking rules are bypassed

**Example:**
```yaml
whitelist:
  - "10.0.0.0/8"        # All 10.x.x.x addresses
  - "192.168.1.0/24"    # 192.168.1.0 - 192.168.1.255
  - "203.0.113.50/32"   # Single IP: 203.0.113.50
  - "2001:db8::/32"     # IPv6 network
```

## How It Works

This plugin uses **Yaegi**, Traefik's Go interpreter, to execute the plugin code at runtime. The Go version specified in `go.mod` is primarily for development and testing purposes. Yaegi interprets the Go source code directly without compilation, which means:

1. Traefik fetches the Go source code from your GitHub repository
2. Yaegi interprets it at runtime (no binary compilation needed)
3. The plugin executes as middleware in Traefik's request processing pipeline

**Note:** This plugin is developed with Go 1.23 and uses only the Go standard library, ensuring compatibility with Traefik's Yaegi interpreter.

The code is ready to use as-is!

## Example Configurations

### Example 1: Block by Hostname

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-admin-subdomains
spec:
  plugin:
    traefik-blocker:
      rules:
        - host: "^admin\\."          # Block admin.example.com
        - host: "\\.staging\\."      # Block *.staging.* domains
      defaultStatus: 403
      logicOperator: "OR"
```

### Example 2: Block Admin Paths

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-admin
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/admin"
        - path: "^/api/admin"
      defaultStatus: 403
      logicOperator: "OR"
```

### Example 3: Block Dangerous Methods

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-dangerous-methods
spec:
  plugin:
    traefik-blocker:
      rules:
        - methods: ["DELETE", "TRACE", "CONNECT"]
      defaultStatus: 405
      logicOperator: "OR"
```

### Example 4: Block Host + Path + Method Combination

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-staging-admin
spec:
  plugin:
    traefik-blocker:
      rules:
        - host: "^staging\\."        # Only on staging subdomain
          path: "^/admin"           # Admin paths
          methods: ["POST", "PUT", "DELETE"]  # Modifying methods
          statusCode: 403
      logicOperator: "OR"
```

### Example 5: Block Specific Path + Method Combination

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-user-deletion
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/api/users/[0-9]+"
          methods: ["DELETE"]
          statusCode: 403
      logicOperator: "OR"
```

### Example 6: AND Logic - Block Only If ALL Rules Match

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-strict
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/api/"
        - methods: ["POST", "PUT", "DELETE"]
      logicOperator: "AND"  # Blocks only if request is to /api/ AND method is POST/PUT/DELETE
```

### Example 7: Hide Endpoints (Return 404)

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: hide-internal
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/internal"
          statusCode: 404
        - path: "^/\\.well-known"
          statusCode: 404
      logicOperator: "OR"
```

### Example 8: Whitelist Trusted Networks

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-with-whitelist
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/admin"
          statusCode: 403
        - methods: ["DELETE", "PUT"]
          statusCode: 403
      logicOperator: "OR"
      # Requests from these networks bypass all blocking rules
      whitelist:
        - "10.0.0.0/8"        # Internal network
        - "192.168.1.0/24"    # Office network
        - "203.0.113.50/32"   # Admin's static IP
```

## Testing the Plugin Locally

Run the tests:

```bash
cd /temp/traefik-blocker
go test -v
```

## Hostname Regex Examples

- `^admin\\.` - Matches: `admin.example.com`, `admin.staging.com`
- `\\.staging\\.` - Matches: `app.staging.example.com`, `api.staging.internal.net`
- `^(dev|test|staging)\\.` - Matches development environments
- `^internal-` - Matches: `internal-api.com`, `internal-tools.net`
- `example\\.com$` - Exact domain match

## Path Regex Examples

- `^/admin$` - Exact match: only `/admin`
- `^/admin` - Prefix match: `/admin`, `/admin/users`, etc.
- `^/api/v[0-9]+/` - Version pattern: `/api/v1/`, `/api/v2/`
- `^/(admin|internal|private)` - Multiple options
- `\\.(env|git|svn)` - File extensions
- `^/api/users/[0-9]+$` - Numeric IDs only

## Troubleshooting

### Plugin Not Loading

1. **Check plugin is in experimental section**: Plugins must be under `experimental.plugins` in static config
2. **Verify repository is public**: Traefik cannot access private repositories by default
3. **Check version tag exists**: Use `git tag -l` to list tags
4. **Check Traefik logs**: `kubectl logs -n traefik deployment/traefik`

### Rules Not Matching

1. **Test regex patterns**: Use an online regex tester with your path
2. **Check method case**: Methods should be uppercase (GET, POST, etc.)
3. **Verify logicOperator**: Ensure OR/AND logic matches your intent
4. **Check middleware is applied**: Verify middleware is referenced in IngressRoute

### Common Errors

- `plugin not found`: Repository URL or version is incorrect
- `invalid regex`: Check your path patterns for syntax errors
- `invalid logicOperator`: Must be exactly "OR" or "AND" (case-insensitive)

## License

MIT License - feel free to use and modify as needed.

## Contributing

Issues and pull requests are welcome at your repository URL.
