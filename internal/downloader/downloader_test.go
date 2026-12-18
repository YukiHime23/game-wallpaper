package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveFileName(t *testing.T) {
	tests := []struct {
		name        string
		rawURL      string
		requested   string
		contentType string
		want        string
	}{
		{
			name:      "does not double-append extension",
			rawURL:    "https://cdn.example.com/a.jpg",
			requested: "Summer Art.JPG",
			want:      "Summer_Art.jpg",
		},
		{
			name:      "preserves dots in title without treating them as extension",
			rawURL:    "https://cdn.example.com/img/art_01.png?v=2",
			requested: "Ver. 1.5 (Artist)",
			want:      "Ver._1.5_(Artist).png",
		},
		{
			name:      "sanitizes windows illegal characters and trailing dots",
			rawURL:    "https://cdn.example.com/file.webp",
			requested: `A/B\C:D*E?F"G<H>I|J... `,
			want:      "A-B-C_D_E_F_G_H_I_J.webp",
		},
		{
			name:      "empty requested name falls back to URL base",
			rawURL:    "https://cdn.example.com/path/hero_banner.png",
			requested: "",
			want:      "hero_banner.png",
		},
		{
			name:        "falls back to content-type when URL and name lack extension",
			rawURL:      "https://cdn.example.com/download?id=42",
			requested:   "Wall 42",
			contentType: "image/jpeg",
			want:        "Wall_42.jpg",
		},
		{
			name:      "empty everything falls back to wallpaper",
			rawURL:    "https://cdn.example.com/",
			requested: "   ",
			want:      "wallpaper",
		},
		{
			name:      "zip URL extension without double-append",
			rawURL:    "https://cdn.example.com/stickers/pack.zip",
			requested: "Taking on Terra's Toughest - 5.zip",
			want:      "Taking_on_Terra's_Toughest_-_5.zip",
		},
		{
			name:        "falls back to application/zip content-type",
			rawURL:      "https://cdn.example.com/download?id=99",
			requested:   "Birthday Pack",
			contentType: "application/zip",
			want:        "Birthday_Pack.zip",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveFileName(tc.rawURL, tc.requested, tc.contentType)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestClient_Fetch(t *testing.T) {
	t.Run("retries 503 then succeeds", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		c := New(srv.Client(), WithMaxRetries(2), WithBackoff(time.Millisecond))
		body, err := c.Fetch(context.Background(), srv.URL)
		require.NoError(t, err)
		assert.Equal(t, `{"ok":true}`, string(body))
		assert.Equal(t, int32(2), calls.Load())
	})

	t.Run("does not retry 404", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()

		c := New(srv.Client(), WithMaxRetries(2), WithBackoff(time.Millisecond))
		_, err := c.Fetch(context.Background(), srv.URL)
		require.Error(t, err)
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("stops immediately when context canceled", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		c := New(srv.Client(), WithMaxRetries(2), WithBackoff(time.Second))
		_, err := c.Fetch(ctx, srv.URL)
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestClient_DownloadFile(t *testing.T) {
	t.Run("downloads file atomically with retry on 500", func(t *testing.T) {
		var calls atomic.Int32
		payload := []byte("fake-png-binary-content")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(payload)
		}))
		defer srv.Close()

		destDir := filepath.Join(t.TempDir(), "out")
		c := New(srv.Client(), WithMaxRetries(2), WithBackoff(time.Millisecond))

		name, err := c.DownloadFile(context.Background(), srv.URL+"/img", "Amiya: Ver 1.0", destDir)
		require.NoError(t, err)
		assert.Equal(t, "Amiya__Ver_1.0.png", name)

		got, err := os.ReadFile(filepath.Join(destDir, name))
		require.NoError(t, err)
		assert.Equal(t, payload, got)
	})

	t.Run("cleans up temp files on truncated body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("short"))
		}))
		defer srv.Close()

		destDir := t.TempDir()
		c := New(srv.Client(), WithMaxRetries(0), WithBackoff(time.Millisecond))

		_, err := c.DownloadFile(context.Background(), srv.URL+"/broken.jpg", "broken", destDir)
		require.Error(t, err)

		entries, err := os.ReadDir(destDir)
		require.NoError(t, err)
		assert.Empty(t, entries, "no partial or temp files should remain")
	})
}
