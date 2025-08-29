package service

import (
	"testing"
	"github.com/andres/stocks-recommender/backend/internal/domain"
)

func ptr(f float64) *float64 { return &f }

func TestRecommendBest_PrefersSmallestPrice(t *testing.T) {
	items := []domain.Stock{
		{ID: "1", Symbol: "AAA", Name: "A", Price: ptr(10)},
		{ID: "2", Symbol: "BBB", Name: "B", Price: ptr(5)},
		{ID: "3", Symbol: "CCC", Name: "C", Price: ptr(8)},
	}
	best := RecommendBest(items)
	if best == nil || best.ID != "2" {
		t.Fatalf("expected ID=2 best, got %#v", best)
	}
}

func TestRecommendBest_HandlesNilPrices(t *testing.T) {
	items := []domain.Stock{
		{ID: "1", Symbol: "AAA", Name: "A", Price: nil},
		{ID: "2", Symbol: "BBB", Name: "B", Price: ptr(7)},
	}
	best := RecommendBest(items)
	if best == nil || best.ID != "2" {
		t.Fatalf("expected ID=2 best with non-nil price, got %#v", best)
	}
}