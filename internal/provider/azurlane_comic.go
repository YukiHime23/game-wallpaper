package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	defaultAzurLaneComicAPI     = "https://admin-azurlane.yo-star.com/api/comic/list?pageIndex=1&pageNum=100&type=1"
	defaultAzurLaneComicBaseURL = "https://webusstatic.yo-star.com/"
	maxComicPages               = 100
)

type azurLaneComicResponse struct {
	Retcode int    `json:"retcode"`
	Msg     string `json:"msg"`
	Data    struct {
		PageCountNum int                   `json:"pageCountNum"`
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

func (p *AzurLaneComic) FetchItems(ctx context.Context, fetcher Fetcher) ([]Item, error) {
	parsedURL, err := url.Parse(p.APIURL)
	if err != nil {
		return nil, fmt.Errorf("parse azur lane comic API URL: %w", err)
	}

	pageIndex := 1
	if rawIdx := strings.TrimSpace(parsedURL.Query().Get("pageIndex")); rawIdx != "" {
		if n, convErr := strconv.Atoi(rawIdx); convErr == nil && n > 0 {
			pageIndex = n
		}
	}

	var chapters []azurLaneComicRecord
	for page := 0; page < maxComicPages; page++ {
		pageURL := *parsedURL
		q := pageURL.Query()
		if page > 0 || q.Has("pageIndex") {
			q.Set("pageIndex", strconv.Itoa(pageIndex))
			pageURL.RawQuery = q.Encode()
		}

		body, err := fetcher.Fetch(ctx, pageURL.String())
		if err != nil {
			return nil, fmt.Errorf("fetch azur lane comics: %w", err)
		}

		var res azurLaneComicResponse
		if err := json.Unmarshal(body, &res); err != nil {
			return nil, fmt.Errorf("parse azur lane comic JSON: %w", err)
		}
		if res.Retcode != 0 && res.Retcode != 2000 {
			return nil, fmt.Errorf("azur lane comic API error (retcode=%d): %s", res.Retcode, res.Msg)
		}
		if len(res.Data.ComicList) == 0 {
			break
		}

		chapters = append(chapters, res.Data.ComicList...)
		if res.Data.PageCountNum <= 0 || len(chapters) >= res.Data.PageCountNum {
			break
		}
		pageIndex++
	}

	items := make([]Item, 0, len(chapters)*3)
	for _, row := range chapters {
		chapterID := strings.TrimSpace(row.ID)
		if chapterID == "" {
			chapterID = strconv.Itoa(row.Chapters)
		}
		subDir := sanitizeSubDir(row.Title, row.Chapters)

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
	return items, nil
}

func sanitizeSubDir(title string, chapter int) string {
	raw := strings.TrimSpace(title)
	if raw == "" {
		return fmt.Sprintf("Chapter_%02d", chapter)
	}
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		switch {
		case r < 32:
			b.WriteByte('_')
		case r == ' ':
			b.WriteByte('_')
		case r == '/' || r == '\\':
			b.WriteByte('-')
		case strings.ContainsRune(`<>:"|?*`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	cleaned := strings.TrimRight(b.String(), ". ")
	if cleaned == "" {
		return fmt.Sprintf("Chapter_%02d", chapter)
	}
	return cleaned
}
