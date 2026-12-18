package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultAzurLaneComicAPI     = "https://admin-azurlane.yo-star.com/api/comic/list?pageIndex=1&pageNum=50&type=1"
	defaultAzurLaneComicBaseURL = "https://webusstatic.yo-star.com/"
)

type azurLaneComicResponse struct {
	Retcode int    `json:"retcode"`
	Msg     string `json:"msg"`
	Data    struct {
		PageCountNum int                   `json:"pageCountNum"`
		Count        int                   `json:"count"`
		Total        int                   `json:"total"`
		ComicList    []azurLaneComicRecord `json:"comicList"`
	} `json:"data"`
}

type azurLaneComicRecord struct {
	ID       string   `json:"_id"`
	Chapters int      `json:"chapters"`
	Title    string   `json:"title"`
	Comic    []string `json:"comic"`
}

// AzurLaneComic implements Provider for Azur Lane 4-koma comics.
type AzurLaneComic struct {
	APIURL       string
	AssetBaseURL string
}

// NewAzurLaneComic returns a Provider configured with the default Azur Lane comic endpoints.
func NewAzurLaneComic() *AzurLaneComic {
	return &AzurLaneComic{
		APIURL:       defaultAzurLaneComicAPI,
		AssetBaseURL: defaultAzurLaneComicBaseURL,
	}
}

func (p *AzurLaneComic) Name() string          { return "azurlane" }
func (p *AzurLaneComic) GameID() string        { return "azurlane" }
func (p *AzurLaneComic) DefaultFolder() string { return "AzurLane_Comic" }

func (p *AzurLaneComic) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	return streamPaginated(ctx, p.APIURL, "pageIndex", "pageNum", fetcher, func(body []byte) (pageResult, error) {
		var res azurLaneComicResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return pageResult{}, fmt.Errorf("parse azur lane comic JSON: %w", err)
		}
		if res.Retcode != 0 && res.Retcode != 2000 {
			return pageResult{}, fmt.Errorf("azur lane comic API error (retcode=%d): %s", res.Retcode, res.Msg)
		}

		items := make([]Item, 0, len(res.Data.ComicList)*3)
		for _, row := range res.Data.ComicList {
			chapterID := strings.TrimSpace(row.ID)
			if chapterID == "" {
				chapterID = strconv.Itoa(row.Chapters)
			}
			subDir := sanitizeName(row.Title, fmt.Sprintf("Chapter_%02d", row.Chapters))

			for i, relURL := range row.Comic {
				resolved := resolveAssetURL(p.AssetBaseURL, relURL)
				if resolved == "" {
					continue
				}
				items = append(items, Item{
					IDGallery: fmt.Sprintf("%s_%02d", chapterID, i+1),
					URL:       resolved,
					FileName:  fmt.Sprintf("%02d", i+1),
					SubDir:    subDir,
					Type:      "comic",
				})
			}
		}

		return pageResult{
			Total:    firstPositive(res.Data.PageCountNum, res.Data.Count, res.Data.Total),
			RowCount: len(res.Data.ComicList),
			Items:    items,
		}, nil
	}, emit)
}
