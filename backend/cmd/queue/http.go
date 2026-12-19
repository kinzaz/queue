package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

func healthRoutes(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		jsonResponse(w, http.StatusOK, map[string]string{"status": "alive"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, "SELECT "+columns+" FROM jobs LIMIT 0"); err != nil {
			unavailable(w, err)
			return
		}
		jsonResponse(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	return mux
}

func jobsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		switch r.Method {
		case http.MethodGet:
			jobs, err := latest(ctx, db)
			if err != nil {
				unavailable(w, err)
				return
			}
			jsonResponse(w, http.StatusOK, map[string][]job{"jobs": jobs})
		case http.MethodPost:
			var body struct {
				Text string `json:"text"`
			}
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			dec.DisallowUnknownFields()
			if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
				jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Ожидается JSON с полем text"})
				return
			}
			text := strings.TrimSpace(body.Text)
			if text == "" || utf8.RuneCountInString(text) > 160 || strings.ContainsRune(text, 0) {
				jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Введите от 1 до 160 символов"})
				return
			}
			j, err := create(ctx, db, text)
			if err != nil {
				unavailable(w, err)
				return
			}
			log.Printf("created job id=%d", j.ID)
			jsonResponse(w, http.StatusCreated, j)
		default:
			w.Header().Set("Allow", "GET, POST")
			jsonResponse(w, http.StatusMethodNotAllowed, map[string]string{"error": "Разрешены GET и POST"})
		}
	}
}

func unavailable(w http.ResponseWriter, err error) {
	log.Printf("database: %s", dbError(err))
	jsonResponse(w, http.StatusServiceUnavailable, map[string]string{"error": "База данных недоступна"})
}

func jsonResponse(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
