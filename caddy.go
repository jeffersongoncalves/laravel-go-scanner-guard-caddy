// Package scannerguardcaddy is the Caddy denylist sink for laravel-go-scanner-guard: every banned IP and IPBlocklist entry in a Caddyfile client_ip matcher, aborted, so banned
// scanners stop at Caddy.
package scannerguardcaddy

import (
	"context"
	"strings"

	laravel "go.laravel.com"

	sg "github.com/jeffersongoncalves/laravel-go-scanner-guard"
)

// Config is where the file goes and how Caddy reloads it.
type Config struct {
	// SCANNER_GUARD_CADDY_PATH, default storage/app/scanner-guard/denylist.caddy (relative to the working directory).
	Path string
	// SCANNER_GUARD_CADDY_RELOAD_COMMAND, e.g. "caddy reload --config /etc/caddy/Caddyfile". "" = no reload.
	ReloadCommand string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{Path: "storage/app/scanner-guard/denylist.caddy"} }

// Contents is a @scanner_guard client_ip matcher with one line per entry, and abort @scanner_guard.
func Contents(entries []sg.DenylistEntry) string {
	// A matcher without a value is a Caddyfile error, so nothing banned = no matcher.
	if len(entries) == 0 {
		return "# nothing banned\n"
	}
	lines := make([]string, len(entries))
	for i, entry := range entries {
		lines[i] = "\tclient_ip " + entry.IP + " " + sg.Comment(entry)
	}
	return "@scanner_guard {\n" + strings.Join(lines, "\n") + "\n}\nabort @scanner_guard\n"
}

// Sink is the package (it reads SCANNER_GUARD_CADDY_*) and the denylist sink: register it and hand
// it to scanner-guard's Config.Sinks.
type Sink struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the sink. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *Sink {
	s := &Sink{configure: configure}
	s.load(func(string) string { return "" })
	return s
}

func (s *Sink) load(env func(name string) string) {
	cfg := DefaultConfig()
	if path := strings.TrimSpace(env("SCANNER_GUARD_CADDY_PATH")); path != "" {
		cfg.Path = path
	}
	cfg.ReloadCommand = strings.TrimSpace(env("SCANNER_GUARD_CADDY_RELOAD_COMMAND"))
	for _, configure := range s.configure {
		configure(&cfg)
	}
	s.config = cfg
}

// Register reads SCANNER_GUARD_CADDY_*.
func (s *Sink) Register(app *laravel.Registrar) error {
	env := app.Env()
	s.load(func(name string) string { return env.String(name, "") })
	return nil
}

// Config returns the settings in use.
func (s *Sink) Config() Config { return s.config }

// Name is "caddy".
func (*Sink) Name() string { return "caddy" }

// Sync writes the file when it changed, then runs the reload command.
func (s *Sink) Sync(_ context.Context, entries []sg.DenylistEntry) error {
	return sg.SyncFile(s.config.Path, Contents(entries), s.config.ReloadCommand)
}
