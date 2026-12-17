package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	defaultArknightsAPI     = "https://arknights.global/api/cms/fankit/queryFankit?pageIndex=1&pageNum=1200&type=1"
	defaultArknightsBaseURL = "https://webusstatic.yo-star.com/"
)

type arknightsResponse struct {
	Retcode int `json:"retcode"`
	Data    struct {
		PageCountNum int               `json:"pageCountNum"`
		FankitList   []arknightsFankit `json:"fankitList"`
	} `json:"data"`
}

type arknightsFankit struct {
	ID         string `json:"_id"`
	Title      string `json:"title"`
	ArtistName string `json:"artistName"`
	Wallpaper  struct {
		L string `json:"l"`
	} `json:"wallpaper"`
}

// Arknights implements Provider for Arknights fankit wallpapers.
type Arknights struct {
	APIURL       string
	AssetBaseURL string
}

// NewArknights returns a Provider configured with the default Arknights endpoints.
func NewArknights() *Arknights {
	return &Arknights{
		APIURL:       defaultArknightsAPI,
		AssetBaseURL: defaultArknightsBaseURL,
	}
}

func (p *Arknights) Name() string          { return "arknights" }
func (p *Arknights) GameID() string        { return "arknight" }
func (p *Arknights) DefaultFolder() string { return "Arknight_Wallpaper" }

func (p *Arknights) FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error) {
	body, err := fetcher.Fetch(ctx, p.APIURL)
	if err != nil {
		return nil, fmt.Errorf("fetch arknights wallpapers: %w", err)
	}

	var res arknightsResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("parse arknights JSON: %w", err)
	}

	items := make([]Item, 0, len(res.Data.FankitList))
	for _, row := range res.Data.FankitList {
		if strings.TrimSpace(row.Wallpaper.L) == "" {
			continue
		}
		items = append(items, Item{
			IDGallery: row.ID,
			URL:       resolveAssetURL(p.AssetBaseURL, row.Wallpaper.L),
			FileName:  fmt.Sprintf("%s (%s)", row.Title, row.ArtistName),
			Type:      "wallpaper",
		})
	}
	return items, nil
}
