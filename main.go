package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	wishtea "charm.land/wish/v2/bubbletea"
	wishlog "charm.land/wish/v2/logging"
	wishrecover "charm.land/wish/v2/recover"
)

const (
	host        = "0.0.0.0"
	defaultPort = "22"
)

func main() {
	if err := run(); err != nil {
		log.Error("Server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := listenPort()
	keyPath := hostKeyPath()
	server, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(keyPath),
		wish.WithIdleTimeout(10*time.Minute),
		wish.WithMiddleware(
			wishtea.Middleware(teaHandler),
			activeterm.Middleware(),
			wishlog.StructuredMiddleware(),
			wishrecover.Middleware(),
		),
	)
	if err != nil {
		return fmt.Errorf("create server: %w", err)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	serveErr := make(chan error, 1)
	log.Info("Starting SSH server", "host", host, "port", port, "key", keyPath)
	go func() {
		serveErr <- server.ListenAndServe()
	}()

	select {
	case <-signals:
		log.Info("Stopping SSH server")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

func listenPort() string {
	if p := os.Getenv("SSH_PORT"); p != "" {
		return p
	}
	return defaultPort
}

func hostKeyPath() string {
	if p := os.Getenv("SSH_HOST_KEY"); p != "" {
		return p
	}
	candidates := []string{"/.ssh/ssh", ".ssh/ssh", "ssh"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	if fi, err := os.Stat("/.ssh"); err == nil && fi.IsDir() {
		return "/.ssh/ssh"
	}
	return ".ssh/ssh"
}
