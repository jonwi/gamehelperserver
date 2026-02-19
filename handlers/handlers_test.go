package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gamehelper/config"
	"gamehelper/handlers"
	"gamehelper/pdf"
)

type mockGeminiClient struct {
	response string
	err      error
}

func (m *mockGeminiClient) AskBoardGameQuestion(ctx context.Context, game, question, language string, pdfData []byte) (string, error) {
	return m.response, m.err
}

func TestAskBoardGameHandler(t *testing.T) {
	mockClient := &mockGeminiClient{
		response: "Yes, you can make a donation when you upgrade the card.",
	}
	handlers.SetGeminiClient(mockClient)
	handlers.SetPDFManager(nil)

	cfg := &config.Config{
		AllowedGames: []string{"Ark Nova", "Catan"},
	}
	handlers.SetConfig(cfg)

	mux := handlers.SetupRoutes()

	t.Run("missing game returns error", func(t *testing.T) {
		req := handlers.AskRequest{Question: "test?"}
		body, _ := json.Marshal(req)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/ask", bytes.NewReader(body)))

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rr.Code)
		}
	})

	t.Run("missing question returns error", func(t *testing.T) {
		req := handlers.AskRequest{Game: "Catan"}
		body, _ := json.Marshal(req)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/ask", bytes.NewReader(body)))

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rr.Code)
		}
	})

	t.Run("game not allowed returns error", func(t *testing.T) {
		req := handlers.AskRequest{Game: "Monopoly", Question: "How do I win?"}
		body, _ := json.Marshal(req)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/ask", bytes.NewReader(body)))

		if rr.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", rr.Code)
		}
	})

	t.Run("ark nova happy path", func(t *testing.T) {
		req := handlers.AskRequest{Game: "Ark Nova", Question: "Can I make a donation when I upgrade the card with the action that i was using?"}
		body, _ := json.Marshal(req)

		t.Logf("Request body: %s", body)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/ask", bytes.NewReader(body)))

		t.Logf("Response status: %d", rr.Code)
		t.Logf("Response body: %s", rr.Body.String())

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}

		var resp map[string]string
		json.Unmarshal(rr.Body.Bytes(), &resp)
		if resp["answer"] != "Yes, you can make a donation when you upgrade the card." {
			t.Errorf("expected answer, got '%s'", resp["answer"])
		}
	})

	t.Run("unsupported language returns error", func(t *testing.T) {
		req := handlers.AskRequest{Game: "Ark Nova", Question: "How do you win?", Language: "fr"}
		body, _ := json.Marshal(req)

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/ask", bytes.NewReader(body)))

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rr.Code)
		}
	})
}

func TestHealthHandler(t *testing.T) {
	mux := handlers.SetupRoutes()

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest("GET", "/health", nil))

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var resp map[string]string
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %s", resp["status"])
	}
}

func TestPDFManager(t *testing.T) {
	mgr := pdf.NewManager()

	mgr.Store("Catan", "en", []byte("test pdf data"))

	if !mgr.Exists("Catan", "en") {
		t.Error("expected Catan (en) to exist")
	}

	if mgr.Exists("Monopoly", "en") {
		t.Error("expected Monopoly to not exist")
	}

	data := mgr.Get("Catan", "en")
	if string(data) != "test pdf data" {
		t.Errorf("expected 'test pdf data', got '%s'", string(data))
	}

	if mgr.Exists("Catan", "de") {
		t.Error("expected Catan (de) to not exist")
	}
}
