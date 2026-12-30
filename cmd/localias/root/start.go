package root

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/peterldowns/localias/cmd/localias/shared"
	"github.com/peterldowns/localias/pkg/config"
	"github.com/peterldowns/localias/pkg/daemon"
	"github.com/peterldowns/localias/pkg/logging"
)

var startCmd = &cobra.Command{ //nolint:gochecknoglobals
	Use:     "start",
	Aliases: []string{"reload", "restart"},
	Short:   "start the proxy server as a daemon process",
	Long: shared.Example(`
Apply the current configuration and start the proxy server as a daemon process.
- If the daemon is not running, starts a new one.
- If the daemon is already running, replaces it with a new one.
	`),
	RunE: startImpl,
}

func startImpl(_ *cobra.Command, _ []string) error {
	// Warn if the daemon was already running
	existing, err := daemon.Status()
	if err != nil {
		return err
	}
	if existing != nil {
		logging.Logger().Info(
			"replacing existing daemon",
			zap.Int("pid", existing.Pid),
		)
	}
	// Apply the config to /etc/hosts
	hctl := shared.Controller()
	cfg := shared.Config()
	if err := config.Apply(hctl, cfg); err != nil {
		return err
	}
	// Start the daemon with the new config.
	return daemon.Start(cfg)
}

func init() {
	Command.AddCommand(startCmd)
}
