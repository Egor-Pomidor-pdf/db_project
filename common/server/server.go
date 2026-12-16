package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
)

// Run binds both listeners before accepting requests and drains both on shutdown.
func Run(ctx context.Context, public *http.Server, internal *grpc.Server, addr string, timeout time.Duration) error {
	rpcListener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("gRPC listen: %w", err)
	}
	httpListener, err := net.Listen("tcp", public.Addr)
	if err != nil {
		rpcListener.Close()
		return fmt.Errorf("HTTP listen: %w", err)
	}
	done := make(chan error, 2)
	go func() { done <- internal.Serve(rpcListener) }()
	go func() { done <- public.Serve(httpListener) }()
	select {
	case <-ctx.Done():
	case err = <-done:
		if errors.Is(err, http.ErrServerClosed) || errors.Is(err, grpc.ErrServerStopped) {
			err = nil
		}
	}
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	stopped := make(chan struct{})
	go func() { internal.GracefulStop(); close(stopped) }()
	if shutdownErr := public.Shutdown(drain); shutdownErr != nil {
		public.Close()
		err = errors.Join(err, shutdownErr)
	}
	select {
	case <-stopped:
	case <-drain.Done():
		internal.Stop()
		err = errors.Join(err, drain.Err())
	}
	return err
}
