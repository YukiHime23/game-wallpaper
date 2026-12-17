package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultAzurLaneAPI     = "https://azurlane.yo-star.com/api/admin/special/public-list?page_index=1&page_num=12000&type=1"
	defaultAzurLaneBaseURL = "https://webusstatic.yo-star.com/"
)

type azurLaneResponse struct {
	StatusCode int `json:"statusCode"`
	Data       struct {
		Count int              `json:"count"`
		Rows  []azurLaneRecord `json:"rows"`
	} `json:"data"`
}

type azurLaneRecord struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Works  string `json:"works"`
}

// AzurLane implements Provider for Azur Lane wallpapers.
type AzurLane struct {
	APIURL       string
	AssetBaseURL string
}

// NewAzurLane returns a Provider configured with the default Azur Lane endpoints.
func NewAzurLane() *AzurLane {
	return &AzurLane{
		APIURL:       defaultAzurLaneAPI,
		AssetBaseURL: defaultAzurLaneBaseURL,
	}
}

func (p *AzurLane) Name() string          { return "azurlane" }
func (p *AzurLane) GameID() string        { return "azurlane" }
func (p *AzurLane) DefaultFolder() string { return "AzurLane_Wallpaper" }

func (p *AzurLane) FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error) {
	body, err := fetcher.Fetch(ctx, p.APIURL)
	if err != nil {
		return nil, fmt.Errorf("fetch azur lane wallpapers: %w", err)
	}

	var res azurLaneResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("parse azur lane JSON: %w", err)
	}

	items := make([]Item, 0, len(res.Data.Rows))
	for _, row := range res.Data.Rows {
		if strings.TrimSpace(row.Works) == "" {
			continue
		}
		items = append(items, Item{
			IDGallery: strconv.Itoa(row.ID),
			URL:       resolveAssetURL(p.AssetBaseURL, row.Works),
			FileName:  fmt.Sprintf("%s(%s)", row.Title, row.Artist),
			Type:      "wallpaper",
		})
	}
	return items, nil
}
