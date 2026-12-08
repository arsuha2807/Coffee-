package pgstorage

import (
	"context"
	"errors"

	"coffee/orders/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGstorage) GetOrder(ctx context.Context, id int64) (models.Order, error) {
	var order models.Order
	q := squirrel.Select(IDColumnName, StatusColumnName, TotalColumnName, CreatedAtColumnName).From(tableName).Where(squirrel.Eq{IDColumnName: id}).PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return order, err
	}
	err = s.db.QueryRow(ctx, sql, args...).Scan(&order.ID, &order.Status, &order.TotalKopecks, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return order, models.ErrNotFound
	}
	if err != nil {
		return order, err
	}
	q = squirrel.Select("menu_item_id", "name", "price_kopecks", "quantity").From(itemsTableName).Where(squirrel.Eq{"order_id": id}).OrderBy("menu_item_id").PlaceholderFormat(squirrel.Dollar)
	sql, args, err = q.ToSql()
	if err != nil {
		return order, err
	}
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return order, err
	}
	defer rows.Close()
	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ItemID, &item.Name, &item.PriceKopecks, &item.Quantity); err != nil {
			return order, err
		}
		order.Items = append(order.Items, item)
	}
	return order, rows.Err()
}

func (s *PGstorage) ListOrders(ctx context.Context) ([]models.Order, error) {
	q := squirrel.Select(IDColumnName).From(tableName).OrderBy("id DESC").Limit(100).PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	orders := []models.Order{}
	for _, id := range ids {
		order, err := s.GetOrder(ctx, id)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}
