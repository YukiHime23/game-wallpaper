package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultMahjongSoulAPI = "https://mahjongsoul.yo-star.com/api/assets/wallpaper?pageIndex=1&pageNum=50"

type mahjongSoulResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Count int                 `json:"count"`
		Total int                 `json:"total"`
		Rows  []mahjongSoulRecord `json:"rows"`
	} `json:"data"`
}

type mahjongSoulRecord struct {
	ID      int    `json:"id"`
	PC      string `json:"pc"`
	Mobile1 string `json:"mobile1"`
	Mobile2 string `json:"mobile2"`
	Title   string `json:"title"`
}

// MahjongSoul implements Provider for Mahjong Soul PC and mobile wallpapers.
type MahjongSoul struct {
	APIURL string
}

// NewMahjongSoul returns a Provider configured with the default Mahjong Soul endpoint.
func NewMahjongSoul() *MahjongSoul {
	return &MahjongSoul{APIURL: defaultMahjongSoulAPI}
}

func (p *MahjongSoul) Name() string          { return "mahjongsoul" }
func (p *MahjongSoul) GameID() string        { return "mahjong_soul" }
func (p *MahjongSoul) DefaultFolder() string { return "MahjongSoul_Wallpaper" }

func (p *MahjongSoul) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "pageIndex", "pageNum", fetcher, func(body []byte) (pageResult, error) {
		var res mahjongSoulResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse mahjong soul JSON: %w", err)
		}
		if res.Code != 0 {
			return pageResult{}, fmt.Errorf("mahjong soul API error (code=%d): %s", res.Code, res.Msg)
		}

		items := make([]Item, 0, len(res.Data.Rows)*3)
		for _, row := range res.Data.Rows {
			id := strconv.Itoa(row.ID)
			variants := []struct {
				rawURL string
				subDir string
				typ    string
			}{
				{rawURL: row.PC, subDir: "pc", typ: "wallpaper"},
				{rawURL: row.Mobile1, subDir: "mobile1", typ: "mobile1"},
				{rawURL: row.Mobile2, subDir: "mobile2", typ: "mobile2"},
			}
			for _, v := range variants {
				if u := strings.TrimSpace(v.rawURL); u != "" {
					items = append(items, Item{
						IDGallery: id,
						URL:       u,
						FileName:  row.Title,
						SubDir:    v.subDir,
						Type:      v.typ,
					})
				}
			}
		}

		return pageResult{
			Total:    firstPositive(res.Data.Count, res.Data.Total),
			RowCount: len(res.Data.Rows),
			Items:    items,
		}, nil
	}, emit)
}
