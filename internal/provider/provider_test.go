package provider

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubFetcher struct {
	body []byte
	err  error
}

func (s stubFetcher) Fetch(context.Context, string) ([]byte, error) {
	return s.body, s.err
}

type funcFetcher func(ctx context.Context, rawURL string) ([]byte, error)

func (f funcFetcher) Fetch(ctx context.Context, rawURL string) ([]byte, error) {
	return f(ctx, rawURL)
}

func TestAetherGazer_FetchItems(t *testing.T) {
	p := NewAetherGazer()
	assert.Equal(t, "aether_gazer", p.GameID())
	assert.Equal(t, "AetherGazer_Wallpaper", p.DefaultFolder())

	payload := `{"code":0,"data":{"count":2,"rows":[
		{"id":1,"title":"T1","creator":"C1","contentImg":"https://cdn/1.jpg","mobileContentImg1":"https://cdn/1m.jpg"},
		{"id":2,"title":"T2","creator":"C2","contentImg":"","mobileContentImg1":"https://cdn/2m.jpg"}
	]}}`

	items, err := p.FetchItems(context.Background(), stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "1", URL: "https://cdn/1.jpg", FileName: "T1(C1)", SubDir: "contentImg", Type: "wallpaper"},
		{IDGallery: "1", URL: "https://cdn/1m.jpg", FileName: "T1(C1)", SubDir: "mobileContentImg", Type: "mobile"},
		{IDGallery: "2", URL: "https://cdn/2m.jpg", FileName: "T2(C2)", SubDir: "mobileContentImg", Type: "mobile"},
	}, items)
}

func TestArknights_FetchItems(t *testing.T) {
	p := NewArknights()
	assert.Equal(t, "arknight", p.GameID())
	assert.Equal(t, "Arknight_Wallpaper", p.DefaultFolder())

	payload := `{"retcode":0,"data":{"fankitList":[
		{"_id":"abc","title":"Amiya","artistName":"Kuro","wallpaper":{"l":"/img/amiya.png"}},
		{"_id":"empty","title":"Empty","artistName":"None","wallpaper":{"l":""}}
	]}}`

	items, err := p.FetchItems(context.Background(), stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "abc", URL: "https://webusstatic.yo-star.com/img/amiya.png", FileName: "Amiya (Kuro)", Type: "wallpaper"},
	}, items)
}

func TestAzurLane_FetchItems(t *testing.T) {
	p := NewAzurLane()
	assert.Equal(t, "azurlane", p.GameID())
	assert.Equal(t, "AzurLane_Wallpaper", p.DefaultFolder())

	payload := `{"statusCode":200,"data":{"rows":[
		{"id":7,"title":"Enterprise","artist":"Hao","works":"az/ent.jpg"},
		{"id":8,"title":"NoWork","artist":"Anon","works":" "}
	]}}`

	items, err := p.FetchItems(context.Background(), stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "7", URL: "https://webusstatic.yo-star.com/az/ent.jpg", FileName: "Enterprise(Hao)", Type: "wallpaper"},
	}, items)
}

func TestMahjongSoul_FetchItems(t *testing.T) {
	p := NewMahjongSoul()
	assert.Equal(t, "mahjong_soul", p.GameID())
	assert.Equal(t, "MahjongSoul_Wallpaper", p.DefaultFolder())

	payload := `{"code":0,"data":{"rows":[
		{"id":10,"title":"Ichihime","pc":"https://cdn/pc.jpg","mobile1":"https://cdn/m1.jpg","mobile2":""},
		{"id":11,"title":"Nikaidou","pc":"","mobile1":"","mobile2":"https://cdn/m2.jpg"}
	]}}`

	items, err := p.FetchItems(context.Background(), stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "10", URL: "https://cdn/pc.jpg", FileName: "Ichihime", SubDir: "pc", Type: "wallpaper"},
		{IDGallery: "10", URL: "https://cdn/m1.jpg", FileName: "Ichihime", SubDir: "mobile1", Type: "mobile1"},
		{IDGallery: "11", URL: "https://cdn/m2.jpg", FileName: "Nikaidou", SubDir: "mobile2", Type: "mobile2"},
	}, items)
}

func TestAzurLaneComic_FetchItems(t *testing.T) {
	p := NewAzurLaneComic()
	assert.Equal(t, "azurlane", p.Name())
	assert.Equal(t, "azurlane", p.GameID())
	assert.Equal(t, "AzurLane_Comic", p.DefaultFolder())

	payload := `{"retcode":2000,"data":{"pageCountNum":2,"comicList":[
		{"_id":"c19","chapters":19,"title":"Chapter 19","comic":["azurlane_4koma_web/comic/1.jpg","","azurlane_4koma_web/comic/2.png"]},
		{"_id":"c18","chapters":18,"title":"Chapter: 18?","comic":["https://cdn.example/3.jpg"]}
	]}}`

	items, err := p.FetchItems(context.Background(), stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "c19_01", URL: "https://webusstatic.yo-star.com/azurlane_4koma_web/comic/1.jpg", FileName: "01", SubDir: "Chapter_19", Type: "comic"},
		{IDGallery: "c19_03", URL: "https://webusstatic.yo-star.com/azurlane_4koma_web/comic/2.png", FileName: "03", SubDir: "Chapter_19", Type: "comic"},
		{IDGallery: "c18_01", URL: "https://cdn.example/3.jpg", FileName: "01", SubDir: "Chapter__18_", Type: "comic"},
	}, items)
}

func TestAzurLaneComic_PaginationAndAPIRetcodeError(t *testing.T) {
	p := NewAzurLaneComic()
	var requestedPages []string
	fetcher := funcFetcher(func(_ context.Context, rawURL string) ([]byte, error) {
		u, err := url.Parse(rawURL)
		require.NoError(t, err)
		page := u.Query().Get("pageIndex")
		requestedPages = append(requestedPages, page)
		if page == "1" {
			return []byte(`{"retcode":2000,"data":{"pageCountNum":3,"comicList":[
				{"_id":"c3","chapters":3,"title":"Chapter 03","comic":["a/3.jpg"]},
				{"_id":"c2","chapters":2,"title":"Chapter 02","comic":["a/2.jpg"]}
			]}}`), nil
		}
		return []byte(`{"retcode":2000,"data":{"pageCountNum":3,"comicList":[
			{"_id":"c1","chapters":1,"title":"Chapter 01","comic":["a/1.jpg"]}
		]}}`), nil
	})

	items, err := p.FetchItems(context.Background(), fetcher)
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, requestedPages)
	assert.Len(t, items, 3)
	assert.Equal(t, "c1_01", items[2].IDGallery)

	_, err = p.FetchItems(context.Background(), stubFetcher{body: []byte(`{"retcode":5002,"msg":"invalid type"}`)})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "5002")
}

func TestProviders_Errors(t *testing.T) {
	providers := []Provider{
		NewAetherGazer(),
		NewArknights(),
		NewAzurLane(),
		NewAzurLaneComic(),
		NewMahjongSoul(),
	}
	for _, p := range providers {
		t.Run(p.Name()+"_fetch_error", func(t *testing.T) {
			_, err := p.FetchItems(context.Background(), stubFetcher{err: errors.New("network down")})
			require.Error(t, err)
		})
		t.Run(p.Name()+"_invalid_json", func(t *testing.T) {
			_, err := p.FetchItems(context.Background(), stubFetcher{body: []byte("{bad json")})
			require.Error(t, err)
		})
	}
}
