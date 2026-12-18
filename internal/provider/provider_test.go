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

func TestAetherGazer_StreamItems(t *testing.T) {
	p := NewAetherGazer()
	assert.Equal(t, "aether_gazer", p.GameID())
	assert.Equal(t, "AetherGazer_Wallpaper", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "size=999")

	payload := `{"errorCode":"0","data":{"total":2,"records":[
		{"id":109,"brief":"","pcUrl":"https://cdn/109.png","h5Url":"https://cdn/109m.png"},
		{"id":110,"brief":"Summer","pcUrl":"","h5Url":"https://cdn/110m.png"}
	]}}`

	items, err := CollectItems(context.Background(), p, stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "109", URL: "https://cdn/109.png", FileName: "109", SubDir: "contentImg", Type: "wallpaper"},
		{IDGallery: "109", URL: "https://cdn/109m.png", FileName: "109", SubDir: "mobileContentImg", Type: "mobile"},
		{IDGallery: "110", URL: "https://cdn/110m.png", FileName: "Summer_110", SubDir: "mobileContentImg", Type: "mobile"},
	}, items)

	_, err = CollectItems(context.Background(), p, stubFetcher{body: []byte(`{"errorCode":"500","message":"bad"}`)})
	require.Error(t, err)
}

func TestArknights_StreamItemsAndPagination(t *testing.T) {
	p := NewArknights()
	assert.Equal(t, "arknight", p.GameID())
	assert.Equal(t, "Arknight_Wallpaper", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "size=50")

	var pages []string
	fetcher := funcFetcher(func(_ context.Context, rawURL string) ([]byte, error) {
		u, err := url.Parse(rawURL)
		require.NoError(t, err)
		idx := u.Query().Get("index")
		pages = append(pages, idx)
		if idx == "1" {
			return []byte(`{"code":0,"message":"ok","data":{"count":3,"rows":[
				{"id":5222,"title":"Thanksgiving","author":"Maeka","image1":"https://cdn/1.png"},
				{"id":5221,"title":"Empty","author":"None","image1":""}
			]}}`), nil
		}
		return []byte(`{"code":0,"message":"ok","data":{"count":3,"rows":[
			{"id":5219,"title":"Azure Dream","author":"","image1":"https://cdn/2.jpg"}
		]}}`), nil
	})

	items, err := CollectItems(context.Background(), p, fetcher)
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, pages)
	assert.Equal(t, []Item{
		{IDGallery: "5222", URL: "https://cdn/1.png", FileName: "Thanksgiving (Maeka)", Type: "wallpaper"},
		{IDGallery: "5219", URL: "https://cdn/2.jpg", FileName: "Azure Dream", Type: "wallpaper"},
	}, items)
}

func TestArknightsStickers_StreamItems(t *testing.T) {
	p := NewArknightsStickers()
	assert.Equal(t, "arknights", p.Name())
	assert.Equal(t, "arknight", p.GameID())
	assert.Equal(t, "Arknights_Stickers", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "size=50")

	var pages []string
	fetcher := funcFetcher(func(_ context.Context, rawURL string) ([]byte, error) {
		u, err := url.Parse(rawURL)
		require.NoError(t, err)
		idx := u.Query().Get("index")
		pages = append(pages, idx)
		if idx == "1" {
			return []byte(`{"code":0,"data":{"total":2,"rows":[
				{"id":5295,"title":"Terra Pack 5","download":["https://cdn/pack5.zip"]}
			]}}`), nil
		}
		return []byte(`{"code":0,"data":{"total":2,"rows":[
			{"id":5193,"title":"Terra Pack 4","download":["https://cdn/p4a.zip","https://cdn/p4b.zip"]}
		]}}`), nil
	})

	items, err := CollectItems(context.Background(), p, fetcher)
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, pages)
	assert.Equal(t, []Item{
		{IDGallery: "5295", URL: "https://cdn/pack5.zip", FileName: "Terra Pack 5", Type: "sticker"},
		{IDGallery: "5193_01", URL: "https://cdn/p4a.zip", FileName: "Terra Pack 4_01", Type: "sticker"},
		{IDGallery: "5193_02", URL: "https://cdn/p4b.zip", FileName: "Terra Pack 4_02", Type: "sticker"},
	}, items)
}

func TestAzurLane_StreamItemsAndPagination(t *testing.T) {
	p := NewAzurLane()
	assert.Equal(t, "azurlane", p.GameID())
	assert.Equal(t, "AzurLane_Wallpaper", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "page_num=50")

	var pages []string
	fetcher := funcFetcher(func(_ context.Context, rawURL string) ([]byte, error) {
		u, err := url.Parse(rawURL)
		require.NoError(t, err)
		idx := u.Query().Get("page_index")
		pages = append(pages, idx)
		if idx == "1" {
			return []byte(`{"statusCode":2000,"data":{"total":2,"rows":[
				{"id":7,"title":"Enterprise","artist":"Hao","works":"az/ent.jpg"}
			]}}`), nil
		}
		return []byte(`{"statusCode":2000,"data":{"total":2,"rows":[
			{"id":8,"title":"Belfast","artist":"Kisetsu","works":"az/bel.png"}
		]}}`), nil
	})

	items, err := CollectItems(context.Background(), p, fetcher)
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, pages)
	assert.Equal(t, []Item{
		{IDGallery: "7", URL: "https://webusstatic.yo-star.com/az/ent.jpg", FileName: "Enterprise(Hao)", Type: "wallpaper"},
		{IDGallery: "8", URL: "https://webusstatic.yo-star.com/az/bel.png", FileName: "Belfast(Kisetsu)", Type: "wallpaper"},
	}, items)
}

func TestMahjongSoul_StreamItems(t *testing.T) {
	p := NewMahjongSoul()
	assert.Equal(t, "mahjong_soul", p.GameID())
	assert.Equal(t, "MahjongSoul_Wallpaper", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "pageNum=50")

	payload := `{"code":0,"data":{"count":2,"rows":[
		{"id":10,"title":"Ichihime","pc":"https://cdn/pc.jpg","mobile1":"https://cdn/m1.jpg","mobile2":""},
		{"id":11,"title":"Nikaidou","pc":"","mobile1":"","mobile2":"https://cdn/m2.jpg"}
	]}}`

	items, err := CollectItems(context.Background(), p, stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "10", URL: "https://cdn/pc.jpg", FileName: "Ichihime", SubDir: "pc", Type: "wallpaper"},
		{IDGallery: "10", URL: "https://cdn/m1.jpg", FileName: "Ichihime", SubDir: "mobile1", Type: "mobile1"},
		{IDGallery: "11", URL: "https://cdn/m2.jpg", FileName: "Nikaidou", SubDir: "mobile2", Type: "mobile2"},
	}, items)
}

func TestMahjongSoulComic_StreamItems(t *testing.T) {
	p := NewMahjongSoulComic()
	assert.Equal(t, "mahjongsoul", p.Name())
	assert.Equal(t, "mahjong_soul", p.GameID())
	assert.Equal(t, "MahjongSoul_Comic", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "pageNum=50")

	payload := `{"code":0,"data":{"count":2,"rows":[
		{"id":166,"title":"Episode 158","content":"https://cdn/158.png","chapters":159},
		{"id":165,"title":"","content":"https://cdn/157.png","chapters":158}
	]}}`

	items, err := CollectItems(context.Background(), p, stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "166", URL: "https://cdn/158.png", FileName: "Episode 158", Type: "comic"},
		{IDGallery: "165", URL: "https://cdn/157.png", FileName: "Episode_158", Type: "comic"},
	}, items)
}

func TestMahjongSoulArt_StreamItems(t *testing.T) {
	p := NewMahjongSoulArt()
	assert.Equal(t, "mahjongsoul", p.Name())
	assert.Equal(t, "mahjong_soul", p.GameID())
	assert.Equal(t, "MahjongSoul_Art", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "pageNum=50")

	payload := `{"code":0,"data":{"count":2,"rows":[
		{
			"id":72,
			"title":"Chi Lin's Birthday Present",
			"banner":"https://cdn/banner72.png",
			"content":"<p><a href=\"https://cdn/all72.zip?v=1&amp;x=2\">download</a> <a href=\"https://cdn/all72.zip?v=1&amp;x=2\">dup</a></p>"
		},
		{
			"id":71,
			"title":"Dual Pack",
			"banner":"",
			"content":"<a href=\"https://cdn/a.zip\">a</a> <a href=\"https://cdn/b.zip\">b</a>"
		}
	]}}`

	items, err := CollectItems(context.Background(), p, stubFetcher{body: []byte(payload)})
	require.NoError(t, err)
	assert.Equal(t, []Item{
		{IDGallery: "72", URL: "https://cdn/banner72.png", FileName: "Chi Lin's Birthday Present_banner", Type: "art_banner"},
		{IDGallery: "72", URL: "https://cdn/all72.zip?v=1&x=2", FileName: "Chi Lin's Birthday Present", Type: "art_zip"},
		{IDGallery: "71_01", URL: "https://cdn/a.zip", FileName: "Dual Pack_01", Type: "art_zip"},
		{IDGallery: "71_02", URL: "https://cdn/b.zip", FileName: "Dual Pack_02", Type: "art_zip"},
	}, items)
}

func TestAzurLaneComic_StreamItemsAndPagination(t *testing.T) {
	p := NewAzurLaneComic()
	assert.Equal(t, "azurlane", p.Name())
	assert.Equal(t, "azurlane", p.GameID())
	assert.Equal(t, "AzurLane_Comic", p.DefaultFolder())
	assert.Contains(t, p.APIURL, "pageNum=50")

	var requestedPages []string
	fetcher := funcFetcher(func(_ context.Context, rawURL string) ([]byte, error) {
		u, err := url.Parse(rawURL)
		require.NoError(t, err)
		page := u.Query().Get("pageIndex")
		requestedPages = append(requestedPages, page)
		if page == "1" {
			return []byte(`{"retcode":2000,"data":{"pageCountNum":3,"comicList":[
				{"_id":"c3","chapters":3,"title":"Chapter 03","comic":["a/3.jpg",""]},
				{"_id":"c2","chapters":2,"title":"Chapter: 02?","comic":["https://cdn.example/2.png"]}
			]}}`), nil
		}
		return []byte(`{"retcode":2000,"data":{"pageCountNum":3,"comicList":[
			{"_id":"c1","chapters":1,"title":"Chapter 01","comic":["a/1.jpg"]}
		]}}`), nil
	})

	items, err := CollectItems(context.Background(), p, fetcher)
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "2"}, requestedPages)
	assert.Equal(t, []Item{
		{IDGallery: "c3_01", URL: "https://webusstatic.yo-star.com/a/3.jpg", FileName: "01", SubDir: "Chapter_03", Type: "comic"},
		{IDGallery: "c2_01", URL: "https://cdn.example/2.png", FileName: "01", SubDir: "Chapter__02_", Type: "comic"},
		{IDGallery: "c1_01", URL: "https://webusstatic.yo-star.com/a/1.jpg", FileName: "01", SubDir: "Chapter_01", Type: "comic"},
	}, items)

	_, err = CollectItems(context.Background(), p, stubFetcher{body: []byte(`{"retcode":5002,"msg":"invalid type"}`)})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "5002")
}

func TestProviders_Errors(t *testing.T) {
	providers := []Provider{
		NewAetherGazer(),
		NewArknights(),
		NewArknightsStickers(),
		NewAzurLane(),
		NewAzurLaneComic(),
		NewMahjongSoul(),
		NewMahjongSoulComic(),
		NewMahjongSoulArt(),
	}
	for _, p := range providers {
		t.Run(p.Name()+"_"+p.DefaultFolder()+"_fetch_error", func(t *testing.T) {
			_, err := CollectItems(context.Background(), p, stubFetcher{err: errors.New("network down")})
			require.Error(t, err)
		})
		t.Run(p.Name()+"_"+p.DefaultFolder()+"_invalid_json", func(t *testing.T) {
			_, err := CollectItems(context.Background(), p, stubFetcher{body: []byte("{bad json")})
			require.Error(t, err)
		})
	}
}
