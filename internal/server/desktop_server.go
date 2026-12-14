package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"stocks_calculator/internal/server/app"
	"stocks_calculator/internal/server/desktop"
	"stocks_calculator/internal/server/handler"
)

// DesktopServer is a loopback-only server for one desktop application launch.
// The caller must keep its capability private and close the store separately.
type DesktopServer struct {
	server     *http.Server
	listener   net.Listener
	capability string
}

// NewDesktopServer binds an available IPv4 loopback port and creates a fresh
// capability. It does not start serving. The frontend must receive the capability
// through a trusted native bridge, not through an unauthenticated HTTP request.
func NewDesktopServer(store *desktop.Store, market app.MoexApi) (*DesktopServer, error) {
	if store == nil || store.Repository == nil || store.UserID <= 0 {
		return nil, errors.New("invalid desktop store")
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, fmt.Errorf("generate desktop capability: %w", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen on desktop loopback: %w", err)
	}
	capability := hex.EncodeToString(secret[:])
	application := app.New(store.Repository, nil, market)
	routes, err := handler.NewDesktopHandler(application, store.UserID, listener.Addr().String(), capability)
	if err != nil {
		listener.Close()
		return nil, err
	}
	return &DesktopServer{
		server: &http.Server{
			Handler: routes, ReadTimeout: 5 * time.Second, ReadHeaderTimeout: 2 * time.Second,
			WriteTimeout: 40 * time.Second, IdleTimeout: 60 * time.Second,
		},
		listener: listener, capability: capability,
	}, nil
}

// URL is the same-origin base address for the trusted desktop frontend.
func (s *DesktopServer) URL() string { return "http://" + s.listener.Addr().String() }

// Capability is secret launch-specific material; do not log it or put it in a URL.
func (s *DesktopServer) Capability() string { return s.capability }

// Serve serves until shutdown or a listener failure. Call it in a goroutine if needed.
func (s *DesktopServer) Serve() error {
	err := s.server.Serve(s.listener)
	if errors.Is(err, http.ErrServerClosed) || errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}

// Shutdown stops accepting requests and waits for active handlers, including when
// called before Serve. The caller must close the store after handlers finish.
func (s *DesktopServer) Shutdown(ctx context.Context) error {
	err := s.server.Shutdown(ctx)
	closeErr := s.listener.Close()
	if errors.Is(closeErr, net.ErrClosed) {
		closeErr = nil
	}
	return errors.Join(err, closeErr)
}

// Close immediately closes open connections, including if Serve was not called.
func (s *DesktopServer) Close() error {
	err := s.server.Close()
	closeErr := s.listener.Close()
	if errors.Is(closeErr, net.ErrClosed) {
		closeErr = nil
	}
	return errors.Join(err, closeErr)
}
