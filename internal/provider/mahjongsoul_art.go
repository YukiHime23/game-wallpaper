package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

const defaultMahjongSoulArtAPI = "https://mahjongsoul.yo-star.com/api/birthday/list?pageIndex=1&pageNum=50&type=0"

var zipURLRegex = regexp.MustCompile(`(?i)https?://[^\s"'<>]+\.zip(?:\?[^\s"'<>]*)?`)

type mahjongSoulArtResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Count int                    `json:"count"`
		Total int                    `json:"total"`
		Rows  []mahjongSoulArtRecord `json:"rows"`
	} `json:"data"`
}

type mahjongSoulArtRecord struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Banner  string `json:"banner"`
	Content string `json:"content"`
}

// MahjongSoulArt implements Provider for Mahjong Soul birthday art (banner + zip archive).
type MahjongSoulArt struct {
	APIURL string
}

// NewMahjongSoulArt returns a Provider configured with the default Mahjong Soul birthday art endpoint.
func NewMahjongSoulArt() *MahjongSoulArt {
	return &MahjongSoulArt{APIURL: defaultMahjongSoulArtAPI}
}

func (p *MahjongSoulArt) Name() string          { return "mahjongsoul" }
func (p *MahjongSoulArt) GameID() string        { return "mahjong_soul" }
func (p *MahjongSoulArt) DefaultFolder() string { return "MahjongSoul_Art" }

func (p *MahjongSoulArt) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "pageIndex", "pageNum", fetcher, func(body []byte) (pageResult, error) {
		var res mahjongSoulArtResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse mahjong soul art JSON: %w", err)
		}
		if res.Code != 0 {
			return pageResult{}, fmt.Errorf("mahjong soul art API error (code=%d): %s", res.Code, res.Msg)
		}

		items := make([]Item, 0, len(res.Data.Rows)*2)
		for _, row := range res.Data.Rows {
			id := strconv.Itoa(row.ID)
			baseTitle := strings.TrimSpace(row.Title)
			if baseTitle == "" {
				baseTitle = fmt.Sprintf("art_%d", row.ID)
			}

			if banner := strings.TrimSpace(row.Banner); banner != "" {
				items = append(items, Item{
					IDGallery: id,
					URL:       banner,
					FileName:  baseTitle + "_banner",
					Type:      "art_banner",
				})
			}

			zips := extractZipURLs(row.Content)
			for i, zURL := range zips {
				idGallery := id
				fileName := baseTitle
				if len(zips) > 1 {
					idGallery = fmt.Sprintf("%s_%02d", id, i+1)
					fileName = fmt.Sprintf("%s_%02d", baseTitle, i+1)
				}
				items = append(items, Item{
					IDGallery: idGallery,
					URL:       zURL,
					FileName:  fileName,
					Type:      "art_zip",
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

func extractZipURLs(content string) []string {
	matches := zipURLRegex.FindAllString(content, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	urls := make([]string, 0, len(matches))
	for _, m := range matches {
		cleaned := strings.TrimSpace(html.UnescapeString(m))
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		urls = append(urls, cleaned)
	}
	return urls
}
