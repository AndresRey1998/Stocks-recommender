package external

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/andres/stocks-recommender/backend/internal/domain"
)

type page struct {
	Items    []domain.ExternalItem `json:"items"`
	NextPage *string               `json:"next_page"`
}

func TestListAll_PaginatesAndAuthHeader(t *testing.T) {
	token := "TEST_TOKEN"
	mux := http.NewServeMux()
	mux.HandleFunc("/swechallenge/list", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		q := r.URL.Query()
		if q.Get("next_page") == "" {
			n := "2"
			_ = json.NewEncoder(w).Encode(page{
				Items: []domain.ExternalItem{{ID: "a1", Symbol: "A", Name: "Alpha"}},
				NextPage: &n,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(page{
			Items: []domain.ExternalItem{{ID: "b1", Symbol: "B", Name: "Beta"}},
			NextPage: nil,
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	c := New(server.URL, "/swechallenge/list", token, 50)
	items, err := c.ListAll(context.Background())
	if err != nil { t.Fatalf("unexpected error: %v", err) }
	if len(items) != 2 { t.Fatalf("expected 2 items, got %d", len(items)) }
}