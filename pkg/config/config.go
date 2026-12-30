package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/adrg/xdg"
	"github.com/caddyserver/caddy/v2/caddyconfig"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/go-yaml/yaml"
)

type Config struct {
	Path    string
	Entries []Entry
	// Quiet, when true, sets the shared localias/Caddy logger's level to
	// ERROR in the generated config. It is a runtime option (set by
	// `localias run --quiet`), not persisted to the config file.
	Quiet bool
}

type Entry struct {
	Alias string
	Port  int
}

// Set will add or update the existing list of entries.  If there is
// already a entry with the same upstream/alias, its downstream/port will be
// updated. If there is not already a entry with the same upstream/alias,
// the new entry will be added to the list.
//
// Returns `true` if an existing entry was updated, `false` if the entry
// was added.
func (c *Config) Set(d Entry) bool {
	for i, existing := range c.Entries {
		if existing.Alias == d.Alias {
			c.Entries[i] = d
			return true
		}
	}
	c.Entries = append(c.Entries, d)
	return false
}

// Import merges the entries from another config into the current one.
// It returns the entries that were added and updated.
func (c *Config) Import(other *Config) (added []Entry, updated []Entry) {
	for _, entry := range other.Entries {
		if c.Set(entry) {
			updated = append(updated, entry)
		} else {
			added = append(added, entry)
		}
	}
	return added, updated
}

// Remove removes all entries from the config that match
// any of the specified aliases.
func (c *Config) Remove(aliases ...string) []Entry {
	var removed []Entry
	previous := c.Entries
	c.Clear()
	for _, d := range previous {
		shouldRemove := false
		for _, alias := range aliases {
			if d.Alias == alias {
				shouldRemove = true
				break
			}
		}
		if shouldRemove {
			removed = append(removed, d)
		} else {
			c.Set(d)
		}
	}
	return removed
}

// Clear removes all entries from the config.
func (c *Config) Clear() []Entry {
	removed := c.Entries
	c.Entries = []Entry{}
	return removed
}

// Save writes the config to disk.
func (c *Config) Save() error {
	entries := yaml.MapSlice{}
	for _, d := range c.Entries {
		entries = append(entries, yaml.MapItem{
			Key:   d.Alias,
			Value: d.Port,
		})
	}
	bytes := []byte(strings.TrimSpace(`
# localias config file syntax
#
# 	alias: port
#
# for example,
#
#   bareTLD: 9003 # serves over https and http
#   implicitly_secure.test: 9002 # serves over https and http
#   https://explicit_secure.test: 9000 # serves over https and http
#   http://explicit_insecure.test: 9001 # serves over http only
#
	`) + "\n")
	if len(entries) != 0 {
		entryBytes, err := yaml.Marshal(entries)
		if err != nil {
			return err
		}
		bytes = append(bytes, entryBytes...)
	}
	return os.WriteFile(c.Path, bytes, 0o644)
}

func (Config) CaddyStatePath() string {
	path, err := xdg.StateFile("localias/caddy")
	if err != nil {
		panic(err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return path
}

func (c Config) Caddyfile() string {
	path := c.CaddyStatePath()
	allowedMap := ""
	for _, entry := range c.Entries {
		allowedMap += fmt.Sprintf("		%s 1\n", entry.Host())
	}
	// The `log` global option sets the level of Caddy's default logger,
	// which localias also logs through after Load (see pkg/logging), so
	// this one option quiets both Caddy runtime logs and localias server
	// logs. When not quiet, no log option is emitted and the generated
	// Caddyfile is unchanged.
	logOption := ""
	if c.Quiet {
		logOption = "\n\tlog {\n\t\tlevel ERROR\n\t}"
	}
	global := fmt.Sprintf(strings.TrimSpace(`
{
	admin off
	persist_config off
	local_certs
	ocsp_stapling off
	storage file_system "%s"%s

	pki {
		ca local {
			name "Localias"
			root_cn "Localias Root"
			intermediate_cn "Localias Intermediate"
		}
	}

}
`), path, logOption)
	blocks := []string{global}
	for _, x := range c.Entries {
		blocks = append(blocks, x.Caddyfile())
	}
	// extra newline prevents "caddy fmt" warning in logs
	return strings.Join(blocks, "\n") + "\n"
}

func (c Config) CaddyJSON() ([]byte, []caddyconfig.Warning, error) {
	caddyfile := c.Caddyfile()
	cfgAdapter := caddyconfig.GetAdapter("caddyfile")
	if cfgAdapter == nil {
		return nil, nil, fmt.Errorf("failed to load caddyfile adapater")
	}
	cfgJSON, warnings, err := cfgAdapter.Adapt([]byte(caddyfile), map[string]any{
		"filename": "Caddyfile",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse configuration: %w", err)
	}
	return cfgJSON, warnings, nil
}

func (entry Entry) String() string {
	return fmt.Sprintf("%s: %d", entry.Alias, entry.Port)
}

func (entry Entry) Host() string {
	a, _ := httpcaddyfile.ParseAddress(entry.Alias)
	return a.Host
}

func (entry Entry) Caddyfile() string {
	tls := "# tls disabled"
	a, _ := httpcaddyfile.ParseAddress(entry.Alias)
	// If no scheme is given, default to https.
	if a.Scheme == "" {
		a.Scheme = "https"
	}
	if a.Scheme == "https" {
		tls = strings.TrimSpace(`
	tls {
		on_demand
		issuer internal {
			ca local
		}
	}
`)
	}
	return fmt.Sprintf(strings.TrimSpace(`
%s {
	reverse_proxy localhost:%d
	%s
}
	`), entry.Alias, entry.Port, tls)
}
