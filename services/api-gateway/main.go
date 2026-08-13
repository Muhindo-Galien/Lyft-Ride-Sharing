package main

import (
	"log"
	"net/http"

	"ride-sharing/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
)

func main() {
	log.Println("Starting API Gateway")

	// create out router
	mux := http.NewServeMux()
	
	mux.HandleFunc("POST /trip/preview", handlePreviewTrip)
	
	// create a server
	server := &http.Server{
		Addr:httpAddr,
		Handler: mux,
	}

	if err:= server.ListenAndServe(); err!= nil{
		log.Printf("Failed to start the HTTP server with error %v",err)
	}
}
