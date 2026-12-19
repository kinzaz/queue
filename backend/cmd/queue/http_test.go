package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectInvalidJobs(t *testing.T) {
	for _, invalid := range []string{
		`{}`, `null`, `not json`, `{"text":123}`, `{"text":"  \t"}`,
		`{"text":"a\u0000b"}`, `{"text":"a","other":1}`, `{"text":"a"} {}`,
		`{"text":"` + strings.Repeat("ж", 161) + `"}`,
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/jobs", strings.NewReader(invalid))
		jobsHandler(nil)(w, req)
		var reply map[string]string
		if w.Code != http.StatusBadRequest || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply["error"] == "" {
			t.Errorf("body %q: got %d %s", invalid, w.Code, w.Body)
		}
	}
}

func TestDatabaseUnavailable(t *testing.T) {
	// Закрытый пул позволяет проверить ошибки БД без запущенного PostgreSQL.
	db, err := sql.Open("pgx", "postgres://localhost/queue")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	mux := healthRoutes(db)
	mux.HandleFunc("/api/jobs", jobsHandler(db))
	for _, tt := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/livez", "", 200},
		{"GET", "/readyz", "", 503},
		{"GET", "/api/jobs", "", 503},
		{"POST", "/api/jobs", `{"text":" ` + strings.Repeat("я", 160) + ` "}`, 503},
		{"DELETE", "/api/jobs", "", 405},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
		if w.Code != tt.want || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s %s: got %d %s, want %d with JSON", tt.method, tt.path, w.Code, w.Body, tt.want)
		}
	}
}
