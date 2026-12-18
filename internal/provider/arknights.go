package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultArknightsAPI = "https://www.arknights.global/api/resource/gallery/list?index=1&size=50"

type arknightsResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Count int               `json:"count"`
		Total int               `json:"total"`
		Rows  []arknightsRecord `json:"rows"`
	} `json:"data"`
}

type arknightsRecord struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Image1 string `json:"image1"`
}

// Arknights implements Provider for Arknights gallery wallpapers.
type Arknights struct {
	APIURL string
}

// NewArknights returns a Provider configured with the default Arknights gallery endpoint.
func NewArknights() *Arknights {
	return &Arknights{APIURL: defaultArknightsAPI}
}

func (p *Arknights) Name() string          { return "arknights" }
func (p *Arknights) GameID() string        { return "arknight" }
func (p *Arknights) DefaultFolder() string { return "Arknight_Wallpaper" }

func (p *Arknights) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "index", "size", fetcher, func(body []byte) (pageResult, error) {
		var res arknightsResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse arknights JSON: %w", err)
		}
		if res.Code != 0 {
			return pageResult{}, fmt.Errorf("arknights API error (code=%d): %s", res.Code, res.Message)
		}

		items := make([]Item, 0, len(res.Data.Rows))
		for _, row := range res.Data.Rows {
			u := strings.TrimSpace(row.Image1)
			if u == "" {
				continue
			}

			title := strings.TrimSpace(row.Title)
			if title == "" {
				title = strconv.Itoa(row.ID)
			}
			fileName := title
			if author := strings.TrimSpace(row.Author); author != "" {
				fileName = fmt.Sprintf("%s (%s)", title, author)
			}

			items = append(items, Item{
				IDGallery: strconv.Itoa(row.ID),
				URL:       u,
				FileName:  fileName,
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
