package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"gamehelper/config"
	"gamehelper/gemini"
	"gamehelper/pdf"
)

var geminiClient gemini.GeminiClient
var pdfManager *pdf.Manager
var cfg *config.Config

var supportedLanguages = map[string]bool{
	"en": true,
	"de": true,
}

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /api/hello", helloHandler)
	mux.HandleFunc("POST /api/ask", askBoardGameHandler)

	return mux
}

func SetGeminiClient(client gemini.GeminiClient) {
	geminiClient = client
}

func SetPDFManager(manager *pdf.Manager) {
	pdfManager = manager
}

func SetConfig(config *config.Config) {
	cfg = config
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Hello from gamehelper!"})
}

type AskRequest struct {
	Game     string `json:"game"`
	Question string `json:"question"`
	Language string `json:"language"`
}

func askBoardGameHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[ASK] Request received")

	if geminiClient == nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Gemini client not configured"})
		return
	}

	var req AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	log.Printf("[ASK] Game: %s, Language: %s, Question: %s", req.Game, req.Language, req.Question)

	if req.Game == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Game is required"})
		return
	}

	if cfg != nil && !cfg.IsGameAllowed(req.Game) {
		w.WriteHeader(http.StatusForbidden)
		if cfg.AllowedGames == nil || len(cfg.AllowedGames) == 0 {
			json.NewEncoder(w).Encode(map[string]string{"error": "No games configured"})
		} else {
			json.NewEncoder(w).Encode(map[string]string{"error": "Game not allowed"})
		}
		return
	}

	if req.Question == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Question is required"})
		return
	}

	language := req.Language
	if language == "" {
		language = "en"
	}

	if !supportedLanguages[language] {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Language not supported. Supported: en, de"})
		return
	}

	var pdfData []byte
	hasPDF := false
	if pdfManager != nil && pdfManager.Exists(req.Game, language) {
		pdfData = pdfManager.Get(req.Game, language)
		hasPDF = true
	}

	log.Printf("[ASK] Using PDF: %v", hasPDF)

	answer, err := geminiClient.AskBoardGameQuestion(r.Context(), req.Game, req.Question, language, pdfData)
	if err != nil {
		log.Printf("[ASK] Error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Printf("[ASK] Success - Answer length: %d", len(answer))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"answer": answer})
}
