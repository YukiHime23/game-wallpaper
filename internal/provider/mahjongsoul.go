package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultMahjongSoulAPI = "https://mahjongsoul.yo-star.com/api/assets/wallpaper?pageIndex=1&pageNum=12000"

type mahjongSoulResponse struct {
	Code int `json:"code"`
	Data struct {
		Count int                 `json:"count"`
		Rows  []mahjongSoulRecord `json:"rows"`
	} `json:"data"`
	Msg string `json:"msg"`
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

func (p *MahjongSoul) FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error) {
	body, err := fetcher.Fetch(ctx, p.APIURL)
	if err != nil {
		return nil, fmt.Errorf("fetch mahjong soul wallpapers: %w", err)
	}

	var res mahjongSoulResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("parse mahjong soul JSON: %w", err)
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
	return items, nil
}
