package provider

import (
	"context"
	"strings"
)

// Item represents a single downloadable asset produced by a game provider.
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

// Provider streams and normalizes downloadable items for a specific game.
type Provider interface {
	Name() string
	GameID() string
	DefaultFolder() string
	StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error
}

// CollectItems gathers all items produced by p into a slice.
func CollectItems(ctx context.Context, p Provider, fetcher Fetcher) ([]Item, error) {
	var items []Item
	err := p.StreamItems(ctx, fetcher, func(item Item) bool {
		items = append(items, item)
		return true
	})
	if err != nil {
		return nil, err
	}
	return items, nil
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

func sanitizeName(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range trimmed {
		switch {
		case r < 32:
			b.WriteByte('_')
		case r == ' ':
			b.WriteByte('_')
		case r == '/' || r == '\\':
			b.WriteByte('-')
		case strings.ContainsRune(`<>:"|?*`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	cleaned := strings.TrimRight(b.String(), ". ")
	if cleaned == "" {
		return fallback
	}
	return cleaned
}
