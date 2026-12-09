package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/BooperDCSS/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	const port = "8080"
	rootPath := "."

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dbURL := os.Getenv("DB_URL")

	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)
	platform := os.Getenv("PLATFORM")

	if platform == "" {
		log.Fatal("Must set PLATFORM variable in env")
	}

	apiCfg := &apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries:      dbQueries,
		platform:       platform,
	}

	mux := http.NewServeMux()

	handlerApp := http.StripPrefix("/app", http.FileServer(http.Dir(rootPath)))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(handlerApp))

	mux.HandleFunc("GET /api/healthz", handlerCheckReady)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetOneChirp)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerSaveChirp)
	mux.HandleFunc("POST /api/login", apiCfg.handlerCreateUser) // add correct handler
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)

	myServer := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	fmt.Printf("Serving on port %q\n", port)

	err = myServer.ListenAndServe()

	if err != nil {
		log.Fatalf("Error on myServer: %v", err)
	}

}
