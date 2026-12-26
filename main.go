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

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("No DB_URL set")
	}

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("Must set PLATFORM variable in env")
	}

	secretValue := os.Getenv("SECRET")
	if secretValue == "" {
		log.Fatal("No SECRET set for database")
	}

	polkaKeyValue := os.Getenv("POLKA_KEY")
	if polkaKeyValue == "" {
		log.Fatal("No POLKA_KEY set for database")
	}

	db, err := sql.Open("postgres", dbURL)
	dbQueries := database.New(db)

	apiCfg := &apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries:      dbQueries,
		platform:       platform,
		secret:         secretValue,
		polkaKey:       polkaKeyValue,
	}

	mux := http.NewServeMux()

	handlerApp := http.StripPrefix("/app", http.FileServer(http.Dir(rootPath)))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(handlerApp))

	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerSaveChirp)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerDeleteOneChirp)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetOneChirp)
	mux.HandleFunc("GET /api/healthz", handlerCheckReady)
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerPromoteRed)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefreshAccess)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevokeRefresh)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	mux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)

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
