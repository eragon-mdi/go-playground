package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	ErrListenAndServe = "server failed to start"
	ErrShutdown       = "server shutdown failed"
)

type Server interface {
	Start() error
	GracefulShutdown(context.Context) error
	WaitingShutdownSignal()
}

type server struct {
	*http.Server
}

func New(ctx context.Context, rHandler http.Handler, cfg cfgServer) Server {
	return server{
		Server: &http.Server{
			Addr:              fmt.Sprintf("%s:%s", cfg.Address(), cfg.Port()),
			Handler:           rHandler,
			ReadTimeout:       cfg.ReadTimeout(),
			WriteTimeout:      cfg.WriteTimeout(),
			ReadHeaderTimeout: cfg.ReadHeaderTimeout(),
			IdleTimeout:       cfg.IdleTimeout(),
			BaseContext: func(net.Listener) context.Context {
				return ctx
			},
		},
	}
}

func (s server) Start() error {
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("%s %w", ErrListenAndServe, err)
	}

	return nil
}

func (s server) GracefulShutdown(ctx context.Context) error {
	if err := s.Shutdown(ctx); err != nil {
		return fmt.Errorf("%s %w", ErrShutdown, err)
	}

	return nil
}

func (s server) WaitingShutdownSignal() {
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)

	<-done
}

type cfgServer interface {
	Address() string
	Port() string
	ReadTimeout() time.Duration
	WriteTimeout() time.Duration
	ReadHeaderTimeout() time.Duration
	IdleTimeout() time.Duration
}
