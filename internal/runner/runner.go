package runner

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/YukiHime23/go-wallpaper-yostar/internal/config"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/downloader"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/provider"
	"github.com/YukiHime23/go-wallpaper-yostar/internal/store"
)

// GalleryStore abstracts persistence operations needed by Runner.
type GalleryStore interface {
	ExistingKeys(ctx context.Context, game string) (map[store.Key]struct{}, error)
	Insert(ctx context.Context, rec store.Record) error
}

// FileDownloader abstracts API fetching and file downloading needed by Runner.
type FileDownloader interface {
	provider.Fetcher
	DownloadFile(ctx context.Context, rawURL, fileName, destDir string) (string, error)
}

// Summary reports the outcome of a download run.
type Summary struct {
	Total      int
	Skipped    int
	Downloaded int
	Failed     int
}

// RunCLI executes the full CLI lifecycle for a game provider and returns a process exit code.
func RunCLI(p provider.Provider, args []string) int {
	cfg, err := config.Load(p.Name(), args, p.DefaultFolder())
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		log.Printf("Configuration error: %v", err)
		return 1
	}
	return RunCLIWithConfig(p, cfg)
}

// RunCLIWithConfig executes the CLI lifecycle using a pre-loaded Config and returns a process exit code.
func RunCLIWithConfig(p provider.Provider, cfg config.Config) int {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Printf("Database error: %v", err)
		return 1
	}
	defer func() {
		if closeErr := st.Close(); closeErr != nil {
			log.Printf("Warning: failed to close database: %v", closeErr)
		}
	}()

	httpClient := &http.Client{Timeout: cfg.Timeout}
	dl := downloader.New(httpClient)

	if _, err := Run(ctx, p, st, dl, cfg, logger); err != nil {
		log.Printf("Execution error: %v", err)
		return 1
	}
	return 0
}

// Run streams items page-by-page from p, skips existing entries, and downloads remaining items concurrently.
func Run(
	ctx context.Context,
	p provider.Provider,
	st GalleryStore,
	dl FileDownloader,
	cfg config.Config,
	logger *log.Logger,
) (Summary, error) {
	if logger == nil {
		logger = log.Default()
	}

	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return Summary{}, fmt.Errorf("create output directory %q: %w", cfg.OutputDir, err)
	}

	existing, err := st.ExistingKeys(ctx, p.GameID())
	if err != nil {
		return Summary{}, err
	}

	seen := make(map[store.Key]struct{}, len(existing))
	for k := range existing {
		seen[k] = struct{}{}
	}

	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	queueSize := cfg.QueueSize
	if queueSize < 1 {
		queueSize = 1
	}

	queue := make(chan provider.Item, queueSize)
	var downloaded atomic.Int64
	var failed atomic.Int64

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range queue {
				if ctx.Err() != nil {
					return
				}

				destDir := cfg.OutputDir
				if item.SubDir != "" {
					destDir = filepath.Join(cfg.OutputDir, item.SubDir)
				}

				savedName, err := dl.DownloadFile(ctx, item.URL, item.FileName, destDir)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					logger.Printf("[%s] error downloading %q: %v", p.Name(), item.FileName, err)
					failed.Add(1)
					continue
				}

				if err := st.Insert(ctx, store.Record{
					IDGallery: item.IDGallery,
					Game:      p.GameID(),
					Type:      item.Type,
					FileName:  savedName,
					URL:       item.URL,
				}); err != nil {
					logger.Printf("[%s] error saving record for %q: %v", p.Name(), savedName, err)
					failed.Add(1)
					continue
				}

				logger.Printf("[%s] downloaded %q (%s)", p.Name(), savedName, item.Type)
				downloaded.Add(1)
			}
		}()
	}

	var total, skipped int
	streamErr := p.StreamItems(ctx, dl, func(item provider.Item) bool {
		total++
		k := store.Key{IDGallery: item.IDGallery, Type: item.Type}
		if _, ok := seen[k]; ok {
			skipped++
			return true
		}
		seen[k] = struct{}{}

		select {
		case <-ctx.Done():
			return false
		case queue <- item:
			return true
		}
	})

	close(queue)
	wg.Wait()

	summary := Summary{
		Total:      total,
		Skipped:    skipped,
		Downloaded: int(downloaded.Load()),
		Failed:     int(failed.Load()),
	}

	logger.Printf(
		"[%s] total=%d downloaded=%d skipped=%d failed=%d",
		p.Name(), summary.Total, summary.Downloaded, summary.Skipped, summary.Failed,
	)

	if streamErr != nil && !errors.Is(streamErr, context.Canceled) && !errors.Is(streamErr, context.DeadlineExceeded) {
		return summary, streamErr
	}

	return summary, nil
}
