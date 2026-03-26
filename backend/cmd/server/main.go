package main

import (
	"log"
	"net/http"
	"os"

	"github.com/course-archive-explorer/backend/internal/api"
	"github.com/course-archive-explorer/backend/internal/models"
)

func main() {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me"
		log.Println("warning: JWT_SECRET not set, using default")
	}
	addr := os.Getenv("PORT")
	if addr == "" {
		addr = "8080"
	}
	if addr[0] != ':' {
		addr = ":" + addr
	}

	db, err := models.InitDB(dataDir)
	if err != nil {
		log.Fatal(err)
	}

	if seedEmail := os.Getenv("SEED_EMAIL"); seedEmail != "" {
		seedPass := os.Getenv("SEED_PASSWORD")
		if seedPass == "" {
			log.Println("warning: SEED_EMAIL set but SEED_PASSWORD is empty, skipping seed")
		} else {
			models.EnsureSeedUser(db, seedEmail, seedPass)
		}
	}

	s := &api.Server{
		DB:        db,
		JWTSecret: jwtSecret,
		DataDir:   dataDir,
	}

	log.Printf("listening on %s data_dir=%s", addr, dataDir)
	if err := http.ListenAndServe(addr, s.Router()); err != nil {
		log.Fatal(err)
	}
}
