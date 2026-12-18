package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultAzurLaneAPI     = "https://azurlane.yo-star.com/api/admin/special/public-list?page_index=1&page_num=50&type=1"
	defaultAzurLaneBaseURL = "https://webusstatic.yo-star.com/"
)

type azurLaneResponse struct {
	StatusCode int `json:"statusCode"`
	Data       struct {
		Count int              `json:"count"`
		Total int              `json:"total"`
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

func (p *AzurLane) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "page_index", "page_num", fetcher, func(body []byte) (pageResult, error) {
		var res azurLaneResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse azur lane JSON: %w", err)
		}
		if res.StatusCode != 0 && res.StatusCode != 200 && res.StatusCode != 2000 {
			return pageResult{}, fmt.Errorf("azur lane API error (statusCode=%d)", res.StatusCode)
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

		return pageResult{
			Total:    firstPositive(res.Data.Count, res.Data.Total),
			RowCount: len(res.Data.Rows),
			Items:    items,
		}, nil
	}, emit)
}
