package pgstorage

import (
	"context"

	"coffee/orders/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGstorage) SaveOrder(ctx context.Context, order models.Order) (models.Order, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback(context.Background())
	q := squirrel.Insert(tableName).Columns(StatusColumnName, TotalColumnName).Values(order.Status, order.TotalKopecks).Suffix("RETURNING id, created_at").PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return models.Order{}, err
	}
	if err = tx.QueryRow(ctx, sql, args...).Scan(&order.ID, &order.CreatedAt); err != nil {
		return models.Order{}, err
	}
	for _, item := range order.Items {
		q := squirrel.Insert(itemsTableName).Columns("order_id", "menu_item_id", "name", "price_kopecks", "quantity").Values(order.ID, item.ItemID, item.Name, item.PriceKopecks, item.Quantity).PlaceholderFormat(squirrel.Dollar)
		sql, args, err := q.ToSql()
		if err != nil {
			return models.Order{}, err
		}
		if _, err = tx.Exec(ctx, sql, args...); err != nil {
			return models.Order{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return models.Order{}, err
	}
	return order, nil
}
