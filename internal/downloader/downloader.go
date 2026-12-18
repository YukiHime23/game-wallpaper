package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultMaxRetries = 2
	defaultBackoff    = 500 * time.Millisecond
)

var knownFileExts = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".gif":  {},
	".webp": {},
	".bmp":  {},
	".avif": {},
	".svg":  {},
	".zip":  {},
}

// Option customizes a Client.
type Option func(*Client)

// WithMaxRetries sets the maximum number of retry attempts after an initial failure.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxRetries = n
		}
	}
}

// WithBackoff sets the base delay before retrying transient failures.
func WithBackoff(d time.Duration) Option {
	return func(c *Client) {
		if d >= 0 {
			c.baseBackoff = d
		}
	}
}

// Client wraps a reusable *http.Client with retries and safe file downloads.
type Client struct {
	httpClient  *http.Client
	maxRetries  int
	baseBackoff time.Duration
}

// New creates a Client wrapping httpClient (or a default client if nil).
func New(httpClient *http.Client, opts ...Option) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	c := &Client{
		httpClient:  httpClient,
		maxRetries:  defaultMaxRetries,
		baseBackoff: defaultBackoff,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Fetch performs a GET request and returns the response body on HTTP 200.
func (c *Client) Fetch(ctx context.Context, rawURL string) ([]byte, error) {
	var body []byte
	err := c.doWithRetry(ctx, rawURL, func(resp *http.Response) (bool, error) {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return true, fmt.Errorf("read response body: %w", err)
		}
		body = data
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}

// DownloadFile downloads rawURL into destDir using a sanitized filename and atomic write.
// It returns the final filename (base + extension) written to destDir.
func (c *Client) DownloadFile(ctx context.Context, rawURL, fileName, destDir string) (string, error) {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("create destination directory: %w", err)
	}

	var resolvedName string
	err := c.doWithRetry(ctx, rawURL, func(resp *http.Response) (bool, error) {
		resolvedName = ResolveFileName(rawURL, fileName, resp.Header.Get("Content-Type"))
		finalPath := filepath.Join(destDir, resolvedName)

		if err := writeAtomically(destDir, finalPath, resp.Body); err != nil {
			return true, err
		}
		return false, nil
	})
	if err != nil {
		return "", err
	}
	return resolvedName, nil
}

type statusError struct {
	code int
}

func (e statusError) Error() string {
	return fmt.Sprintf("unexpected HTTP status %d", e.code)
}

func (c *Client) doWithRetry(
	ctx context.Context,
	rawURL string,
	consume func(*http.Response) (retryable bool, err error),
) error {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !sleepBackoff(ctx, attempt, c.maxRetries, c.baseBackoff) {
				return ctx.Err()
			}
			continue
		}

		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			lastErr = statusError{code: resp.StatusCode}
			if !isRetryableStatus(resp.StatusCode) {
				return lastErr
			}
			if !sleepBackoff(ctx, attempt, c.maxRetries, c.baseBackoff) {
				return ctx.Err()
			}
			continue
		}

		retryable, err := consume(resp)
		_ = resp.Body.Close()
		if err == nil {
			return nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !retryable || !sleepBackoff(ctx, attempt, c.maxRetries, c.baseBackoff) {
			return lastErr
		}
	}
	return lastErr
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || (code >= 500 && code <= 599)
}

func sleepBackoff(ctx context.Context, attempt, maxRetries int, base time.Duration) bool {
	if attempt >= maxRetries {
		return false
	}
	if base <= 0 {
		return ctx.Err() == nil
	}
	delay := base * time.Duration(attempt+1)
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func writeAtomically(destDir, finalPath string, body io.Reader) error {
	tmpFile, err := os.CreateTemp(destDir, ".yostar-tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmpFile, body); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, finalPath); err != nil {
		// On Windows os.Rename may fail if destination already exists.
		_ = os.Remove(finalPath)
		if err2 := os.Rename(tmpPath, finalPath); err2 != nil {
			return fmt.Errorf("rename temp file: %w", err2)
		}
	}

	cleanup = false
	return nil
}

// ResolveFileName determines a safe, non-duplicated filename with an appropriate image extension.
func ResolveFileName(rawURL, requestedName, contentType string) string {
	urlBase := urlBaseName(rawURL)
	urlExt := knownExt(urlBase)

	name := strings.TrimSpace(requestedName)
	if name == "" {
		name = urlBase
	}

	ext := knownExt(name)
	base := name
	if ext != "" {
		base = name[:len(name)-len(ext)]
		ext = strings.ToLower(ext)
	} else if urlExt != "" {
		ext = strings.ToLower(urlExt)
	} else {
		ext = extFromContentType(contentType)
	}

	sanitizedBase := SanitizeFileName(base)
	return sanitizedBase + ext
}

// SanitizeFileName cleans characters that are invalid or problematic on Windows/POSIX filesystems.
func SanitizeFileName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range strings.TrimSpace(name) {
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
		return "wallpaper"
	}
	return cleaned
}

func urlBaseName(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Path != "" {
		base := path.Base(u.Path)
		if base != "." && base != "/" {
			return base
		}
	}
	return ""
}

func knownExt(name string) string {
	ext := path.Ext(name)
	if ext == "" {
		return ""
	}
	if _, ok := knownFileExts[strings.ToLower(ext)]; ok {
		return ext
	}
	return ""
}

func extFromContentType(contentType string) string {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "jpeg") || strings.Contains(ct, "jpg"):
		return ".jpg"
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "bmp"):
		return ".bmp"
	case strings.Contains(ct, "avif"):
		return ".avif"
	case strings.Contains(ct, "zip"):
		return ".zip"
	default:
		return ""
	}
}
