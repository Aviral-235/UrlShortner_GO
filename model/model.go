package model

import "time"


type Url struct {
	UrlId string `json:"urlid"`
	Alias string `bson:"alias"`
}

type Response struct {
	ResponseId string `json:"responseid"`
}

type Link struct {
	Code      string    `bson:"code"`
	LongURL   string    `bson:"long_url"`
	CreatedAt time.Time `bson:"created_at"`
	Clicks    int64     `bson:"clicks"`
}

type StatsResponse struct {
	Code      string    `json:"code"`
	LongURL   string    `json:"long_url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}
