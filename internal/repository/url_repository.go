package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepository struct {
	db *pgxpool.Pool
}

func NewURLRepository(db *pgxpool.Pool) *URLRepository {
	return &URLRepository{db: db}
}

// Create inserts a new URL row with a temporary short_code placeholder and
// returns the generated id. We insert a small temporary unique short_code
// to satisfy NOT NULL/UNIQUE constraints, then caller can update the
// short_code to the final value.
func (r *URLRepository) Create(ctx context.Context, originalURL string) (int64, error) {
	// generate a short, likely-unique placeholder (10 chars max)
	placeholder := fmt.Sprintf("t%09d", time.Now().UnixNano()%1000000000)

	query := `
		INSERT INTO urls (short_code, original_url)
		VALUES ($1, $2)
		RETURNING id
	`

	var id int64
	err := r.db.QueryRow(ctx, query, placeholder, originalURL).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateShortCode updates the short_code for the given id.
func (r *URLRepository) UpdateShortCode(ctx context.Context, id int64, shortCode string) error {
	query := `
		UPDATE urls SET short_code = $1
		WHERE id = $2
	`
	_, err := r.db.Exec(ctx, query, shortCode, id)
	return err
}