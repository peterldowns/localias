package server

import (
	"strings"
	"testing"

	"github.com/peterldowns/testy/assert"

	"github.com/peterldowns/localias/pkg/config"
)

// The quiet Caddyfile must adapt to valid Caddy JSON config carrying the
// ERROR log level, and the default must carry no logging config at all.
// This lives in pkg/server because adapting requires Caddy's standard
// modules, which this package imports.
func TestQuietCaddyJSON(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		Entries: []config.Entry{
			{Alias: "secure.test", Port: 9000},
			{Alias: "alias.local", Port: 9001},
		},
	}
	cfgJSON, _, err := cfg.CaddyJSON()
	assert.NoError(t, err)
	assert.False(t, strings.Contains(string(cfgJSON), `"logging"`))

	cfg.Quiet = true
	cfgJSON, _, err = cfg.CaddyJSON()
	assert.NoError(t, err)
	assert.True(
		t,
		strings.Contains(
			string(cfgJSON),
			`"logging":{"logs":{"default":{"level":"ERROR"}}}`,
		),
	)
}
