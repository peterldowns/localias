package server

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/caddyserver/caddy/v2"
	// enable all the default plugins and modules for caddy
	_ "github.com/caddyserver/caddy/v2/modules/standard"

	"github.com/hashicorp/mdns"
	"go.uber.org/zap"

	"github.com/peterldowns/localias/pkg/config"
	"github.com/peterldowns/localias/pkg/logging"
)

func WaitForExitSignal() {
	quitChannel := make(chan os.Signal, 1)
	signal.Notify(quitChannel, syscall.SIGINT, syscall.SIGTERM, syscall.SIGABRT)
	<-quitChannel
}

type Server struct {
	Config     *config.Config
	MDNSServer *mdns.Server
}

func (s *Server) Start() error {
	if err := s.StartCaddy(); err != nil {
		return err
	}
	return s.StartMDNS()
}

func (s *Server) StartCaddy() error {
	// Start (or restart) the global Caddy service and load the current
	// configuration.
	cfgJSON, _, err := s.Config.CaddyJSON()
	if err != nil {
		return err
	}
	return caddy.Load(cfgJSON, false)
}

func (s *Server) StartMDNS() error {
	var err error
	s.MDNSServer, err = newMDNSServer(s.Config.Entries)
	if err != nil {
		// An error, not a warning: a .local alias the user configured
		// is not being served, so this stays visible under --quiet.
		logging.Logger().Error("failed to start mDNS server", zap.Error(err))
	}
	return nil
}

func (s *Server) Stop() error {
	if err := caddy.Stop(); err != nil {
		return err
	}
	if s.MDNSServer != nil {
		if err := s.MDNSServer.Shutdown(); err != nil {
			return err
		}
		s.MDNSServer = nil
	}
	return nil
}
