package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultMahjongSoulComicAPI = "https://mahjongsoul.yo-star.com/api/comic/list?pageIndex=1&pageNum=50&type=1"

type mahjongSoulComicResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Count int                      `json:"count"`
		Total int                      `json:"total"`
		Rows  []mahjongSoulComicRecord `json:"rows"`
	} `json:"data"`
}

type mahjongSoulComicRecord struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Chapters int    `json:"chapters"`
}

// MahjongSoulComic implements Provider for Mahjong Soul comics.
type MahjongSoulComic struct {
	APIURL string
}

// NewMahjongSoulComic returns a Provider configured with the default Mahjong Soul comic endpoint.
func NewMahjongSoulComic() *MahjongSoulComic {
	return &MahjongSoulComic{APIURL: defaultMahjongSoulComicAPI}
}

func (p *MahjongSoulComic) Name() string          { return "mahjongsoul" }
func (p *MahjongSoulComic) GameID() string        { return "mahjong_soul" }
func (p *MahjongSoulComic) DefaultFolder() string { return "MahjongSoul_Comic" }

func (p *MahjongSoulComic) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "pageIndex", "pageNum", fetcher, func(body []byte) (pageResult, error) {
		var res mahjongSoulComicResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse mahjong soul comic JSON: %w", err)
		}
		if res.Code != 0 {
			return pageResult{}, fmt.Errorf("mahjong soul comic API error (code=%d): %s", res.Code, res.Msg)
		}

		items := make([]Item, 0, len(res.Data.Rows))
		for _, row := range res.Data.Rows {
			u := strings.TrimSpace(row.Content)
			if u == "" {
				continue
			}

			title := strings.TrimSpace(row.Title)
			if title == "" {
				title = fmt.Sprintf("Episode_%03d", row.Chapters)
			}

			items = append(items, Item{
				IDGallery: strconv.Itoa(row.ID),
				URL:       u,
				FileName:  title,
				Type:      "comic",
			})
		}

		return pageResult{
			Total:    firstPositive(res.Data.Count, res.Data.Total),
			RowCount: len(res.Data.Rows),
			Items:    items,
		}, nil
	}, emit)
}
