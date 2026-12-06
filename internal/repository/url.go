package repository

import (
	"context"
	"errors"
	"url-shulture/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepo struct {
	db *pgxpool.Pool
}

func NewURLRepo(db *pgxpool.Pool) *URLRepo {
	return &URLRepo{db: db}
}

func (r *URLRepo) Create(ctx context.Context, original, code string)(model.URL, error){
	var u model.URL
	err := r.db.QueryRow(ctx,
		`insert into urls (original_url, short_code) values ($1, $2) RETURNING id, original_url, short_code`,
		original, code,
	).Scan(&u.ID, &u.OriginalUrl, &u.ShortCode)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.URL{}, model.ErrCodeExists
		}
	}
	return u, nil
}

func (r *URLRepo) GetByCode(ctx context.Context, code string) (model.URL, error) {
	var u model.URL
	err := r.db.QueryRow(ctx,
		`SELECT id, original_url, short_code FROM urls WHERE short_code = $1`, code,
	).Scan(&u.ID, &u.OriginalUrl, &u.ShortCode)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.URL{}, model.ErrNotFound
	}
	return u, err
}

func (r *URLRepo) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = $1)`, code,
	).Scan(&exists)
	return exists, err
}