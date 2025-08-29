package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/andres/stocks-recommender/backend/internal/domain"
)

type Repository struct { DB *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{DB: db} }

const q = `
			INSERT INTO stocks
			  (symbol, name, price, target_from, target_to, action, brokerage, rating_from, rating_to, event_time, source)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			ON CONFLICT (symbol, brokerage, event_time) DO UPDATE SET
			  name        = EXCLUDED.name,
			  price       = EXCLUDED.price,
			  target_from = EXCLUDED.target_from,
			  target_to   = EXCLUDED.target_to,
			  action      = EXCLUDED.action,
			  brokerage   = EXCLUDED.brokerage,
			  rating_from = EXCLUDED.rating_from,
			  rating_to   = EXCLUDED.rating_to,
			  source      = EXCLUDED.source;`

func (r *Repository) UpsertStocks(ctx context.Context, items []domain.Stock) error {
	if len(items) == 0 { return nil }
	b := &pgx.Batch{}
	for _, s := range items {
		b.Queue(q,
			s.Symbol, s.Name, s.Price,
			s.TargetFrom, s.TargetTo, s.Action, s.Brokerage,
			s.RatingFrom, s.RatingTo, s.EventTime, s.Source,
		)
	}
	br := r.DB.SendBatch(ctx, b)
	return br.Close() // respeta el timeout del ctx
}

func (r *Repository) ListStocks(ctx context.Context, q string, limit, offset int) ([]domain.Stock, error) {
	where := ""
	args := []any{}
	limitPH, offsetPH := "$1", "$2"
	if q != "" {
		where = "WHERE symbol ILIKE $1 OR name ILIKE $1"
		args = append(args, "%"+q+"%")
		limitPH, offsetPH = "$2", "$3"
	}

	query := "SELECT id, symbol, name, price, source, created_at FROM stocks " +
		where + " ORDER BY created_at DESC LIMIT " + limitPH + " OFFSET " + offsetPH

	args = append(args, limit, offset)

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil { return nil, err }
	defer rows.Close()

	var res []domain.Stock
	for rows.Next() {
		var s domain.Stock
		if err := rows.Scan(&s.ID, &s.Symbol, &s.Name, &s.Price, &s.Source, &s.CreatedAt); err != nil { return nil, err }
		res = append(res, s)
	}
	return res, rows.Err()
}
func (r *Repository) ClearStocks(ctx context.Context) error {
	_, err := r.DB.Exec(ctx, "TRUNCATE TABLE stocks")
	return err
}