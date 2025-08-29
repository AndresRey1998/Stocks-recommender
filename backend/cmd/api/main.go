package main

import (
	"context"
	"fmt"
	"log"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andres/stocks-recommender/backend/internal/config"
	"github.com/andres/stocks-recommender/backend/internal/external"
	"github.com/andres/stocks-recommender/backend/internal/ports"
	"github.com/andres/stocks-recommender/backend/internal/repo"
	"github.com/andres/stocks-recommender/backend/internal/service"
)

func connectCockroachWithRetry(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	backoff := []time.Duration{1 * time.Second, 2 * time.Second, 3 * time.Second, 5 * time.Second, 8 * time.Second, 13 * time.Second}
	var pool *pgxpool.Pool
	var err error

	for i, wait := range backoff {
		pool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			if pingErr := pool.Ping(ctx); pingErr == nil {
				log.Printf("[db] connected on attempt %d", i+1)
				return pool, nil
			}
			err = fmt.Errorf("ping failed: %w", err)
			pool.Close()
		}
		log.Printf("[db] attempt %d failed: %v (retry in %v)", i+1, err, wait)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return nil, fmt.Errorf("db not ready: %w", err)
}

func main() {
	cfg := config.New()
	ctx := context.Background()

	pool, err := connectCockroachWithRetry(ctx, cfg.CRDBConnString)
	if err != nil {
		log.Printf("[db] WARN could not connect at startup: %v", err)
	}
	defer func() { if pool != nil { pool.Close() } }()

	repository := repo.NewRepository(pool)
	ext := external.NewClient(cfg.SwechBase, cfg.SwechListPath, cfg.SwechToken, cfg.SwechPageSize)
	stocksSvc := service.NewStockService(ext, repository)

	// Limpia y repuebla al inicio, pero solo si hay pool
	if pool != nil {
		if err := repository.ClearStocks(ctx); err != nil {
			log.Printf("WARN clear: %v", err)
		}
		if err := stocksSvc.Refresh(ctx); err != nil {
			log.Printf("WARN refresh: %v", err)
		}
	} else {
		log.Printf("WARN skipping initial refresh; DB not ready")
	}

	r := ports.NewRouter(stocksSvc, repository)
	if err := r.Run(":" + cfg.Port); err != nil { log.Fatal(err) }
}