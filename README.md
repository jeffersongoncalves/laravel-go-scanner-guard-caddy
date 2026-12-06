![Laravel Go Scanner Guard Caddy](banners/laravel-go-scanner-guard-caddy.png)

# Laravel Go Scanner Guard Caddy

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-scanner-guard-caddy?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-scanner-guard-caddy/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-scanner-guard-caddy/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-scanner-guard-caddy/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-scanner-guard-caddy?style=flat-square)](LICENSE.md)

Caddy denylist sink for [laravel-go-scanner-guard](https://github.com/jeffersongoncalves/laravel-go-scanner-guard). Writes every banned IP and `IPBlocklist` entry as a Caddyfile snippet (`client_ip` matcher + `abort`), so banned scanners are rejected by Caddy before they reach the app.

```caddyfile
@scanner_guard {
	client_ip 185.177.72.0/24 # static
	client_ip 203.0.113.7 # scanner_path, expires 2026-11-20T10:00:00Z
}
abort @scanner_guard
```

Go port of [jeffersongoncalves/laravel-scanner-guard-caddy](https://github.com/jeffersongoncalves/laravel-scanner-guard-caddy). Same file, same lines, same env vars.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-scanner-guard-caddy
```

```go
import (
	sg "github.com/jeffersongoncalves/laravel-go-scanner-guard"
	sgcaddy "github.com/jeffersongoncalves/laravel-go-scanner-guard-caddy"
	vf "github.com/jeffersongoncalves/laravel-go-visitor-fingerprint"
)

sink := sgcaddy.New()
laravel.Options{
	Packages: []laravel.Package{
		vf.New(),
		sg.New(func(cfg *sg.Config) { cfg.Sinks = append(cfg.Sinks, sink) }),
		sink, // reads SCANNER_GUARD_CADDY_*
	},
}
```

`import` the file from your site block:

```caddyfile
example.com {
    import /var/www/app/storage/app/scanner-guard/denylist.caddy
    reverse_proxy localhost:8000
}
```

Running FrankenPHP in front of the app? It is Caddy: use this module.

`scanner-guard:sync-denylist` now runs every minute, and right after every ban, unban and blocklist change.

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `SCANNER_GUARD_CADDY_PATH` | `storage/app/scanner-guard/denylist.caddy` | Relative to the app's working directory |
| `SCANNER_GUARD_CADDY_RELOAD_COMMAND` | — | e.g. `caddy reload --config /etc/caddy/Caddyfile` |

Or in code: `sgcaddy.New(func(cfg *sgcaddy.Config) { cfg.ReloadCommand = "..." })`.

The file is only rewritten when its content changes, through a temp file renamed over the target, so Caddy never reads a half-written list. Caddy only re-reads the file on reload: the command runs after a write, never otherwise. A non-zero exit is logged, never returned, and every sync runs it again until it succeeds (a `.reload` file next to the list marks it). The app's user must be allowed to run it without a password (sudoers).

### Behind a proxy or CDN

`client_ip` matches the client address Caddy resolved. Behind Cloudflare or a load balancer, set the global `servers { trusted_proxies ... }` (and `client_ip_headers CF-Connecting-IP` for Cloudflare), trusting only the proxy's ranges. Otherwise the denylist never matches a visitor.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
