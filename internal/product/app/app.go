package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/internal/product/entity"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const (
	readTimeout     = 15 * time.Second
	writeTimeout    = 15 * time.Second
	idleTimeout     = 60 * time.Second
	shutdownTimeout = 5 * time.Second
)

func Run(cfg *config.Config) {
	l := logger.New(cfg.Level)
	l.Info("Init %s %s", cfg.Name, cfg.Version)

	// Repository
	// ...

	// Use case
	// ...

	// HTTP Server
	srv := newHTTPServer(cfg, l)

	go func() {
		l.Info("server start at http://%s", srv.Addr)

		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.Fatal("http server: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err := srv.Shutdown(ctx)
	if err != nil {
		l.Error("http server shutdown: %s", err)
	}
}

func newHTTPServer(cfg *config.Config, l *logger.Logger) *http.Server {
	router := mux.NewRouter()
	router.HandleFunc("/v1/api/item-types", getItemTypes(l)).Methods(http.MethodGet)

	return &http.Server{
		Handler:      router,
		Addr:         net.JoinHostPort(cfg.Host, cfg.Port),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}
}

func getItemTypes(l *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		l.Info("GET: getItemTypes")

		itemTypeDtos := []entity.ItemTypeDto{
			{Name: "CAPPUCCINO", Type: 0},
			{Name: "COFFEE_BLACK", Type: 1},
			{Name: "COFFEE_WITH_ROOM", Type: 2},
			{Name: "ESPRESSO", Type: 3},
			{Name: "ESPRESSO_DOUBLE", Type: 4},
			{Name: "LATTE", Type: 5},
			{Name: "CAKEPOP", Type: 6},
			{Name: "CROISSANT", Type: 7},
			{Name: "MUFFIN", Type: 8},
			{Name: "CROISSANT_CHOCOLATE", Type: 9},
		}

		responseWithJSON(w, l, http.StatusOK, itemTypeDtos)
	}
}

func responseWithJSON(w http.ResponseWriter, l *logger.Logger, code int, payload any) {
	res, err := json.Marshal(payload)
	if err != nil {
		l.Error("couldn't marshal response: %s", err)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	_, err = w.Write(res)
	if err != nil {
		l.Error("couldn't write response: %s", err)
	}
}
