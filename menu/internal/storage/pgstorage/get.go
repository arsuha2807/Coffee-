package pgstorage

import (
	"context"

	"coffee/menu/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGstorage) getQuery(ids []int64) squirrel.Sqlizer {
	q := squirrel.Select(IDColumnName, NameColumnName, PriceColumnName, AvailableColumnName).From(tableName).OrderBy(IDColumnName).PlaceholderFormat(squirrel.Dollar)
	if ids != nil {
		q = q.Where(squirrel.Eq{IDColumnName: ids})
	}
	return q
}

func (s *PGstorage) ListMenu(ctx context.Context) ([]models.MenuItem, error) {
	return s.readMenu(ctx, s.getQuery(nil))
}

func (s *PGstorage) GetMenuItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	return s.readMenu(ctx, s.getQuery(ids))
}

func (s *PGstorage) readMenu(ctx context.Context, q squirrel.Sqlizer) ([]models.MenuItem, error) {
	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return readMenu(rows)
}

func readMenu(rows pgx.Rows) ([]models.MenuItem, error) {
	defer rows.Close()
	items := []models.MenuItem{}
	for rows.Next() {
		var item models.MenuItem
		err := rows.Scan(&item.ID, &item.Name, &item.PriceKopecks, &item.Available)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PGstorage) Stats(ctx context.Context) ([]models.Stat, error) {
	q := squirrel.Select("m.id", "m.name", "COALESCE(s.ordered_quantity, 0)").From("menu_items m").LeftJoin("item_stats s ON s.item_id=m.id").OrderBy("COALESCE(s.ordered_quantity, 0) DESC", "m.id").PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stats := []models.Stat{}
	for rows.Next() {
		var stat models.Stat
		if err := rows.Scan(&stat.ItemID, &stat.Name, &stat.OrderedQuantity); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}
