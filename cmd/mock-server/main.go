package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mojtaba-arvin/remote-vault-contract/internal/mockvault"
)

func main() {
	address := os.Getenv("REMOTE_VAULT_MOCK_ADDR")
	if address == "" {
		address = "127.0.0.1:8090"
	}
	if err := validateLoopbackAddress(address); err != nil {
		log.Fatal(err)
	}
	mock := mockvault.NewWithTestControlToken(os.Getenv("MOCKVAULT_TEST_CONTROL_TOKEN"))
	mock.SeedDeviceListFixtures()
	server := &http.Server{
		Addr:              address,
		Handler:           mock.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Fatal(err)
		}
		if err := <-done; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}

func validateLoopbackAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid REMOTE_VAULT_MOCK_ADDR %q: %w", address, err)
	}
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("mock server must bind to loopback only; got %q", host)
	}
	return nil
}
