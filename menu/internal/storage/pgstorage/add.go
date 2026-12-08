package pgstorage

import (
	"context"
	"errors"

	"coffee/menu/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGstorage) CreateMenuItem(ctx context.Context, input models.MenuInput) (models.MenuItem, error) {
	q := squirrel.Insert(tableName).Columns(NameColumnName, PriceColumnName, AvailableColumnName).Values(input.Name, input.PriceKopecks, input.Available).Suffix("RETURNING id, name, price_kopecks, available").PlaceholderFormat(squirrel.Dollar)
	return s.saveItem(ctx, q)
}

func (s *PGstorage) UpdateMenuItem(ctx context.Context, id int64, input models.MenuInput) (models.MenuItem, error) {
	q := squirrel.Update(tableName).Set(NameColumnName, input.Name).Set(PriceColumnName, input.PriceKopecks).Set(AvailableColumnName, input.Available).Where(squirrel.Eq{IDColumnName: id}).Suffix("RETURNING id, name, price_kopecks, available").PlaceholderFormat(squirrel.Dollar)
	return s.saveItem(ctx, q)
}

func (s *PGstorage) saveItem(ctx context.Context, q squirrel.Sqlizer) (models.MenuItem, error) {
	var item models.MenuItem
	sql, args, err := q.ToSql()
	if err != nil {
		return item, err
	}
	err = s.db.QueryRow(ctx, sql, args...).Scan(&item.ID, &item.Name, &item.PriceKopecks, &item.Available)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, models.ErrNotFound
	}
	return item, err
}

func (s *PGstorage) ApplyEvent(ctx context.Context, event models.OrderCreated) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	q := squirrel.Insert("processed_events").Columns("event_id").Values(event.EventID).Suffix("ON CONFLICT DO NOTHING").PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}
	result, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return nil
	}
	for _, item := range event.Items {
		q := squirrel.Insert("item_stats").Columns("item_id", "ordered_quantity").Values(item.ItemID, item.Quantity).Suffix("ON CONFLICT (item_id) DO UPDATE SET ordered_quantity = item_stats.ordered_quantity + EXCLUDED.ordered_quantity").PlaceholderFormat(squirrel.Dollar)
		sql, args, err := q.ToSql()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, sql, args...); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
