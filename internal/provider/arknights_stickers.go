package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultArknightsStickersAPI = "https://www.arknights.global/api/resource/stickers/list?index=1&size=50"

type arknightsStickersResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Count int                     `json:"count"`
		Total int                     `json:"total"`
		Rows  []arknightsStickerGroup `json:"rows"`
	} `json:"data"`
}

type arknightsStickerGroup struct {
	ID       int      `json:"id"`
	Title    string   `json:"title"`
	Download []string `json:"download"`
}

// ArknightsStickers implements Provider for Arknights sticker zip packs.
type ArknightsStickers struct {
	APIURL string
}

// NewArknightsStickers returns a Provider configured with the default Arknights stickers endpoint.
func NewArknightsStickers() *ArknightsStickers {
	return &ArknightsStickers{APIURL: defaultArknightsStickersAPI}
}

func (p *ArknightsStickers) Name() string          { return "arknights" }
func (p *ArknightsStickers) GameID() string        { return "arknight" }
func (p *ArknightsStickers) DefaultFolder() string { return "Arknights_Stickers" }

func (p *ArknightsStickers) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "index", "size", fetcher, func(body []byte) (pageResult, error) {
		var res arknightsStickersResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse arknights stickers JSON: %w", err)
		}
		if res.Code != 0 {
			return pageResult{}, fmt.Errorf("arknights stickers API error (code=%d): %s", res.Code, res.Message)
		}

		items := make([]Item, 0, len(res.Data.Rows))
		for _, row := range res.Data.Rows {
			urls := make([]string, 0, len(row.Download))
			for _, raw := range row.Download {
				if u := strings.TrimSpace(raw); u != "" {
					urls = append(urls, u)
				}
			}
			if len(urls) == 0 {
				continue
			}

			baseTitle := strings.TrimSpace(row.Title)
			if baseTitle == "" {
				baseTitle = fmt.Sprintf("sticker_%d", row.ID)
			}

			for i, u := range urls {
				idGallery := strconv.Itoa(row.ID)
				fileName := baseTitle
				if len(urls) > 1 {
					idGallery = fmt.Sprintf("%d_%02d", row.ID, i+1)
					fileName = fmt.Sprintf("%s_%02d", baseTitle, i+1)
				}
				items = append(items, Item{
					IDGallery: idGallery,
					URL:       u,
					FileName:  fileName,
					Type:      "sticker",
				})
			}
		}

		return pageResult{
			Total:    firstPositive(res.Data.Count, res.Data.Total),
			RowCount: len(res.Data.Rows),
			Items:    items,
		}, nil
	}, emit)
}
