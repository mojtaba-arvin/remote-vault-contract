package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mojtaba-arvin/remote-vault-contract/internal/mockvault"
)

func main() {
	address := os.Getenv("REMOTE_VAULT_MOCK_ADDR")
	if address == "" { address = ":8090" }
	server := &http.Server{Addr: address, Handler: mockvault.New().Handler(), ReadHeaderTimeout: 5*time.Second, IdleTimeout: 30*time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error,1)
	go func(){ done <- server.ListenAndServe() }()
	select {
	case err:=<-done:
		if err!=nil && !errors.Is(err,http.ErrServerClosed) { log.Fatal(err) }
	case <-ctx.Done():
		shutdown,cancel:=context.WithTimeout(context.Background(),5*time.Second); defer cancel()
		if err:=server.Shutdown(shutdown); err!=nil { log.Fatal(err) }
		if err:=<-done; err!=nil && !errors.Is(err,http.ErrServerClosed) { log.Fatal(err) }
	}
}
