package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/Yengner/mini-apollo/internal/hub"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7070", "address to listen on")
	flag.Parse()

	srv := &http.Server{
		Addr:         *addr,
		Handler:      hub.New().Handler(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
