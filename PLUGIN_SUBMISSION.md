# How to Register Your Plugin with Traefik Plugin Catalog

## Steps to Submit Your Plugin

1. **Go to Traefik Plugins Website**
   Visit: https://plugins.traefik.io/

2. **Sign in with GitHub**
   Click "Submit a Plugin" or sign in with your GitHub account

3. **Submit Your Repository**
   Provide your repository URL: https://github.com/marcportabellaclotet-mt/traefik-blocker-plugin

4. **Requirements Check**
   Your plugin must have:
   - ✅ `.traefik.yml` file (you have this)
   - ✅ `go.mod` file (you have this)
   - ✅ Valid Go code with proper structure (you have this)
   - ✅ Public repository (you have this)
   - ✅ Git tag for versioning (you have v0.0.1)

5. **Wait for Approval**
   The Traefik team will review and approve your plugin.
   This can take a few days to a week.

## Alternative: Use It Unregistered (if supported)

Some Traefik versions allow direct GitHub plugins without catalog registration.
Try these configs:

### Config A: Direct GitHub reference
```yaml
experimental:
  plugins:
    traefik-blocker:
      moduleName: github.com/marcportabellaclotet-mt/traefik-blocker-plugin
      version: main  # Use branch name instead of tag
```

### Config B: Specific commit
```yaml
experimental:
  plugins:
    traefik-blocker:
      moduleName: github.com/marcportabellaclotet-mt/traefik-blocker-plugin
      version: 6142ae196fd3c4ae0693f9cbf121aca0b416e4cd  # Full commit hash
```

## Check Traefik Documentation

The behavior changed between Traefik versions. Check your version's docs:
- Traefik v2: More permissive with direct GitHub plugins
- Traefik v3: Stricter, prefers catalog plugins

Your version: v3.6.6
