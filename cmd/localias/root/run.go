package root

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/peterldowns/localias/cmd/localias/shared"
	"github.com/peterldowns/localias/pkg/config"
	"github.com/peterldowns/localias/pkg/daemon"
	"github.com/peterldowns/localias/pkg/logging"
	"github.com/peterldowns/localias/pkg/server"
)

var runCmd = &cobra.Command{ //nolint:gochecknoglobals
	Use:   "run",
	Short: "run the proxy server in the foreground",
	RunE:  runImpl,
}

var runFlags struct { //nolint:gochecknoglobals
	Quiet *bool
}

func runImpl(_ *cobra.Command, _ []string) error {
	// Apply the config to /etc/hosts
	hctl := shared.Controller()
	cfg := shared.Config()
	cfg.Quiet = *runFlags.Quiet
	if err := config.Apply(hctl, cfg); err != nil {
		return err
	}
	// If the daemon is already running, log that this instance is
	// replacing it, then kill it so this instance can run instead.
	existing, err := daemon.Status()
	if err != nil {
		return err
	}
	if existing != nil {
		// This logs before caddy.Load applies the configured log level,
		// so gate on quiet explicitly; after startup, the shared
		// logger's level does this for us.
		if !cfg.Quiet {
			logging.Logger().Info(
				"replacing existing daemon",
				zap.Int("pid", existing.Pid),
			)
		}
		if err := daemon.Kill(); err != nil {
			return err
		}
	}
	// Start the servers.
	instance := &server.Server{Config: cfg}
	if err := instance.Start(); err != nil {
		return err
	}
	// Loop and run until sigint/sigterm/sigabrt
	server.WaitForExitSignal()
	return nil
}

func init() {
	runFlags.Quiet = runCmd.Flags().BoolP(
		"quiet", "q", false,
		"set the server log level to error (suppresses info and warn logs)",
	)
	Command.AddCommand(runCmd)
}
