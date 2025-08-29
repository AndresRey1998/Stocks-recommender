package external

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/andres/stocks-recommender/backend/internal/domain"
)

type Client struct {
    BaseURL   string
    ListPath  string
    Token     string 
    PageSize  int
    httpc     *http.Client
}

func NewClient(base, path, token string, pageSize int) *Client {
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   3 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &Client{
		BaseURL: base, ListPath: path, Token: token, PageSize: pageSize,
		httpc: &http.Client{Timeout: 12 * time.Second, Transport: tr},
	}
}

func (c *Client) listOnce(ctx context.Context, cursor string) (*domain.ExternalListResponse, error) {
	u, _ := url.Parse(c.BaseURL)
	u.Path = c.ListPath
	q := u.Query()
	if c.PageSize > 0 { q.Set("limit", fmt.Sprint(c.PageSize)) }
	if cursor != ""   { q.Set("page", cursor) }
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.httpc.Do(req)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return nil, fmt.Errorf("upstream %d", resp.StatusCode) }

	var out domain.ExternalListResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
	return &out, nil
}

func (c *Client) ListFirstPage(ctx context.Context) ([]domain.ExternalItem, error) {
	page, err := c.listOnce(ctx, "")
	if err != nil { return nil, err }
	return page.Items, nil
}

func (c *Client) ListAll(ctx context.Context) ([]domain.ExternalItem, error) {
    cursor := ""
    var all []domain.ExternalItem
    for {
        page, err := c.listOnce(ctx, cursor)
        if err != nil { return nil, err }
        all = append(all, page.Items...)
        if page.NextPage == nil || *page.NextPage == "" {
            break
        }
        cursor = *page.NextPage
    }
    return all, nil
}
