package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("shortlink not found")
var ErrExpired = errors.New("shortlink has expired")

type Shortlink struct {
	ID          string
	ShortCode   string
	OriginalURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	Clicks      int64
}

type ShortlinkRepository interface {
	Save(ctx context.Context, s Shortlink) error
	FindByShortCode(ctx context.Context, code string) (*Shortlink, error)
	FindByOriginalURL(ctx context.Context, originalURL string) (*Shortlink, error)
	IncrementClicks(ctx context.Context, code string) error
}

type shortlinkRepository struct {
	db *sql.DB
}

func NewShortlinkRepository(db *sql.DB) ShortlinkRepository {
	return &shortlinkRepository{db: db}
}

func (r *shortlinkRepository) Save(ctx context.Context, s Shortlink) error {
	const q = `
		INSERT INTO shortlinks (id, short_code, original_url, created_at, expires_at, clicks)
		VALUES (?, ?, ?, ?, ?, 0)`

	_, err := r.db.ExecContext(ctx, q, s.ID, s.ShortCode, s.OriginalURL, s.CreatedAt, s.ExpiresAt)
	if err != nil {
		return fmt.Errorf("save shortlink: %w", err)
	}
	return nil
}

func (r *shortlinkRepository) FindByShortCode(ctx context.Context, code string) (*Shortlink, error) {
	const q = `
		SELECT id, short_code, original_url, created_at, expires_at, clicks
		FROM shortlinks
		WHERE short_code = ?`

	row := r.db.QueryRowContext(ctx, q, code)

	var s Shortlink
	var expiresAt sql.NullTime

	if err := row.Scan(&s.ID, &s.ShortCode, &s.OriginalURL, &s.CreatedAt, &expiresAt, &s.Clicks); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find shortlink: %w", err)
	}

	if expiresAt.Valid {
		s.ExpiresAt = &expiresAt.Time
	}

	return &s, nil
}

func (r *shortlinkRepository) FindByOriginalURL(ctx context.Context, originalURL string) (*Shortlink, error) {
	const q = `
		SELECT id, short_code, original_url, created_at, expires_at, clicks
		FROM shortlinks
		WHERE original_url = ?
		LIMIT 1`

	row := r.db.QueryRowContext(ctx, q, originalURL)

	var s Shortlink
	var expiresAt sql.NullTime

	if err := row.Scan(&s.ID, &s.ShortCode, &s.OriginalURL, &s.CreatedAt, &expiresAt, &s.Clicks); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find by original url: %w", err)
	}

	if expiresAt.Valid {
		s.ExpiresAt = &expiresAt.Time
	}

	return &s, nil
}

func (r *shortlinkRepository) List(ctx context.Context, page, pageSize int) ([]*Shortlink, error) {
	const q = `
		SELECT id, short_code, original_url, created_at, expires_at, clicks
		FROM shortlinks
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, q, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, fmt.Errorf("list shortlinks: %w", err)
	}
	defer rows.Close()

	var shortlinks []*Shortlink
	for rows.Next() {
		var s Shortlink
		var expiresAt sql.NullTime

		if err := rows.Scan(&s.ID, &s.ShortCode, &s.OriginalURL, &s.CreatedAt, &expiresAt, &s.Clicks); err != nil {
			return nil, fmt.Errorf("scan shortlink: %w", err)
		}

		if expiresAt.Valid {
			s.ExpiresAt = &expiresAt.Time
		}

		shortlinks = append(shortlinks, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shortlinks: %w", err)
	}

	return shortlinks, nil
}

func (r *shortlinkRepository) IncrementClicks(ctx context.Context, code string) error {
	const q = `UPDATE shortlinks SET clicks = clicks + 1 WHERE short_code = ?`
	_, err := r.db.ExecContext(ctx, q, code)
	if err != nil {
		return fmt.Errorf("increment clicks: %w", err)
	}
	return nil
}
