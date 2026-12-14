package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Run serves until cancellation or a listener failure and drains in-flight requests.
func Run(ctx context.Context, server *http.Server, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		server.Close()
		return err
	}
	return nil
}
