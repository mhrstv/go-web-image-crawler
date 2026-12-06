package model

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type Image struct {
	ID        int64
	URL       string
	PageURL   string
	Filename  string
	Alt       string
	Title     string
	Width     int
	Height    int
	Format    string
	Thumbnail string
	CreatedAt time.Time
}

func (i Image) Hash() string {
	sum := sha256.Sum256([]byte(i.URL))
	return hex.EncodeToString(sum[:])
}

type Filter struct {
	URL       string
	PageURL   string
	Filename  string
	Alt       string
	Title     string
	Format    string
	MinWidth  int
	MaxWidth  int
	MinHeight int
	MaxHeight int
}
