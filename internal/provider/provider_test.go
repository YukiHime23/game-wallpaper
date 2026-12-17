package provider

import (
	"context"
	"errors"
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

func TestProviders_Errors(t *testing.T) {
	providers := []Provider{
		NewAetherGazer(),
		NewArknights(),
		NewAzurLane(),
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
