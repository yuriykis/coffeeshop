package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const (
	listenAddr        = ":8080"
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
	maxBodyBytes      = 1 << 20
)

func main() {
	l := logger.New("debug")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	err := run(ctx, l)

	stop()

	if err != nil {
		l.Fatal("proxy: %s", err)
	}
}

func run(ctx context.Context, l *logger.Logger) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest(l))

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	stop := context.AfterFunc(ctx, func() {
		l.Info("shutting down")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			shutdownTimeout,
		)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			l.Error("shutdown server: %s", err)
		}
	})
	defer stop()

	l.Info("proxy listening on %s", listenAddr)

	err := srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func handleRequest(l *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			l.Error(
				"read body (%q %q): %s",
				r.Method,
				r.URL.RequestURI(),
				err,
			)
			http.Error(w, "invalid request body", http.StatusBadRequest)

			return
		}

		l.Info("%q %q body=%q", r.Method, r.URL.RequestURI(), body)

		w.WriteHeader(http.StatusOK)
	}
}
