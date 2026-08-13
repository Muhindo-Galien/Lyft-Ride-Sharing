package main

import (
	"net/http"
	"log"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"ride-sharing/shared/env"
	h "ride-sharing/services/trip-service/internal/infrastructure/http"
)

func main() {
	var (
		httpAddr = env.GetString("HTTP_ADDR", ":8083")
	)

	// create out router
	mux := http.NewServeMux()

	inmemRepo := repository.NewInmemRepository()

	svc := service.NewService(inmemRepo)

	// fare := &domain.RideFareModel{
	// 	UserID: "42",
	// }

	// t, err := svc.CreateTrip(ctx, fare)

	httpHandler :=  h.HttpHandler{Service: svc}

	mux.HandleFunc("POST /preview",httpHandler.HandleTripPreview)

	// create a server
	server := &http.Server{
		Addr:httpAddr,
		Handler: mux,
	}

	if err:= server.ListenAndServe(); err!= nil{
		log.Printf("Failed to start the HTTP server with error %v",err)
	}

}
