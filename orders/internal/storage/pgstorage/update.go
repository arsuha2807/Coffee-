package pgstorage

import (
	"context"

	"coffee/orders/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGstorage) SetStatus(ctx context.Context, id int64, previous, next string) (models.Order, error) {
	q := squirrel.Update(tableName).Set(StatusColumnName, next).Where(squirrel.Eq{IDColumnName: id, StatusColumnName: previous}).PlaceholderFormat(squirrel.Dollar)
	sql, args, err := q.ToSql()
	if err != nil {
		return models.Order{}, err
	}
	result, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return models.Order{}, err
	}
	if result.RowsAffected() == 0 {
		return models.Order{}, models.ErrConflict
	}
	return s.GetOrder(ctx, id)
}
