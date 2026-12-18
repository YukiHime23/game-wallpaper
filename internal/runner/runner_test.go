package runner

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/YukiHime23/go-wallpaper-yostar/internal/config"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/downloader"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/provider"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_EndToEndDedupAndPartialFailure(t *testing.T) {
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"errorCode":"0","data":{"total":2,"records":[
			{"id":1,"brief":"Wall1","pcUrl":"%s/img/1.jpg","h5Url":"%s/img/1m.png"},
			{"id":2,"brief":"Wall2","pcUrl":"%s/img/missing.jpg","h5Url":""}
		]}}`, srvURL, srvURL, srvURL)
	})
	mux.HandleFunc("/img/1.jpg", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("jpg-bytes"))
	})
	mux.HandleFunc("/img/1m.png", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("png-bytes"))
	})
	mux.HandleFunc("/img/missing.jpg", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	root := t.TempDir()
	dbPath := filepath.Join(root, "test.db")
	outDir := filepath.Join(root, "out")

	ctx := context.Background()
	st, err := store.Open(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	// Pre-seed id=1 wallpaper to verify type-aware dedup still downloads id=1 mobile.
	require.NoError(t, st.Insert(ctx, store.Record{
		IDGallery: "1",
		Game:      "aether_gazer",
		Type:      "wallpaper",
		FileName:  "Wall1_1.jpg",
		URL:       srvURL + "/img/1.jpg",
	}))

	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.AetherGazer{APIURL: srvURL + "/api"}
	cfg := config.Config{
		OutputDir: outDir,
		DBPath:    dbPath,
		Workers:   2,
		QueueSize: 10,
		Timeout:   5 * time.Second,
	}
	logger := log.New(io.Discard, "", 0)

	sum, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 3, Skipped: 1, Downloaded: 1, Failed: 1}, sum)

	mobileData, err := os.ReadFile(filepath.Join(outDir, "mobileContentImg", "Wall1_1.png"))
	require.NoError(t, err)
	assert.Equal(t, []byte("png-bytes"), mobileData)

	// Second run skips both id=1 wallpaper and id=1 mobile, only attempts missing.jpg.
	sum2, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 3, Skipped: 2, Downloaded: 0, Failed: 1}, sum2)
}

func TestRun_StreamingPaginationAndZipArt(t *testing.T) {
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/birthday/list", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageIndex") == "1" {
			fmt.Fprintf(w, `{"code":0,"data":{"count":2,"rows":[
				{"id":72,"title":"Chi Lin","banner":"%s/b72.png","content":"<a href=\"%s/p72.zip\">zip</a>"}
			]}}`, srvURL, srvURL)
			return
		}
		fmt.Fprintf(w, `{"code":0,"data":{"count":2,"rows":[
			{"id":71,"title":"Mila","banner":"%s/b71.png","content":"<a href=\"%s/p71.zip\">zip</a>"}
		]}}`, srvURL, srvURL)
	})
	mux.HandleFunc("/b72.png", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("b72")) })
	mux.HandleFunc("/p72.zip", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("z72")) })
	mux.HandleFunc("/b71.png", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("b71")) })
	mux.HandleFunc("/p71.zip", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("z71")) })

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	root := t.TempDir()
	dbPath := filepath.Join(root, "art.db")
	outDir := filepath.Join(root, "art")

	ctx := context.Background()
	st, err := store.Open(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.MahjongSoulArt{APIURL: srvURL + "/api/birthday/list?pageIndex=1&pageNum=1&type=0"}
	cfg := config.Config{
		OutputDir: outDir,
		DBPath:    dbPath,
		Workers:   2,
		QueueSize: 4,
		Timeout:   5 * time.Second,
	}
	logger := log.New(io.Discard, "", 0)

	sum, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 4, Skipped: 0, Downloaded: 4, Failed: 0}, sum)

	b72, err := os.ReadFile(filepath.Join(outDir, "Chi_Lin_banner.png"))
	require.NoError(t, err)
	assert.Equal(t, []byte("b72"), b72)

	z71, err := os.ReadFile(filepath.Join(outDir, "Mila.zip"))
	require.NoError(t, err)
	assert.Equal(t, []byte("z71"), z71)

	sum2, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 4, Skipped: 4, Downloaded: 0, Failed: 0}, sum2)
}

func TestRun_MidStreamAPIError(t *testing.T) {
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("index") == "1" {
			fmt.Fprintf(w, `{"code":0,"data":{"count":2,"rows":[
				{"id":1,"title":"Page1","author":"Art","image1":"%s/1.png"}
			]}}`, srvURL)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("/1.png", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("page1-ok"))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	outDir := t.TempDir()
	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.Arknights{APIURL: srvURL + "/api?index=1&size=1"}
	cfg := config.Config{
		OutputDir: outDir,
		Workers:   2,
		QueueSize: 4,
		Timeout:   5 * time.Second,
	}

	sum, err := Run(ctx, p, st, dl, cfg, log.New(io.Discard, "", 0))
	require.Error(t, err)
	assert.Equal(t, 1, sum.Downloaded)

	got, readErr := os.ReadFile(filepath.Join(outDir, "Page1_(Art).png"))
	require.NoError(t, readErr)
	assert.Equal(t, []byte("page1-ok"), got)
}

func TestRun_FatalAPIFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.AzurLane{APIURL: srv.URL}
	cfg := config.Config{
		OutputDir: t.TempDir(),
		Workers:   2,
		QueueSize: 10,
		Timeout:   5 * time.Second,
	}

	_, err = Run(ctx, p, st, dl, cfg, log.New(io.Discard, "", 0))
	require.Error(t, err)
}

func TestRun_ContextCanceled(t *testing.T) {
	var srvURL string
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"code":0,"data":{"count":1,"rows":[
			{"id":1,"title":"Slow","pc":"%s/slow.jpg"}
		]}}`, srvURL)
	})
	mux.HandleFunc("/slow.jpg", func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	st, err := store.Open(context.Background(), ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	outDir := t.TempDir()
	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.MahjongSoul{APIURL: srvURL + "/api"}
	cfg := config.Config{
		OutputDir: outDir,
		Workers:   1,
		QueueSize: 10,
		Timeout:   5 * time.Second,
	}

	sum, err := Run(ctx, p, st, dl, cfg, log.New(io.Discard, "", 0))
	require.NoError(t, err)
	assert.Equal(t, 0, sum.Downloaded)

	entries, err := os.ReadDir(filepath.Join(outDir, "pc"))
	if err == nil {
		assert.Empty(t, entries)
	}
}

func TestRun_AzurLaneComicEndToEnd(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/comic/list", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"retcode":2000,"data":{"pageCountNum":1,"comicList":[
			{"_id":"ch19","chapters":19,"title":"Chapter 19","comic":["comic/1.jpg","comic/2.jpg","comic/3.png"]}
		]}}`))
	})
	mux.HandleFunc("/comic/1.jpg", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("p1")) })
	mux.HandleFunc("/comic/2.jpg", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("p2")) })
	mux.HandleFunc("/comic/3.png", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("p3")) })

	srv := httptest.NewServer(mux)
	defer srv.Close()

	root := t.TempDir()
	dbPath := filepath.Join(root, "comic.db")
	outDir := filepath.Join(root, "comics")

	ctx := context.Background()
	st, err := store.Open(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	// Pre-seed one wallpaper entry and page 1 of chapter 19.
	require.NoError(t, st.Insert(ctx, store.Record{
		IDGallery: "ch19_01",
		Game:      "azurlane",
		Type:      "wallpaper",
		FileName:  "Wall.jpg",
		URL:       srv.URL + "/wall.jpg",
	}))
	require.NoError(t, st.Insert(ctx, store.Record{
		IDGallery: "ch19_01",
		Game:      "azurlane",
		Type:      "comic",
		FileName:  "01.jpg",
		URL:       srv.URL + "/comic/1.jpg",
	}))

	dl := downloader.New(srv.Client(), downloader.WithMaxRetries(0), downloader.WithBackoff(time.Millisecond))
	p := &provider.AzurLaneComic{
		APIURL:       srv.URL + "/api/comic/list?pageIndex=1&pageNum=50&type=1",
		AssetBaseURL: srv.URL + "/",
	}
	cfg := config.Config{
		OutputDir: outDir,
		DBPath:    dbPath,
		Workers:   2,
		QueueSize: 10,
		Timeout:   5 * time.Second,
	}
	logger := log.New(io.Discard, "", 0)

	sum, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 3, Skipped: 1, Downloaded: 2, Failed: 0}, sum)

	p2, err := os.ReadFile(filepath.Join(outDir, "Chapter_19", "02.jpg"))
	require.NoError(t, err)
	assert.Equal(t, []byte("p2"), p2)

	p3, err := os.ReadFile(filepath.Join(outDir, "Chapter_19", "03.png"))
	require.NoError(t, err)
	assert.Equal(t, []byte("p3"), p3)

	// Second run skips all 3 comic pages.
	sum2, err := Run(ctx, p, st, dl, cfg, logger)
	require.NoError(t, err)
	assert.Equal(t, Summary{Total: 3, Skipped: 3, Downloaded: 0, Failed: 0}, sum2)
}
