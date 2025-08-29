package service

import (
    "context"
    "fmt"
    "strconv"
    "strings"
    "sync/atomic"
    "time"

    "github.com/andres/stocks-recommender/backend/internal/domain"
    "github.com/andres/stocks-recommender/backend/internal/external"
    "github.com/andres/stocks-recommender/backend/internal/repo"
)

type StockService struct {
	Ext        *external.Client
	Repo       *repo.Repository
	refreshing atomic.Bool // <-- flag para evitar solapes
}

func NewStockService(ext *external.Client, r *repo.Repository) *StockService {
	return &StockService{Ext: ext, Repo: r}
}

func parseUSD(s string) *float64 {
    s = strings.TrimSpace(strings.TrimPrefix(s, "$"))
    s = strings.ReplaceAll(s, ",", "")
    if s == "" { return nil }
    if v, err := strconv.ParseFloat(s, 64); err == nil { return &v }
    return nil
}
func parseTimeRFC3339(s string) *time.Time {
    t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(s))
    if err != nil { return nil }
    return &t
}

func makeID(it domain.ExternalItem) string {
    base := strings.TrimSpace(it.Ticker) + "|" + strings.TrimSpace(it.Brokerage) + "|" + strings.TrimSpace(it.Time)
    if strings.Trim(base, "|") == "" {
        return fmt.Sprintf("auto|%d", time.Now().UnixNano())
    }
    return base
}
func (s *StockService) IsRefreshing() bool {
	return s.refreshing.Load()
}

func (s *StockService) Refresh(ctx context.Context) error {
	if !s.refreshing.CompareAndSwap(false, true) {
		return fmt.Errorf("refresh already running")
	}
	defer s.refreshing.Store(false)

	t0 := time.Now()

	httpCtx, cancelHTTP := context.WithTimeout(ctx, 10*time.Second)
	items, err := s.Ext.ListFirstPage(httpCtx)
	cancelHTTP()
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}
	fmt.Printf("[refresh] fetched=%d in %v\n", len(items), time.Since(t0))

	rows := make([]domain.Stock, 0, len(items))
	for _, it := range items {
		if strings.TrimSpace(it.Ticker) == "" || strings.TrimSpace(it.Company) == "" {
			continue
		}
		rows = append(rows, domain.Stock{
			Symbol:     it.Ticker,
			Name:       it.Company,
			Price:      parseUSD(it.TargetTo),
			TargetFrom: parseUSD(it.TargetFrom),
			TargetTo:   parseUSD(it.TargetTo),
			Action:     it.Action,
			Brokerage:  it.Brokerage,
			RatingFrom: it.RatingFrom,
			RatingTo:   it.RatingTo,
			EventTime:  parseTimeRFC3339(it.Time),
			Source:     "karenai",
		})
	}

	dbCtx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	err = s.Repo.UpsertStocks(dbCtx, rows)
	cancelDB()
	if err != nil {
		return fmt.Errorf("upsert: %w", err)
	}

	fmt.Printf("[refresh] saved=%d total=%v\n", len(rows), time.Since(t0))
	return nil
}