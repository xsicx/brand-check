# BrandCheck

CLI tool that checks brand name availability across social networks and domains in a single command.

```
  BrandCheck — Checking "acmecorp"

  Social Networks
  ✓ GitHub           available   https://github.com/acmecorp
  ✗ Twitter/X        taken       https://x.com/acmecorp
  ✗ Instagram        taken       https://www.instagram.com/acmecorp/
  ✓ TikTok           available   https://www.tiktok.com/@acmecorp
  ✓ YouTube          available   https://www.youtube.com/@acmecorp
  ✗ Reddit           taken       https://www.reddit.com/user/acmecorp
  ⚠ LinkedIn         error       blocked by LinkedIn (HTTP 999)
  ✓ Telegram         available   https://t.me/acmecorp

  Domains
  ✗ acmecorp.com     taken
  ✓ acmecorp.net     available
  ✓ acmecorp.org     available
  ✓ acmecorp.io      available

  [12/12 complete]  Press q to quit
```

## Install

```bash
go install github.com/xsicx/brandcheck/cmd/brandcheck@latest
```

Or build from source:

```bash
git clone https://github.com/xsicx/brandcheck.git
cd brandcheck
go build ./cmd/brandcheck/
```

## Usage

```bash
brandcheck --name acme
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--name` | `-n` | (required) | Brand name to check |
| `--format` | `-f` | `tui` | Output format: `tui`, `json`, `plain` |
| `--platforms` | `-p` | `all` | Comma-separated platform filter |
| `--timeout` | `-t` | `10s` | Per-checker timeout |
| `--no-cache` | | `false` | Disable session cache |
| `--verbose` | `-v` | `false` | Debug logging |

### Environment Variables

| Variable | Description |
|----------|-------------|
| `GITHUB_API_TOKEN` | GitHub API token (avoids rate limiting) |
| `TWITTER_BEARER_TOKEN` | Twitter/X bearer token |
| `BRANDCHECK_TIMEOUT` | Default timeout (fallback for `--timeout`) |
| `BRANDCHECK_PLATFORMS` | Default platforms (fallback for `--platforms`) |
| `BRANDCHECK_FORMAT` | Default format (fallback for `--format`) |

### Examples

```bash
# Interactive TUI (default)
brandcheck --name myproject

# JSON output for scripting
brandcheck --name myproject --format json

# Plain text output
brandcheck --name myproject --format plain

# Check specific platforms only
brandcheck --name myproject --platforms GitHub,Twitter/X,domain:.com

# With API tokens for better rate limits
GITHUB_API_TOKEN=ghp_xxx brandcheck --name myproject
```

## Platforms

### Social Networks (8)

| Platform | Method |
|----------|--------|
| GitHub | HTTP probe / API with token |
| Twitter/X | HTTP probe / bearer token |
| Instagram | HTTP probe with browser headers |
| TikTok | HTTP probe with redirect detection |
| YouTube | HTTP probe |
| Reddit | HTTP probe |
| LinkedIn | HTTP probe |
| Telegram | HTTP probe |

### Domains (4)

| TLD | Method |
|-----|--------|
| .com | WHOIS |
| .net | WHOIS |
| .org | WHOIS |
| .io | WHOIS |

## Output Formats

### JSON

```bash
brandcheck --name acme --format json
```

```json
[
  {
    "platform": "GitHub",
    "category": "social",
    "status": "available",
    "profile_url": "https://github.com/acme",
    "duration_ms": 245,
    "cached": false
  }
]
```

### Plain

```bash
brandcheck --name acme --format plain
```

Colored text output grouped by social networks and domains with a summary line.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All checks completed successfully |
| 1 | One or more checks failed with errors |
| 2 | Invalid input or configuration error |

## Development

```bash
make test    # Run tests
make lint    # Run linter
```

## License

MIT
