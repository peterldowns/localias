// Package logging provides the logger used by localias itself.
//
// Caddy does not allow injecting a custom logger, so localias logs its
// server-path messages through Caddy's current default logger (caddy.Log),
// named "localias". The level configured in the generated Caddy config
// (see config.Config.Quiet) therefore governs both Caddy's runtime logs
// and localias's post-Load server logs. It does not govern everything in
// the process: pre-Load messages must gate on the quiet setting
// themselves, and some dependencies (truststore, hashicorp/mdns) log
// outside this logger.
//
// Note that caddy.Log only reflects the configured level after caddy.Load
// has applied the config. Callers that log before then must gate on the
// quiet setting themselves.
package logging

import (
	"github.com/caddyserver/caddy/v2"
	"go.uber.org/zap"
)

// Logger returns localias's logger, backed by Caddy's current default
// logger. Call it at log time, not once at startup, so that it picks up
// the level from the most recently loaded Caddy config.
func Logger() *zap.Logger {
	return caddy.Log().Named("localias")
}
