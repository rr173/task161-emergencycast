package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task161-emergencycast/internal/httpapi"
	"task161-emergencycast/internal/service"
	"task161-emergencycast/internal/store"
)

func main() {
	dbPath := flag.String("db", "emergencycast.db", "SQLite database path")
	address := flag.String("addr", ":8080", "HTTP address")
	smoke := flag.Bool("smoke-test", false, "run deterministic self-check and exit")
	flag.Parse()

	if *smoke {
		if err := service.RunFullDemo(); err != nil {
			log.Fatal(err)
		}
		fmt.Fprintln(os.Stdout, "smoke test exited 0")
		return
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	app := service.New(st)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	counts, err := app.Recover(ctx)
	if err != nil {
		log.Fatalf("recover: %v", err)
	}
	log.Printf("recovered state: %v", counts)

	server := &http.Server{
		Addr:              *address,
		Handler:           httpapi.New(app).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("emergencycast listening on %s", *address)
	log.Fatal(server.ListenAndServe())
}
