package main

import (
	"log"
	"net/http"

	"wise_downloader/internal/api"
	"wise_downloader/internal/config"
	"wise_downloader/internal/wise"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	wiseClient, err := wise.NewClient(cfg.WiseAPIBaseURL, cfg.WiseAPIToken, nil)
	if err != nil {
		log.Fatalf("wise client error: %v", err)
	}

	server := api.NewServer(wiseClient, api.Defaults{
		ProfileID: cfg.DefaultProfileID,
		AccountID: cfg.DefaultAccountID,
	})

	addr := ":" + cfg.Port
	log.Printf("wise downloader started on %s", addr)
	if err := http.ListenAndServe(addr, server.Routes()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
