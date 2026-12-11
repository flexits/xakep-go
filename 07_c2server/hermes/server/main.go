package main

import (
	"context"
	"fmt"

	"hermes/server/internal/handlers"
	"hermes/server/internal/repositories"
	"hermes/server/internal/services"

	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	beaconRepo := repositories.NewBeaconInfoInmemoryRepo()
	beaconService := services.NewBeaconInfoService(beaconRepo)
	commandsService := services.NewCommandQueueService()
	dockHandler := handlers.NewDockHandler(beaconService, commandsService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", homeHandler)
	mux.HandleFunc("POST /dock", dockHandler.HandleDock)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("Starting server on %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server died: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("Exiting...")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown failed: %v", err)
	}

	printBeaconsInfo(beaconService)
}

func homeHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "Hermes")
	// ctx := r.Context() // from BaseContext
}

func printBeaconsInfo(s *services.BeaconInfoService) {
	records, err := s.GetAll()
	if err != nil {
		return
	}
	for _, r := range records {
		fmt.Printf("%d: Beacon 0x%04X seen at %s with %d\n",
			r.Id, r.BeaconId, r.LastSeen.Format(time.DateTime), r.LastPayload)
	}
}
