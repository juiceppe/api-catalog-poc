package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/goose-org/catalog-lib/catalog"
)

func main() {
	dataPath := flag.String("data", defaultPath("GOOSE_DATA_PATH", "./data/catalog.json"), "path to catalog.json")
	addr := flag.String("addr", defaultPath("GOOSE_ADDR", ":8080"), "host:port to listen on")
	seed := flag.Bool("seed", false, "if set, populate the store with sample APIs on startup (skips entries that already exist)")
	flag.Parse()

	store, err := catalog.NewJSONStore(*dataPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}

	if *seed {
		seeded := 0
		for _, api := range catalog.Seed() {
			if err := store.Create(context.Background(), api); err != nil {
				if errors.Is(err, catalog.ErrDuplicate) {
					continue
				}
				log.Fatalf("seed: %v", err)
			}
			seeded++
		}
		log.Printf("seed: inserted %d / %d sample APIs", seeded, len(catalog.Seed()))
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	registerRoutes(r, store)

	log.Printf("goose-org catalog API listening on %s, data=%s", *addr, *dataPath)
	if err := r.Run(*addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func defaultPath(envKey, fallback string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return fallback
}

func registerRoutes(r *gin.Engine, store catalog.Store) {
	r.GET("/health", healthHandler)

	r.POST("/spec/parse", parseSpecAPI)

	r.GET("/apis", listAPIs(store))
	r.POST("/apis", createAPI(store))
	r.GET("/apis/:id", getAPI(store))
	r.PUT("/apis/:id", updateAPI(store))
	r.DELETE("/apis/:id", deleteAPI(store))
	r.GET("/apis/:id/score", scoreAPI(store))
	r.GET("/apis/:id/catalog-info", catalogInfoAPI(store))
}
