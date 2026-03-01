# creddy-daytona

Creddy plugin for ephemeral Daytona API keys.

Agents request `creddy get daytona` and receive a scoped, time-limited API key to manage Daytona workspaces (sandboxes).

## Installation

```bash
creddy plugin install daytona
```

## Setup

Add the backend with your Daytona API key:

```bash
creddy backend add daytona
```

You'll be prompted for:
- **api_key**: Daytona API key (from dashboard)
- **base_url**: API endpoint (default: `https://api.daytona.io`)

### Configuration Options

```json
{
  "api_key": "daytona_xxx",
  "base_url": "https://api.daytona.io",
  "organization_id": "org-123"
}
```

## Usage

### Basic

```bash
# Get an API key
DAYTONA_KEY=$(creddy get daytona)

# List workspaces
curl -H "Authorization: Bearer $DAYTONA_KEY" \
  https://api.daytona.io/workspaces
```

### Create a Workspace

```bash
DAYTONA_KEY=$(creddy get daytona --ttl 30m)

curl -X POST -H "Authorization: Bearer $DAYTONA_KEY" \
  -H "Content-Type: application/json" \
  https://api.daytona.io/workspaces \
  -d '{"repository": "github.com/org/repo"}'
```

### In CI/CD

```yaml
jobs:
  test:
    steps:
      - name: Create sandbox
        run: |
          DAYTONA_KEY=$(creddy get daytona --ttl 1h)
          WORKSPACE=$(curl -X POST -H "Authorization: Bearer $DAYTONA_KEY" \
            https://api.daytona.io/workspaces \
            -d '{"repository": "${{ github.repository }}"}')
          
      - name: Run tests in sandbox
        run: |
          # Execute tests in isolated Daytona workspace
          daytona exec $WORKSPACE -- make test
```

## Scopes

| Scope | Description |
|-------|-------------|
| `daytona` | Full Daytona API access |
| `daytona:workspaces` | Create and manage workspaces |
| `daytona:workspaces:read` | List and view workspaces only |
| `daytona:org:*` | Access scoped to specific organization |

## TTL Constraints

- **Minimum TTL:** 1 minute
- **Maximum TTL:** 24 hours
- **Default TTL:** 10 minutes

## Development

```bash
make test              # Unit tests
make test-integration  # Integration tests (needs DAYTONA_API_KEY)
make build             # Build binary
make install           # Install to ~/.local/share/creddy/plugins/
```

## License

MIT
