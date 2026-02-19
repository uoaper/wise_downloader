package wise

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestGetStatementBuildsPathAndQuery(t *testing.T) {
	var gotPath string
	var gotQuery url.Values

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		_, _ = io.WriteString(w, "ok")
	}))
	defer ts.Close()

	client, err := NewClient(ts.URL, "token", ts.Client())
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 31, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC)

	body, status, err := client.GetStatement(1, 2, "usd", start, end, FormatCSV)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("unexpected status: %d", status)
	}
	if string(body) != "ok" {
		t.Fatalf("unexpected body: %s", string(body))
	}
	if gotPath != "/v1/profiles/1/balance-statements/2/statement.csv" {
		t.Fatalf("unexpected path: %s", gotPath)
	}
	if gotQuery.Get("currency") != "USD" {
		t.Fatalf("unexpected currency: %s", gotQuery.Get("currency"))
	}
	if gotQuery.Get("type") != "COMPACT" {
		t.Fatalf("unexpected type: %s", gotQuery.Get("type"))
	}
}
