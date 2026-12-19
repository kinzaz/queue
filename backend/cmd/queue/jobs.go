package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"log"
	"strings"
	"time"
)

//go:embed schema.sql
var schema string

type job struct {
	ID          int64      `json:"id"`
	Text        string     `json:"text"`
	Status      string     `json:"status"`
	Result      *string    `json:"result"`
	CreatedAt   time.Time  `json:"created_at"`
	ProcessedAt *time.Time `json:"processed_at"`
}

const columns = "id, text, status, result, created_at, processed_at"

func scanJob(row interface{ Scan(...any) error }) (job, error) {
	var j job
	err := row.Scan(&j.ID, &j.Text, &j.Status, &j.Result, &j.CreatedAt, &j.ProcessedAt)
	return j, err
}

func latest(ctx context.Context, db *sql.DB) ([]job, error) {
	rows, err := db.QueryContext(ctx, "SELECT "+columns+" FROM jobs ORDER BY id DESC LIMIT 30")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []job{}
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

func create(ctx context.Context, db *sql.DB, text string) (job, error) {
	return scanJob(db.QueryRowContext(ctx, "INSERT INTO jobs (text) VALUES ($1) RETURNING "+columns, text))
}

func work(ctx context.Context, db *sql.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
			id, err := processOne(attempt, db)
			cancel()
			if err == nil {
				log.Printf("processed job id=%d", id)
			} else if !errors.Is(err, sql.ErrNoRows) && ctx.Err() == nil {
				log.Printf("worker: %s", dbError(err))
			}
		}
	}
}

func processOne(ctx context.Context, db *sql.DB) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// До конца транзакции другие worker пропустят занятую строку.
	var id int64
	var text string
	err = tx.QueryRowContext(ctx, `
		SELECT id, text FROM jobs WHERE status = 'pending'
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &text)
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE jobs SET status = 'done', result = $1, processed_at = now()
		WHERE id = $2`, strings.ToUpper(text), id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}
