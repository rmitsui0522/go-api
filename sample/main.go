package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/signal"

	"github.com/gorilla/mux"
)

func main() {

	server := &http.Server{
		Addr:    ":" + os.Getenv("PORT"),
		Handler: handler(),
	}

	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt)

		<-stop
		logger.Info("Shutting down...")

		if err := server.Shutdown(context.Background()); err != nil {
			logger.Error("server.Shutdown() failed: " + err.Error())
		}

		logger.Info("Server stopped.")
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		logger.Fatal("server.ListenAndServe() failed: " + err.Error())
	}
}

func handler() http.Handler {
	// initialize routers
	api := mux.NewRouter()

	// register routes
	api.HandleFunc("/health", health).Methods("GET")

	return api
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	body := map[string]string{"message": "Hello, sample api.", "version": "1.0.0"}

	json.NewEncoder(w).Encode(body)
}
