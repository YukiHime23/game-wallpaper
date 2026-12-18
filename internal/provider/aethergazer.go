package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const defaultAetherGazerAPI = "https://us-api.yongshigame.com/game-website-server/pass/game/image/list?websiteId=1&type=gameWallpaper&current=1&size=999"

type aetherGazerResponse struct {
	ErrorCode string `json:"errorCode"`
	Message   string `json:"message"`
	Data      struct {
		Total   int                 `json:"total"`
		Records []aetherGazerRecord `json:"records"`
	} `json:"data"`
}

type aetherGazerRecord struct {
	ID    int    `json:"id"`
	Brief string `json:"brief"`
	PCURL string `json:"pcUrl"`
	H5URL string `json:"h5Url"`
}

// AetherGazer implements Provider for Aether Gazer wallpapers.
type AetherGazer struct {
	APIURL string
}

// NewAetherGazer returns a Provider configured with the default Aether Gazer endpoint.
func NewAetherGazer() *AetherGazer {
	return &AetherGazer{APIURL: defaultAetherGazerAPI}
}

func (p *AetherGazer) Name() string          { return "aethergazer" }
func (p *AetherGazer) GameID() string        { return "aether_gazer" }
func (p *AetherGazer) DefaultFolder() string { return "AetherGazer_Wallpaper" }

func (p *AetherGazer) StreamItems(ctx context.Context, fetcher Fetcher, emit func(Item) bool) error {
	body, err := fetcher.Fetch(ctx, p.APIURL)
	if err != nil {
		return fmt.Errorf("fetch aether gazer wallpapers: %w", err)
	}

	var res aetherGazerResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return fmt.Errorf("parse aether gazer JSON: %w", err)
	}
	if res.ErrorCode != "" && res.ErrorCode != "0" {
		return fmt.Errorf("aether gazer API error (errorCode=%s): %s", res.ErrorCode, res.Message)
	}

	for _, row := range res.Data.Records {
		id := strconv.Itoa(row.ID)
		fileName := id
		if brief := strings.TrimSpace(row.Brief); brief != "" {
			fileName = fmt.Sprintf("%s_%s", brief, id)
		}

		if u := strings.TrimSpace(row.PCURL); u != "" {
			if !emit(Item{
				IDGallery: id,
				URL:       u,
				FileName:  fileName,
				SubDir:    "contentImg",
				Type:      "wallpaper",
			}) {
				return ctx.Err()
			}
		}
		if u := strings.TrimSpace(row.H5URL); u != "" {
			if !emit(Item{
				IDGallery: id,
				URL:       u,
				FileName:  fileName,
				SubDir:    "mobileContentImg",
				Type:      "mobile",
			}) {
				return ctx.Err()
			}
		}
	}
	return nil
}
