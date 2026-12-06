package main

import (
	"context"
	"log"
	"net/http"

	_ "github.com/joho/godotenv/autoload"

	"imgcrawler/internal/config"
	"imgcrawler/internal/crawler"
	"imgcrawler/internal/imaging"
	"imgcrawler/internal/storage"
	"imgcrawler/internal/web"
)

func main() {
	cfg := config.Load()
	opts, err := config.ParseFlags()
	if err != nil {
		log.Fatal(err)
	}

	store, err := storage.Open(cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	if err := store.Migrate(); err != nil {
		log.Fatal(err)
	}

	if len(opts.URLs) > 0 {
		processor, err := imaging.New(cfg.ThumbsDir)
		if err != nil {
			log.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
		engine := crawler.New(opts.Workers, opts.External, cfg.RenderWait, processor, store)
		err = engine.Run(ctx, opts.URLs)
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		log.Println("crawling finished")
	}

	server := web.New(store, cfg.ThumbsDir)
	log.Printf("listening on %s", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, server.Handler()))
}
