package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdulba7i/ecom-tech/inits"
	"github.com/abdulba7i/ecom-tech/internal/routes"
)

func main() {
	/* init store */
	store := inits.Store()

	/* init service */
	service := inits.Service(store)

	/* init handler */
	handler := inits.Handler(service)

	/* init router */
	router := routes.NewRouter(handler)

	/* http server with timeouts */
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("server is starting on port :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(fmt.Errorf("server error: %w", err))
		}
	}()

	<-ctx.Done()
	fmt.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Println("server forced to shutdown:", err)
	}

	fmt.Println("server exited properly")
}
