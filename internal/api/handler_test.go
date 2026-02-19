package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wise_downloader/internal/wise"
)

func TestHealth(t *testing.T) {
	ws := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "[]")
	}))
	defer ws.Close()

	client, err := wise.NewClient(ws.URL, "token", ws.Client())
	if err != nil {
		t.Fatalf("client init failed: %v", err)
	}

	server := NewServer(client, Defaults{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	server.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected response: %s", rr.Body.String())
	}
}
