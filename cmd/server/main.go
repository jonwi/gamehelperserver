package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gamehelper/config"
	"gamehelper/gemini"
	"gamehelper/handlers"
	"gamehelper/middleware"
	"gamehelper/pdf"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: No .env file found")
	}

	cfg := config.Load()

	handlers.SetConfig(cfg)

	geminiClient, err := gemini.NewClient(cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}
	handlers.SetGeminiClient(geminiClient)

	pdfManager := pdf.NewManager()
	if err := loadManuals(pdfManager, "manuals"); err != nil {
		log.Printf("Warning: Failed to load manuals: %v", err)
	}
	handlers.SetPDFManager(pdfManager)

	mux := handlers.SetupRoutes()

	handler := middleware.Logging(mux)

	addr := "0.0.0.0:" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func loadManuals(mgr *pdf.Manager, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		gameName := entry.Name()
		gameDir := filepath.Join(dir, gameName)

		files, err := os.ReadDir(gameDir)
		if err != nil {
			continue
		}

		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".pdf") {
				continue
			}

			language := strings.TrimSuffix(file.Name(), ".pdf")
			if language != "en" && language != "de" {
				log.Printf("Warning: Skipping unknown language file %s/%s", gameName, file.Name())
				continue
			}

			data, err := os.ReadFile(filepath.Join(gameDir, file.Name()))
			if err != nil {
				log.Printf("Warning: Failed to read PDF %s/%s: %v", gameName, file.Name(), err)
				continue
			}
			mgr.Store(gameName, language, data)
			log.Printf("Loaded manual for: %s (%s)", gameName, language)
		}
	}

	return nil
}
