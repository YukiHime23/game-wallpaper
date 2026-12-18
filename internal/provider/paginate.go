package provider

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const (
	// DefaultPageSize is the standard page size used for paginated list APIs.
	DefaultPageSize    = 50
	maxPaginationPages = 200
)

type pageResult struct {
	Total    int
	RowCount int
	Items    []Item
}

func firstPositive(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

func streamPaginated(
	ctx context.Context,
	rawAPIURL, pageParam, sizeParam string,
	fetcher Fetcher,
	parsePage func([]byte) (pageResult, error),
	emit func(Item) bool,
) error {
	parsedURL, err := url.Parse(rawAPIURL)
	if err != nil {
		return fmt.Errorf("parse API URL %q: %w", rawAPIURL, err)
	}

	pageIndex := 1
	if pageParam != "" {
		if raw := strings.TrimSpace(parsedURL.Query().Get(pageParam)); raw != "" {
			if n, convErr := strconv.Atoi(raw); convErr == nil && n > 0 {
				pageIndex = n
			}
		}
	}

	pageSize := DefaultPageSize
	if sizeParam != "" {
		if raw := strings.TrimSpace(parsedURL.Query().Get(sizeParam)); raw != "" {
			if n, convErr := strconv.Atoi(raw); convErr == nil && n > 0 {
				pageSize = n
			}
		}
	}

	seenRows := 0
	for page := 0; page < maxPaginationPages; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		pageURL := *parsedURL
		q := pageURL.Query()
		if pageParam != "" && (page > 0 || q.Has(pageParam)) {
			q.Set(pageParam, strconv.Itoa(pageIndex))
			pageURL.RawQuery = q.Encode()
		}

		body, err := fetcher.Fetch(ctx, pageURL.String())
		if err != nil {
			return err
		}

		res, err := parsePage(body)
		if err != nil {
			return err
		}

		for _, item := range res.Items {
			if !emit(item) {
				return ctx.Err()
			}
		}

		if res.RowCount == 0 {
			break
		}

		seenRows += res.RowCount
		if res.Total > 0 && seenRows >= res.Total {
			break
		}
		if res.Total <= 0 && (pageSize <= 0 || res.RowCount < pageSize) {
			break
		}
		pageIndex++
	}

	return nil
}
