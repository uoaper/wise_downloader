package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wise_downloader/internal/wise"
)

type Defaults struct {
	ProfileID *int64
	AccountID *int64
}

type Server struct {
	wiseClient *wise.Client
	defaults   Defaults
}

func NewServer(wiseClient *wise.Client, defaults Defaults) *Server {
	return &Server{wiseClient: wiseClient, defaults: defaults}
}

type statementRequest struct {
	ProfileID     *int64 `json:"profile_id"`
	AccountID     *int64 `json:"account_id"`
	Currency      string `json:"currency"`
	IntervalStart string `json:"interval_start"`
	IntervalEnd   string `json:"interval_end"`
	Format        string `json:"format"`
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /profiles", s.handleProfiles)
	mux.HandleFunc("GET /profiles/", s.handleBalances)
	mux.HandleFunc("POST /statements", s.handleStatement)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleProfiles(w http.ResponseWriter, _ *http.Request) {
	body, status, err := s.wiseClient.GetProfiles()
	if err != nil {
		respondRawError(w, status, body, err)
		return
	}
	respondRawJSON(w, http.StatusOK, body)
}

func (s *Server) handleBalances(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/balances") {
		http.NotFound(w, r)
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/profiles/")
	profilePart := strings.TrimSuffix(trimmed, "/balances")
	profileID, err := strconv.ParseInt(profilePart, 10, 64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "invalid profile_id"})
		return
	}

	body, status, callErr := s.wiseClient.GetBalances(profileID)
	if callErr != nil {
		respondRawError(w, status, body, callErr)
		return
	}
	respondRawJSON(w, http.StatusOK, body)
}

func (s *Server) handleStatement(w http.ResponseWriter, r *http.Request) {
	var req statementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "invalid JSON body"})
		return
	}
	if req.Format == "" {
		req.Format = string(wise.FormatJSON)
	}

	profileID := req.ProfileID
	accountID := req.AccountID
	if profileID == nil {
		profileID = s.defaults.ProfileID
	}
	if accountID == nil {
		accountID = s.defaults.AccountID
	}
	if profileID == nil || accountID == nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "profile_id and account_id are required"})
		return
	}

	if len(req.Currency) != 3 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "currency must be 3-letter ISO code"})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.IntervalStart)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "interval_start must be YYYY-MM-DD"})
		return
	}
	endDate, err := time.Parse("2006-01-02", req.IntervalEnd)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "interval_end must be YYYY-MM-DD"})
		return
	}

	intervalStart := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC)

	format := wise.StatementFormat(strings.ToLower(req.Format))
	if format != wise.FormatJSON && format != wise.FormatCSV && format != wise.FormatPDF {
		respondJSON(w, http.StatusBadRequest, map[string]string{"detail": "format must be json, csv, or pdf"})
		return
	}

	body, status, callErr := s.wiseClient.GetStatement(*profileID, *accountID, req.Currency, intervalStart, intervalEnd, format)
	if callErr != nil {
		respondRawError(w, status, body, callErr)
		return
	}

	contentType := map[wise.StatementFormat]string{
		wise.FormatJSON: "application/json",
		wise.FormatCSV:  "text/csv",
		wise.FormatPDF:  "application/pdf",
	}[format]
	filename := fmt.Sprintf("wise_statement_%s_%s_%s.%s", strings.ToLower(req.Currency), req.IntervalStart, req.IntervalEnd, format)

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondRawJSON(w http.ResponseWriter, status int, payload []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

func respondRawError(w http.ResponseWriter, status int, payload []byte, err error) {
	if len(payload) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(payload)
		return
	}
	respondJSON(w, status, map[string]string{"detail": err.Error()})
}
