package store

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_OpenReopenAndExistingKeys(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nested", "gallery.db")

	st, err := Open(ctx, dbPath)
	require.NoError(t, err)

	require.NoError(t, st.Insert(ctx, Record{
		IDGallery: "101",
		Game:      "aether_gazer",
		Type:      "wallpaper",
		FileName:  "img1.jpg",
		URL:       "https://example.com/1.jpg",
	}))
	require.NoError(t, st.Insert(ctx, Record{
		IDGallery: "101",
		Game:      "aether_gazer",
		Type:      "mobile",
		FileName:  "img1_m.jpg",
		URL:       "https://example.com/1m.jpg",
	}))
	require.NoError(t, st.Insert(ctx, Record{
		IDGallery: "101",
		Game:      "azurlane",
		Type:      "wallpaper",
		FileName:  "az1.jpg",
		URL:       "https://example.com/az1.jpg",
	}))
	require.NoError(t, st.Close())

	// Reopen existing file and verify data persists.
	reopened, err := Open(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = reopened.Close() })

	agKeys, err := reopened.ExistingKeys(ctx, "aether_gazer")
	require.NoError(t, err)
	assert.Len(t, agKeys, 2)
	assert.Contains(t, agKeys, Key{IDGallery: "101", Type: "wallpaper"})
	assert.Contains(t, agKeys, Key{IDGallery: "101", Type: "mobile"})

	azKeys, err := reopened.ExistingKeys(ctx, "azurlane")
	require.NoError(t, err)
	assert.Len(t, azKeys, 1)
	assert.Contains(t, azKeys, Key{IDGallery: "101", Type: "wallpaper"})
}

func TestStore_ConcurrentInserts(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "concurrent.db")

	st, err := Open(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })

	const workers = 10
	const perWorker = 10

	var wg sync.WaitGroup
	errs := make(chan error, workers*perWorker)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				id := fmt.Sprintf("%d-%d", workerID, i)
				if err := st.Insert(ctx, Record{
					IDGallery: id,
					Game:      "mahjong_soul",
					Type:      "wallpaper",
					FileName:  id + ".png",
					URL:       "https://example.com/" + id + ".png",
				}); err != nil {
					errs <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		require.NoError(t, err)
	}

	keys, err := st.ExistingKeys(ctx, "mahjong_soul")
	require.NoError(t, err)
	assert.Len(t, keys, workers*perWorker)
}
