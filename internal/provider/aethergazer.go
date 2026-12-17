package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultAetherGazerAPI = "https://aethergazer.com/api/gallery/list?pageIndex=1&pageNum=12000&type=wallpaper"

type aetherGazerResponse struct {
	Code int `json:"code"`
	Data struct {
		Count int                 `json:"count"`
		Rows  []aetherGazerRecord `json:"rows"`
	} `json:"data"`
	Msg string `json:"msg"`
}

type aetherGazerRecord struct {
	ID                int    `json:"id"`
	Title             string `json:"title"`
	ContentImg        string `json:"contentImg"`
	MobileContentImg1 string `json:"mobileContentImg1"`
	Creator           string `json:"creator"`
}

// AetherGazer implements Provider for Aether Gazer wallpapers.
type AetherGazer struct {
	APIURL string
}

// NewAetherGazer returns a Provider configured with the default Aether Gazer endpoint.
func NewAetherGazer() *AetherGazer {
	return &AetherGazer{APIURL: defaultAetherGazerAPI}
}

func (p *AetherGazer) Name() string          { return "aethergazer" }
func (p *AetherGazer) GameID() string        { return "aether_gazer" }
func (p *AetherGazer) DefaultFolder() string { return "AetherGazer_Wallpaper" }

func (p *AetherGazer) FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error) {
	body, err := fetcher.Fetch(ctx, p.APIURL)
	if err != nil {
		return nil, fmt.Errorf("fetch aether gazer wallpapers: %w", err)
	}

	var res aetherGazerResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("parse aether gazer JSON: %w", err)
	}

	items := make([]Item, 0, len(res.Data.Rows)*2)
	for _, row := range res.Data.Rows {
		id := strconv.Itoa(row.ID)
		fileName := fmt.Sprintf("%s(%s)", row.Title, row.Creator)

		if u := strings.TrimSpace(row.ContentImg); u != "" {
			items = append(items, Item{
				IDGallery: id,
				URL:       u,
				FileName:  fileName,
				SubDir:    "contentImg",
				Type:      "wallpaper",
			})
		}
		if u := strings.TrimSpace(row.MobileContentImg1); u != "" {
			items = append(items, Item{
				IDGallery: id,
				URL:       u,
				FileName:  fileName,
				SubDir:    "mobileContentImg",
				Type:      "mobile",
			})
		}
	}
	return items, nil
}
