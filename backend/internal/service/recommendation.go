package service

import (
	"github.com/andres/stocks-recommender/backend/internal/domain"
)

func RecommendBest(items []domain.Stock) *domain.Stock {
	if len(items) == 0 {
		return nil
	}
	best := items[0]
	for _, s := range items[1:] {
		if s.Price != nil && (best.Price == nil || *s.Price < *best.Price) {
			best = s
		}
	}
	return &best
}


func RecommendBestWithReason(items []domain.Stock) (*domain.Stock, float64, string) {
	var best *domain.Stock
	bestScore := -1.0
	for i := range items {
		s := &items[i]
		score := 0.0
		if s.Price != nil && *s.Price > 0 {
			score = 1.0 / (1.0 + *s.Price)
		}
		if score > bestScore {
			best = s
			bestScore = score
		}
	}
	if best == nil {
		return nil, 0, "no data"
	}
	reason := "Basado en precio disponible: priorizamos menor precio (score = 1/(1+price))."
	if best.Price == nil {
		reason = "Sin precio disponible: seleccionado por fallback."
	}
	return best, bestScore, reason
}
