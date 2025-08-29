package domain

import "time"

type ExternalItem struct {
    Ticker     string  `json:"ticker"`
    Company    string  `json:"company"`
    TargetFrom string  `json:"target_from"`
    TargetTo   string  `json:"target_to"`
    Action     string  `json:"action"`
    Brokerage  string  `json:"brokerage"`
    RatingFrom string  `json:"rating_from"`
    RatingTo   string  `json:"rating_to"`
    Time       string  `json:"time"`
}

type ExternalListResponse struct {
    Items    []ExternalItem `json:"items"`
    NextPage *string        `json:"next_page"`
}


type Stock struct {
    ID         int64      `json:"id"`         
    Symbol     string     `json:"symbol"`
    Name       string     `json:"name"`
    Price      *float64   `json:"price"`
    TargetFrom *float64   `json:"target_from"`
    TargetTo   *float64   `json:"target_to"`
    Action     string     `json:"action"`
    Brokerage  string     `json:"brokerage"`
    RatingFrom string     `json:"rating_from"`
    RatingTo   string     `json:"rating_to"`
    EventTime  *time.Time `json:"time"`
    Source     string     `json:"source"`
    CreatedAt  time.Time  `json:"created_at"`
}
