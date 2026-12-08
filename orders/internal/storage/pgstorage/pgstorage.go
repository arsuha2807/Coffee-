package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGstorage struct{ db *pgxpool.Pool }

func NewPGStorage(url string) (*PGstorage, error) {
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return nil, err
	}
	storage := &PGstorage{db: db}
	if err = storage.initTables(); err != nil {
		db.Close()
		return nil, err
	}
	return storage, nil
}

func (s *PGstorage) Close() { s.db.Close() }
func (s *PGstorage) initTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    status TEXT NOT NULL CHECK (status IN ('created','preparing','ready')),
    total_kopecks BIGINT NOT NULL CHECK (total_kopecks > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`,
		`CREATE TABLE IF NOT EXISTS order_items (
    order_id BIGINT NOT NULL REFERENCES orders(id),
    menu_item_id BIGINT NOT NULL,
    name VARCHAR(120) NOT NULL,
    price_kopecks BIGINT NOT NULL CHECK (price_kopecks > 0),
    quantity BIGINT NOT NULL CHECK (quantity BETWEEN 1 AND 1000),
    PRIMARY KEY (order_id,menu_item_id)
)`,
	}
	for _, q := range queries {
		if _, err := s.db.Exec(context.Background(), q); err != nil {
			return err
		}
	}
	return nil
}
