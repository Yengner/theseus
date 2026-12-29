package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/Yengner/theseus/internal/hub"
	"github.com/Yengner/theseus/internal/key"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7070", "address to listen on")
	dbPath := flag.String("db", "theseus.db", "database file")
	flag.Parse()
	secret, err := key.Load()
	if err != nil {
		log.Fatal(err)
	}


	h, err := hub.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer h.Close()

	srv := &http.Server{
		Addr:         *addr,
		Handler:      hub.RequireKey(secret, h.Handler()),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
