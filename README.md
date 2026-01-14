# Traefik Blocker Plugin

A Traefik v3 middleware plugin for blocking HTTP requests based on paths, methods, or combined rules with flexible AND/OR logic.

## Features

- 🚫 Block requests by path (regex patterns)
- 🌐 Block requests by hostname (regex patterns)
- 🔒 Block requests by HTTP method(s)
- 🎯 Combine host, path, and method rules (AND logic within a rule)
- 🔀 Multiple rules with OR/AND logic
- 📊 Custom status codes per rule (default: 403)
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
```

## How It Works

This plugin uses **Yaegi**, Traefik's Go interpreter. No compilation or build step is required - Traefik will:
1. Fetch the Go source code from your GitHub repository
2. Interpret it at runtime using Yaegi
3. Execute it as middleware

The code is ready to use as-is!

## Deployment in Kubernetes

### Step 1: Publish Plugin to GitHub

1. Create a new **public** GitHub repository at `github.com/marcportabellaclotet-mt/traefik-blocker-plugin`

2. Push this plugin code to the repository:

```bash
cd /temp/traefik-blocker
git init
git add .
git commit -m "Initial commit: Traefik blocker plugin"
git remote add origin https://github.com/marcportabellaclotet-mt/traefik-blocker-plugin.git
git push -u origin main
```

3. Create a version tag (required for Traefik plugins):

```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

### Step 2: Configure Traefik Static Configuration

Add the plugin to your Traefik static configuration. You have two options:

#### Option A: Helm Chart Values (Recommended for Kubernetes)

If using the official Traefik Helm chart, add to your `values.yaml`:

```yaml
experimental:
  plugins:
    traefik-blocker:
      moduleName: github.com/marcportabellaclotet-mt/traefik-blocker-plugin
      version: v0.1.0
```

Then install/upgrade Traefik:

```bash
helm repo add traefik https://traefik.github.io/charts
helm repo update
helm upgrade --install traefik traefik/traefik \
  --namespace traefik \
  --create-namespace \
  -f values.yaml
```

#### Option B: Static Configuration File

If using a static configuration file (`traefik.yml`):

```yaml
experimental:
  plugins:
    traefik-blocker:
      moduleName: github.com/marcportabellaclotet-mt/traefik-blocker-plugin
      version: v0.1.0
```

Mount this as a ConfigMap in your Traefik deployment.

### Step 3: Apply Middleware Configuration

Create a Middleware resource in Kubernetes:

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: block-admin-endpoints
  namespace: default
spec:
  plugin:
    traefik-blocker:
      rules:
        - path: "^/admin"
          methods: ["POST", "DELETE", "PUT"]
          statusCode: 403
        - path: "^/api/internal"
          statusCode: 404
        - methods: ["TRACE"]
      defaultStatus: 403
      logicOperator: "OR"
```

Apply it:

```bash
kubectl apply -f middleware.yaml
```

### Step 4: Use Middleware in IngressRoute

Apply the middleware to your IngressRoute:

```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: myapp
  namespace: default
spec:
  entryPoints:
    - web
  routes:
    - match: Host(`myapp.example.com`)
      kind: Rule
      services:
        - name: myapp-service
          port: 80
      middlewares:
        - name: block-admin-endpoints
```

Apply it:

```bash
kubectl apply -f ingressroute.yaml
```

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
