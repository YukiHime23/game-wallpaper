package provider

import (
	"context"
	"strings"
)

// Item represents a single downloadable wallpaper asset produced by a game provider.
type Item struct {
	IDGallery string
	URL       string
	FileName  string
	SubDir    string
	Type      string
}

// Fetcher retrieves raw bytes from an HTTP endpoint.
type Fetcher interface {
	Fetch(ctx context.Context, rawURL string) ([]byte, error)
}

// Provider fetches and normalizes wallpaper items for a specific game.
type Provider interface {
	Name() string
	GameID() string
	DefaultFolder() string
	FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error)
}

func resolveAssetURL(base, rel string) string {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return ""
	}
	if strings.HasPrefix(rel, "http://") || strings.HasPrefix(rel, "https://") {
		return rel
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(rel, "/")
}
